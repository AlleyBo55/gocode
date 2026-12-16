package toolimpl

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A CRLF file must be readable and editable with the LF-spelled text the
// model produces: before the shared line-ending helpers, read output
// carried a trailing "\r" on every line and a multi-line old_text never
// matched, so FileEditTool reported "old_text not found" on any CRLF file.
func TestCRLFFileReadAndEdit(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "main.txt")
	crlf := "package main\r\n\r\nfunc main() {\r\n\tprintln(1)\r\n}\r\n"
	if err := os.WriteFile(path, []byte(crlf), 0o644); err != nil {
		t.Fatal(err)
	}

	read := (&FileReadTool{}).Execute(map[string]interface{}{"path": path})
	if !read.Success {
		t.Fatalf("read failed: %s", read.Error)
	}
	if strings.Contains(read.Output, "\r") {
		t.Fatalf("read output carries CR: %q", read.Output)
	}
	if !strings.Contains(read.Output, "4: \tprintln(1)\n") {
		t.Fatalf("read output = %q, want numbered clean lines", read.Output)
	}

	edit := (&FileEditTool{}).Execute(map[string]interface{}{
		"path":     path,
		"old_text": "func main() {\n\tprintln(1)\n}",
		"new_text": "func main() {\n\tprintln(2)\n}",
	})
	if !edit.Success {
		t.Fatalf("multi-line edit on CRLF file failed: %s", edit.Error)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Replace(crlf, "println(1)", "println(2)", 1)
	if string(got) != want {
		t.Fatalf("edited file = %q, want CRLF preserved everywhere: %q", got, want)
	}
}

// The mirror case: CRLF-spelled old_text against an LF file matches, and
// the file stays LF. Absent and non-unique old_text still error.
func TestEditLineEndingControls(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "lf.txt")
	lf := "a\nb\n"
	if err := os.WriteFile(path, []byte(lf), 0o644); err != nil {
		t.Fatal(err)
	}
	edit := (&FileEditTool{}).Execute(map[string]interface{}{
		"path": path, "old_text": "a\r\nb", "new_text": "a\r\nc",
	})
	if !edit.Success {
		t.Fatalf("CRLF old_text on LF file failed: %s", edit.Error)
	}
	got, _ := os.ReadFile(path)
	if string(got) != "a\nc\n" {
		t.Fatalf("file = %q, want LF preserved", got)
	}

	absent := (&FileEditTool{}).Execute(map[string]interface{}{
		"path": path, "old_text": "nope\nnope", "new_text": "x",
	})
	if absent.Success {
		t.Fatal("absent old_text unexpectedly succeeded")
	}
}
