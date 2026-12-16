package frameguard

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestParseContentLengthForms(t *testing.T) {
	cases := []struct {
		line    string
		want    int
		wantOK  bool
		wantErr bool
	}{
		// Positive controls: the spellings real servers send.
		{"Content-Length: 12", 12, true, false},
		{"content-length: 12", 12, true, false},
		{"CONTENT-LENGTH:12", 12, true, false},
		{"Content-Length:   4096  ", 4096, true, false},
		{"Content-Length: 0", 0, true, false},
		{"Content-Length: 33554432", MaxPayloadBytes, true, false},
		// Not a Content-Length header: caller keeps scanning.
		{"Content-Type: application/vscode-jsonrpc; charset=utf-8", 0, false, false},
		{"", 0, false, false},
		{"garbage without colon", 0, false, false},
		// Malformed or hostile values: error, never a partial parse.
		{"Content-Length: 12junk", 0, true, true},
		{"Content-Length: -12", 0, true, true},
		{"Content-Length: +12", 0, true, true},
		{"Content-Length:", 0, true, true},
		{"Content-Length: 33554433", 0, true, true},
		{"Content-Length: 1073741824", 0, true, true},
		{"Content-Length: 99999999999999999999999", 0, true, true},
	}
	for _, tc := range cases {
		got, ok, err := ParseContentLength(tc.line)
		if ok != tc.wantOK || (err != nil) != tc.wantErr || (!tc.wantErr && got != tc.want) {
			t.Errorf("ParseContentLength(%q) = %d, %v, %v; want %d, %v, err=%v",
				tc.line, got, ok, err, tc.want, tc.wantOK, tc.wantErr)
		}
	}
}

func TestParseContentLengthTooLargeIsErrTooLarge(t *testing.T) {
	_, _, err := ParseContentLength("Content-Length: 1073741824")
	if !errors.Is(err, ErrTooLarge) {
		t.Fatalf("err = %v, want ErrTooLarge", err)
	}
}

func TestReadPayloadControls(t *testing.T) {
	got, err := ReadPayload(strings.NewReader("hello"), 5)
	if err != nil || string(got) != "hello" {
		t.Fatalf("ReadPayload = %q, %v", got, err)
	}
	got, err = ReadPayload(bytes.NewReader(nil), 0)
	if err != nil || len(got) != 0 {
		t.Fatalf("ReadPayload(0) = %q, %v", got, err)
	}
	if _, err := ReadPayload(strings.NewReader("hi"), 5); err == nil {
		t.Fatal("short payload must error")
	}
}

func TestReadPayloadRejectsDeclaredLengthBeforeAllocating(t *testing.T) {
	// The reader holds nothing: rejection must come from the declared
	// length alone, without waiting for (or allocating for) the payload.
	for _, n := range []uint64{MaxPayloadBytes + 1, 1 << 40, ^uint64(0)} {
		if _, err := ReadPayload(bytes.NewReader(nil), n); !errors.Is(err, ErrTooLarge) {
			t.Errorf("ReadPayload(n=%d) err = %v, want ErrTooLarge", n, err)
		}
	}
}
