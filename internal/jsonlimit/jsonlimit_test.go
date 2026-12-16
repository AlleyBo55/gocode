package jsonlimit

import (
	"errors"
	"strings"
	"testing"
)

func TestDecodeValid(t *testing.T) {
	var v struct {
		Message string `json:"message"`
	}
	if err := Decode(strings.NewReader(`{"message":"hi"}`), &v, RequestBody); err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if v.Message != "hi" {
		t.Fatalf("message = %q, want hi", v.Message)
	}
}

func TestDecodeExactlyAtCap(t *testing.T) {
	body := `{"a":"` + strings.Repeat("x", 100) + `"}`
	var v map[string]string
	if err := Decode(strings.NewReader(body), &v, int64(len(body))); err != nil {
		t.Fatalf("Decode at cap: %v", err)
	}
	if len(v["a"]) != 100 {
		t.Fatalf("a length = %d, want 100", len(v["a"]))
	}
}

func TestDecodeOverCapRefused(t *testing.T) {
	// A well-formed JSON body that is simply too large: previously this
	// was buffered whole, however big the peer chose to make it.
	body := `{"a":"` + strings.Repeat("x", 1<<20) + `"}`
	var v map[string]string
	err := Decode(strings.NewReader(body), &v, ProbeBody/2)
	if !errors.Is(err, ErrTooLarge) {
		t.Fatalf("err = %v, want ErrTooLarge", err)
	}
}

func TestDecodeEndlessBodyRefused(t *testing.T) {
	var v map[string]string
	err := Decode(strings.NewReader(strings.Repeat(" ", 4<<20)), &v, 1024)
	if !errors.Is(err, ErrTooLarge) {
		t.Fatalf("err = %v, want ErrTooLarge", err)
	}
}

func TestDecodeInvalidAndTrailing(t *testing.T) {
	var v map[string]string
	if err := Decode(strings.NewReader(`{nope`), &v, RequestBody); err == nil {
		t.Fatal("invalid JSON accepted")
	}
	if err := Decode(strings.NewReader(`{"a":"b"} {"c":"d"}`), &v, RequestBody); err == nil {
		t.Fatal("trailing second document accepted")
	}
	if err := Decode(strings.NewReader(``), &v, RequestBody); err == nil {
		t.Fatal("empty body accepted")
	}
}

func TestDecodeNonPositiveCap(t *testing.T) {
	var v map[string]string
	if err := Decode(strings.NewReader(`{}`), &v, 0); err == nil {
		t.Fatal("zero cap accepted")
	}
}

func TestReadCappedTruncates(t *testing.T) {
	got := ReadCapped(strings.NewReader(strings.Repeat("e", 100000)), ErrorBody)
	if int64(len(got)) != ErrorBody {
		t.Fatalf("len = %d, want %d", len(got), ErrorBody)
	}
	if got := ReadCapped(strings.NewReader("short"), ErrorBody); string(got) != "short" {
		t.Fatalf("got %q, want short", got)
	}
	if got := ReadCapped(strings.NewReader("x"), 0); got != nil {
		t.Fatalf("zero cap got %q, want nil", got)
	}
}
