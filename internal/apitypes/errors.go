package apitypes

import (
	"fmt"
	"strings"
)

// ApiError kind constants  ApiError enum.
const (
	ErrMissingCredentials = "missing_credentials"
	ErrExpiredOAuthToken  = "expired_oauth_token"
	ErrAuth               = "auth"
	ErrInvalidApiKeyEnv   = "invalid_api_key_env"
	ErrHttp               = "http"
	ErrIo                 = "io"
	ErrJson               = "json"
	ErrApi                = "api"
	ErrRetriesExhausted   = "retries_exhausted"
	ErrInvalidSseFrame    = "invalid_sse_frame"
	ErrBackoffOverflow    = "backoff_overflow"
)

// ApiError is a structured error type  ApiError enum.
type ApiError struct {
	Kind      string
	Status    int
	ErrorType string
	// Code is the provider's machine-readable error code when it is separate
	// from ErrorType. OpenAI-compatible APIs put "context_length_exceeded" here
	// while ErrorType stays "invalid_request_error"; Anthropic leaves it empty.
	Code      string
	Message   string
	Body      string
	Retryable bool
	Wrapped   error
	Provider  string
	EnvVars   []string
	Attempts  int
}

// Error implements the error interface with descriptive messages per Kind.
func (e *ApiError) Error() string {
	switch e.Kind {
	case ErrMissingCredentials:
		if e.Message != "" {
			return e.Message
		}
		return fmt.Sprintf("missing %s credentials; export %s before calling the API", e.Provider, joinOr(e.EnvVars))
	case ErrExpiredOAuthToken:
		return "saved OAuth token is expired and no refresh token is available"
	case ErrAuth:
		return fmt.Sprintf("auth error: %s", e.Message)
	case ErrInvalidApiKeyEnv:
		if e.Wrapped != nil {
			return fmt.Sprintf("failed to read credential environment variable: %v", e.Wrapped)
		}
		return "failed to read credential environment variable"
	case ErrHttp:
		if e.Wrapped != nil {
			return fmt.Sprintf("http error: %v", e.Wrapped)
		}
		return "http error"
	case ErrIo:
		if e.Wrapped != nil {
			return fmt.Sprintf("io error: %v", e.Wrapped)
		}
		return "io error"
	case ErrJson:
		if e.Wrapped != nil {
			return fmt.Sprintf("json error: %v", e.Wrapped)
		}
		return "json error"
	case ErrApi:
		if e.ErrorType != "" && e.Message != "" {
			return fmt.Sprintf("api returned %d (%s): %s", e.Status, e.ErrorType, e.Message)
		}
		return fmt.Sprintf("api returned %d: %s", e.Status, e.Body)
	case ErrRetriesExhausted:
		if e.Wrapped != nil {
			return fmt.Sprintf("api failed after %d attempts: %v", e.Attempts, e.Wrapped)
		}
		return fmt.Sprintf("api failed after %d attempts", e.Attempts)
	case ErrInvalidSseFrame:
		return fmt.Sprintf("invalid sse frame: %s", e.Message)
	case ErrBackoffOverflow:
		return fmt.Sprintf("retry backoff overflowed on attempt %d", e.Attempts)
	default:
		return fmt.Sprintf("api error (%s): %s", e.Kind, e.Message)
	}
}

// Unwrap returns the wrapped error.
func (e *ApiError) Unwrap() error { return e.Wrapped }

// IsRetryable returns true if this error should trigger a retry.
func (e *ApiError) IsRetryable() bool {
	switch e.Kind {
	case ErrHttp:
		return true
	case ErrApi:
		return e.Retryable
	case ErrRetriesExhausted:
		if inner, ok := e.Wrapped.(*ApiError); ok {
			return inner.IsRetryable()
		}
		return false
	default:
		return false
	}
}

// NewMissingCredentials creates a MissingCredentials error.
func NewMissingCredentials(provider string, envVars ...string) *ApiError {
	return &ApiError{Kind: ErrMissingCredentials, Provider: provider, EnvVars: envVars}
}

// NewApiError creates an API response error.
func NewApiError(status int, errorType, message, body string) *ApiError {
	return &ApiError{
		Kind:      ErrApi,
		Status:    status,
		ErrorType: errorType,
		Message:   message,
		Body:      body,
		Retryable: IsRetryableStatus(status),
	}
}

// NewRetriesExhausted creates a RetriesExhausted error.
func NewRetriesExhausted(attempts int, lastErr error) *ApiError {
	return &ApiError{Kind: ErrRetriesExhausted, Attempts: attempts, Wrapped: lastErr}
}

// WrapHttp wraps an HTTP transport error.
func WrapHttp(err error) *ApiError { return &ApiError{Kind: ErrHttp, Wrapped: err} }

// WrapIo wraps an I/O error.
func WrapIo(err error) *ApiError { return &ApiError{Kind: ErrIo, Wrapped: err} }

// WrapJson wraps a JSON error.
func WrapJson(err error) *ApiError { return &ApiError{Kind: ErrJson, Wrapped: err} }

// statusRetryRule classifies one HTTP status for the two retry tiers. The
// tiers are deliberately different, and this table is the one place that
// says how: providerRetry statuses are retried inside a provider against
// the same model, while transient statuses are the narrower set that also
// justifies switching models (fallback) or a session-level transient
// recovery. 408/409 are provider-retry only: a timeout or conflict is
// worth another attempt, not a different model.
type statusRetryRule struct {
	status        int
	providerRetry bool
	transient     bool
}

var statusRetryRules = []statusRetryRule{
	{408, true, false},
	{409, true, false},
	{429, true, true},
	{500, true, true},
	{502, true, true},
	{503, true, true},
	{504, true, true},
}

func statusRetryRuleFor(status int) (statusRetryRule, bool) {
	for _, rule := range statusRetryRules {
		if rule.status == status {
			return rule, true
		}
	}
	return statusRetryRule{}, false
}

// IsRetryableStatus returns true for HTTP status codes a provider should
// retry against the same model.
func IsRetryableStatus(status int) bool {
	rule, ok := statusRetryRuleFor(status)
	return ok && rule.providerRetry
}

// IsTransientStatus returns true for the narrower set of HTTP status codes
// that count as a transient API failure beyond one provider: model
// fallback and session recovery both key off this tier.
func IsTransientStatus(status int) bool {
	rule, ok := statusRetryRuleFor(status)
	return ok && rule.transient
}

// contextWindowMarkers are the substrings providers use to signal a
// context-window-exceeded error. Anthropic puts "context_window_exceeded"
// in the error type; OpenAI-compatible APIs keep the type generic
// ("invalid_request_error") and put "context_length_exceeded" in the code.
var contextWindowMarkers = []string{
	"context_length_exceeded",
	"context_window",
}

// IsContextWindowExceeded reports whether this error signals that the
// request exceeded the model's context window, checking both the error
// type and the provider code, case-insensitively.
func (e *ApiError) IsContextWindowExceeded() bool {
	for _, s := range []string{e.ErrorType, e.Code} {
		lower := strings.ToLower(s)
		for _, marker := range contextWindowMarkers {
			if strings.Contains(lower, marker) {
				return true
			}
		}
	}
	return false
}

func joinOr(ss []string) string {
	if len(ss) == 0 {
		return ""
	}
	if len(ss) == 1 {
		return ss[0]
	}
	return fmt.Sprintf("%s or %s", ss[0], ss[len(ss)-1])
}
