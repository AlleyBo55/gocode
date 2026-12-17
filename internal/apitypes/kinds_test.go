package apitypes

import "testing"

// The constants are wire strings: renaming one breaks every provider and
// every stored session, so pin each value exactly.
func TestKindValuesAreWireStrings(t *testing.T) {
	want := map[string]string{
		BlockText: "text", BlockToolUse: "tool_use", BlockToolResult: "tool_result",
		BlockImage: "image", BlockThinking: "thinking", BlockRedactedThinking: "redacted_thinking",
		EventMessageStart: "message_start", EventContentBlockStart: "content_block_start",
		EventContentBlockDelta: "content_block_delta", EventContentBlockStop: "content_block_stop",
		EventMessageDelta: "message_delta", EventMessageStop: "message_stop",
		EventPing: "ping", EventError: "error",
		DeltaText: "text_delta", DeltaInputJSON: "input_json_delta",
		DeltaThinking: "thinking_delta", DeltaSignature: "signature_delta",
	}
	if len(want) != 18 {
		t.Fatalf("kind catalog has %d distinct values, want 18 (a duplicate value collapsed the map)", len(want))
	}
	for got, w := range want {
		if got != w {
			t.Errorf("kind value %q, want wire string %q", got, w)
		}
	}
}

// Positive control: constructors stamp the catalog values, so a consumer
// switching on the constants sees what a producer built.
func TestConstructorsUseKindCatalog(t *testing.T) {
	if msg := UserText("hi"); msg.Content[0].Kind != BlockText {
		t.Errorf("UserText kind = %q, want BlockText", msg.Content[0].Kind)
	}
	if msg := UserToolResult("id", "out", false); msg.Content[0].Kind != BlockToolResult {
		t.Errorf("ToolResultMessage kind = %q, want BlockToolResult", msg.Content[0].Kind)
	}
}
