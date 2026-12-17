// Package envutil is the one place environment variables are read.
//
// Every variable gocode reads -- API keys, base URLs, editor markers,
// shell/OS names, tool paths -- is a token, URL or path for which
// surrounding whitespace is never meaningful; it only ever arrives by
// accident (a pasted key, `export X=" "` in a profile, a CI secret with a
// trailing newline). The hand-rolled reads this package replaces had
// drifted on exactly that case: the auth and Ollama-host reads treated a
// whitespace-only value as unset, while the provider router, profile
// detection, doctor reports and editor detection treated it as set -- so
// OPENAI_BASE_URL=" " routed every request to an OpenAI-compatible
// provider whose base URL was a single space, and the doctor reported
// whitespace-only API keys as "set".
//
// Get therefore defines the shared semantics: the value trimmed of
// surrounding whitespace, with unset, empty and whitespace-only all
// reading as "". Or adds a fallback for the "" case and Set is the
// presence test. The one deliberate exception is NO_COLOR, whose spec is
// presence-based (set-but-empty still disables color); its caller keeps
// using os.LookupEnv directly.
package envutil

import (
	"os"
	"strings"
)

// Get returns the trimmed value of the named environment variable, or ""
// when it is unset, empty or whitespace-only.
func Get(key string) string {
	return strings.TrimSpace(os.Getenv(key))
}

// Or returns Get(key), or fallback when that is "".
func Or(key, fallback string) string {
	if v := Get(key); v != "" {
		return v
	}
	return fallback
}

// Set reports whether the named environment variable holds a usable
// (non-empty after trimming) value.
func Set(key string) bool {
	return Get(key) != ""
}
