package apiserver

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// RFC 7235: the auth scheme is case-insensitive, and RFC 6750 allows
// 1*SP between the scheme and the token. Clients that send
// "bearer <token>" or "Bearer  <token>" hold a valid key and must not
// be rejected with 401.
func TestRequireAuthAcceptsBearerSchemeSpellings(t *testing.T) {
	handler := NewHandler(
		Config{Version: "test"},
		func(msg string) (string, error) { return "ok", nil },
		func() (int, string) { return 0, "none" },
		func(token string) bool { return token == "s3cret" },
	)

	for _, auth := range []string{
		"Bearer s3cret",
		"bearer s3cret",
		"BEARER s3cret",
		"Bearer  s3cret",
	} {
		req := httptest.NewRequest(http.MethodGet, "/v1/status", nil)
		req.Header.Set("Authorization", auth)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Errorf("Authorization %q: got status %d, want %d", auth, rec.Code, http.StatusOK)
		}
	}

	for _, auth := range []string{
		"",
		"Bearer",
		"Bearer ",
		"Bearer wrong",
		"Basic s3cret",
		"BearerS3cret",
	} {
		req := httptest.NewRequest(http.MethodGet, "/v1/status", nil)
		if auth != "" {
			req.Header.Set("Authorization", auth)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("Authorization %q: got status %d, want %d", auth, rec.Code, http.StatusUnauthorized)
		}
	}
}
