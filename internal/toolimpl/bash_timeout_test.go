package toolimpl

import (
	"strings"
	"testing"
	"time"
)

// A long-running child that keeps stdout open must not hold the tool open
// after timeout_ms.
func TestBashToolReturnsAtTimeoutWhenChildHoldsOutput(t *testing.T) {
	for _, command := range []string{
		"cd . && sleep 30",
		"sleep 30 & echo started",
	} {
		start := time.Now()
		res := (&BashTool{}).Execute(map[string]interface{}{
			"command":    command,
			"timeout_ms": float64(500),
		})
		if elapsed := time.Since(start); elapsed > 5*time.Second {
			t.Fatalf("%q: tool returned after %v, want about 500ms", command, elapsed)
		}
		if res.Success || !strings.Contains(res.Error, "timed out") {
			t.Fatalf("%q: want a timeout error, got %+v", command, res)
		}
	}
}

// A timeout_ms that is not a positive number of milliseconds (zero, negative,
// sub-millisecond, or spelled as a string the other tools accept) must not
// kill the command before it starts: it falls back to the default, the same
// way a hook timeout at or below zero does.
func TestBashToolNonPositiveTimeoutFallsBackToDefault(t *testing.T) {
	for _, timeout := range []interface{}{
		float64(0),
		float64(-5000),
		0.5,
		"5000",
	} {
		res := (&BashTool{}).Execute(map[string]interface{}{
			"command":    "echo ran",
			"timeout_ms": timeout,
		})
		if !res.Success || !strings.Contains(res.Output, "ran") {
			t.Fatalf("timeout_ms %v: want the command to run, got %+v", timeout, res)
		}
	}
}
