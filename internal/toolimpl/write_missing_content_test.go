package toolimpl

import (
	"os"
	"path/filepath"
	"testing"
)

// The tool schemas (data/tools.json) list content and new_text as required.
// A call that omits them (or sends a non-string) must fail, not write the
// zero value: that silently truncates the target file / deletes old_text
// while reporting success. An explicit empty string stays valid.
func TestFileWriteMissingContentDoesNotTruncate(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "keep.txt")
	if err := os.WriteFile(path, []byte("important\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	tool := &FileWriteTool{}
	for name, params := range map[string]map[string]interface{}{
		"absent":     {"path": path},
		"non-string": {"path": path, "content": 42.0},
		"null":       {"path": path, "content": nil},
	} {
		r := tool.Execute(params)
		if r.Success {
			t.Errorf("%s content: want failure, got success %q", name, r.Output)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if string(data) != "important\n" {
			t.Errorf("%s content: file became %q, want untouched", name, data)
		}
	}
	// Explicit empty content is a deliberate empty file.
	r := tool.Execute(map[string]interface{}{"path": path, "content": ""})
	if !r.Success {
		t.Fatalf("explicit empty content: want success, got %s", r.Error)
	}
	if data, _ := os.ReadFile(path); len(data) != 0 {
		t.Errorf("explicit empty content: file = %q, want empty", data)
	}
}

func TestFileEditMissingNewTextDoesNotDelete(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "keep.txt")
	if err := os.WriteFile(path, []byte("alpha beta\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	tool := &FileEditTool{}
	for name, params := range map[string]map[string]interface{}{
		"absent":     {"path": path, "old_text": "beta"},
		"non-string": {"path": path, "old_text": "beta", "new_text": true},
		"null":       {"path": path, "old_text": "beta", "new_text": nil},
	} {
		r := tool.Execute(params)
		if r.Success {
			t.Errorf("%s new_text: want failure, got success %q", name, r.Output)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if string(data) != "alpha beta\n" {
			t.Errorf("%s new_text: file became %q, want untouched", name, data)
		}
	}
	// Explicit empty new_text is a deliberate deletion.
	r := tool.Execute(map[string]interface{}{"path": path, "old_text": " beta", "new_text": ""})
	if !r.Success {
		t.Fatalf("explicit empty new_text: want success, got %s", r.Error)
	}
	if data, _ := os.ReadFile(path); string(data) != "alpha\n" {
		t.Errorf("explicit empty new_text: file = %q, want %q", data, "alpha\n")
	}
}
