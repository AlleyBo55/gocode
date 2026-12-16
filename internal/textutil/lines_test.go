package textutil

import (
	"reflect"
	"testing"
)

func TestSplitLines(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want []string
	}{
		{"lf", "a\nb\n", []string{"a", "b", ""}},
		{"crlf", "a\r\nb\r\n", []string{"a", "b", ""}},
		{"mixed", "a\r\nb\nc\r\n", []string{"a", "b", "c", ""}},
		{"no trailing newline", "a\r\nb", []string{"a", "b"}},
		{"empty", "", []string{""}},
		{"lone cr is content", "a\rb\nc", []string{"a\rb", "c"}},
		{"blank crlf line", "a\r\n\r\nb", []string{"a", "", "b"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := SplitLines(tc.in); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("SplitLines(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestLineEnding(t *testing.T) {
	cases := []struct{ in, want string }{
		{"a\nb\n", "\n"},
		{"a\r\nb\r\n", "\r\n"},
		{"a\r\nb\r\nc\n", "\r\n"},
		{"a\nb\nc\r\n", "\n"},
		{"no newline", "\n"},
		{"", "\n"},
	}
	for _, tc := range cases {
		if got := LineEnding(tc.in); got != tc.want {
			t.Errorf("LineEnding(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestWithLineEnding(t *testing.T) {
	cases := []struct{ in, ending, want string }{
		{"a\nb\n", "\r\n", "a\r\nb\r\n"},
		{"a\r\nb\r\n", "\n", "a\nb\n"},
		{"a\r\nb\r\n", "\r\n", "a\r\nb\r\n"},
		{"a\nb\n", "\n", "a\nb\n"},
		{"single line", "\r\n", "single line"},
		{"lone\rcr\n", "\r\n", "lone\rcr\r\n"},
	}
	for _, tc := range cases {
		if got := WithLineEnding(tc.in, tc.ending); got != tc.want {
			t.Errorf("WithLineEnding(%q, %q) = %q, want %q", tc.in, tc.ending, got, tc.want)
		}
	}
}
