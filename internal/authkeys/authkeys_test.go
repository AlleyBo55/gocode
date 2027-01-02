package authkeys

import (
	"os"
	"path/filepath"
	"testing"
)

// `gocode auth generate` in a fresh directory: Load tolerates the missing
// file, so Save must create the .gocode directory instead of failing.
func TestSaveCreatesParentDirectory(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".gocode", "auth_keys.json")
	store := NewStore(path)
	if err := store.Load(); err != nil {
		t.Fatalf("Load on missing file: %v", err)
	}
	if _, err := store.Generate("laptop"); err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if err := store.Save(); err != nil {
		t.Fatalf("Save into a not-yet-existing directory: %v", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("saved file missing: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Fatalf("saved file perm = %o, want 600", perm)
	}

	reloaded := NewStore(path)
	if err := reloaded.Load(); err != nil {
		t.Fatalf("reload: %v", err)
	}
	if len(reloaded.List()) != 1 {
		t.Fatalf("reloaded %d keys, want 1", len(reloaded.List()))
	}
}
