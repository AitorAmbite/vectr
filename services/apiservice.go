package services

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"vectr/internal/httpclient"
	"vectr/internal/importer"
	"vectr/internal/models"
	"vectr/internal/storage"
)

const maxImportBytes = 10 * 1024 * 1024 // 10 MB cap for imported collection files

// APIService exposes HTTP execution, workspace persistence, and cURL utilities to Wails3.
type APIService struct {
	engine *httpclient.Engine
	store  *storage.Store
}

// NewAPIService constructs the service with its HTTP engine and local store.
func NewAPIService(store *storage.Store) *APIService {
	return &APIService{
		engine: httpclient.NewEngine(),
		store:  store,
	}
}

func (s *APIService) findEnvironment(ws *models.WorkspaceData, envID string) *models.Environment {
	if envID == "" || ws == nil {
		return nil
	}
	for i := range ws.Environments {
		if ws.Environments[i].ID == envID {
			return &ws.Environments[i]
		}
	}
	return nil
}

// LoadWorkspace returns the persisted workspace state.
func (s *APIService) LoadWorkspace() (models.WorkspaceData, error) {
	return s.store.Load()
}

// SaveWorkspace persists the workspace state to disk.
func (s *APIService) SaveWorkspace(data models.WorkspaceData) error {
	return s.store.Save(data)
}

// SendRequest executes an HTTP request using the specified environment for variable interpolation.
func (s *APIService) SendRequest(req models.RequestSpec, envID string) models.ResponseResult {
	ws, loadErr := s.store.Load()
	var activeEnv *models.Environment
	if loadErr == nil {
		activeEnv = s.findEnvironment(&ws, envID)
	}

	res := s.engine.Execute(req, activeEnv)

	if loadErr == nil && res.Error != "Request cancelled" {
		targetURL := res.ResolvedURL
		if targetURL == "" {
			targetURL = req.URL
		}
		entry := models.HistoryEntry{
			ID:         fmt.Sprintf("hist-%d", time.Now().UnixNano()),
			Timestamp:  res.Timestamp,
			Method:     req.Method,
			URL:        targetURL,
			StatusCode: res.StatusCode,
			DurationMs: res.DurationMs,
			SizeBytes:  res.SizeBytes,
			Request:    redactForHistory(req),
		}
		ws.History = append([]models.HistoryEntry{entry}, ws.History...)
		_ = s.store.Save(ws)
	}

	return res
}

// CancelRequest aborts an in-flight HTTP request by ID.
func (s *APIService) CancelRequest(requestID string) bool {
	return s.engine.Cancel(requestID)
}

// ExportCurl generates a POSIX-safe cURL command for the given request.
func (s *APIService) ExportCurl(req models.RequestSpec, envID string) string {
	var activeEnv *models.Environment
	if ws, err := s.store.Load(); err == nil {
		activeEnv = s.findEnvironment(&ws, envID)
	}
	return httpclient.ExportCurl(req, activeEnv)
}

// ImportCurl parses a cURL string into a RequestSpec.
func (s *APIService) ImportCurl(raw string) (models.RequestSpec, error) {
	return httpclient.ImportCurl(raw)
}

// ExportCollectionsJSON returns formatted JSON for all collections (or one collection if collectionID is set).
func (s *APIService) ExportCollectionsJSON(collectionID string) (string, error) {
	ws, err := s.store.Load()
	if err != nil {
		return "", err
	}
	cols := ws.Collections
	if collectionID != "" {
		cols = nil
		for _, c := range ws.Collections {
			if c.ID == collectionID {
				cols = []models.Collection{c}
				break
			}
		}
		if len(cols) == 0 {
			return "", fmt.Errorf("collection not found: %s", collectionID)
		}
	}

	payload := struct {
		Schema      string              `json:"schema"`
		ExportedAt  string              `json:"exportedAt"`
		Collections []models.Collection `json:"collections"`
	}{
		Schema:      "vectr.collections/v1",
		ExportedAt:  time.Now().UTC().Format(time.RFC3339),
		Collections: cols,
	}
	encoded, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return "", err
	}
	return string(encoded), nil
}

// ExportCollections opens a native save dialog and writes the exported collections JSON to disk (0600).
// Returns the saved path, or an empty string if the user cancelled.
func (s *APIService) ExportCollections(collectionID string) (string, error) {
	raw, err := s.ExportCollectionsJSON(collectionID)
	if err != nil {
		return "", err
	}

	app := application.Get()
	if app == nil {
		return "", fmt.Errorf("native save dialog unavailable outside desktop runtime")
	}

	dialog := app.Dialog.SaveFile().
		SetFilename("vectr-collections.json").
		AddFilter("JSON Files", "*.json")

	if win := app.Window.Current(); win != nil {
		dialog.AttachToWindow(win)
	}

	targetPath, err := dialog.PromptForSingleSelection()
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(targetPath) == "" {
		return "", nil
	}

	if err := storage.WriteFileAtomic(targetPath, []byte(raw)); err != nil {
		return "", err
	}
	return targetPath, nil
}

// ImportCollectionsFromJSON parses and merges VECTR or Postman v2.1 JSON into the workspace.
func (s *APIService) ImportCollectionsFromJSON(raw string) (models.WorkspaceData, error) {
	cols, err := importer.ParseCollections([]byte(raw))
	if err != nil {
		return models.WorkspaceData{}, err
	}
	ws, err := s.store.Load()
	if err != nil {
		return models.WorkspaceData{}, err
	}
	ws.Collections = append(ws.Collections, cols...)
	if err := s.store.Save(ws); err != nil {
		return models.WorkspaceData{}, err
	}
	return ws, nil
}

// ImportCollections opens a native file picker for a VECTR or Postman v2.1 JSON file and imports it.
func (s *APIService) ImportCollections() (models.WorkspaceData, error) {
	app := application.Get()
	if app == nil {
		return models.WorkspaceData{}, fmt.Errorf("native file dialog unavailable outside desktop runtime")
	}

	dialog := app.Dialog.OpenFile().
		SetTitle("Import Collections (VECTR / Postman v2.1)").
		AddFilter("JSON Files", "*.json")
	if win := app.Window.Current(); win != nil {
		dialog.AttachToWindow(win)
	}

	path, err := dialog.PromptForSingleSelection()
	if err != nil {
		return models.WorkspaceData{}, err
	}
	if strings.TrimSpace(path) == "" {
		return s.store.Load()
	}

	f, err := os.Open(path)
	if err != nil {
		return models.WorkspaceData{}, err
	}
	defer f.Close()

	raw, err := io.ReadAll(io.LimitReader(f, maxImportBytes+1))
	if err != nil {
		return models.WorkspaceData{}, err
	}
	if len(raw) > maxImportBytes {
		return models.WorkspaceData{}, fmt.Errorf("import file exceeds 10 MB limit")
	}
	return s.ImportCollectionsFromJSON(string(raw))
}

// PickFile opens a native file picker and returns the selected local file path (for multipart uploads).
func (s *APIService) PickFile() (string, error) {
	app := application.Get()
	if app == nil {
		return "", fmt.Errorf("native file dialog unavailable outside desktop runtime")
	}
	dialog := app.Dialog.OpenFile().SetTitle("Select File to Upload")
	if win := app.Window.Current(); win != nil {
		dialog.AttachToWindow(win)
	}
	return dialog.PromptForSingleSelection()
}

// SaveResponseBody opens a native save dialog and writes the response body atomically to disk (0600).
func (s *APIService) SaveResponseBody(content string, suggestedName string) (string, error) {
	app := application.Get()
	if app == nil {
		return "", fmt.Errorf("native save dialog unavailable outside desktop runtime")
	}
	if strings.TrimSpace(suggestedName) == "" {
		suggestedName = "response.txt"
	}
	dialog := app.Dialog.SaveFile().SetFilename(suggestedName)
	if win := app.Window.Current(); win != nil {
		dialog.AttachToWindow(win)
	}
	targetPath, err := dialog.PromptForSingleSelection()
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(targetPath) == "" {
		return "", nil
	}
	if err := storage.WriteFileAtomic(targetPath, []byte(content)); err != nil {
		return "", err
	}
	return targetPath, nil
}

// RunBenchmark executes a concurrent HTTP load test and returns latency percentiles and RPS.
func (s *APIService) RunBenchmark(req models.RequestSpec, envID string, cfg models.BenchmarkConfig) models.BenchmarkResult {
	var activeEnv *models.Environment
	if ws, err := s.store.Load(); err == nil {
		activeEnv = s.findEnvironment(&ws, envID)
	}
	return s.engine.Benchmark(req, activeEnv, cfg)
}

// CancelBenchmark aborts an active benchmark run for the given request ID.
func (s *APIService) CancelBenchmark(requestID string) bool {
	return s.engine.Cancel("bench:" + requestID)
}

// ImportOpenAPIURL fetches an OpenAPI 3.x / Swagger 2.0 JSON spec from an HTTP(S) URL and imports it.
func (s *APIService) ImportOpenAPIURL(specURL string) (models.WorkspaceData, error) {
	res := s.engine.Execute(models.RequestSpec{
		Method:          "GET",
		URL:             strings.TrimSpace(specURL),
		TimeoutMs:       15000,
		FollowRedirects: true,
	}, nil)
	if res.Error != "" {
		return models.WorkspaceData{}, fmt.Errorf("failed fetching OpenAPI spec: %s", res.Error)
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return models.WorkspaceData{}, fmt.Errorf("OpenAPI endpoint returned HTTP %d %s", res.StatusCode, res.StatusText)
	}
	return s.ImportCollectionsFromJSON(res.Body)
}

func isVarRef(v string) bool {
	t := strings.TrimSpace(v)
	return strings.HasPrefix(t, "{{") && strings.HasSuffix(t, "}}")
}

func isSensitiveHeader(name string) bool {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "authorization", "proxy-authorization", "cookie", "x-api-key", "api-key":
		return true
	default:
		return false
	}
}

// redactForHistory strips literal credentials before persisting to history while keeping {{var}} templates.
func redactForHistory(req models.RequestSpec) models.RequestSpec {
	out := req
	if !isVarRef(out.Auth.Token) {
		out.Auth.Token = ""
	}
	if !isVarRef(out.Auth.Password) {
		out.Auth.Password = ""
	}
	if !isVarRef(out.Auth.APIKeyValue) {
		out.Auth.APIKeyValue = ""
	}
	if len(req.Headers) > 0 {
		out.Headers = make([]models.KeyValue, len(req.Headers))
		for i, h := range req.Headers {
			if isSensitiveHeader(h.Key) && !isVarRef(h.Value) {
				h.Value = ""
			}
			out.Headers[i] = h
		}
	}
	return out
}
