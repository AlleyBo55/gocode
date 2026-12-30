package toolimpl

import (
	"os"
	"path/filepath"
	"testing"
)

// A malformed search pattern is a caller error, not an empty result:
// reporting "No files matched" / "No matches found" sends the model
// looking for files that exist instead of fixing its pattern.
func TestGlobToolInvalidPatternFails(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	tool := &GlobTool{}
	for _, pattern := range []string{"[", "src/[", "**/["} {
		r := tool.Execute(map[string]interface{}{"pattern": pattern, "path": dir})
		if r.Success {
			t.Errorf("pattern %q: want failure, got success %q", pattern, r.Output)
		}
	}
	if r := tool.Execute(map[string]interface{}{"pattern": "*.go", "path": dir}); !r.Success {
		t.Errorf("valid pattern: want success, got %s", r.Error)
	}
}

func TestGrepToolInvalidIncludeFails(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte("needle\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	tool := &GrepTool{}
	r := tool.Execute(map[string]interface{}{"pattern": "needle", "path": dir, "include": "["})
	if r.Success {
		t.Errorf("invalid include: want failure, got success %q", r.Output)
	}
	r = tool.Execute(map[string]interface{}{"pattern": "needle", "path": dir, "include": "*.go"})
	if !r.Success {
		t.Errorf("valid include: want success, got %s", r.Error)
	}
}
