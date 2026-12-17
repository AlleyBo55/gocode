// Package gitutil is the one place gocode shells out to git. The frontends,
// the checkpoint and worktree managers and the eval runner used to spell out
// exec.Command("git", ...) at every site — the branch lookup alone was
// copied five times, the undo stash message was a bare literal in two
// frontends, and the checkpoint and worktree packages each carried their own
// trimmed-output runner with different error handling. Every helper here
// preserves the exact capture mode of the site it replaces: Output and
// Trimmed read stdout only, CombinedOutput and CombinedTrimmed merge stderr,
// and Run discards both, so callers keep deciding what an error means.
package gitutil

import (
	"fmt"
	"os/exec"
	"strings"
)

// UndoStashMessage is the stash message the undo fallback pushes and the
// redo path searches for. It was spelled as a literal at both ends, so
// renaming one side would have silently broken redo.
const UndoStashMessage = "gocode-undo"

// Command builds a git command running in dir (the process working
// directory when dir is empty). Callers that need to adjust the command —
// for example a custom environment — use this directly.
func Command(dir string, args ...string) *exec.Cmd {
	cmd := exec.Command("git", args...)
	if dir != "" {
		cmd.Dir = dir
	}
	return cmd
}

// Output runs git in dir and returns its stdout.
func Output(dir string, args ...string) ([]byte, error) {
	return Command(dir, args...).Output()
}

// CombinedOutput runs git in dir and returns stdout and stderr merged.
func CombinedOutput(dir string, args ...string) ([]byte, error) {
	return Command(dir, args...).CombinedOutput()
}

// Run runs git in dir and discards its output.
func Run(dir string, args ...string) error {
	return Command(dir, args...).Run()
}

// Trimmed runs git in dir and returns its stdout with surrounding whitespace
// removed, or "" and the raw error when the command fails.
func Trimmed(dir string, args ...string) (string, error) {
	out, err := Output(dir, args...)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// CombinedTrimmed runs git in dir, returns the merged output trimmed, and on
// failure wraps the error with the argument list and the trimmed output.
func CombinedTrimmed(dir string, args ...string) (string, error) {
	out, err := CombinedOutput(dir, args...)
	if err != nil {
		return "", fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out)), nil
}

// Branch returns the current branch name in dir.
func Branch(dir string) (string, error) {
	return Trimmed(dir, "rev-parse", "--abbrev-ref", "HEAD")
}

// Diff returns the unstaged diff in dir.
func Diff(dir string) ([]byte, error) {
	return Output(dir, "diff")
}

// DiffStat returns the diffstat in dir, for the index when cached is true.
func DiffStat(dir string, cached bool) ([]byte, error) {
	if cached {
		return Output(dir, "diff", "--cached", "--stat")
	}
	return Output(dir, "diff", "--stat")
}

// StatusShort returns the short status in dir.
func StatusShort(dir string) ([]byte, error) {
	return Output(dir, "status", "--short")
}
