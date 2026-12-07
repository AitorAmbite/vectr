package services

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"vectr/internal/models"
	"vectr/internal/storage"
)

func TestRedactForHistory(t *testing.T) {
	literal := models.RequestSpec{
		Auth: models.AuthConfig{
			Type:        "bearer",
			Token:       "live_secret_token",
			Password:    "hunter2",
			APIKeyValue: "raw_api_key",
		},
		Headers: []models.KeyValue{
			{Key: "Authorization", Value: "Bearer raw", Enabled: true},
			{Key: "X-API-Key", Value: "{{api_key}}", Enabled: true},
			{Key: "Accept", Value: "application/json", Enabled: true},
		},
	}

	got := redactForHistory(literal)
	if got.Auth.Token != "" || got.Auth.Password != "" || got.Auth.APIKeyValue != "" {
		t.Fatalf("expected literal auth secrets redacted, got %+v", got.Auth)
	}
	if got.Headers[0].Value != "" {
		t.Fatalf("expected literal Authorization header redacted, got %q", got.Headers[0].Value)
	}
	if got.Headers[1].Value != "{{api_key}}" {
		t.Fatalf("expected {{var}} header preserved, got %q", got.Headers[1].Value)
	}
	if got.Headers[2].Value != "application/json" {
		t.Fatalf("expected non-sensitive header preserved, got %q", got.Headers[2].Value)
	}
}

func TestExportCollectionsJSON(t *testing.T) {
	st, err := storage.NewStoreWithPath(filepath.Join(t.TempDir(), "ws.json"))
	if err != nil {
		t.Fatalf("NewStoreWithPath failed: %v", err)
	}
	svc := NewAPIService(st)

	raw, err := svc.ExportCollectionsJSON("")
	if err != nil {
		t.Fatalf("ExportCollectionsJSON failed: %v", err)
	}

	var parsed struct {
		Schema      string              `json:"schema"`
		Collections []models.Collection `json:"collections"`
	}
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		t.Fatalf("invalid exported JSON: %v", err)
	}
	if parsed.Schema != "vectr.collections/v1" || len(parsed.Collections) == 0 {
		t.Fatalf("unexpected exported payload: %+v", parsed)
	}
}
