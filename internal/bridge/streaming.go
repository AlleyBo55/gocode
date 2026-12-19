package bridge

import (
	"encoding/json"
	"fmt"
)

// chatPayload is the JSON payload for a chat streaming message.
type chatPayload struct {
	Text string `json:"text"`
}

// notificationPayload is the JSON payload for a notification message.
type notificationPayload struct {
	Message string `json:"message"`
}

// marshalMessage marshals payload and wraps it in a Message of the given
// type and ID, reporting a marshal failure under the caller's label. Every
// outbound bridge message that carries a typed payload -- chat streaming,
// notifications, permission requests, the handshake and the invalid-format
// error -- is built here, so the marshal,
// the error wording and the envelope can never drift apart between them.
func marshalMessage(msgType MessageType, id string, payload any, label string) (Message, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return Message{}, fmt.Errorf("%s: marshal payload: %w", label, err)
	}
	return Message{
		Type:    msgType,
		ID:      id,
		Payload: data,
	}, nil
}

// sendPayload builds a Message carrying payload and sends it to the session.
func sendPayload(b *Bridge, sessionID string, msgType MessageType, payload any, label string) error {
	msg, err := marshalMessage(msgType, generateID(), payload, label)
	if err != nil {
		return err
	}
	return b.Send(sessionID, msg)
}

// StreamToBridge sends agent response text to the IDE session in real-time.
// It wraps the text as a MsgChat message with the text as payload.
func StreamToBridge(b *Bridge, sessionID string, text string) error {
	return sendPayload(b, sessionID, MsgChat, chatPayload{Text: text}, "bridge stream")
}

// NotifyToBridge sends a notification message to the IDE session.
func NotifyToBridge(b *Bridge, sessionID string, notification string) error {
	return sendPayload(b, sessionID, MsgNotification, notificationPayload{Message: notification}, "bridge notify")
}
