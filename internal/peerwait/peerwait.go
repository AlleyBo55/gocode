// Package peerwait bounds waits for a peer process's response.
//
// Both subprocess JSON-RPC clients (internal/lsp and internal/mcpclient)
// used to wait for a response with no deadline: a peer that stayed alive
// but never answered — wedged, waiting on its own stdin, or speaking the
// wrong framing — hung the caller forever. The lsp client additionally
// read a closed pending channel as a zero-value response, so a peer that
// died mid-request was reported to the caller as success with a nil
// result. Wait is the one place that distinguishes the three outcomes:
// a value, a closed channel, and a timeout.
package peerwait

import (
	"errors"
	"time"
)

// ErrTimeout is returned by Wait when no value arrives within the timeout.
var ErrTimeout = errors.New("peerwait: timed out waiting for response")

// Wait returns the next value received from ch. ok is false when ch was
// closed before a value arrived, so callers can tell a dead peer apart
// from a zero-value response. If timeout elapses first, Wait returns
// ErrTimeout; the sender is unaffected, so ch should be buffered (or the
// sender otherwise unblocked) if a late value may still arrive. A
// non-positive timeout waits indefinitely, matching a plain receive.
func Wait[T any](ch <-chan T, timeout time.Duration) (value T, ok bool, err error) {
	if timeout <= 0 {
		value, ok = <-ch
		return value, ok, nil
	}
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case value, ok = <-ch:
		return value, ok, nil
	case <-timer.C:
		var zero T
		return zero, false, ErrTimeout
	}
}
