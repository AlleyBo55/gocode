package kiro

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGenerateSteeringFileRejectsTraversalName(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "steering")
	cfg := SteeringConfig{Inclusion: "auto", Sections: map[string]string{"S": "body"}}
	if _, err := GenerateSteeringFile(dir, "../escape", cfg); err == nil {
		t.Fatal("GenerateSteeringFile with a traversal name succeeded")
	}
	if _, err := os.Stat(filepath.Join(root, "escape.md")); !os.IsNotExist(err) {
		t.Fatalf("steering file written outside its directory (stat err = %v)", err)
	}
}

func TestGenerateSteeringFileOrdinaryName(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "steering")
	cfg := SteeringConfig{Inclusion: "auto", Sections: map[string]string{"S": "body"}}
	path, err := GenerateSteeringFile(dir, "gocode-runtime", cfg)
	if err != nil {
		t.Fatalf("GenerateSteeringFile: %v", err)
	}
	if want := filepath.Join(dir, "gocode-runtime.md"); path != want {
		t.Fatalf("path = %q, want %q", path, want)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("steering file not written: %v", err)
	}
}
