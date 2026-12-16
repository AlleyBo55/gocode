package httpserver

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
)

func okHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "ok")
	})
}

// serve starts srv on a loopback listener and returns its address.
func serve(t *testing.T, srv *http.Server) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	go srv.Serve(ln)
	t.Cleanup(func() { srv.Close() })
	return ln.Addr().String()
}

func TestNewSetsDeadlines(t *testing.T) {
	srv := New("127.0.0.1:0", okHandler())
	if srv.ReadHeaderTimeout != ReadHeaderTimeout {
		t.Errorf("ReadHeaderTimeout = %v, want %v", srv.ReadHeaderTimeout, ReadHeaderTimeout)
	}
	if srv.IdleTimeout != IdleTimeout {
		t.Errorf("IdleTimeout = %v, want %v", srv.IdleTimeout, IdleTimeout)
	}
	if srv.MaxHeaderBytes != MaxHeaderBytes {
		t.Errorf("MaxHeaderBytes = %d, want %d", srv.MaxHeaderBytes, MaxHeaderBytes)
	}
	// Long chat turns, tool calls and WebSocket sessions must not be cut
	// off, so the whole-request deadlines stay unset.
	if srv.ReadTimeout != 0 || srv.WriteTimeout != 0 {
		t.Errorf("ReadTimeout/WriteTimeout = %v/%v, want unset", srv.ReadTimeout, srv.WriteTimeout)
	}
}

func TestCompleteRequestSucceeds(t *testing.T) {
	addr := serve(t, New("", okHandler()))
	resp, err := http.Get("http://" + addr + "/")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	if resp.StatusCode != http.StatusOK || string(body) != "ok" {
		t.Fatalf("got %d %q, want 200 ok", resp.StatusCode, body)
	}
}

// A client that never finishes its headers must be cut off at the header
// deadline instead of holding the connection forever.
func TestSlowHeaderTrickleIsCutOff(t *testing.T) {
	srv := New("", okHandler())
	srv.ReadHeaderTimeout = 100 * time.Millisecond
	addr := serve(t, srv)

	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()
	// Partial request line and one header, then silence: no terminating
	// blank line ever arrives.
	if _, err := fmt.Fprintf(conn, "GET / HTTP/1.1\r\nHost: %s\r\n", addr); err != nil {
		t.Fatalf("write partial headers: %v", err)
	}
	start := time.Now()
	conn.SetReadDeadline(start.Add(5 * time.Second))
	_, err = bufio.NewReader(conn).ReadString('\n')
	if err == nil {
		t.Fatal("server answered a request whose headers never completed")
	}
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Fatalf("connection held for %v, want cut off near the 100ms header deadline", elapsed)
	}
}

// A header block past MaxHeaderBytes is refused, not buffered.
func TestOversizedHeadersRefused(t *testing.T) {
	addr := serve(t, New("", okHandler()))
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(5 * time.Second))
	fmt.Fprintf(conn, "GET / HTTP/1.1\r\nHost: %s\r\nX-Pad: %s\r\n\r\n",
		addr, strings.Repeat("a", MaxHeaderBytes+1024))
	status, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		t.Fatalf("read status: %v", err)
	}
	if !strings.Contains(status, "431") {
		t.Fatalf("status = %q, want 431 Request Header Fields Too Large", strings.TrimSpace(status))
	}
}
