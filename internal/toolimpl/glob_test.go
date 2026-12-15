package toolimpl

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGlobToolDocumentedPatterns(t *testing.T) {
	dir := t.TempDir()
	write := func(rel string) {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("main.go")
	write("cmd/gocode/main.go")
	write("src/app.ts")
	write("src/lib/util.ts")
	write("src/lib/util.js")
	write("readme.md")

	tool := &GlobTool{}
	run := func(pattern string) string {
		r := tool.Execute(map[string]interface{}{"pattern": pattern, "path": dir})
		if !r.Success {
			t.Fatalf("pattern %q: success=false error=%s", pattern, r.Error)
		}
		return r.Output
	}
	has := func(out, rel string) bool {
		return strings.Contains(out, filepath.FromSlash(rel))
	}

	out := run("**/*.go")
	if !has(out, "main.go") || !has(out, "cmd/gocode/main.go") {
		t.Errorf("**/*.go = %q, want the two .go files (the pattern in the tool schema)", out)
	}
	if has(out, "readme.md") || has(out, ".ts") {
		t.Errorf("**/*.go unexpectedly included non-go files: %q", out)
	}

	out = run("src/**/*.ts")
	if !has(out, "src/app.ts") || !has(out, "src/lib/util.ts") {
		t.Errorf("src/**/*.ts = %q, want both .ts files under src/", out)
	}
	if has(out, "util.js") || has(out, "main.go") {
		t.Errorf("src/**/*.ts unexpectedly included other files: %q", out)
	}

	out = run("*.go")
	if !has(out, "main.go") || !has(out, "cmd/gocode/main.go") {
		t.Errorf("*.go = %q, want the two .go files (basename match at any depth)", out)
	}
}
