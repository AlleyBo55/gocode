// Package httputil holds the one definition of how gocode's HTTP handlers
// write a JSON response.
package httputil

import (
	"encoding/json"
	"net/http"
)

// WriteJSON writes v as the JSON response body with the given status:
// Content-Type application/json, status line, then the encoded value.
//
// Every handler used to spell that sequence out by hand -
// w.Header().Set("Content-Type", "application/json") followed by
// json.NewEncoder(w).Encode(v), with the chat handler additionally
// interleaving w.WriteHeader(http.StatusInternalServerError) between the
// two - and the copies had drifted:
//
//   - The API server's six error replies were JSON bodies sent through
//     http.Error, which stamps them Content-Type text/plain and
//     X-Content-Type-Options: nosniff, so a client dispatching on the
//     content type saw plain text where the body was JSON. One of them
//     also interpolated the decode error into a JSON string literal with
//     fmt.Sprintf, so an error containing a quote or a backslash produced
//     a body that was not valid JSON at all.
//   - The bridge health handler formatted its JSON by hand with
//     fmt.Fprintf and no trailing newline, unlike every encoder site.
//
// Defining the response once means the header, the status and the encoding
// cannot drift apart again. Plain-text http.Error replies (the MCP
// transport guards, the WebSocket upgrade failures) are a different family
// and stay as they are.
func WriteJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// WriteError writes {"error": message} as JSON with the given status - the
// error shape the API server always meant to send, now with the JSON
// content type to match and the message escaped by the encoder instead of
// interpolated into a string literal.
func WriteError(w http.ResponseWriter, status int, message string) {
	WriteJSON(w, status, map[string]string{"error": message})
}
