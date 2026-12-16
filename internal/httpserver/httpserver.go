// Package httpserver builds every HTTP server gocode runs — the IDE bridge,
// the MCP HTTP transport and the REST API — with the same connection
// deadlines, instead of each call site constructing a bare http.Server (or
// http.ListenAndServe, which is one) with none.
//
// A server with no ReadHeaderTimeout lets a client hold a connection open
// forever by trickling request headers a byte at a time (slowloris): the
// goroutine and socket are never reclaimed. That matters here because two
// of the three servers can be bound beyond loopback — `gocode serve`
// defaults to :3000 on all interfaces, and `mcp-serve --transport http`
// accepts any --addr — and the MCP handler reaches the shell and file tools.
//
// ReadTimeout and WriteTimeout are deliberately left unset: a chat turn, an
// MCP tools/call and a hijacked WebSocket session all legitimately run for
// minutes, and either deadline would cut them off mid-flight. The bounds
// below only cover the parts of a connection that should never be slow:
// sending the request headers, sitting idle between keep-alive requests,
// and the size of the header block itself.
package httpserver

import (
	"net/http"
	"time"
)

const (
	// ReadHeaderTimeout bounds how long a client may take to send the
	// complete request header block once it connects.
	ReadHeaderTimeout = 10 * time.Second

	// IdleTimeout bounds how long a keep-alive connection may sit idle
	// between requests before the server closes it.
	IdleTimeout = 120 * time.Second

	// MaxHeaderBytes caps the request header block. The net/http default
	// is 1 MiB; nothing these handlers accept needs anywhere near that.
	MaxHeaderBytes = 64 << 10
)

// New returns an http.Server for addr and handler with the shared
// deadlines above. Callers that bind their own listener (the bridge, which
// retries sequential ports) pass an empty addr and call Serve themselves.
//
// A handler that hijacks the connection (the bridge's WebSocket upgrade)
// inherits the header read deadline on the raw socket; it must clear it
// with conn.SetDeadline(time.Time{}) or the session dies when the header
// deadline passes.
func New(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: ReadHeaderTimeout,
		IdleTimeout:       IdleTimeout,
		MaxHeaderBytes:    MaxHeaderBytes,
	}
}

// ListenAndServe is New(addr, handler).ListenAndServe(), for call sites
// that do not need the Server value.
func ListenAndServe(addr string, handler http.Handler) error {
	return New(addr, handler).ListenAndServe()
}
