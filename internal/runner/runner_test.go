package runner

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestHelperProcess is not a test: it is the child process the tests
// below run through the runner, so they need no external binary. It only
// acts when GO_WANT_HELPER_PROCESS is set, which the parent test sets and
// the child inherits.
func TestHelperProcess(t *testing.T) {
	if os.Getenv("GO_WANT_HELPER_PROCESS") != "1" {
		return
	}
	args := os.Args
	for len(args) > 0 && args[0] != "--" {
		args = args[1:]
	}
	if len(args) < 2 {
		os.Exit(2)
	}
	switch args[1] {
	case "echo":
		fmt.Fprint(os.Stdout, strings.Join(args[2:], " "))
	case "both":
		fmt.Fprint(os.Stdout, "out")
		fmt.Fprint(os.Stderr, "err")
		os.Exit(3)
	case "echo-sleep":
		fmt.Fprint(os.Stdout, "partial")
		time.Sleep(30 * time.Second)
	case "sleep":
		time.Sleep(30 * time.Second)
	case "pwd":
		wd, err := os.Getwd()
		if err != nil {
			os.Exit(2)
		}
		fmt.Fprint(os.Stdout, wd)
	default:
		os.Exit(2)
	}
	os.Exit(0)
}

func helper(t *testing.T, args ...string) (string, []string) {
	t.Helper()
	t.Setenv("GO_WANT_HELPER_PROCESS", "1")
	return os.Args[0], append([]string{"-test.run=TestHelperProcess", "--"}, args...)
}

func TestOutputReturnsStdout(t *testing.T) {
	name, args := helper(t, "echo", "hello", "world")
	out, err := Output(DefaultTimeout, name, args...)
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != "hello world" {
		t.Fatalf("got %q, want %q", out, "hello world")
	}
}

func TestCaptureSeparatesStreamsAndExitError(t *testing.T) {
	name, args := helper(t, "both")
	stdout, stderr, err := Capture(DefaultTimeout, name, args...)
	if err == nil {
		t.Fatal("expected a non-zero exit error")
	}
	if errors.Is(err, ErrTimeout) {
		t.Fatalf("exit error misreported as timeout: %v", err)
	}
	if string(stdout) != "out" || string(stderr) != "err" {
		t.Fatalf("got stdout %q stderr %q, want %q and %q", stdout, stderr, "out", "err")
	}
}

func TestCombinedOutputInterleavesAndReturnsOnError(t *testing.T) {
	name, args := helper(t, "both")
	out, err := CombinedOutput(DefaultTimeout, name, args...)
	if err == nil {
		t.Fatal("expected a non-zero exit error")
	}
	if !strings.Contains(string(out), "out") || !strings.Contains(string(out), "err") {
		t.Fatalf("combined output %q missing a stream", out)
	}
}

func TestRunDiscardsOutput(t *testing.T) {
	name, args := helper(t, "echo", "hello")
	if err := Run(DefaultTimeout, name, args...); err != nil {
		t.Fatal(err)
	}
	name, args = helper(t, "both")
	if err := Run(DefaultTimeout, name, args...); err == nil {
		t.Fatal("expected a non-zero exit error")
	}
}

// The defect this package exists for: a child that never returns used to
// block the caller forever. It must now be killed at the deadline and
// reported as ErrTimeout, promptly.
func TestHungChildIsKilledAtDeadline(t *testing.T) {
	name, args := helper(t, "sleep")
	start := time.Now()
	_, err := Output(100*time.Millisecond, name, args...)
	if !errors.Is(err, ErrTimeout) {
		t.Fatalf("got %v, want ErrTimeout", err)
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Fatalf("took %s to kill a hung child", elapsed)
	}
}

func TestCaptureReturnsPartialOutputOnTimeout(t *testing.T) {
	name, args := helper(t, "echo-sleep")
	stdout, _, err := Capture(100*time.Millisecond, name, args...)
	if !errors.Is(err, ErrTimeout) {
		t.Fatalf("got %v, want ErrTimeout", err)
	}
	if string(stdout) != "partial" {
		t.Fatalf("got partial stdout %q, want %q", stdout, "partial")
	}
}

func TestNonPositiveTimeoutFallsBackToDefault(t *testing.T) {
	name, args := helper(t, "echo", "ok")
	out, err := Output(0, name, args...)
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != "ok" {
		t.Fatalf("got %q, want %q", out, "ok")
	}
}

func TestOutputInStartsChildInDir(t *testing.T) {
	dir := t.TempDir()
	name, args := helper(t, "pwd")
	out, err := OutputIn(DefaultTimeout, dir, name, args...)
	if err != nil {
		t.Fatal(err)
	}
	got, err := filepath.EvalSymlinks(strings.TrimSpace(string(out)))
	if err != nil {
		t.Fatal(err)
	}
	want, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("child ran in %q, want %q", got, want)
	}
}

func TestMissingBinaryIsNotATimeout(t *testing.T) {
	_, err := Output(DefaultTimeout, "gocode-no-such-binary-xyz")
	if err == nil {
		t.Fatal("expected an error for a missing binary")
	}
	if errors.Is(err, ErrTimeout) {
		t.Fatalf("missing binary misreported as timeout: %v", err)
	}
}
