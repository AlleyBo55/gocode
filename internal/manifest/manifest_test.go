package manifest

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBuildPortManifestSkipsGeneratedDirs(t *testing.T) {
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
	write("dist/bundle.go")

	m, err := BuildPortManifest(dir)
	if err != nil {
		t.Fatal(err)
	}
	if m.TotalGoFiles != 2 {
		t.Errorf("TotalGoFiles = %d, want 2 (project files only)", m.TotalGoFiles)
	}
	for _, mod := range m.TopLevelModules {
		if mod.Name == "vendor" || mod.Name == "node_modules" || mod.Name == "dist" {
			t.Errorf("generated tree counted as module: %+v", mod)
		}
	}
}
