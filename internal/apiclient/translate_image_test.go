package apiclient

import (
	"reflect"
	"testing"

	"github.com/AlleyBo55/gocode/internal/apitypes"
)

// Positive controls: messages without an image keep the exact legacy shape.
func TestTranslateMessageLegacyShapes(t *testing.T) {
	text := translateMessage(apitypes.UserText("hello"))
	wantText := []map[string]interface{}{{"role": "user", "content": "hello"}}
	if !reflect.DeepEqual(text, wantText) {
		t.Errorf("text message = %v, want %v", text, wantText)
	}
	tool := translateMessage(apitypes.UserToolResult("id1", "out", false))
	wantTool := []map[string]interface{}{{"role": "tool", "tool_call_id": "id1", "content": "out"}}
	if !reflect.DeepEqual(tool, wantTool) {
		t.Errorf("tool result = %v, want %v", tool, wantTool)
	}
}

// Regression: an image block used to vanish in translation, so the model
// answered about a picture it never saw.
func TestTranslateMessageKeepsImage(t *testing.T) {
	msg := apitypes.InputMessage{Role: "user", Content: []apitypes.InputContentBlock{
		{Kind: apitypes.BlockImage, Source: &apitypes.ImageSource{Type: "base64", MediaType: "image/png", Data: "QUJD"}},
		{Kind: apitypes.BlockText, Text: "what is this?"},
	}}
	got := translateMessage(msg)
	want := []map[string]interface{}{{"role": "user", "content": []map[string]interface{}{
		{"type": "image_url", "image_url": map[string]interface{}{"url": "data:image/png;base64,QUJD"}},
		{"type": "text", "text": "what is this?"},
	}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("image message = %v, want %v", got, want)
	}
}
