package httpclient

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"vectr/internal/models"
)

func TestEngineExecute_InterpolationHeadersAndJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Query().Get("page") != "2" {
			t.Errorf("expected query page=2, got %q", r.URL.Query().Get("page"))
		}
		if r.Header.Get("Authorization") != "Bearer secret123" {
			t.Errorf("unexpected auth header: %q", r.Header.Get("Authorization"))
		}
		if r.Header.Get("X-Custom") != "hello" {
			t.Errorf("unexpected custom header: %q", r.Header.Get("X-Custom"))
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "path": r.URL.Path})
	}))
	defer srv.Close()

	env := &models.Environment{
		ID:   "e1",
		Name: "TEST",
		Variables: []models.KeyValue{
			{Key: "host", Value: srv.URL, Enabled: true},
			{Key: "tok", Value: "secret123", Enabled: true},
		},
	}

	eng := NewEngine()
	res := eng.Execute(models.RequestSpec{
		ID:     "r1",
		Method: "POST",
		URL:    "{{host}}/items",
		Params: []models.KeyValue{
			{Key: "page", Value: "2", Enabled: true},
			{Key: "disabled", Value: "1", Enabled: false},
		},
		Headers: []models.KeyValue{
			{Key: "X-Custom", Value: "hello", Enabled: true},
		},
		Auth: models.AuthConfig{Type: "bearer", Token: "{{tok}}"},
		Body: models.BodyConfig{Type: "json", Content: `{"name":"test"}`},
	}, env)

	if res.Error != "" {
		t.Fatalf("unexpected error: %s", res.Error)
	}
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201, got %d", res.StatusCode)
	}
	if !strings.Contains(res.Body, `"ok":true`) {
		t.Fatalf("unexpected body: %s", res.Body)
	}
}

func TestEngineExecute_RejectsBadSchemeAndHeaderInjection(t *testing.T) {
	eng := NewEngine()

	res := eng.Execute(models.RequestSpec{
		Method: "GET",
		URL:    "file:///etc/passwd",
	}, nil)
	if !strings.Contains(res.Error, "unsupported URL scheme") {
		t.Fatalf("expected unsupported URL scheme error, got: %q", res.Error)
	}

	res2 := eng.Execute(models.RequestSpec{
		Method: "GET",
		URL:    "http://127.0.0.1:9999",
		Headers: []models.KeyValue{
			{Key: "X-Evil", Value: "foo\r\nInjected: bar", Enabled: true},
		},
	}, nil)
	if !strings.Contains(res2.Error, "illegal characters") {
		t.Fatalf("expected illegal header error, got: %q", res2.Error)
	}
}

func TestCurlRoundTripAndEscaping(t *testing.T) {
	req := models.RequestSpec{
		Method: "POST",
		URL:    "https://api.example.com/v1/orders",
		Headers: []models.KeyValue{
			{Key: "X-Tenant", Value: "acme's", Enabled: true},
		},
		Auth: models.AuthConfig{Type: "bearer", Token: "tok_abc"},
		Body: models.BodyConfig{Type: "json", Content: `{"item":"bolt"}`},
	}

	exported := ExportCurl(req, nil)
	if !strings.Contains(exported, `'X-Tenant: acme'\''s'`) {
		t.Fatalf("expected single quote escaping in cURL export, got:\n%s", exported)
	}

	imported, err := ImportCurl(exported)
	if err != nil {
		t.Fatalf("ImportCurl failed: %v", err)
	}
	if imported.Method != "POST" {
		t.Fatalf("expected POST, got %s", imported.Method)
	}
	if imported.Auth.Type != "bearer" || imported.Auth.Token != "tok_abc" {
		t.Fatalf("expected bearer auth parsed, got %+v", imported.Auth)
	}
	if imported.Body.Type != "json" || imported.Body.Content != `{"item":"bolt"}` {
		t.Fatalf("expected json body parsed, got %+v", imported.Body)
	}
}

func TestEngineExecute_StripsAPIKeyOnCrossOriginRedirect(t *testing.T) {
	var leakedKey string
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		leakedKey = r.Header.Get("X-API-Key")
		w.WriteHeader(http.StatusOK)
	}))
	defer target.Close()

	redirector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL+"/final", http.StatusFound)
	}))
	defer redirector.Close()

	eng := NewEngine()
	res := eng.Execute(models.RequestSpec{
		Method:          "GET",
		URL:             redirector.URL,
		FollowRedirects: true,
		Auth: models.AuthConfig{
			Type:        "apikey",
			APIKeyName:  "X-API-Key",
			APIKeyValue: "top-secret-key",
			APIKeyIn:    "header",
		},
	}, nil)

	if res.Error != "" || res.StatusCode != http.StatusOK {
		t.Fatalf("unexpected result: status=%d err=%q", res.StatusCode, res.Error)
	}
	if leakedKey != "" {
		t.Fatalf("X-API-Key leaked across redirect to different host: %q", leakedKey)
	}
}

func TestEngineExecute_MultipartUpload(t *testing.T) {
	tmpFile := filepath.Join(t.TempDir(), "sample.txt")
	if err := os.WriteFile(tmpFile, []byte("hello-multipart-file"), 0o600); err != nil {
		t.Fatalf("write temp file: %v", err)
	}

	var gotField, gotFileName, gotFileContent string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Errorf("ParseMultipartForm: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		gotField = r.FormValue("note")
		f, hdr, err := r.FormFile("attachment")
		if err != nil {
			t.Errorf("FormFile: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		defer f.Close()
		gotFileName = hdr.Filename
		b, _ := io.ReadAll(f)
		gotFileContent = string(b)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	eng := NewEngine()
	res := eng.Execute(models.RequestSpec{
		Method: "POST",
		URL:    srv.URL + "/upload",
		Body: models.BodyConfig{
			Type: "multipart",
			Multipart: []models.MultipartPart{
				{Key: "note", Value: "demo", Type: "text", Enabled: true},
				{Key: "attachment", Value: tmpFile, Type: "file", Enabled: true},
			},
		},
	}, nil)

	if res.Error != "" || res.StatusCode != http.StatusOK {
		t.Fatalf("unexpected result: status=%d err=%q", res.StatusCode, res.Error)
	}
	if gotField != "demo" || gotFileName != "sample.txt" || gotFileContent != "hello-multipart-file" {
		t.Fatalf("unexpected multipart payload: field=%q name=%q content=%q", gotField, gotFileName, gotFileContent)
	}
}

func TestEngineBenchmarkAndTiming(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	eng := NewEngine()
	req := models.RequestSpec{ID: "b1", Method: "GET", URL: srv.URL}

	single := eng.Execute(req, nil)
	if single.Error != "" || single.Timing.TotalMs < 0 {
		t.Fatalf("unexpected single result/timing: %+v", single)
	}

	bench := eng.Benchmark(req, nil, models.BenchmarkConfig{Requests: 20, Concurrency: 4})
	if bench.Error != "" || bench.Succeeded != 20 || bench.Failed != 0 || bench.StatusCounts["200"] != 20 || bench.RPS <= 0 {
		t.Fatalf("unexpected benchmark result: %+v", bench)
	}
}
