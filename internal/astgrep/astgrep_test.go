package astgrep

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// fakeAstGrep installs a stand-in ast-grep binary on PATH that mimics the
// real CLI contract: --json emits a JSON match array, --update-all applies
// silently, and a bare --rewrite prints a human diff and changes nothing.
// Every invocation's argv is appended to the returned log path.
func fakeAstGrep(t *testing.T) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("fake binary is a shell script")
	}
	dir := t.TempDir()
	logPath := filepath.Join(dir, "argv.log")
	script := "#!/bin/sh\n" +
		"echo \"$@\" >> \"$FAKE_AST_GREP_LOG\"\n" +
		"for a in \"$@\"; do\n" +
		"  if [ \"$a\" = \"--json\" ]; then\n" +
		"    echo '[{\"file\":\"x.go\",\"range\":{\"start\":{\"line\":3,\"column\":0}},\"text\":\"foo()\"}]'\n" +
		"    exit 0\n" +
		"  fi\n" +
		"  if [ \"$a\" = \"--update-all\" ]; then exit 0; fi\n" +
		"done\n" +
		"echo '--- a/x.go'\n" +
		"echo '+++ b/x.go'\n"
	if err := os.WriteFile(filepath.Join(dir, "ast-grep"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FAKE_AST_GREP_LOG", logPath)
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return logPath
}

func TestReplaceAppliesRewriteAndReturnsMatches(t *testing.T) {
	logPath := fakeAstGrep(t)
	engine := &Engine{}
	matches, err := engine.Replace("foo()", "bar()", ".", "go")
	if err != nil {
		t.Fatalf("Replace() error: %v", err)
	}
	if len(matches) != 1 || matches[0].File != "x.go" || matches[0].Line != 3 {
		t.Fatalf("Replace() matches = %+v, want the one x.go match", matches)
	}
	log, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	calls := strings.Split(strings.TrimSpace(string(log)), "\n")
	if len(calls) != 2 {
		t.Fatalf("ast-grep invoked %d times (%q), want a --json preview pass and an --update-all apply pass", len(calls), log)
	}
	if !strings.Contains(calls[0], "--json") {
		t.Errorf("first call %q does not request --json", calls[0])
	}
	if !strings.Contains(calls[1], "--update-all") {
		t.Errorf("second call %q does not pass --update-all, so no file is rewritten", calls[1])
	}
}
