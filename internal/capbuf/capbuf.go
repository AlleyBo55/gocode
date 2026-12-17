// Package capbuf bounds how much subprocess output gocode holds in memory.
//
// Every subprocess capture in the codebase used to be unbounded: the bash
// tool accumulated stdout/stderr in plain bytes.Buffers (a command printing
// for its whole timeout — `yes`, a verbose build, `cat` of a huge file —
// grew memory without limit, and the 40 KB tool-output truncation only ran
// afterwards), and every git/gh/hook/version probe used cmd.Output or
// cmd.CombinedOutput, which buffer the child's entire output however large
// (a `git diff` over a huge change, a hook that spews logs).
//
// Buffer is an io.Writer that keeps at most max bytes and drains (counts and
// discards) the rest, so the child is never blocked on a full pipe and never
// sees a write error it would not have seen with an unbounded buffer.
// Output and CombinedOutput are drop-in replacements for the exec.Cmd
// methods of the same names, including the ExitError.Stderr seam.
package capbuf

import (
	"errors"
	"os/exec"
	"sync"
)

// Capture caps. DefaultMax covers probes and diffs whose output is parsed or
// shown; LargeMax covers machine-readable output parsed whole (ast-grep
// JSON), where a tight cap would break legitimate large result sets.
const (
	DefaultMax = 4 << 20  // 4 MiB
	LargeMax   = 16 << 20 // 16 MiB
)

// stderrPrefixMax mirrors the 32 KiB prefix exec.Cmd keeps for
// ExitError.Stderr when Stderr is unset.
const stderrPrefixMax = 32 << 10

// Buffer is a goroutine-safe io.Writer retaining at most max bytes.
type Buffer struct {
	mu      sync.Mutex
	max     int
	buf     []byte
	dropped int64
}

// New returns a Buffer retaining at most max bytes. A non-positive max
// retains nothing but still drains.
func New(max int) *Buffer {
	if max < 0 {
		max = 0
	}
	return &Buffer{max: max}
}

// Write consumes all of p, retaining only what fits under the cap. It always
// reports len(p) written and never errors, so a chatty child runs to
// completion exactly as it would against an unbounded buffer.
func (b *Buffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if room := b.max - len(b.buf); room > 0 {
		keep := p
		if len(keep) > room {
			keep = keep[:room]
		}
		b.buf = append(b.buf, keep...)
		b.dropped += int64(len(p) - len(keep))
	} else {
		b.dropped += int64(len(p))
	}
	return len(p), nil
}

// Bytes returns the retained bytes.
func (b *Buffer) Bytes() []byte {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]byte(nil), b.buf...)
}

// String returns the retained bytes as a string.
func (b *Buffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return string(b.buf)
}

// Len returns the number of retained bytes.
func (b *Buffer) Len() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.buf)
}

// Dropped returns how many bytes were drained past the cap.
func (b *Buffer) Dropped() int64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.dropped
}

// Truncated reports whether any output was dropped past the cap.
func (b *Buffer) Truncated() bool {
	return b.Dropped() > 0
}

// Output runs cmd and returns at most max bytes of its stdout. It mirrors
// exec.Cmd.Output: a preset Stdout is an error, and when Stderr is unset an
// *exec.ExitError carries the captured stderr prefix in its Stderr field.
func Output(cmd *exec.Cmd, max int) ([]byte, error) {
	if cmd.Stdout != nil {
		return nil, errors.New("exec: Stdout already set")
	}
	stdout := New(max)
	cmd.Stdout = stdout
	var stderr *Buffer
	if cmd.Stderr == nil {
		stderr = New(stderrPrefixMax)
		cmd.Stderr = stderr
	}
	err := cmd.Run()
	if err != nil && stderr != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitErr.Stderr = stderr.Bytes()
		}
	}
	return stdout.Bytes(), err
}

// CombinedOutput runs cmd and returns at most max bytes of its combined
// stdout and stderr. It mirrors exec.Cmd.CombinedOutput: a preset Stdout or
// Stderr is an error.
func CombinedOutput(cmd *exec.Cmd, max int) ([]byte, error) {
	if cmd.Stdout != nil {
		return nil, errors.New("exec: Stdout already set")
	}
	if cmd.Stderr != nil {
		return nil, errors.New("exec: Stderr already set")
	}
	combined := New(max)
	cmd.Stdout = combined
	cmd.Stderr = combined
	err := cmd.Run()
	return combined.Bytes(), err
}
