package httpclient

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"math"
	"net/http"
	"sort"
	"strconv"
	"sync"
	"time"

	"vectr/internal/models"
)

const (
	maxBenchRequests    = 5000
	maxBenchConcurrency = 100
)

// Benchmark runs a concurrent HTTP load test using pooled Go workers and returns latency percentiles.
func (e *Engine) Benchmark(reqSpec models.RequestSpec, env *models.Environment, cfg models.BenchmarkConfig) models.BenchmarkResult {
	vars := envMap(env)
	method := normalizeMethod(reqSpec.Method)
	if !allowedMethods[method] {
		return models.BenchmarkResult{Error: fmt.Sprintf("unsupported HTTP method: %s", method)}
	}

	resolvedURL, err := buildURL(reqSpec, vars)
	if err != nil {
		return models.BenchmarkResult{Error: err.Error()}
	}

	bodyReader, defaultCT, err := buildBody(reqSpec.Body, vars)
	if err != nil {
		return models.BenchmarkResult{ResolvedURL: resolvedURL, Error: err.Error()}
	}
	var bodyBytes []byte
	if bodyReader != nil {
		bodyBytes, err = io.ReadAll(bodyReader)
		if err != nil {
			return models.BenchmarkResult{ResolvedURL: resolvedURL, Error: err.Error()}
		}
	}

	headers, err := resolveHeaders(reqSpec, vars, defaultCT, true)
	if err != nil {
		return models.BenchmarkResult{ResolvedURL: resolvedURL, Error: err.Error()}
	}

	total := cfg.Requests
	if total <= 0 {
		total = 50
	} else if total > maxBenchRequests {
		total = maxBenchRequests
	}
	conc := cfg.Concurrency
	if conc <= 0 {
		conc = 10
	} else if conc > maxBenchConcurrency {
		conc = maxBenchConcurrency
	}
	if conc > total {
		conc = total
	}

	timeoutMs := reqSpec.TimeoutMs
	if timeoutMs <= 0 {
		timeoutMs = defaultTimeoutMs
	} else if timeoutMs > maxTimeoutMs {
		timeoutMs = maxTimeoutMs
	}

	transport := e.stdTransport
	if reqSpec.InsecureTLS {
		transport = e.getInsecureTransport()
	}
	client := &http.Client{
		Transport: transport,
		Timeout:   time.Duration(timeoutMs) * time.Millisecond,
	}

	benchCtx, cancel := context.WithCancel(context.Background())
	benchKey := "bench:" + reqSpec.ID
	e.mu.Lock()
	if prev, ok := e.cancels[benchKey]; ok {
		prev()
	}
	e.cancels[benchKey] = cancel
	e.mu.Unlock()
	defer func() {
		e.mu.Lock()
		delete(e.cancels, benchKey)
		e.mu.Unlock()
		cancel()
	}()

	jobs := make(chan struct{}, total)
	for i := 0; i < total; i++ {
		jobs <- struct{}{}
	}
	close(jobs)

	var (
		resMu        sync.Mutex
		latencies    = make([]float64, 0, total)
		statusCounts = make(map[string]int)
		succeeded    int
		failed       int
		wg           sync.WaitGroup
	)

	startAll := time.Now()
	for w := 0; w < conc; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range jobs {
				if benchCtx.Err() != nil {
					return
				}
				var r io.Reader
				if len(bodyBytes) > 0 {
					r = bytes.NewReader(bodyBytes)
				}
				hreq, reqErr := http.NewRequestWithContext(benchCtx, method, resolvedURL, r)
				if reqErr != nil {
					resMu.Lock()
					failed++
					resMu.Unlock()
					continue
				}
				for _, h := range headers {
					hreq.Header.Add(h.Key, h.Value)
				}

				t0 := time.Now()
				resp, doErr := client.Do(hreq)
				latMs := float64(time.Since(t0).Microseconds()) / 1000.0
				if doErr != nil {
					resMu.Lock()
					failed++
					resMu.Unlock()
					continue
				}
				_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxResponseBytes))
				_ = resp.Body.Close()

				resMu.Lock()
				succeeded++
				latencies = append(latencies, latMs)
				statusCounts[strconv.Itoa(resp.StatusCode)]++
				resMu.Unlock()
			}
		}()
	}
	wg.Wait()
	elapsed := time.Since(startAll)
	elapsedMs := elapsed.Milliseconds()
	if elapsedMs == 0 {
		elapsedMs = 1
	}

	out := models.BenchmarkResult{
		TotalRequests: succeeded + failed,
		Succeeded:     succeeded,
		Failed:        failed,
		DurationMs:    elapsedMs,
		RPS:           round2(float64(succeeded+failed) / elapsed.Seconds()),
		StatusCounts:  statusCounts,
		ResolvedURL:   resolvedURL,
	}

	if len(latencies) > 0 {
		sort.Float64s(latencies)
		var sum float64
		for _, v := range latencies {
			sum += v
		}
		out.MinMs = round2(latencies[0])
		out.AvgMs = round2(sum / float64(len(latencies)))
		out.P50Ms = round2(percentile(latencies, 0.50))
		out.P95Ms = round2(percentile(latencies, 0.95))
		out.P99Ms = round2(percentile(latencies, 0.99))
		out.MaxMs = round2(latencies[len(latencies)-1])
	}
	return out
}

func percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	idx := int(math.Ceil(p*float64(len(sorted)))) - 1
	if idx < 0 {
		idx = 0
	}
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}
