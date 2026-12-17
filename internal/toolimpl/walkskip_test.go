package toolimpl

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The glob/grep/list walks must not descend into dependency or
// build-output trees, but a walk rooted inside one (the caller named it
// explicitly) must still work.
func TestSearchToolsSkipGeneratedDirs(t *testing.T) {
	dir := t.TempDir()
	write := func(rel, content string) {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("main.go", "needle\n")
	write("pkg/a.go", "needle\n")
	write("node_modules/dep/index.go", "needle\n")
	write("vendor/lib/v.go", "needle\n")
	write("dist/bundle.go", "needle\n")
	write(".hidden/s.go", "needle\n")

	glob := (&GlobTool{}).Execute(map[string]interface{}{"pattern": "*.go", "path": dir})
	if !glob.Success {
		t.Fatalf("glob: %s", glob.Error)
	}
	for _, want := range []string{"main.go", filepath.FromSlash("pkg/a.go")} {
		if !strings.Contains(glob.Output, want) {
			t.Errorf("glob output missing %q:\n%s", want, glob.Output)
		}
	}
	for _, unwanted := range []string{"node_modules", "vendor", "dist", ".hidden"} {
		if strings.Contains(glob.Output, unwanted) {
			t.Errorf("glob output descended into %q:\n%s", unwanted, glob.Output)
		}
	}

	grep := (&GrepTool{}).Execute(map[string]interface{}{"pattern": "needle", "path": dir})
	if !grep.Success {
		t.Fatalf("grep: %s", grep.Error)
	}
	if strings.Contains(grep.Output, "node_modules") || strings.Contains(grep.Output, "vendor") {
		t.Errorf("grep descended into dependency tree:\n%s", grep.Output)
	}
	if !strings.Contains(grep.Output, "main.go") {
		t.Errorf("grep missed project file:\n%s", grep.Output)
	}

	list := (&ListDirectoryTool{}).Execute(map[string]interface{}{"path": dir, "recursive": true})
	if !list.Success {
		t.Fatalf("list: %s", list.Error)
	}
	if strings.Contains(list.Output, "index.go") || strings.Contains(list.Output, "bundle.go") {
		t.Errorf("recursive list descended into generated tree:\n%s", list.Output)
	}

	// Positive control: rooting the walk inside node_modules still works.
	inside := (&GlobTool{}).Execute(map[string]interface{}{
		"pattern": "*.go", "path": filepath.Join(dir, "node_modules"),
	})
	if !inside.Success || !strings.Contains(inside.Output, "index.go") {
		t.Errorf("glob rooted in node_modules = %+v, want index.go found", inside)
	}
}
