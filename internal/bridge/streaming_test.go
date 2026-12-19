package bridge

import (
	"encoding/json"
	"net"
	"strings"
	"testing"
	"time"
)

// pipeBridge returns a Bridge with one live session whose frames can be
// read from the returned client end of an in-memory pipe.
func pipeBridge(t *testing.T) (*Bridge, net.Conn) {
	t.Helper()
	b := NewBridge(0)
	server, client := net.Pipe()
	b.sessions["sess"] = &Session{ID: "sess", conn: server}
	t.Cleanup(func() {
		server.Close()
		client.Close()
	})
	return b, client
}

func readBridgeMessage(t *testing.T, client net.Conn) Message {
	t.Helper()
	if err := client.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatalf("SetReadDeadline: %v", err)
	}
	data, err := readWSFrame(client)
	if err != nil {
		t.Fatalf("readWSFrame: %v", err)
	}
	var msg Message
	if err := json.Unmarshal(data, &msg); err != nil {
		t.Fatalf("Unmarshal frame %q: %v", data, err)
	}
	return msg
}

// TestMarshalMessageFamily pins the shared envelope behind chat streaming,
// notifications and permission requests: exact type, ID and payload bytes
// for each payload shape, and the exact labelled marshal error.
func TestMarshalMessageFamily(t *testing.T) {
	cases := []struct {
		msgType MessageType
		payload any
		label   string
		want    string
	}{
		{MsgChat, chatPayload{Text: "hello"}, "bridge stream", `{"text":"hello"}`},
		{MsgNotification, notificationPayload{Message: "done"}, "bridge notify", `{"message":"done"}`},
		{MsgToolPermission, permissionPayload{ToolName: "bash", Operation: "run"}, "bridge permission", `{"tool_name":"bash","operation":"run"}`},
	}
	for _, tc := range cases {
		msg, err := marshalMessage(tc.msgType, "id-1", tc.payload, tc.label)
		if err != nil {
			t.Fatalf("marshalMessage(%s): %v", tc.msgType, err)
		}
		if msg.Type != tc.msgType || msg.ID != "id-1" || msg.SessionID != "" {
			t.Errorf("marshalMessage(%s) envelope = %+v", tc.msgType, msg)
		}
		if string(msg.Payload) != tc.want {
			t.Errorf("marshalMessage(%s) payload = %s, want %s", tc.msgType, msg.Payload, tc.want)
		}
	}

	if _, err := marshalMessage(MsgChat, "id-2", make(chan int), "bridge stream"); err == nil ||
		!strings.HasPrefix(err.Error(), "bridge stream: marshal payload: ") ||
		!strings.Contains(err.Error(), "unsupported type") {
		t.Errorf("marshalMessage(chan) error = %v, want labelled marshal error", err)
	}
}

// TestStreamAndNotifyDeliverExactFrames is the positive control for the
// shared send path: both helpers deliver one frame with the right type,
// session and payload to a live session.
func TestStreamAndNotifyDeliverExactFrames(t *testing.T) {
	b, client := pipeBridge(t)

	errCh := make(chan error, 1)
	go func() { errCh <- StreamToBridge(b, "sess", "hello <world>") }()
	msg := readBridgeMessage(t, client)
	if err := <-errCh; err != nil {
		t.Fatalf("StreamToBridge: %v", err)
	}
	if msg.Type != MsgChat || msg.SessionID != "sess" || msg.ID == "" ||
		string(msg.Payload) != `{"text":"hello \u003cworld\u003e"}` {
		t.Errorf("stream frame = %+v payload %s", msg, msg.Payload)
	}

	go func() { errCh <- NotifyToBridge(b, "sess", "finished") }()
	msg = readBridgeMessage(t, client)
	if err := <-errCh; err != nil {
		t.Fatalf("NotifyToBridge: %v", err)
	}
	if msg.Type != MsgNotification || msg.SessionID != "sess" || msg.ID == "" ||
		string(msg.Payload) != `{"message":"finished"}` {
		t.Errorf("notify frame = %+v payload %s", msg, msg.Payload)
	}
}

// TestSendFamilyExactNoSessionErrors pins the exact missing-session error
// through every sender, including the permission prompter's send wrap, and
// that a failed permission send leaves nothing pending.
func TestSendFamilyExactNoSessionErrors(t *testing.T) {
	b := NewBridge(0)
	const want = `bridge: session "missing-session" not found`
	if err := StreamToBridge(b, "missing-session", "hello"); err == nil || err.Error() != want {
		t.Errorf("StreamToBridge error = %v, want %q", err, want)
	}
	if err := NotifyToBridge(b, "missing-session", "note"); err == nil || err.Error() != want {
		t.Errorf("NotifyToBridge error = %v, want %q", err, want)
	}

	prompter := NewBridgePermissionPrompter(b, "missing-session")
	approved, err := prompter.Prompt("bash", "run command")
	if approved || err == nil || err.Error() != "bridge permission: send: "+want {
		t.Errorf("Prompt = %v, %v; want false, %q", approved, err, "bridge permission: send: "+want)
	}
	if len(prompter.pending) != 0 {
		t.Errorf("pending after failed send = %d, want 0", len(prompter.pending))
	}
}

// TestPermissionPromptApprovedRoundTrip is the positive control for the
// permission sender: the exact tool_permission frame goes out and an
// approved response matched by message ID resolves the prompt.
func TestPermissionPromptApprovedRoundTrip(t *testing.T) {
	b, client := pipeBridge(t)
	prompter := NewBridgePermissionPrompter(b, "sess")

	type result struct {
		approved bool
		err      error
	}
	resCh := make(chan result, 1)
	go func() {
		approved, err := prompter.Prompt("bash", "run command")
		resCh <- result{approved, err}
	}()

	msg := readBridgeMessage(t, client)
	if msg.Type != MsgToolPermission || msg.SessionID != "sess" || msg.ID == "" ||
		string(msg.Payload) != `{"tool_name":"bash","operation":"run command"}` {
		t.Fatalf("permission frame = %+v payload %s", msg, msg.Payload)
	}
	prompter.HandleResponse(msg.ID, json.RawMessage(`{"approved":true}`))

	select {
	case res := <-resCh:
		if !res.approved || res.err != nil {
			t.Errorf("Prompt = %v, %v; want true, nil", res.approved, res.err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Prompt did not resolve after approved response")
	}
	if len(prompter.pending) != 0 {
		t.Errorf("pending after response = %d, want 0", len(prompter.pending))
	}
}

// TestHandshakeAndErrorFramesPinExactPayloads pins the two frames that used
// to hand-roll their envelope: exact type, session and payload bytes through
// the shared marshalMessage path.
func TestHandshakeAndErrorFramesPinExactPayloads(t *testing.T) {
	hs, err := handshakeMessage("sess-1")
	if err != nil {
		t.Fatalf("handshakeMessage: %v", err)
	}
	if hs.Type != MsgStatus || hs.ID == "" || hs.SessionID != "sess-1" {
		t.Fatalf("handshake envelope = %+v", hs)
	}
	if want := `{"client_type":"","session_id":"sess-1","protocol_version":"` + ProtocolVersion + `"}`; string(hs.Payload) != want {
		t.Fatalf("handshake payload = %s, want %s", hs.Payload, want)
	}
	em, err := invalidFormatMessage("sess-1")
	if err != nil {
		t.Fatalf("invalidFormatMessage: %v", err)
	}
	if em.Type != MsgError || em.ID == "" || em.SessionID != "sess-1" {
		t.Fatalf("error envelope = %+v", em)
	}
	if want := `{"error":"invalid message format"}`; string(em.Payload) != want {
		t.Fatalf("error payload = %s, want %s", em.Payload, want)
	}
}
