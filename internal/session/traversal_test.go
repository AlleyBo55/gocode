package session

import (
	"os"
	"path/filepath"
	"testing"
)

// A session ID comes from the caller (MCP session_load argument, the
// load-session CLI argument), so it must never be able to name a file
// outside the session directory.
func TestLoadRejectsTraversalSessionID(t *testing.T) {
	root := t.TempDir()
	store := NewSessionStore(filepath.Join(root, "sessions"))
	outside := filepath.Join(root, "outside.json")
	if err := os.WriteFile(outside, []byte(`{"session_id":"x","messages":[{"role":"user","content":"secret"}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Load("../outside"); err == nil {
		t.Fatal("Load(\"../outside\") read a file outside the session directory")
	}
}

func TestSaveRejectsTraversalSessionID(t *testing.T) {
	root := t.TempDir()
	store := NewSessionStore(filepath.Join(root, "sessions"))
	if _, err := store.Save(StoredSession{SessionID: "../escape"}); err == nil {
		t.Fatal("Save with a traversal session ID succeeded")
	}
	if _, err := os.Stat(filepath.Join(root, "escape.json")); !os.IsNotExist(err) {
		t.Fatalf("Save wrote outside the session directory (stat err = %v)", err)
	}
}
