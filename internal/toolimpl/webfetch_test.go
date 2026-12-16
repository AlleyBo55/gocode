package toolimpl

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// A response body is a stream: one Read may return only the first chunk the
// server flushed, even when the whole page is well under the size cap.
// WebFetch must keep reading until EOF (or the cap), not stop after one Read.
func TestWebFetchReadsBodyDeliveredInChunks(t *testing.T) {
	want := strings.Repeat("first chunk\n", 10) + strings.Repeat("second chunk\n", 10)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		flusher, ok := w.(http.Flusher)
		if !ok {
			t.Error("ResponseWriter does not support flushing")
			return
		}
		fmt.Fprint(w, strings.Repeat("first chunk\n", 10))
		flusher.Flush()
		time.Sleep(50 * time.Millisecond)
		fmt.Fprint(w, strings.Repeat("second chunk\n", 10))
	}))
	defer srv.Close()

	res := (&WebFetchTool{}).Execute(map[string]interface{}{"url": srv.URL})
	if !res.Success {
		t.Fatalf("fetch failed: %s", res.Error)
	}
	if res.Output != want {
		t.Fatalf("got %d of %d bytes:\n%q", len(res.Output), len(want), res.Output)
	}
}

// The 10KB cap still applies to a body larger than the cap.
func TestWebFetchCapsBodyAt10KB(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, strings.Repeat("x", 20000))
	}))
	defer srv.Close()

	res := (&WebFetchTool{}).Execute(map[string]interface{}{"url": srv.URL})
	if !res.Success {
		t.Fatalf("fetch failed: %s", res.Error)
	}
	if len(res.Output) != 10240 {
		t.Fatalf("got %d bytes, want the 10240-byte cap", len(res.Output))
	}
}

// An HTTP error status is not a fetched page: a 404 or 500 body returned as
// success reads to the model like the page it asked for. The status must be
// reported as the failure it is, with the body kept for diagnosis.
func TestWebFetchReportsHTTPErrorStatus(t *testing.T) {
	for _, status := range []int{http.StatusNotFound, http.StatusInternalServerError} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(status)
			fmt.Fprint(w, "error page body")
		}))
		res := (&WebFetchTool{}).Execute(map[string]interface{}{"url": srv.URL})
		srv.Close()
		if res.Success {
			t.Fatalf("status %d: want failure, got success with output %q", status, res.Output)
		}
		if !strings.Contains(res.Error, fmt.Sprint(status)) {
			t.Fatalf("status %d: error %q does not name the status", status, res.Error)
		}
		if !strings.Contains(res.Output, "error page body") {
			t.Fatalf("status %d: output %q does not keep the body", status, res.Output)
		}
	}
}
