package apitypes

import "testing"

func textResp(blocks ...OutputContentBlock) *MessageResponse {
	return &MessageResponse{Content: blocks}
}

func TestTextPositiveControls(t *testing.T) {
	// Shapes every old copy already agreed on.
	cases := []struct {
		name string
		resp *MessageResponse
		want string
	}{
		{"single block", textResp(OutputContentBlock{Kind: "text", Text: "hello world"}), "hello world"},
		{"two blocks", textResp(
			OutputContentBlock{Kind: "text", Text: "line one"},
			OutputContentBlock{Kind: "text", Text: "line two"},
		), "line one\nline two"},
		{"mixed content", textResp(
			OutputContentBlock{Kind: "text", Text: "before"},
			OutputContentBlock{Kind: "tool_use", Name: "bash"},
			OutputContentBlock{Kind: "text", Text: "after"},
		), "before\nafter"},
		{"thinking skipped", textResp(
			OutputContentBlock{Kind: "thinking", Thinking: "secret"},
			OutputContentBlock{Kind: "text", Text: "visible"},
		), "visible"},
		{"no content", textResp(), ""},
		{"only tool use", textResp(OutputContentBlock{Kind: "tool_use", Name: "bash"}), ""},
	}
	for _, tc := range cases {
		if got := tc.resp.Text(); got != tc.want {
			t.Errorf("%s: Text() = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestTextNilResponse(t *testing.T) {
	// The planner's copy dereferenced the response with no nil check
	// while the ultraplan/orchestrator copies guarded; the shared
	// helper guards for every caller.
	var resp *MessageResponse
	if got := resp.Text(); got != "" {
		t.Errorf("nil Text() = %q, want empty", got)
	}
}

func TestTextSkipsEmptyBlocks(t *testing.T) {
	// The orchestrator's copy kept empty blocks, so an empty block
	// between two text blocks produced a blank line and a trailing
	// one a trailing newline; the concat copies glued blocks
	// together with no separator at all.
	cases := []struct {
		name string
		resp *MessageResponse
		want string
	}{
		{"leading empty", textResp(
			OutputContentBlock{Kind: "text", Text: ""},
			OutputContentBlock{Kind: "text", Text: "hello"},
		), "hello"},
		{"trailing empty", textResp(
			OutputContentBlock{Kind: "text", Text: "hello"},
			OutputContentBlock{Kind: "text", Text: ""},
		), "hello"},
		{"empty between", textResp(
			OutputContentBlock{Kind: "text", Text: "a"},
			OutputContentBlock{Kind: "text", Text: ""},
			OutputContentBlock{Kind: "text", Text: "b"},
		), "a\nb"},
		{"only empty", textResp(
			OutputContentBlock{Kind: "text", Text: ""},
			OutputContentBlock{Kind: "text", Text: ""},
		), ""},
	}
	for _, tc := range cases {
		if got := tc.resp.Text(); got != tc.want {
			t.Errorf("%s: Text() = %q, want %q", tc.name, got, tc.want)
		}
	}
}
