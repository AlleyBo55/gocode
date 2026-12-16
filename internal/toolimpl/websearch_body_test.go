package toolimpl

import (
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"
)

// chunkReader delivers its payload at most chunk bytes per Read, the way a
// server that flushes in pieces does. io.Reader permits any short count, so
// callers that need the whole payload must keep reading.
type chunkReader struct {
	data  []byte
	chunk int
}

func (r *chunkReader) Read(p []byte) (int, error) {
	if len(r.data) == 0 {
		return 0, io.EOF
	}
	n := r.chunk
	if n > len(p) {
		n = len(p)
	}
	if n > len(r.data) {
		n = len(r.data)
	}
	copy(p, r.data[:n])
	r.data = r.data[n:]
	return n, nil
}

// The web-search sources used to do one Read into a fixed buffer and hand
// the fragment to json.Unmarshal. A payload delivered in chunks — well
// under the cap — was truncated mid-JSON, the unmarshal failed, and that
// source silently contributed no results. readBodyCapped must return the
// complete payload however it is chunked.
func TestReadBodyCappedReadsChunkedJSON(t *testing.T) {
	payload := `{"query":{"search":[{"title":"Jakarta","snippet":"` +
		strings.Repeat("capital city ", 40) + `"}]}}`
	for _, chunk := range []int{1, 7, 64, 1024, len(payload)} {
		body, err := readBodyCapped(&chunkReader{data: []byte(payload), chunk: chunk}, 32768)
		if err != nil {
			t.Fatalf("chunk %d: %v", chunk, err)
		}
		if string(body) != payload {
			t.Fatalf("chunk %d: got %d of %d bytes", chunk, len(body), len(payload))
		}
		var sr struct {
			Query struct {
				Search []struct {
					Title string `json:"title"`
				} `json:"search"`
			} `json:"query"`
		}
		if err := json.Unmarshal(body, &sr); err != nil {
			t.Fatalf("chunk %d: unmarshal: %v", chunk, err)
		}
		if len(sr.Query.Search) != 1 || sr.Query.Search[0].Title != "Jakarta" {
			t.Fatalf("chunk %d: unexpected result %+v", chunk, sr)
		}
	}
}

// Positive control: a body delivered in one piece is returned unchanged.
func TestReadBodyCappedWholeBody(t *testing.T) {
	body, err := readBodyCapped(strings.NewReader("hello"), 32768)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "hello" {
		t.Fatalf("got %q", body)
	}
}

// The per-source caps still apply to a body larger than the cap.
func TestReadBodyCappedEnforcesLimit(t *testing.T) {
	body, err := readBodyCapped(&chunkReader{data: []byte(strings.Repeat("x", 40000)), chunk: 1024}, 32768)
	if err != nil {
		t.Fatal(err)
	}
	if len(body) != 32768 {
		t.Fatalf("got %d bytes, want the 32768-byte cap", len(body))
	}
}

// An empty body is an empty result, not an error.
func TestReadBodyCappedEmpty(t *testing.T) {
	body, err := readBodyCapped(strings.NewReader(""), 32768)
	if err != nil {
		t.Fatal(err)
	}
	if len(body) != 0 {
		t.Fatalf("got %q, want empty", body)
	}
}

type failingReader struct{ sent bool }

func (r *failingReader) Read(p []byte) (int, error) {
	if r.sent {
		return 0, errors.New("connection reset")
	}
	r.sent = true
	return copy(p, "partial"), nil
}

// A mid-body failure surfaces the error with the bytes read so far, so
// callers keep the same partial-payload behaviour they had before.
func TestReadBodyCappedSurfacesError(t *testing.T) {
	body, err := readBodyCapped(&failingReader{}, 32768)
	if err == nil {
		t.Fatal("want error, got nil")
	}
	if string(body) != "partial" {
		t.Fatalf("got %q, want the partial payload", body)
	}
}
