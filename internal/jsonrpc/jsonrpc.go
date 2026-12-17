// Package jsonrpc defines the JSON-RPC 2.0 wire envelope once for every
// peer gocode talks to: the MCP server, the MCP client and the LSP client
// each used to spell out their own copy of the request/response/error
// structs, the "2.0" version string and the numeric error codes, and the
// copies had already drifted (the LSP error type dropped the data field
// the other two kept, and the two clients formatted the same error with
// different prefixes).
package jsonrpc

import (
	"encoding/json"
	"fmt"
)

// Version is the JSON-RPC protocol version sent in every envelope.
const Version = "2.0"

// The predefined JSON-RPC 2.0 error codes.
const (
	ParseError     = -32700
	InvalidRequest = -32600
	MethodNotFound = -32601
	InvalidParams  = -32602
	InternalError  = -32603
)

// Error is a JSON-RPC 2.0 error object. Data is kept raw so a peer's
// diagnostic payload survives decoding instead of being dropped.
type Error struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data,omitempty"`
}

func (e *Error) Error() string {
	return fmt.Sprintf("JSON-RPC error %d: %s", e.Code, e.Message)
}

// Request is a client-side JSON-RPC request with a numeric id.
type Request struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      int64       `json:"id"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params,omitempty"`
}

// NewRequest builds a client request envelope.
func NewRequest(id int64, method string, params interface{}) Request {
	return Request{JSONRPC: Version, ID: id, Method: method, Params: params}
}

// Notification is a JSON-RPC notification: no id, no response expected.
type Notification struct {
	JSONRPC string      `json:"jsonrpc"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params,omitempty"`
}

// NewNotification builds a notification envelope.
func NewNotification(method string, params interface{}) Notification {
	return Notification{JSONRPC: Version, Method: method, Params: params}
}

// Response is a client-side JSON-RPC response; Result stays raw until the
// caller knows the shape it asked for.
type Response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      int64           `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *Error          `json:"error,omitempty"`
}

// ServerRequest is a server-side JSON-RPC request or notification. The id
// is whatever JSON value the client sent (number, string, or absent for a
// notification) and params arrive as a decoded object.
type ServerRequest struct {
	JSONRPC string                 `json:"jsonrpc"`
	ID      interface{}            `json:"id,omitempty"`
	Method  string                 `json:"method"`
	Params  map[string]interface{} `json:"params,omitempty"`
}

// ServerResponse is a server-side JSON-RPC response echoing the client's id.
type ServerResponse struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      interface{} `json:"id"`
	Result  interface{} `json:"result,omitempty"`
	Error   *Error      `json:"error,omitempty"`
}

// Result builds a success response for id.
func Result(id, result interface{}) *ServerResponse {
	return &ServerResponse{JSONRPC: Version, ID: id, Result: result}
}

// ErrorResponse builds an error response for id. A nil data is omitted
// from the wire, matching the envelopes this replaces.
func ErrorResponse(id interface{}, code int, message string, data interface{}) *ServerResponse {
	errObj := &Error{Code: code, Message: message}
	if data != nil {
		if raw, err := json.Marshal(data); err == nil {
			errObj.Data = raw
		}
	}
	return &ServerResponse{JSONRPC: Version, ID: id, Error: errObj}
}
