package apitypes

import "testing"

// The two tiers are pinned exactly: provider retry is the wider set,
// transient (fallback / session recovery) the narrower one, and 408/409
// are the deliberate difference between them.
func TestStatusRetryTiers(t *testing.T) {
	providerRetry := map[int]bool{408: true, 409: true, 429: true, 500: true, 502: true, 503: true, 504: true}
	transient := map[int]bool{429: true, 500: true, 502: true, 503: true, 504: true}
	for status := 100; status < 600; status++ {
		if got := IsRetryableStatus(status); got != providerRetry[status] {
			t.Errorf("IsRetryableStatus(%d) = %v, want %v", status, got, providerRetry[status])
		}
		if got := IsTransientStatus(status); got != transient[status] {
			t.Errorf("IsTransientStatus(%d) = %v, want %v", status, got, transient[status])
		}
		// Every transient status is also provider-retryable; the reverse
		// is false exactly for 408/409.
		if IsTransientStatus(status) && !IsRetryableStatus(status) {
			t.Errorf("status %d is transient but not provider-retryable", status)
		}
	}
	for _, status := range []int{0, -1, 99, 600, 999} {
		if IsRetryableStatus(status) || IsTransientStatus(status) {
			t.Errorf("status %d must be in neither tier", status)
		}
	}
	// NewApiError stamps the provider-retry tier onto the error.
	if !NewApiError(408, "timeout", "slow", "").Retryable {
		t.Error("408 ApiError must be Retryable (provider tier)")
	}
	if NewApiError(400, "invalid_request_error", "bad", "").Retryable {
		t.Error("400 ApiError must not be Retryable")
	}
}

func TestIsContextWindowExceeded(t *testing.T) {
	cases := []struct {
		name string
		err  *ApiError
		want bool
	}{
		{"anthropic type", &ApiError{Kind: ErrApi, Status: 400, ErrorType: "context_window_exceeded"}, true},
		{"openai code", &ApiError{Kind: ErrApi, Status: 400, ErrorType: "invalid_request_error", Code: "context_length_exceeded"}, true},
		{"marker in type substring", &ApiError{Kind: ErrApi, ErrorType: "prompt_context_window_too_large"}, true},
		{"case insensitive type", &ApiError{Kind: ErrApi, ErrorType: "Context_Window_Exceeded"}, true},
		{"case insensitive code", &ApiError{Kind: ErrApi, ErrorType: "invalid_request_error", Code: "CONTEXT_LENGTH_EXCEEDED"}, true},
		{"unrelated code", &ApiError{Kind: ErrApi, Status: 400, ErrorType: "invalid_request_error", Code: "invalid_api_key"}, false},
		{"unrelated type", &ApiError{Kind: ErrApi, Status: 401, ErrorType: "authentication_error"}, false},
		{"empty", &ApiError{Kind: ErrApi, Status: 500}, false},
		{"partial marker only", &ApiError{Kind: ErrApi, ErrorType: "context", Code: "length_exceeded"}, false},
	}
	for _, tc := range cases {
		if got := tc.err.IsContextWindowExceeded(); got != tc.want {
			t.Errorf("%s: IsContextWindowExceeded() = %v, want %v", tc.name, got, tc.want)
		}
	}
}
