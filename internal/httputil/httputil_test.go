package httputil

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWriteJSONSetsContentTypeStatusAndBody(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteJSON(rec, http.StatusCreated, map[string]string{"status": "ok"})
	if rec.Code != http.StatusCreated {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusCreated)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
	if body := rec.Body.String(); body != "{\"status\":\"ok\"}\n" {
		t.Errorf("body = %q, want the encoded value plus the encoder newline", body)
	}
}

func TestWriteErrorIsJSONNotPlainText(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteError(rec, http.StatusUnauthorized, "unauthorized")
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
	// Positive control: the hand-written copies sent this body through
	// http.Error, which stamps it text/plain - that drift must not return.
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json (http.Error would say text/plain)", ct)
	}
	var decoded map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &decoded); err != nil {
		t.Fatalf("body %q is not valid JSON: %v", rec.Body.String(), err)
	}
	if decoded["error"] != "unauthorized" {
		t.Errorf("error = %q, want unauthorized", decoded["error"])
	}
}

func TestWriteErrorEscapesMessage(t *testing.T) {
	// The invalid-json reply used to interpolate the decode error into a
	// JSON string literal, so a quote in the message broke the body.
	message := `invalid json: unexpected "x" \ path` + "\n" + "second line"
	rec := httptest.NewRecorder()
	WriteError(rec, http.StatusBadRequest, message)
	var decoded map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &decoded); err != nil {
		t.Fatalf("body %q is not valid JSON: %v", rec.Body.String(), err)
	}
	if decoded["error"] != message {
		t.Errorf("error = %q, want %q", decoded["error"], message)
	}
	if strings.Contains(rec.Body.String(), "\nsecond") {
		t.Errorf("body %q carries a raw newline inside the string", rec.Body.String())
	}
}
