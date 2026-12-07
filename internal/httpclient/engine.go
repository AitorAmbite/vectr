package httpclient

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/http/httpguts"

	"vectr/internal/models"
)

const (
	defaultTimeoutMs   = 30000
	maxTimeoutMs       = 300000
	maxResponseBytes   = 10 * 1024 * 1024 // 10 MB hard cap to prevent OOM
	maxUploadFileBytes = 50 * 1024 * 1024 // 50 MB cap per multipart file
	maxRedirects       = 10
	defaultUserAgent   = "VECTR/1.0"
)

var (
	varPattern     = regexp.MustCompile(`\{\{\s*([a-zA-Z0-9_.-]+)\s*\}\}`)
	allowedMethods = map[string]bool{
		http.MethodGet:     true,
		http.MethodPost:    true,
		http.MethodPut:     true,
		http.MethodPatch:   true,
		http.MethodDelete:  true,
		http.MethodHead:    true,
		http.MethodOptions: true,
	}
)

// Engine executes HTTP requests with pooled transports and per-request cancellation.
type Engine struct {
	stdTransport      *http.Transport
	insecureTransport *http.Transport

	mu      sync.Mutex
	cancels map[string]context.CancelFunc
}

// NewEngine initializes an HTTP engine with tuned connection pools.
func NewEngine() *Engine {
	return &Engine{
		stdTransport: newTransport(false),
		cancels:      make(map[string]context.CancelFunc),
	}
}

func newTransport(insecure bool) *http.Transport {
	return &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   10 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          20,
		MaxIdleConnsPerHost:   6,
		IdleConnTimeout:       60 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		TLSClientConfig: &tls.Config{
			MinVersion:         tls.VersionTLS12,
			InsecureSkipVerify: insecure, //nolint:gosec // Explicitly opt-in per request for local/self-signed dev targets.
		},
	}
}

func (e *Engine) getInsecureTransport() *http.Transport {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.insecureTransport == nil {
		e.insecureTransport = newTransport(true)
	}
	return e.insecureTransport
}

// Cancel aborts an in-flight request by ID.
func (e *Engine) Cancel(requestID string) bool {
	e.mu.Lock()
	cancel, ok := e.cancels[requestID]
	if ok {
		delete(e.cancels, requestID)
	}
	e.mu.Unlock()
	if ok {
		cancel()
	}
	return ok
}

// Execute sends an HTTP request and returns a structured ResponseResult.
func (e *Engine) Execute(reqSpec models.RequestSpec, env *models.Environment) models.ResponseResult {
	now := time.Now().UnixMilli()
	vars := envMap(env)

	method := normalizeMethod(reqSpec.Method)
	if !allowedMethods[method] {
		return errResult(now, "", fmt.Sprintf("unsupported HTTP method: %s", method))
	}

	resolvedURL, err := buildURL(reqSpec, vars)
	if err != nil {
		return errResult(now, "", err.Error())
	}

	bodyReader, defaultContentType, err := buildBody(reqSpec.Body, vars)
	if err != nil {
		return errResult(now, resolvedURL, err.Error())
	}

	headers, err := resolveHeaders(reqSpec, vars, defaultContentType, true)
	if err != nil {
		return errResult(now, resolvedURL, err.Error())
	}

	timeoutMs := reqSpec.TimeoutMs
	if timeoutMs <= 0 {
		timeoutMs = defaultTimeoutMs
	} else if timeoutMs > maxTimeoutMs {
		timeoutMs = maxTimeoutMs
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeoutMs)*time.Millisecond)
	if reqSpec.ID != "" {
		e.mu.Lock()
		if prev, exists := e.cancels[reqSpec.ID]; exists {
			prev()
		}
		e.cancels[reqSpec.ID] = cancel
		e.mu.Unlock()
		defer func() {
			e.mu.Lock()
			delete(e.cancels, reqSpec.ID)
			e.mu.Unlock()
			cancel()
		}()
	} else {
		defer cancel()
	}

	var (
		dnsStart, connStart, tlsStart, wroteReq, firstByte time.Time
		dnsDur, connDur, tlsDur                            time.Duration
		reusedConn                                         bool
	)
	trace := &httptrace.ClientTrace{
		GotConn: func(info httptrace.GotConnInfo) {
			reusedConn = info.Reused
		},
		DNSStart: func(_ httptrace.DNSStartInfo) { dnsStart = time.Now() },
		DNSDone: func(_ httptrace.DNSDoneInfo) {
			if !dnsStart.IsZero() {
				dnsDur = time.Since(dnsStart)
			}
		},
		ConnectStart: func(_, _ string) { connStart = time.Now() },
		ConnectDone: func(_, _ string, _ error) {
			if !connStart.IsZero() {
				connDur = time.Since(connStart)
			}
		},
		TLSHandshakeStart: func() { tlsStart = time.Now() },
		TLSHandshakeDone: func(_ tls.ConnectionState, _ error) {
			if !tlsStart.IsZero() {
				tlsDur = time.Since(tlsStart)
			}
		},
		WroteRequest: func(_ httptrace.WroteRequestInfo) { wroteReq = time.Now() },
		GotFirstResponseByte: func() {
			if firstByte.IsZero() {
				firstByte = time.Now()
			}
		},
	}

	httpReq, err := http.NewRequestWithContext(httptrace.WithClientTrace(ctx, trace), method, resolvedURL, bodyReader)
	if err != nil {
		return errResult(now, resolvedURL, fmt.Sprintf("invalid request: %v", err))
	}
	for _, h := range headers {
		httpReq.Header.Add(h.Key, h.Value)
	}

	transport := e.stdTransport
	if reqSpec.InsecureTLS {
		transport = e.getInsecureTransport()
	}

	apiKeyHeader := ""
	if reqSpec.Auth.Type == "apikey" && reqSpec.Auth.APIKeyIn != "query" {
		apiKeyHeader = strings.TrimSpace(Interpolate(reqSpec.Auth.APIKeyName, vars))
	}

	client := &http.Client{
		Transport: transport,
		CheckRedirect: func(next *http.Request, via []*http.Request) error {
			if !reqSpec.FollowRedirects {
				return http.ErrUseLastResponse
			}
			if next.URL.Scheme != "http" && next.URL.Scheme != "https" {
				return fmt.Errorf("blocked redirect to unsupported scheme: %s", next.URL.Scheme)
			}
			if len(via) >= maxRedirects {
				return errors.New("stopped after 10 redirects")
			}
			// Strip sensitive auth headers on cross-origin redirects.
			if len(via) > 0 && !strings.EqualFold(next.URL.Host, via[0].URL.Host) {
				next.Header.Del("Authorization")
				next.Header.Del("Cookie")
				if apiKeyHeader != "" {
					next.Header.Del(apiKeyHeader)
				}
			}
			return nil
		},
	}

	start := time.Now()
	resp, err := client.Do(httpReq)
	durationMs := time.Since(start).Milliseconds()
	if err != nil {
		msg := err.Error()
		if errors.Is(err, context.Canceled) {
			msg = "Request cancelled"
		}
		return models.ResponseResult{
			Error:       msg,
			DurationMs:  durationMs,
			ResolvedURL: resolvedURL,
			Timestamp:   now,
		}
	}
	defer resp.Body.Close()

	rawBody, readErr := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	end := time.Now()
	totalMs := end.Sub(start).Milliseconds()
	if readErr != nil {
		return models.ResponseResult{
			StatusCode:  resp.StatusCode,
			StatusText:  statusPhrase(resp.StatusCode, resp.Status),
			Proto:       resp.Proto,
			Error:       fmt.Sprintf("failed reading response body: %v", readErr),
			DurationMs:  totalMs,
			ResolvedURL: resolvedURL,
			Timestamp:   now,
		}
	}

	var ttfbMs, downloadMs int64
	if !firstByte.IsZero() {
		if !wroteReq.IsZero() && firstByte.After(wroteReq) {
			ttfbMs = firstByte.Sub(wroteReq).Milliseconds()
		} else {
			ttfbMs = firstByte.Sub(start).Milliseconds()
		}
		downloadMs = end.Sub(firstByte).Milliseconds()
	}

	truncated := len(rawBody) > maxResponseBytes
	if truncated {
		rawBody = rawBody[:maxResponseBytes]
	}

	return models.ResponseResult{
		StatusCode:  resp.StatusCode,
		StatusText:  statusPhrase(resp.StatusCode, resp.Status),
		Proto:       resp.Proto,
		Body:        string(rawBody),
		ContentType: resp.Header.Get("Content-Type"),
		Headers:     flattenHeaders(resp.Header),
		DurationMs:  totalMs,
		Timing: models.TimingBreakdown{
			DNSMs:      dnsDur.Milliseconds(),
			ConnectMs:  connDur.Milliseconds(),
			TLSMs:      tlsDur.Milliseconds(),
			TTFBMs:     ttfbMs,
			DownloadMs: downloadMs,
			TotalMs:    totalMs,
			ReusedConn: reusedConn,
		},
		SizeBytes:   int64(len(rawBody)),
		Truncated:   truncated,
		ResolvedURL: resolvedURL,
		Timestamp:   now,
	}
}

func normalizeMethod(m string) string {
	m = strings.ToUpper(strings.TrimSpace(m))
	if m == "" {
		return http.MethodGet
	}
	return m
}

func errResult(ts int64, resolvedURL, msg string) models.ResponseResult {
	return models.ResponseResult{
		Error:       msg,
		ResolvedURL: resolvedURL,
		Timestamp:   ts,
	}
}

func statusPhrase(code int, full string) string {
	if text := http.StatusText(code); text != "" {
		return text
	}
	if parts := strings.SplitN(full, " ", 2); len(parts) == 2 {
		return parts[1]
	}
	return full
}

func envMap(env *models.Environment) map[string]string {
	m := make(map[string]string)
	if env == nil {
		return m
	}
	for _, kv := range env.Variables {
		if kv.Enabled && strings.TrimSpace(kv.Key) != "" {
			m[strings.TrimSpace(kv.Key)] = kv.Value
		}
	}
	return m
}

// Interpolate replaces {{var}} tokens using the provided variable map.
func Interpolate(input string, vars map[string]string) string {
	if len(vars) == 0 || !strings.Contains(input, "{{") {
		return input
	}
	return varPattern.ReplaceAllStringFunc(input, func(match string) string {
		if sub := varPattern.FindStringSubmatch(match); len(sub) == 2 {
			if val, ok := vars[sub[1]]; ok {
				return val
			}
		}
		return match
	})
}

func buildURL(req models.RequestSpec, vars map[string]string) (string, error) {
	raw := strings.TrimSpace(Interpolate(req.URL, vars))
	if raw == "" {
		return "", errors.New("URL is required")
	}

	if !strings.Contains(raw, "://") {
		if strings.HasPrefix(raw, "localhost") || strings.HasPrefix(raw, "127.0.0.1") || strings.HasPrefix(raw, "[::1]") {
			raw = "http://" + raw
		} else {
			raw = "https://" + raw
		}
	}

	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("invalid URL: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", fmt.Errorf("unsupported URL scheme: %s (only http and https are allowed)", u.Scheme)
	}
	if u.Host == "" {
		return "", errors.New("URL host is required")
	}

	q := u.Query()
	for _, p := range req.Params {
		if !p.Enabled {
			continue
		}
		if k := strings.TrimSpace(Interpolate(p.Key, vars)); k != "" {
			q.Set(k, Interpolate(p.Value, vars))
		}
	}

	if req.Auth.Type == "apikey" && req.Auth.APIKeyIn == "query" {
		if k := strings.TrimSpace(Interpolate(req.Auth.APIKeyName, vars)); k != "" {
			q.Set(k, Interpolate(req.Auth.APIKeyValue, vars))
		}
	}

	u.RawQuery = q.Encode()
	return u.String(), nil
}

func buildBody(body models.BodyConfig, vars map[string]string) (io.Reader, string, error) {
	switch body.Type {
	case "", "none":
		return nil, "", nil
	case "json":
		return strings.NewReader(Interpolate(body.Content, vars)), "application/json", nil
	case "raw":
		return strings.NewReader(Interpolate(body.Content, vars)), "text/plain; charset=utf-8", nil
	case "urlencoded":
		form := url.Values{}
		for _, kv := range body.FormParams {
			if !kv.Enabled {
				continue
			}
			if k := strings.TrimSpace(Interpolate(kv.Key, vars)); k != "" {
				form.Add(k, Interpolate(kv.Value, vars))
			}
		}
		return strings.NewReader(form.Encode()), "application/x-www-form-urlencoded", nil
	case "multipart":
		return buildMultipartBody(body.Multipart, vars)
	default:
		return nil, "", fmt.Errorf("unsupported body type: %s", body.Type)
	}
}

func buildMultipartBody(parts []models.MultipartPart, vars map[string]string) (io.Reader, string, error) {
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)

	for _, p := range parts {
		if !p.Enabled {
			continue
		}
		key := strings.TrimSpace(Interpolate(p.Key, vars))
		if key == "" {
			continue
		}
		val := Interpolate(p.Value, vars)
		if p.Type == "file" {
			if strings.TrimSpace(val) == "" {
				continue
			}
			f, err := os.Open(val)
			if err != nil {
				return nil, "", fmt.Errorf("failed to open multipart file %q: %w", val, err)
			}
			part, err := mw.CreateFormFile(key, filepath.Base(val))
			if err != nil {
				_ = f.Close()
				return nil, "", err
			}
			written, copyErr := io.Copy(part, io.LimitReader(f, maxUploadFileBytes+1))
			_ = f.Close()
			if copyErr != nil {
				return nil, "", fmt.Errorf("failed to read multipart file %q: %w", val, copyErr)
			}
			if written > maxUploadFileBytes {
				return nil, "", fmt.Errorf("multipart file %q exceeds 50 MB limit", filepath.Base(val))
			}
		} else {
			if err := mw.WriteField(key, val); err != nil {
				return nil, "", err
			}
		}
	}

	if err := mw.Close(); err != nil {
		return nil, "", err
	}
	return &buf, mw.FormDataContentType(), nil
}

func validateHeaderKV(k, v string) error {
	if !httpguts.ValidHeaderFieldName(k) {
		return fmt.Errorf("invalid header name: %q", k)
	}
	if !httpguts.ValidHeaderFieldValue(v) {
		return fmt.Errorf("invalid header value for %q: contains illegal characters", k)
	}
	return nil
}

// resolveHeaders builds the final validated header list (user headers + defaults + auth).
// Shared by Execute and ExportCurl to keep header/auth semantics 100% DRY.
func resolveHeaders(req models.RequestSpec, vars map[string]string, defaultContentType string, includeDefaultUA bool) ([]models.KeyValue, error) {
	out := make([]models.KeyValue, 0, len(req.Headers)+3)
	hasContentType := false
	hasUserAgent := false

	appendValidated := func(k, v string) error {
		if err := validateHeaderKV(k, v); err != nil {
			return err
		}
		out = append(out, models.KeyValue{Key: k, Value: v, Enabled: true})
		return nil
	}

	for _, h := range req.Headers {
		if !h.Enabled {
			continue
		}
		k := strings.TrimSpace(Interpolate(h.Key, vars))
		if k == "" {
			continue
		}
		if strings.EqualFold(k, "Content-Type") {
			hasContentType = true
		}
		if strings.EqualFold(k, "User-Agent") {
			hasUserAgent = true
		}
		if err := appendValidated(k, Interpolate(h.Value, vars)); err != nil {
			return nil, err
		}
	}

	if defaultContentType != "" && !hasContentType {
		out = append(out, models.KeyValue{Key: "Content-Type", Value: defaultContentType, Enabled: true})
	}
	if includeDefaultUA && !hasUserAgent {
		out = append(out, models.KeyValue{Key: "User-Agent", Value: defaultUserAgent, Enabled: true})
	}

	switch req.Auth.Type {
	case "bearer":
		if tok := strings.TrimSpace(Interpolate(req.Auth.Token, vars)); tok != "" {
			if err := appendValidated("Authorization", "Bearer "+tok); err != nil {
				return nil, err
			}
		}
	case "basic":
		user := Interpolate(req.Auth.Username, vars)
		pass := Interpolate(req.Auth.Password, vars)
		encoded := base64.StdEncoding.EncodeToString([]byte(user + ":" + pass))
		out = append(out, models.KeyValue{Key: "Authorization", Value: "Basic " + encoded, Enabled: true})
	case "apikey":
		if req.Auth.APIKeyIn != "query" {
			if k := strings.TrimSpace(Interpolate(req.Auth.APIKeyName, vars)); k != "" {
				if err := appendValidated(k, Interpolate(req.Auth.APIKeyValue, vars)); err != nil {
					return nil, err
				}
			}
		}
	}

	return out, nil
}

func flattenHeaders(h http.Header) []models.KeyValue {
	keys := make([]string, 0, len(h))
	for k := range h {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	out := make([]models.KeyValue, 0, len(keys))
	for _, k := range keys {
		for i, v := range h[k] {
			out = append(out, models.KeyValue{
				ID:      fmt.Sprintf("%s-%d", k, i),
				Key:     k,
				Value:   v,
				Enabled: true,
			})
		}
	}
	return out
}
