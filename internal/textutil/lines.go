package textutil

import "strings"

// SplitLines splits s into lines on "\n", stripping the "\r" of a CRLF
// ending from each line. It is strings.Split(s, "\n") for LF text; for CRLF
// text the bare Split leaves a trailing "\r" on every line, which then
// leaks into read-tool output, grep results and hashline annotations. A
// lone "\r" inside a line is content and is preserved, and the empty final
// element after a trailing newline is kept, exactly as strings.Split
// returns it, so callers' line counting is unchanged.
func SplitLines(s string) []string {
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimSuffix(line, "\r")
	}
	return lines
}

// LineEnding returns the dominant line ending of s: "\r\n" when most of its
// newlines are CRLF, "\n" otherwise (including text with no newline at
// all). Dominant rather than first, so one stray CRLF in an LF file (or the
// reverse) does not flip how the whole file is treated.
func LineEnding(s string) string {
	crlf := strings.Count(s, "\r\n")
	bare := strings.Count(s, "\n") - crlf
	if crlf > bare {
		return "\r\n"
	}
	return "\n"
}

// WithLineEnding rewrites the newlines of s to ending ("\n" or "\r\n", as
// returned by LineEnding). Existing CRLF pairs are normalised first, so the
// result never gains a doubled "\r"; a lone "\r" not part of a newline is
// left alone. Text already using ending is returned unchanged in content.
func WithLineEnding(s, ending string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	if ending == "\r\n" {
		s = strings.ReplaceAll(s, "\n", "\r\n")
	}
	return s
}
