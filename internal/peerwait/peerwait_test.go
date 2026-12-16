package peerwait

import (
	"errors"
	"testing"
	"time"
)

func TestWaitReturnsValue(t *testing.T) {
	ch := make(chan int, 1)
	ch <- 42
	v, ok, err := Wait(ch, time.Second)
	if err != nil || !ok || v != 42 {
		t.Fatalf("Wait = (%d, %v, %v), want (42, true, nil)", v, ok, err)
	}
}

func TestWaitReportsClosedChannel(t *testing.T) {
	ch := make(chan int)
	close(ch)
	_, ok, err := Wait(ch, time.Second)
	if err != nil || ok {
		t.Fatalf("Wait on closed channel = (ok=%v, err=%v), want (false, nil)", ok, err)
	}
}

func TestWaitTimesOutOnWedgedPeer(t *testing.T) {
	ch := make(chan int, 1)
	start := time.Now()
	_, ok, err := Wait(ch, 20*time.Millisecond)
	if !errors.Is(err, ErrTimeout) || ok {
		t.Fatalf("Wait = (ok=%v, err=%v), want (false, ErrTimeout)", ok, err)
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Fatalf("Wait took %s, want a prompt timeout", elapsed)
	}
	// A late value must not block the sender: the channel is buffered.
	ch <- 7
}

func TestWaitNonPositiveTimeoutStillReceives(t *testing.T) {
	ch := make(chan string, 1)
	ch <- "ok"
	v, ok, err := Wait(ch, 0)
	if err != nil || !ok || v != "ok" {
		t.Fatalf("Wait = (%q, %v, %v), want (\"ok\", true, nil)", v, ok, err)
	}
}
