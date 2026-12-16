// Package jsonlimit bounds how much of an HTTP body is read into memory
// before it is decoded as JSON.
//
// Every HTTP body in the tree used to be decoded (or, for API errors, read)
// with no size limit at all: the /v1/chat and MCP HTTP request handlers, the
// Anthropic and OpenAI-compatible non-streaming responses, the local-server
// probe, and the API error envelope. A peer that streams an endless or
// simply huge body — a hostile or broken endpoint, a misconfigured local
// server, a client posting gigabytes at the loopback MCP handler — would
// grow memory without bound until the process died. The MCP stdio transport
// already caps a frame at 10 MiB; the HTTP paths had no equivalent.
//
// Decode and ReadCapped are the one shared guard for that family. Callers
// pick the cap that fits their body from the constants below.
package jsonlimit

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

// Body caps, sized to the largest legitimate body each caller sees.
const (
	// RequestBody caps an inbound HTTP request body. It matches the
	// 10 MiB frame cap the MCP stdio transport already enforces.
	RequestBody = 10 << 20
	// ResponseBody caps a non-streaming model API response, which can
	// legitimately carry long completions and tool payloads.
	ResponseBody = 32 << 20
	// ProbeBody caps a local-server model-list probe response.
	ProbeBody = 1 << 20
	// ErrorBody caps an API error envelope, read only for its message.
	ErrorBody = 64 << 10
)

// ErrTooLarge reports a body larger than the caller's cap.
var ErrTooLarge = errors.New("json body exceeds size limit")

// Decode reads at most max bytes from r and unmarshals them into v. A body
// larger than max is refused with ErrTooLarge instead of being buffered
// whole; the read itself never holds more than max+1 bytes.
func Decode(r io.Reader, v any, max int64) error {
	if max <= 0 {
		return fmt.Errorf("jsonlimit: max must be positive, got %d", max)
	}
	data, err := io.ReadAll(io.LimitReader(r, max+1))
	if err != nil {
		return err
	}
	if int64(len(data)) > max {
		return fmt.Errorf("%w (%d bytes)", ErrTooLarge, max)
	}
	return json.Unmarshal(data, v)
}

// ReadCapped reads at most max bytes from r, truncating anything beyond
// that. It is for bodies whose tail carries no information worth keeping,
// such as an API error envelope read only for its message.
func ReadCapped(r io.Reader, max int64) []byte {
	if max <= 0 {
		return nil
	}
	data, _ := io.ReadAll(io.LimitReader(r, max))
	return data
}
