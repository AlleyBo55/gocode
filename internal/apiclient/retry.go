package apiclient

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/AlleyBo55/gocode/internal/apitypes"
)

// sendWithRetry is the one retry loop both providers share. It used to be
// copy-pasted into the Anthropic and OpenAI-compatible providers, and both
// copies had the same two defects: the backoff was a plain time.Sleep, so
// cancelling the context during the wait did nothing until the sleep ended
// and another attempt was fired with a dead context; and the server's
// Retry-After header was discarded, so a 429 that said "come back in 30s"
// was retried after the local 200ms backoff and rate-limited again.
//
// The wait now selects on ctx.Done, and the delay is the larger of the
// local backoff and any Retry-After the server sent. Attempt counting and
// error wrapping are unchanged: a retryable failure on the last attempt is
// wrapped in RetriesExhausted, a non-retryable API error returns as-is.
func sendWithRetry(ctx context.Context, cfg apitypes.RetryConfig, send func() (*http.Response, error)) (*http.Response, error) {
	var lastErr error
	for attempt := 1; attempt <= cfg.MaxRetries+1; attempt++ {
		resp, err := send()
		if err != nil {
			if attempt > cfg.MaxRetries {
				return nil, apitypes.NewRetriesExhausted(attempt, err)
			}
			lastErr = err
			if wErr := waitBackoff(ctx, cfg, attempt, 0); wErr != nil {
				return nil, wErr
			}
			continue
		}
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			return resp, nil
		}
		retryAfter := parseRetryAfter(resp.Header.Get("Retry-After"), time.Now())
		apiErr := readApiError(resp)
		if !apiErr.Retryable {
			return nil, apiErr
		}
		if attempt > cfg.MaxRetries {
			return nil, apitypes.NewRetriesExhausted(attempt, apiErr)
		}
		lastErr = apiErr
		if wErr := waitBackoff(ctx, cfg, attempt, retryAfter); wErr != nil {
			return nil, wErr
		}
	}
	return nil, apitypes.NewRetriesExhausted(cfg.MaxRetries+1, lastErr)
}

// waitBackoff waits out one retry delay: the configured backoff for the
// attempt, raised to the server's Retry-After when that is longer. It
// returns ctx.Err() as soon as the context is cancelled instead of
// sleeping through the cancellation.
func waitBackoff(ctx context.Context, cfg apitypes.RetryConfig, attempt int, retryAfter time.Duration) error {
	backoff, err := cfg.BackoffForAttempt(attempt)
	if err != nil {
		return err
	}
	if retryAfter > backoff {
		backoff = retryAfter
	}
	return waitRetry(ctx, backoff)
}

func waitRetry(ctx context.Context, d time.Duration) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if d <= 0 {
		return nil
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// parseRetryAfter reads a Retry-After header value in either of its two
// RFC 9110 forms: delay-seconds ("30", some providers send a fraction) or
// an HTTP-date. Anything unparseable, zero, negative or already past
// yields 0, meaning "no server guidance, use the local backoff".
func parseRetryAfter(v string, now time.Time) time.Duration {
	v = strings.TrimSpace(v)
	if v == "" {
		return 0
	}
	if secs, err := strconv.ParseFloat(v, 64); err == nil {
		if secs <= 0 {
			return 0
		}
		return time.Duration(secs * float64(time.Second))
	}
	if t, err := http.ParseTime(v); err == nil {
		if d := t.Sub(now); d > 0 {
			return d
		}
	}
	return 0
}
