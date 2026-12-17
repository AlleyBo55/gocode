package portcontext

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCountFilesSkipsGeneratedDirs(t *testing.T) {
	dir := t.TempDir()
	write := func(rel string) {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("package x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("main.go")
	write("pkg/a.go")
	write("vendor/lib/v.go")
	write("node_modules/dep/x.go")

	n := countFiles(dir, func(name string) bool { return filepath.Ext(name) == ".go" })
	if n != 2 {
		t.Errorf("countFiles = %d, want 2 (project files only)", n)
	}
	// Positive control: counting inside vendor itself still works.
	n = countFiles(filepath.Join(dir, "vendor"), func(name string) bool { return filepath.Ext(name) == ".go" })
	if n != 1 {
		t.Errorf("countFiles(vendor) = %d, want 1", n)
	}
}
