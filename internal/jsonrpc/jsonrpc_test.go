package jsonrpc

import (
	"encoding/json"
	"strings"
	"testing"
)

func marshal(t *testing.T, v interface{}) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return string(b)
}

func TestVersionAndCodes(t *testing.T) {
	if Version != "2.0" {
		t.Errorf("Version = %q, want 2.0", Version)
	}
	codes := map[string]int{
		"ParseError": ParseError, "InvalidRequest": InvalidRequest,
		"MethodNotFound": MethodNotFound, "InvalidParams": InvalidParams,
		"InternalError": InternalError,
	}
	want := map[string]int{
		"ParseError": -32700, "InvalidRequest": -32600,
		"MethodNotFound": -32601, "InvalidParams": -32602,
		"InternalError": -32603,
	}
	for name, got := range codes {
		if got != want[name] {
			t.Errorf("%s = %d, want %d", name, got, want[name])
		}
	}
}

func TestRequestWireShape(t *testing.T) {
	got := marshal(t, NewRequest(7, "tools/list", nil))
	want := `{"jsonrpc":"2.0","id":7,"method":"tools/list"}`
	if got != want {
		t.Errorf("request = %s, want %s", got, want)
	}
	got = marshal(t, NewRequest(8, "initialize", map[string]string{"protocolVersion": "2024-11-05"}))
	want = `{"jsonrpc":"2.0","id":8,"method":"initialize","params":{"protocolVersion":"2024-11-05"}}`
	if got != want {
		t.Errorf("request with params = %s, want %s", got, want)
	}
}

func TestNotificationHasNoID(t *testing.T) {
	got := marshal(t, NewNotification("notifications/initialized", nil))
	want := `{"jsonrpc":"2.0","method":"notifications/initialized"}`
	if got != want {
		t.Errorf("notification = %s, want %s", got, want)
	}
	if strings.Contains(got, `"id"`) {
		t.Errorf("notification must not carry an id: %s", got)
	}
}

func TestResultWireShape(t *testing.T) {
	got := marshal(t, Result(1, map[string]interface{}{}))
	want := `{"jsonrpc":"2.0","id":1,"result":{}}`
	if got != want {
		t.Errorf("result = %s, want %s", got, want)
	}
	// A string id from the client is echoed verbatim.
	got = marshal(t, Result("abc", map[string]interface{}{"prompts": []interface{}{}}))
	want = `{"jsonrpc":"2.0","id":"abc","result":{"prompts":[]}}`
	if got != want {
		t.Errorf("result with string id = %s, want %s", got, want)
	}
}

func TestErrorResponseWireShape(t *testing.T) {
	// Nil data is omitted, as the hand-built envelopes did.
	got := marshal(t, ErrorResponse(2, InvalidParams, "Resource not found", nil))
	want := `{"jsonrpc":"2.0","id":2,"error":{"code":-32602,"message":"Resource not found"}}`
	if got != want {
		t.Errorf("error response = %s, want %s", got, want)
	}
	// String data travels as a JSON string.
	got = marshal(t, ErrorResponse(nil, ParseError, "Parse error", "unexpected end of JSON input"))
	want = `{"jsonrpc":"2.0","id":null,"error":{"code":-32700,"message":"Parse error","data":"unexpected end of JSON input"}}`
	if got != want {
		t.Errorf("parse error response = %s, want %s", got, want)
	}
}

func TestResponseDecodingKeepsErrorData(t *testing.T) {
	var resp Response
	wire := `{"jsonrpc":"2.0","id":3,"error":{"code":-32602,"message":"Invalid params","data":{"detail":"missing uri"}}}`
	if err := json.Unmarshal([]byte(wire), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.Error == nil || resp.Error.Code != InvalidParams {
		t.Fatalf("error = %+v", resp.Error)
	}
	if string(resp.Error.Data) != `{"detail":"missing uri"}` {
		t.Errorf("error data dropped: %s", resp.Error.Data)
	}
	if got := resp.Error.Error(); got != "JSON-RPC error -32602: Invalid params" {
		t.Errorf("Error() = %q", got)
	}
}

func TestServerRequestNotificationOmitsID(t *testing.T) {
	var req ServerRequest
	if err := json.Unmarshal([]byte(`{"jsonrpc":"2.0","method":"notifications/initialized"}`), &req); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if req.ID != nil {
		t.Errorf("notification id = %v, want nil", req.ID)
	}
	got := marshal(t, ServerRequest{JSONRPC: Version, Method: "ping"})
	want := `{"jsonrpc":"2.0","method":"ping"}`
	if got != want {
		t.Errorf("server request = %s, want %s", got, want)
	}
}
