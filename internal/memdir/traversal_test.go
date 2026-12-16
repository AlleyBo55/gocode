package memdir

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Entry IDs are read back from stored files (Age re-saves what Load read),
// so a planted entry must not be able to write outside the memory directory.
func TestSaveRejectsTraversalID(t *testing.T) {
	root := t.TempDir()
	store := NewStoreWithDirs(
		filepath.Join(root, "project"),
		filepath.Join(root, "user"),
		filepath.Join(root, "team"),
	)
	for _, id := range []string{"", "../escape", `..\escape`} {
		entry := MemoryEntry{ID: id, Content: "x", Scope: ScopeProject, CreatedAt: time.Now()}
		if err := store.Save(entry); err == nil {
			t.Errorf("Save with ID %q succeeded, want error", id)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "escape.json")); !os.IsNotExist(err) {
		t.Fatalf("Save wrote outside the memory directory (stat err = %v)", err)
	}
}

func TestSaveOrdinaryID(t *testing.T) {
	root := t.TempDir()
	store := NewStoreWithDirs(
		filepath.Join(root, "project"),
		filepath.Join(root, "user"),
		filepath.Join(root, "team"),
	)
	entry := MemoryEntry{ID: "mem-1", Content: "x", Scope: ScopeProject, CreatedAt: time.Now()}
	if err := store.Save(entry); err != nil {
		t.Fatalf("Save: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "project", "mem-1.json")); err != nil {
		t.Fatalf("entry file not written: %v", err)
	}
}
