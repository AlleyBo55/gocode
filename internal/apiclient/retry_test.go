package apiclient

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/AlleyBo55/gocode/internal/apitypes"
)

func retryResponse(status int, retryAfter string) *http.Response {
	h := http.Header{}
	if retryAfter != "" {
		h.Set("Retry-After", retryAfter)
	}
	return &http.Response{
		StatusCode: status,
		Header:     h,
		Body:       io.NopCloser(strings.NewReader(`{"error":{"type":"rate_limit_error","message":"slow down"}}`)),
	}
}

func TestParseRetryAfterForms(t *testing.T) {
	now := time.Date(2026, 12, 16, 23, 0, 0, 0, time.UTC)
	cases := []struct {
		in   string
		want time.Duration
	}{
		{"", 0},
		{"30", 30 * time.Second},
		{" 5 ", 5 * time.Second},
		{"1.5", 1500 * time.Millisecond},
		{"0", 0},
		{"-3", 0},
		{"soon-ish", 0},
		{now.Add(45 * time.Second).Format(http.TimeFormat), 45 * time.Second},
		{now.Add(-time.Minute).Format(http.TimeFormat), 0},
	}
	for _, tc := range cases {
		if got := parseRetryAfter(tc.in, now); got != tc.want {
			t.Errorf("parseRetryAfter(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestSendWithRetryCancelDuringBackoffStops(t *testing.T) {
	// The old loops slept through cancellation and then fired another
	// attempt with a dead context. Cancelling during the wait must return
	// promptly with the context error and no further attempt.
	cfg := apitypes.RetryConfig{MaxRetries: 2, InitialBackoff: 10 * time.Second, MaxBackoff: 10 * time.Second}
	attempts := 0
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(50 * time.Millisecond)
		cancel()
	}()
	start := time.Now()
	_, err := sendWithRetry(ctx, cfg, func() (*http.Response, error) {
		attempts++
		return retryResponse(http.StatusTooManyRequests, ""), nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	if attempts != 1 {
		t.Errorf("attempts = %d, want 1 (no attempt after cancel)", attempts)
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Errorf("took %v; cancellation was slept through", elapsed)
	}
}

func TestSendWithRetryHonoursRetryAfter(t *testing.T) {
	// Local backoff is 1ms, but the server said wait a second. The retry
	// must not go out before that.
	attempts := 0
	start := time.Now()
	resp, err := sendWithRetry(context.Background(), fastRetry(), func() (*http.Response, error) {
		attempts++
		if attempts == 1 {
			return retryResponse(http.StatusTooManyRequests, "1"), nil
		}
		return retryResponse(http.StatusOK, ""), nil
	})
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if attempts != 2 {
		t.Errorf("attempts = %d, want 2", attempts)
	}
	if elapsed := time.Since(start); elapsed < 900*time.Millisecond {
		t.Errorf("retried after %v, before the server's Retry-After of 1s", elapsed)
	}
}

func TestSendWithRetryControlsUnchanged(t *testing.T) {
	// Positive controls: the consolidation must not change attempt
	// counting or error wrapping for the paths that already worked.
	t.Run("ok first try", func(t *testing.T) {
		attempts := 0
		resp, err := sendWithRetry(context.Background(), fastRetry(), func() (*http.Response, error) {
			attempts++
			return retryResponse(http.StatusOK, ""), nil
		})
		if err != nil || attempts != 1 {
			t.Fatalf("err=%v attempts=%d", err, attempts)
		}
		resp.Body.Close()
	})
	t.Run("non-retryable returns as-is", func(t *testing.T) {
		attempts := 0
		_, err := sendWithRetry(context.Background(), fastRetry(), func() (*http.Response, error) {
			attempts++
			return retryResponse(http.StatusBadRequest, ""), nil
		})
		var apiErr *apitypes.ApiError
		if !errors.As(err, &apiErr) || apiErr.Status != 400 || apiErr.Kind == apitypes.ErrRetriesExhausted {
			t.Fatalf("err = %v, want plain 400 ApiError", err)
		}
		if attempts != 1 {
			t.Errorf("attempts = %d, want 1", attempts)
		}
	})
	t.Run("exhausted wraps cause", func(t *testing.T) {
		attempts := 0
		_, err := sendWithRetry(context.Background(), fastRetry(), func() (*http.Response, error) {
			attempts++
			return retryResponse(http.StatusTooManyRequests, ""), nil
		})
		var apiErr *apitypes.ApiError
		if !errors.As(err, &apiErr) || apiErr.Kind != apitypes.ErrRetriesExhausted || apiErr.Attempts != 3 {
			t.Fatalf("err = %v, want RetriesExhausted after 3", err)
		}
		if attempts != 3 {
			t.Errorf("attempts = %d, want 3", attempts)
		}
	})
	t.Run("transport error then ok", func(t *testing.T) {
		attempts := 0
		resp, err := sendWithRetry(context.Background(), fastRetry(), func() (*http.Response, error) {
			attempts++
			if attempts == 1 {
				return nil, apitypes.WrapHttp(errors.New("connection reset"))
			}
			return retryResponse(http.StatusOK, ""), nil
		})
		if err != nil || attempts != 2 {
			t.Fatalf("err=%v attempts=%d", err, attempts)
		}
		resp.Body.Close()
	})
}

func TestWaitRetryAlreadyCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := waitRetry(ctx, time.Hour); !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want context.Canceled", err)
	}
	if err := waitRetry(context.Background(), 0); err != nil {
		t.Errorf("zero wait err = %v, want nil", err)
	}
}
