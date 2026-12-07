package storage

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"

	"vectr/internal/models"
)

const maxHistoryEntries = 100

// Store handles atomic, thread-safe local persistence of workspace data.
type Store struct {
	mu   sync.RWMutex
	path string
}

// NewStore creates a Store backed by the user's OS config directory.
func NewStore() (*Store, error) {
	baseDir, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(baseDir, "vectr")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	return &Store{
		path: filepath.Join(dir, "workspace.json"),
	}, nil
}

// NewStoreWithPath creates a Store at a specific file path (useful for tests).
func NewStoreWithPath(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	return &Store{path: path}, nil
}

// Load reads workspace state from disk, seeding defaults if no file exists yet.
func (s *Store) Load() (models.WorkspaceData, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	raw, err := os.ReadFile(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return defaultWorkspace(), nil
		}
		return models.WorkspaceData{}, err
	}

	var data models.WorkspaceData
	if err := json.Unmarshal(raw, &data); err != nil {
		return defaultWorkspace(), nil
	}
	normalizeWorkspace(&data)
	return data, nil
}

// Save atomically persists workspace state to disk with 0600 permissions.
func (s *Store) Save(data models.WorkspaceData) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	normalizeWorkspace(&data)
	if len(data.History) > maxHistoryEntries {
		data.History = data.History[:maxHistoryEntries]
	}

	encoded, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}

	return WriteFileAtomic(s.path, encoded)
}

// WriteFileAtomic writes data to path atomically with 0600 permissions.
func WriteFileAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	tmpFile, err := os.CreateTemp(dir, ".vectr-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmpFile.Name()
	cleanup := func() {
		_ = tmpFile.Close()
		_ = os.Remove(tmpPath)
	}
	if err := tmpFile.Chmod(0o600); err != nil {
		cleanup()
		return err
	}
	if _, err := tmpFile.Write(data); err != nil {
		cleanup()
		return err
	}
	if err := tmpFile.Sync(); err != nil {
		cleanup()
		return err
	}
	if err := tmpFile.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	return nil
}

func normalizeWorkspace(d *models.WorkspaceData) {
	if d.Collections == nil {
		d.Collections = []models.Collection{}
	}
	if d.Environments == nil {
		d.Environments = []models.Environment{}
	}
	if d.History == nil {
		d.History = []models.HistoryEntry{}
	}
	for i := range d.Collections {
		if d.Collections[i].Requests == nil {
			d.Collections[i].Requests = []models.RequestSpec{}
		}
	}
	for i := range d.Environments {
		if d.Environments[i].Variables == nil {
			d.Environments[i].Variables = []models.KeyValue{}
		}
	}
}

func defaultWorkspace() models.WorkspaceData {
	return models.WorkspaceData{
		ActiveEnvID: "env-prod",
		Environments: []models.Environment{
			{
				ID:   "env-prod",
				Name: "PUBLIC DEMO",
				Variables: []models.KeyValue{
					{ID: "v1", Key: "base_url", Value: "https://jsonplaceholder.typicode.com", Enabled: true},
					{ID: "v2", Key: "httpbin", Value: "https://httpbin.org", Enabled: true},
					{ID: "v3", Key: "api_token", Value: "vctr_live_demo_9821", Enabled: true},
				},
			},
			{
				ID:   "env-local",
				Name: "LOCALHOST",
				Variables: []models.KeyValue{
					{ID: "v4", Key: "base_url", Value: "http://127.0.0.1:8080", Enabled: true},
					{ID: "v5", Key: "api_token", Value: "dev_token_local", Enabled: true},
				},
			},
		},
		Collections: []models.Collection{
			{
				ID:   "col-core",
				Name: "CORE API",
				Requests: []models.RequestSpec{
					{
						ID:           "req-get-users",
						CollectionID: "col-core",
						Name:         "List Users",
						Method:       "GET",
						URL:          "{{base_url}}/users",
						Params: []models.KeyValue{
							{ID: "p1", Key: "_limit", Value: "5", Enabled: true},
						},
						Headers: []models.KeyValue{
							{ID: "h1", Key: "Accept", Value: "application/json", Enabled: true},
						},
						Auth:            models.AuthConfig{Type: "none", APIKeyIn: "header"},
						Body:            models.BodyConfig{Type: "none", FormParams: []models.KeyValue{}},
						TimeoutMs:       15000,
						FollowRedirects: true,
					},
					{
						ID:           "req-create-post",
						CollectionID: "col-core",
						Name:         "Create Post",
						Method:       "POST",
						URL:          "{{base_url}}/posts",
						Params:       []models.KeyValue{},
						Headers: []models.KeyValue{
							{ID: "h2", Key: "Accept", Value: "application/json", Enabled: true},
						},
						Auth: models.AuthConfig{
							Type:     "bearer",
							Token:    "{{api_token}}",
							APIKeyIn: "header",
						},
						Body: models.BodyConfig{
							Type:       "json",
							Content:    "{\n  \"title\": \"VECTR Benchmark\",\n  \"body\": \"Zero bloat HTTP client\",\n  \"userId\": 1\n}",
							FormParams: []models.KeyValue{},
						},
						TimeoutMs:       15000,
						FollowRedirects: true,
					},
					{
						ID:           "req-delete-post",
						CollectionID: "col-core",
						Name:         "Delete Post",
						Method:       "DELETE",
						URL:          "{{base_url}}/posts/1",
						Params:       []models.KeyValue{},
						Headers:      []models.KeyValue{},
						Auth:         models.AuthConfig{Type: "none", APIKeyIn: "header"},
						Body:         models.BodyConfig{Type: "none", FormParams: []models.KeyValue{}},
						TimeoutMs:       15000,
						FollowRedirects: true,
					},
				},
			},
		},
		History: []models.HistoryEntry{},
	}
}
