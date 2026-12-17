package linescan

import (
	"bufio"
	"errors"
	"strings"
	"testing"
)

func scanAll(t *testing.T, input string) ([]string, error) {
	t.Helper()
	var lines []string
	s := New(strings.NewReader(input))
	for s.Scan() {
		lines = append(lines, s.Text())
	}
	return lines, s.Err()
}

// Positive controls: ordinary input scans exactly as it did with a
// default bufio.Scanner.
func TestNewPositiveControls(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  []string
	}{
		{"single line", "hello\n", []string{"hello"}},
		{"multiple lines", "one\ntwo\nthree\n", []string{"one", "two", "three"}},
		{"no final newline", "one\ntwo", []string{"one", "two"}},
		{"empty input", "", nil},
		{"blank lines kept", "one\n\nthree\n", []string{"one", "", "three"}},
		{"crlf stripped", "one\r\ntwo\r\n", []string{"one", "two"}},
		{"selection answer", "3\n", []string{"3"}},
		{"permission answer", "y\n", []string{"y"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := scanAll(t, tc.input)
			if err != nil {
				t.Fatalf("scan %q: unexpected error %v", tc.input, err)
			}
			if len(got) != len(tc.want) {
				t.Fatalf("scan %q: got %q, want %q", tc.input, got, tc.want)
			}
			for i := range tc.want {
				if got[i] != tc.want[i] {
					t.Errorf("scan %q line %d: got %q, want %q", tc.input, i, got[i], tc.want[i])
				}
			}
		})
	}
}

// The regression: a single line past the default scanner's 64 KiB
// token cap — a pasted log or diff in the REPL — must scan, not fail
// with bufio.ErrTooLong and end the loop.
func TestNewScansLineBeyondDefaultCap(t *testing.T) {
	for _, n := range []int{64*1024 + 1, 200_000, 1024 * 1024} {
		line := strings.Repeat("a", n)
		got, err := scanAll(t, line+"\nnext\n")
		if err != nil {
			t.Fatalf("%d-byte line: unexpected error %v", n, err)
		}
		if len(got) != 2 || got[0] != line || got[1] != "next" {
			t.Fatalf("%d-byte line: got %d lines, want the long line then %q", n, len(got), "next")
		}
	}
}

// The bound is still a bound: a line past MaxLineBytes fails with
// bufio.ErrTooLong instead of buffering without limit.
func TestNewRejectsLineBeyondCap(t *testing.T) {
	line := strings.Repeat("a", MaxLineBytes+1)
	got, err := scanAll(t, line+"\n")
	if !errors.Is(err, bufio.ErrTooLong) {
		t.Fatalf("over-cap line: got lines=%d err=%v, want bufio.ErrTooLong", len(got), err)
	}
	if len(got) != 0 {
		t.Fatalf("over-cap line: got %d lines, want none", len(got))
	}
}

// A long line does not poison the lines around it, and a line just
// under the cap still scans.
func TestNewLongLineAmongShortOnes(t *testing.T) {
	long := strings.Repeat("b", MaxLineBytes/2)
	got, err := scanAll(t, "before\n"+long+"\nafter\n")
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	if len(got) != 3 || got[0] != "before" || got[1] != long || got[2] != "after" {
		t.Fatalf("got %d lines, want before/long/after", len(got))
	}
}
