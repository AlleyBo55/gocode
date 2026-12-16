package pathguard

import (
	"path/filepath"
	"testing"
)

func TestJoinRejectsNamesThatLeaveTheDirectory(t *testing.T) {
	dir := filepath.Join("root", "plugins")
	for _, name := range []string{"", ".", "..", "../escape", `..\escape`, "a/b", `a\b`, "/abs"} {
		if got, err := Join(dir, name); err == nil {
			t.Errorf("Join(%q, %q) = %q, want error", dir, name, got)
		}
	}
}

func TestJoinAcceptsOrdinaryNames(t *testing.T) {
	dir := filepath.Join("root", "plugins")
	for _, name := range []string{"demo", "safety-guard", "mem-1", "..."} {
		got, err := Join(dir, name)
		if err != nil {
			t.Errorf("Join(%q, %q): %v", dir, name, err)
			continue
		}
		if want := filepath.Join(dir, name); got != want {
			t.Errorf("Join(%q, %q) = %q, want %q", dir, name, got, want)
		}
	}
}
