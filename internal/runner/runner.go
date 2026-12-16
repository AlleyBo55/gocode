// Package runner runs short-lived external commands under a deadline.
//
// Every short-lived subprocess in the tree — git and gh plumbing in the
// REPL, TUI and CLI, ast-grep, tmux, pdfinfo/pdftoppm, formatters, version
// probes — used to be exec.Command with no context, so a wedged child (a
// credential prompt on the tty, a pager, a hung network filesystem, gh
// waiting on the network, a formatter that never returns) blocked the
// interface forever with no way out but killing gocode. Routing them
// through here bounds every one of them: the child is killed at the
// deadline and the caller gets ErrTimeout instead of a frozen terminal.
//
// Long-lived servers (the LSP and MCP clients) and commands that already
// carry their own context and timeout (hooks, the bash tool) deliberately
// do not belong here.
package runner

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"time"
)

// Timeout tiers for the call sites. Pick by what the child does, not by
// how long a hang is tolerable: every tier is a bound, not a target.
const (
	// DefaultTimeout bounds local plumbing: git queries, tmux, version
	// probes, formatters.
	DefaultTimeout = 30 * time.Second
	// NetworkTimeout bounds commands that talk to a remote: gh.
	NetworkTimeout = time.Minute
	// LongTimeout bounds work that legitimately takes a while on a big
	// tree: git commit (hooks may run tests), stash push/pop, worktree
	// checkout, ast-grep over a whole tree, pdftoppm rendering.
	LongTimeout = 5 * time.Minute
)

// ErrTimeout reports that a command was killed at its deadline. Test for
// it with errors.Is.
var ErrTimeout = errors.New("timed out")

// waitDelay bounds how long Wait keeps copying output after the deadline
// kills the child, for the case where a grandchild inherits the output
// pipe and holds it open.
const waitDelay = 5 * time.Second

func command(timeout time.Duration, dir, name string, args ...string) (*exec.Cmd, context.Context, context.CancelFunc, time.Duration) {
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.WaitDelay = waitDelay
	return cmd, ctx, cancel, timeout
}

func wrap(ctx context.Context, timeout time.Duration, name string, err error) error {
	if err != nil && errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return fmt.Errorf("running %s: %w after %s", name, ErrTimeout, timeout)
	}
	return err
}

// Output runs name with args and returns its stdout, like
// exec.Cmd.Output: on a non-zero exit the error is an *exec.ExitError
// whose Stderr holds what the child wrote there.
func Output(timeout time.Duration, name string, args ...string) ([]byte, error) {
	return OutputIn(timeout, "", name, args...)
}

// OutputIn is Output with the child started in dir.
func OutputIn(timeout time.Duration, dir, name string, args ...string) ([]byte, error) {
	cmd, ctx, cancel, timeout := command(timeout, dir, name, args...)
	defer cancel()
	out, err := cmd.Output()
	return out, wrap(ctx, timeout, name, err)
}

// CombinedOutput runs name with args and returns stdout and stderr
// interleaved, like exec.Cmd.CombinedOutput. The output is returned even
// when err is non-nil, so callers can show what the child said.
func CombinedOutput(timeout time.Duration, name string, args ...string) ([]byte, error) {
	return CombinedOutputIn(timeout, "", name, args...)
}

// CombinedOutputIn is CombinedOutput with the child started in dir.
func CombinedOutputIn(timeout time.Duration, dir, name string, args ...string) ([]byte, error) {
	cmd, ctx, cancel, timeout := command(timeout, dir, name, args...)
	defer cancel()
	out, err := cmd.CombinedOutput()
	return out, wrap(ctx, timeout, name, err)
}

// Capture runs name with args and returns stdout and stderr separately.
// Both are returned even when err is non-nil, so a caller that tolerates
// a non-zero exit when stdout is non-empty (ast-grep) keeps working.
func Capture(timeout time.Duration, name string, args ...string) (stdout, stderr []byte, err error) {
	cmd, ctx, cancel, timeout := command(timeout, "", name, args...)
	defer cancel()
	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf
	err = cmd.Run()
	return outBuf.Bytes(), errBuf.Bytes(), wrap(ctx, timeout, name, err)
}

// Run runs name with args and discards its output, like exec.Cmd.Run
// with no Stdout or Stderr set.
func Run(timeout time.Duration, name string, args ...string) error {
	cmd, ctx, cancel, timeout := command(timeout, "", name, args...)
	defer cancel()
	return wrap(ctx, timeout, name, cmd.Run())
}
