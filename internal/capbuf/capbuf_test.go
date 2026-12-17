package capbuf

import (
	"bytes"
	"errors"
	"os/exec"
	"strings"
	"sync"
	"testing"
)

func TestBufferWithinCap(t *testing.T) {
	for _, n := range []int{0, 1, 100, 1024} {
		b := New(1024)
		data := bytes.Repeat([]byte("x"), n)
		written, err := b.Write(data)
		if err != nil || written != n {
			t.Fatalf("n=%d: Write = %d, %v", n, written, err)
		}
		if !bytes.Equal(b.Bytes(), data) || b.Len() != n || b.Truncated() || b.Dropped() != 0 {
			t.Fatalf("n=%d: retained %d bytes, truncated=%v dropped=%d", n, b.Len(), b.Truncated(), b.Dropped())
		}
	}
}

func TestBufferExactCapNotTruncated(t *testing.T) {
	b := New(8)
	if _, err := b.Write([]byte("12345678")); err != nil {
		t.Fatal(err)
	}
	if b.String() != "12345678" || b.Truncated() {
		t.Fatalf("got %q truncated=%v", b.String(), b.Truncated())
	}
}

func TestBufferOverCapDrainsAndCounts(t *testing.T) {
	b := New(8)
	// One oversized write, then more writes past the cap: every write must
	// report full consumption so the child never blocks or errors.
	for _, chunk := range []string{"123456789012", "more", "even more output"} {
		written, err := b.Write([]byte(chunk))
		if err != nil || written != len(chunk) {
			t.Fatalf("Write(%q) = %d, %v", chunk, written, err)
		}
	}
	if b.String() != "12345678" {
		t.Fatalf("retained %q, want first 8 bytes", b.String())
	}
	wantDropped := int64(len("123456789012") + len("more") + len("even more output") - 8)
	if !b.Truncated() || b.Dropped() != wantDropped {
		t.Fatalf("truncated=%v dropped=%d, want dropped=%d", b.Truncated(), b.Dropped(), wantDropped)
	}
}

func TestBufferNonPositiveCapDrains(t *testing.T) {
	b := New(0)
	written, err := b.Write([]byte("hello"))
	if err != nil || written != 5 || b.Len() != 0 || b.Dropped() != 5 {
		t.Fatalf("written=%d err=%v len=%d dropped=%d", written, err, b.Len(), b.Dropped())
	}
}

func TestBufferConcurrentWrites(t *testing.T) {
	b := New(1 << 20)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				_, _ = b.Write([]byte("0123456789"))
			}
		}()
	}
	wg.Wait()
	if b.Len() != 8000 || b.Truncated() {
		t.Fatalf("len=%d truncated=%v", b.Len(), b.Truncated())
	}
}

func requireSh(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sh not available")
	}
}

func TestOutputSmallCommand(t *testing.T) {
	requireSh(t)
	out, err := Output(exec.Command("sh", "-c", "printf hello"), DefaultMax)
	if err != nil || string(out) != "hello" {
		t.Fatalf("out=%q err=%v", out, err)
	}
}

func TestOutputCapsLargeStdout(t *testing.T) {
	requireSh(t)
	out, err := Output(exec.Command("sh", "-c", "head -c 5000000 /dev/zero | tr '\\0' x"), 1024)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 1024 || strings.Trim(string(out), "x") != "" {
		t.Fatalf("len=%d, want 1024 x bytes", len(out))
	}
}

func TestOutputExitErrorCarriesStderr(t *testing.T) {
	requireSh(t)
	out, err := Output(exec.Command("sh", "-c", "printf out; printf oops >&2; exit 3"), DefaultMax)
	if string(out) != "out" {
		t.Fatalf("out=%q", out)
	}
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("err=%T %v, want *exec.ExitError", err, err)
	}
	if exitErr.ExitCode() != 3 || string(exitErr.Stderr) != "oops" {
		t.Fatalf("code=%d stderr=%q", exitErr.ExitCode(), exitErr.Stderr)
	}
}

func TestOutputPresetStdoutRejected(t *testing.T) {
	cmd := exec.Command("sh", "-c", "true")
	cmd.Stdout = New(8)
	if _, err := Output(cmd, DefaultMax); err == nil {
		t.Fatal("expected error for preset Stdout")
	}
}

func TestCombinedOutputCapturesBothStreams(t *testing.T) {
	requireSh(t)
	out, err := CombinedOutput(exec.Command("sh", "-c", "printf out; printf err >&2"), DefaultMax)
	if err != nil || !strings.Contains(string(out), "out") || !strings.Contains(string(out), "err") {
		t.Fatalf("out=%q err=%v", out, err)
	}
}

func TestCombinedOutputCapsAndPresetRejected(t *testing.T) {
	requireSh(t)
	out, err := CombinedOutput(exec.Command("sh", "-c", "head -c 5000000 /dev/zero | tr '\\0' y; head -c 5000000 /dev/zero | tr '\\0' z >&2"), 2048)
	if err != nil || len(out) != 2048 {
		t.Fatalf("len=%d err=%v", len(out), err)
	}
	cmd := exec.Command("sh", "-c", "true")
	cmd.Stderr = New(8)
	if _, err := CombinedOutput(cmd, DefaultMax); err == nil {
		t.Fatal("expected error for preset Stderr")
	}
}

func TestCapsOrdered(t *testing.T) {
	if !(LargeMax > DefaultMax && DefaultMax > 0) {
		t.Fatalf("LargeMax=%d DefaultMax=%d", LargeMax, DefaultMax)
	}
}
