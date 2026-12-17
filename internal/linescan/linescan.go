// Package linescan constructs the line scanners used for stdin and
// stdio transports, so every site shares one explicit line-length cap.
//
// bufio.NewScanner on its own caps a line at bufio.MaxScanTokenSize
// (64 KiB): Scan then fails with bufio.ErrTooLong. That is far below
// what these callers legitimately receive — a pasted log, diff, or
// stack trace in the REPL is routinely a single line longer than
// 64 KiB, and one such paste ended the REPL loop with "token too
// long". The MCP stdio transport had already worked around this by
// hand with a 10 MiB buffer; the other scanners had not.
//
// New keeps that same 10 MiB bound — generous for real input, still
// finite so a peer or paste cannot grow memory without limit — and
// applies it everywhere a line scanner is constructed.
package linescan

import (
	"bufio"
	"io"
)

// MaxLineBytes is the longest single line New will scan, in bytes.
// A longer line makes Scan return false with bufio.ErrTooLong,
// exactly as an over-long line did under the default scanner, only
// at a limit real input does not hit.
const MaxLineBytes = 10 * 1024 * 1024

// New returns a bufio.Scanner over r with the shared line cap.
// The initial buffer is small and grows only as lines demand it,
// so short-line callers (prompts, selections) pay no 10 MiB up front.
func New(r io.Reader) *bufio.Scanner {
	s := bufio.NewScanner(r)
	s.Buffer(make([]byte, 0, 64*1024), MaxLineBytes)
	return s
}
