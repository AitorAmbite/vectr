package storage

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"vectr/internal/models"
)

func TestStoreSaveAndLoadAtomic(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "workspace.json")

	st, err := NewStoreWithPath(path)
	if err != nil {
		t.Fatalf("NewStoreWithPath failed: %v", err)
	}

	// First load seeds defaults
	ws, err := st.Load()
	if err != nil {
		t.Fatalf("Load default failed: %v", err)
	}
	if len(ws.Collections) == 0 || len(ws.Environments) == 0 {
		t.Fatalf("expected seeded defaults")
	}

	ws.ActiveEnvID = "env-local"
	ws.History = append(ws.History, models.HistoryEntry{
		ID:         "h1",
		Method:     "GET",
		URL:        "http://127.0.0.1:8080/health",
		StatusCode: 200,
	})
	if err := st.Save(ws); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat failed: %v", err)
	}
	// Windows uses ACLs and does not expose Unix permission bits through Mode.
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("expected 0600 permissions, got %o", info.Mode().Perm())
	}

	reloaded, err := st.Load()
	if err != nil {
		t.Fatalf("Reload failed: %v", err)
	}
	if reloaded.ActiveEnvID != "env-local" || len(reloaded.History) != 1 {
		t.Fatalf("unexpected reloaded workspace: %+v", reloaded)
	}
}
