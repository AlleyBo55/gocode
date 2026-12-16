// Package frameguard bounds the length-prefixed frames gocode reads from a
// peer: WebSocket frames on the IDE bridge, Content-Length framed JSON-RPC
// from a language server, and the same framing from an MCP server.
//
// Every one of those readers used to trust the peer-declared length as an
// allocation size (`make([]byte, length)`) before a single payload byte had
// arrived. A peer announcing a terabyte — a buggy or hostile local process
// on the bridge port, a broken language/MCP server on stdio — forced that
// allocation up front, and a WebSocket length above the maximum int panicked
// the process outright. The Content-Length parsers had also drifted apart:
// the MCP client matched the header case-insensitively but parsed the value
// with Sscanf, so "12junk" read as 12, while the LSP client matched
// case-sensitively, so a lowercase "content-length:" header was ignored and
// the message body was then parsed as headers, desyncing the stream.
//
// This package is the one place that decides what a declared length may be:
// ParseContentLength for the header form, CheckLength/ReadPayload for a
// length already decoded from a binary frame header.
package frameguard

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// MaxPayloadBytes is the largest single frame payload gocode will allocate
// for. It is deliberately generous — the MCP stdio server already caps its
// messages at 10MiB, and chat, tool-result and diagnostics payloads are far
// smaller — while keeping a peer-declared length from deciding how much
// memory the process commits before any payload arrives.
const MaxPayloadBytes = 32 << 20

// ErrTooLarge reports a peer-declared length above MaxPayloadBytes.
var ErrTooLarge = errors.New("declared frame length exceeds limit")

// CheckLength reports whether a peer-declared payload length of n bytes may
// be allocated for.
func CheckLength(n uint64) error {
	if n > MaxPayloadBytes {
		return fmt.Errorf("%w: %d bytes (limit %d)", ErrTooLarge, n, MaxPayloadBytes)
	}
	return nil
}

// ParseContentLength parses one header line. It returns ok=false when the
// line is not a Content-Length header (some other header, or no colon), so
// callers can keep scanning headers. The header name matches
// case-insensitively, as HTTP-style header names do; the value must be a
// plain non-negative decimal integer within MaxPayloadBytes — trailing
// junk, a sign, an empty value or an over-limit length is an error, never a
// silently truncated or unbounded allocation.
func ParseContentLength(line string) (length int, ok bool, err error) {
	name, value, found := strings.Cut(line, ":")
	if !found || !strings.EqualFold(strings.TrimSpace(name), "Content-Length") {
		return 0, false, nil
	}
	value = strings.TrimSpace(value)
	if value == "" || value[0] < '0' || value[0] > '9' {
		return 0, true, fmt.Errorf("invalid Content-Length %q", value)
	}
	n, perr := strconv.ParseUint(value, 10, 64)
	if perr != nil {
		return 0, true, fmt.Errorf("invalid Content-Length %q: %w", value, perr)
	}
	if err := CheckLength(n); err != nil {
		return 0, true, err
	}
	return int(n), true, nil
}

// ReadPayload reads exactly n payload bytes from r, refusing a declared
// length above MaxPayloadBytes before allocating anything.
func ReadPayload(r io.Reader, n uint64) ([]byte, error) {
	if err := CheckLength(n); err != nil {
		return nil, err
	}
	payload := make([]byte, n)
	if _, err := io.ReadFull(r, payload); err != nil {
		return nil, err
	}
	return payload, nil
}
