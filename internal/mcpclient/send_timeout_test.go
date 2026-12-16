package mcpclient

import (
	"bufio"
	"io"
	"strings"
	"testing"
	"time"
)

func shrinkCallTimeout(t *testing.T, d time.Duration) {
	t.Helper()
	old := callTimeout
	callTimeout = d
	t.Cleanup(func() { callTimeout = old })
}

// A server that accepts the request but never answers must surface a
// timeout instead of hanging tools/call (and sc.mu) forever.
func TestSendTimesOutOnWedgedServer(t *testing.T) {
	shrinkCallTimeout(t, 50*time.Millisecond)
	reqR, reqW := io.Pipe()
	respR, respW := io.Pipe()
	defer respW.Close()
	sc := &ServerConn{
		def:        ServerDef{Name: "fake"},
		stdin:      reqW,
		stdout:     bufio.NewReader(respR),
		stdoutPipe: respR,
		alive:      true,
	}
	// Drain the request so the client's write completes, then stay silent.
	go io.Copy(io.Discard, reqR)

	start := time.Now()
	_, err := sc.send("tools/call", nil)
	if err == nil || !strings.Contains(err.Error(), "no response to tools/call within") {
		t.Fatalf("send err = %v, want a no-response timeout", err)
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Fatalf("send took %s, want a prompt timeout", elapsed)
	}
	// forceClose closed our stdout end, so the wedged reader goroutine
	// fails and releases sc.mu: a later send must error, not block.
	done := make(chan error, 1)
	go func() {
		_, err := sc.send("tools/call", nil)
		done <- err
	}()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("send after timeout succeeded, want an error")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("send after timeout blocked: sc.mu was leaked by the wedged call")
	}
}

// Positive control: a server that answers promptly still gets its reply.
func TestSendReturnsResponse(t *testing.T) {
	shrinkCallTimeout(t, 5*time.Second)
	fp := newPipeConn(t, "")
	go func() {
		line, err := fp.serverRead.ReadString('\n')
		if err != nil || !strings.Contains(line, `"method":"tools/list"`) {
			return
		}
		io.WriteString(fp.serverWriteW, "{\"jsonrpc\":\"2.0\",\"id\":1,\"result\":{\"tools\":[]}}\n")
	}()
	resp, err := fp.conn.send("tools/list", nil)
	if err != nil || resp == nil || string(resp.Result) != `{"tools":[]}` {
		t.Fatalf("send = (%+v, %v), want result {\"tools\":[]}", resp, err)
	}
}
