package apiclient

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"

	"github.com/AlleyBo55/gocode/internal/apitypes"
)

// SseFrame represents a parsed SSE frame with event type and data payload.
type SseFrame struct {
	Event string
	Data  string
}

// utf8BOM is the byte order mark some servers and proxies prepend to a
// stream. The SSE spec says it is ignored; left in place it glues itself to
// the first field name ("\ufeffdata:") and the first frame is dropped.
const utf8BOM = "\xef\xbb\xbf"

// SseParser is a stateful SSE frame parser  SseParser.
type SseParser struct {
	buffer []byte
	// started records that the stream head has been checked for a BOM.
	started bool
}

// NewSseParser creates a new SSE parser.
func NewSseParser() *SseParser {
	return &SseParser{}
}

// Push appends raw bytes to the buffer and returns any complete StreamEvents.
func (p *SseParser) Push(data []byte) ([]apitypes.StreamEvent, error) {
	p.buffer = append(p.buffer, data...)
	if !p.started {
		if len(p.buffer) == 0 {
			return nil, nil
		}
		// A read boundary can land inside the BOM; wait for the rest of
		// it rather than mistaking its first bytes for frame content.
		if len(p.buffer) < len(utf8BOM) && bytes.HasPrefix([]byte(utf8BOM), p.buffer) {
			return nil, nil
		}
		p.buffer = bytes.TrimPrefix(p.buffer, []byte(utf8BOM))
		p.started = true
	}
	var events []apitypes.StreamEvent
	for {
		frame := p.nextFrame()
		if frame == nil {
			break
		}
		event, err := parseFrame(frame)
		if err != nil {
			return events, err
		}
		if event != nil {
			events = append(events, *event)
		}
	}
	return events, nil
}

// Finish processes any remaining data in the buffer.
func (p *SseParser) Finish() ([]apitypes.StreamEvent, error) {
	if len(p.buffer) == 0 {
		return nil, nil
	}
	trailing := string(bytes.TrimPrefix(p.buffer, []byte(utf8BOM)))
	p.buffer = nil
	event, err := parseFrame(&trailing)
	if err != nil {
		return nil, err
	}
	if event != nil {
		return []apitypes.StreamEvent{*event}, nil
	}
	return nil, nil
}

// nextFrame extracts the next complete SSE frame from the buffer.
//
// A frame ends at a blank line, and a line may end in LF, CRLF or a bare CR
// (all three are line terminators in the SSE spec), so the blank line is any
// pair of consecutive terminators. One scanner walks terminator by
// terminator and takes the earliest blank line, which covers the whole
// family at once: pure LF, pure CRLF, CR-only, and streams that mix them
// (a CRLF frame followed by an LF frame in one read, an LF data line closed
// by a CRLF blank line). Searching for one separator spelling before the
// other instead merges a CRLF frame into the LF frame after it and hands
// parseFrame two payloads as one invalid JSON document.
//
// A CR at the very end of the buffer is left unconsumed: the next byte
// decides whether it was a bare CR or half of a CRLF, and guessing would
// leave a stray LF behind as a phantom blank line. Finish flushes whatever
// is still buffered when the stream ends there.
func (p *SseParser) nextFrame() *string {
	lineStart := 0
	for i := 0; i < len(p.buffer); {
		var termEnd int
		switch p.buffer[i] {
		case '\n':
			termEnd = i + 1
		case '\r':
			if i+1 == len(p.buffer) {
				return nil
			}
			termEnd = i + 1
			if p.buffer[i+1] == '\n' {
				termEnd = i + 2
			}
		default:
			i++
			continue
		}
		if i == lineStart {
			// Blank line: the frame is everything before it.
			frame := string(p.buffer[:lineStart])
			p.buffer = p.buffer[termEnd:]
			return &frame
		}
		lineStart = termEnd
		i = termEnd
	}
	return nil
}

// parseFrame parses a single SSE frame string into a StreamEvent.
// Returns nil for ping events, [DONE] markers, and comment-only frames.
func parseFrame(frame *string) (*apitypes.StreamEvent, error) {
	trimmed := strings.TrimSpace(*frame)
	if trimmed == "" {
		return nil, nil
	}

	var dataLines []string
	var eventName string

	// Lines inside a frame use the same terminator family as the frame
	// boundary; normalise before splitting so a CR-only frame parses.
	trimmed = strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(trimmed)
	for _, line := range strings.Split(trimmed, "\n") {
		// Comment lines
		if strings.HasPrefix(line, ":") {
			continue
		}
		if strings.HasPrefix(line, "event:") {
			eventName = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
			continue
		}
		if strings.HasPrefix(line, "data:") {
			dataLines = append(dataLines, strings.TrimPrefix(line, "data:"))
		}
	}

	// Discard ping events
	if eventName == "ping" {
		return nil, nil
	}

	if len(dataLines) == 0 {
		return nil, nil
	}

	// Trim leading space from each data line (SSE spec: single space after "data:")
	for i, dl := range dataLines {
		if len(dl) > 0 && dl[0] == ' ' {
			dataLines[i] = dl[1:]
		}
	}

	payload := strings.Join(dataLines, "\n")
	if payload == "[DONE]" {
		return nil, nil
	}

	var event apitypes.StreamEvent
	if err := json.Unmarshal([]byte(payload), &event); err != nil {
		return nil, &apitypes.ApiError{Kind: apitypes.ErrInvalidSseFrame, Message: err.Error()}
	}
	if event.Kind == "error" {
		// Anthropic reports mid-stream failures (overloaded_error, api_error) as
		// an "error" frame whose payload is not a content block. Reshape it into
		// the error event the REPL renders, otherwise it is forwarded with no
		// text and silently dropped.
		var envelope struct {
			Error struct {
				Type    string `json:"type"`
				Message string `json:"message"`
			} `json:"error"`
		}
		_ = json.Unmarshal([]byte(payload), &envelope)
		msg := envelope.Error.Message
		if envelope.Error.Type != "" {
			msg = envelope.Error.Type + ": " + msg
		}
		if msg == "" {
			msg = payload
		}
		event = errorEvent("Error: stream " + msg)
	}
	return &event, nil
}

// errorEvent builds the stream event the runtime and REPL treat as a surfaced
// error: Kind "error" with the message in BlockDelta.Text. Keep every producer
// on this one shape so the consumer check in repl.go stays a single condition.
func errorEvent(text string) apitypes.StreamEvent {
	return apitypes.StreamEvent{
		Kind:       "error",
		BlockDelta: &apitypes.ContentBlockDelta{Kind: "text_delta", Text: text},
	}
}

// streamErrorEvent wraps a transport or parse failure as an error event.
func streamErrorEvent(err error) apitypes.StreamEvent {
	return errorEvent("Error: stream interrupted: " + err.Error())
}

// forwardEvents sends events until done or the context is cancelled. It
// reports false when the consumer has gone away so the producer can stop.
// A cancelled context is the user's doing, not a failure, which is why an
// error event queued after Ctrl-C is dropped here rather than displayed.
func forwardEvents(ctx context.Context, ch chan<- apitypes.StreamEvent, events []apitypes.StreamEvent) bool {
	for _, ev := range events {
		if ctx.Err() != nil {
			return false
		}
		select {
		case ch <- ev:
		case <-ctx.Done():
			return false
		}
	}
	return true
}
