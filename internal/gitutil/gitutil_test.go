package gitutil

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// repo builds a one-commit repository with one unstaged change.
func repo(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		if err := Run(dir, args...); err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
	}
	run("init", "-q", "-b", "main")
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("one\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run("add", "a.txt")
	run("-c", "user.email=test@example.com", "-c", "user.name=test", "commit", "-q", "-m", "init")
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("one\ntwo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestBranchDiffAndStatus(t *testing.T) {
	dir := repo(t)
	branch, err := Branch(dir)
	if err != nil || branch != "main" {
		t.Fatalf("Branch = %q, %v; want main", branch, err)
	}
	diff, err := Diff(dir)
	if err != nil || !strings.Contains(string(diff), "+two") {
		t.Fatalf("Diff = %q, %v", diff, err)
	}
	stat, err := DiffStat(dir, false)
	if err != nil || !strings.Contains(string(stat), "a.txt") {
		t.Fatalf("DiffStat = %q, %v", stat, err)
	}
	cached, err := DiffStat(dir, true)
	if err != nil || strings.TrimSpace(string(cached)) != "" {
		t.Fatalf("DiffStat(cached) = %q, %v; want empty", cached, err)
	}
	status, err := StatusShort(dir)
	if err != nil || !strings.Contains(string(status), "a.txt") {
		t.Fatalf("StatusShort = %q, %v", status, err)
	}
}

func TestTrimmedAndCombinedTrimmedErrors(t *testing.T) {
	dir := repo(t)
	if got, err := Trimmed(dir, "rev-parse", "--abbrev-ref", "HEAD"); err != nil || got != "main" {
		t.Fatalf("Trimmed = %q, %v", got, err)
	}
	if got, err := Trimmed(dir, "rev-parse", "--verify", "no-such-ref"); err == nil || got != "" {
		t.Fatalf("Trimmed(bad ref) = %q, %v; want empty and error", got, err)
	}
	_, err := CombinedTrimmed(dir, "rev-parse", "--verify", "no-such-ref")
	if err == nil || !strings.HasPrefix(err.Error(), "git rev-parse --verify no-such-ref: ") {
		t.Fatalf("CombinedTrimmed error = %v", err)
	}
	if got, err := CombinedTrimmed(dir, "rev-parse", "--abbrev-ref", "HEAD"); err != nil || got != "main" {
		t.Fatalf("CombinedTrimmed = %q, %v", got, err)
	}
}

func TestCommandDirAndUndoMessage(t *testing.T) {
	if UndoStashMessage != "gocode-undo" {
		t.Fatalf("UndoStashMessage = %q", UndoStashMessage)
	}
	if cmd := Command("/some/dir", "status"); cmd.Dir != "/some/dir" || cmd.Args[0] != "git" {
		t.Fatalf("Command = dir %q args %v", cmd.Dir, cmd.Args)
	}
	if cmd := Command("", "status"); cmd.Dir != "" {
		t.Fatalf("Command empty dir = %q", cmd.Dir)
	}
}
