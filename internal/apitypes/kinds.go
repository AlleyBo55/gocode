package apitypes

// The Kind vocabulary shared by content blocks, stream events and block
// deltas. Every producer and consumer spelled these wire strings out for
// itself, so a typo on either side compiled fine and then silently never
// matched: the block, event or delta was dropped with no error anywhere.
// These constants are the one definition; the values are the exact wire
// strings and must not change.

// Content block kinds (InputContentBlock.Kind, OutputContentBlock.Kind).
const (
	BlockText             = "text"
	BlockToolUse          = "tool_use"
	BlockToolResult       = "tool_result"
	BlockImage            = "image"
	BlockThinking         = "thinking"
	BlockRedactedThinking = "redacted_thinking"
)

// Stream event kinds (StreamEvent.Kind, and the SSE event name for ping).
// EventError is the synthetic kind producers reshape failures into so
// consumers have a single condition to render.
const (
	EventMessageStart      = "message_start"
	EventContentBlockStart = "content_block_start"
	EventContentBlockDelta = "content_block_delta"
	EventContentBlockStop  = "content_block_stop"
	EventMessageDelta      = "message_delta"
	EventMessageStop       = "message_stop"
	EventPing              = "ping"
	EventError             = "error"
)

// Block delta kinds (ContentBlockDelta.Kind).
const (
	DeltaText      = "text_delta"
	DeltaInputJSON = "input_json_delta"
	DeltaThinking  = "thinking_delta"
	DeltaSignature = "signature_delta"
)
