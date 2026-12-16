package lsp

import (
	"bytes"
	"strings"
	"sync"
	"testing"
	"time"
)

type nopWriteCloser struct{ buf bytes.Buffer }

func (w *nopWriteCloser) Write(p []byte) (int, error) { return w.buf.Write(p) }
func (w *nopWriteCloser) Close() error                { return nil }

func newTestClient() (*Client, *nopWriteCloser) {
	stdin := &nopWriteCloser{}
	return &Client{
		stdin:   stdin,
		pending: make(map[int64]chan jsonrpcResponse),
		readErr: make(chan error, 1),
	}, stdin
}

func shrinkCallTimeout(t *testing.T, d time.Duration) {
	t.Helper()
	old := callTimeout
	callTimeout = d
	t.Cleanup(func() { callTimeout = old })
}

// A server that never answers must surface a timeout, not hang forever.
func TestCallTimesOutOnWedgedServer(t *testing.T) {
	shrinkCallTimeout(t, 30*time.Millisecond)
	c, _ := newTestClient()
	start := time.Now()
	_, err := c.call("textDocument/definition", nil)
	if err == nil || !strings.Contains(err.Error(), "no response within") {
		t.Fatalf("call err = %v, want a no-response timeout", err)
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Fatalf("call took %s, want a prompt timeout", elapsed)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.pending) != 0 {
		t.Fatalf("pending = %d entries after timeout, want 0", len(c.pending))
	}
}

// When the connection dies mid-request, drainPending closes the pending
// channel; that must be an error, not a nil result reported as success.
func TestCallReportsDrainedPendingAsError(t *testing.T) {
	shrinkCallTimeout(t, 5*time.Second)
	c, _ := newTestClient()
	done := make(chan error, 1)
	go func() {
		_, err := c.call("textDocument/references", nil)
		done <- err
	}()
	// Wait for the request to register, then simulate the read loop dying.
	deadline := time.Now().Add(5 * time.Second)
	for {
		c.mu.Lock()
		n := len(c.pending)
		c.mu.Unlock()
		if n == 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("request never registered as pending")
		}
		time.Sleep(time.Millisecond)
	}
	c.drainPending()
	if err := <-done; err == nil || !strings.Contains(err.Error(), "connection closed") {
		t.Fatalf("call err = %v, want connection-closed error", err)
	}
}

// Positive control: a normal response still returns its result.
func TestCallReturnsResult(t *testing.T) {
	shrinkCallTimeout(t, 5*time.Second)
	c, _ := newTestClient()
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			c.mu.Lock()
			for id, ch := range c.pending {
				delete(c.pending, id)
				c.mu.Unlock()
				ch <- jsonrpcResponse{JSONRPC: "2.0", ID: id, Result: []byte(`{"ok":true}`)}
				return
			}
			c.mu.Unlock()
			time.Sleep(time.Millisecond)
		}
	}()
	result, err := c.call("initialize", nil)
	wg.Wait()
	if err != nil || string(result) != `{"ok":true}` {
		t.Fatalf("call = (%s, %v), want ({\"ok\":true}, nil)", result, err)
	}
}
