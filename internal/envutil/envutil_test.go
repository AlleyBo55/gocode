package envutil

import "testing"

func TestGet(t *testing.T) {
	cases := []struct {
		name  string
		value string
		set   bool
		want  string
	}{
		{"unset", "", false, ""},
		{"empty", "", true, ""},
		{"whitespace only", " \t\n", true, ""},
		{"plain", "sk-test", true, "sk-test"},
		{"padded key", "  sk-test\n", true, "sk-test"},
		{"inner space kept", "a b", true, "a b"},
		{"url padded", " http://localhost:11434 ", true, "http://localhost:11434"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if c.set {
				t.Setenv("GOCODE_ENVUTIL_TEST", c.value)
			}
			if got := Get("GOCODE_ENVUTIL_TEST"); got != c.want {
				t.Errorf("Get = %q, want %q", got, c.want)
			}
			if got := Set("GOCODE_ENVUTIL_TEST"); got != (c.want != "") {
				t.Errorf("Set = %v, want %v", got, c.want != "")
			}
		})
	}
}

func TestOr(t *testing.T) {
	t.Setenv("GOCODE_ENVUTIL_TEST", "  ")
	if got := Or("GOCODE_ENVUTIL_TEST", "fallback"); got != "fallback" {
		t.Errorf("Or whitespace = %q, want fallback", got)
	}
	t.Setenv("GOCODE_ENVUTIL_TEST", " value ")
	if got := Or("GOCODE_ENVUTIL_TEST", "fallback"); got != "value" {
		t.Errorf("Or set = %q, want value", got)
	}
	if got := Or("GOCODE_ENVUTIL_UNSET_XYZ", "fallback"); got != "fallback" {
		t.Errorf("Or unset = %q, want fallback", got)
	}
	// An empty key name (a provider config with no BaseURLEnv) reads as
	// unset rather than panicking, so Or yields the default base.
	if got := Or("", "fallback"); got != "fallback" {
		t.Errorf("Or empty key = %q, want fallback", got)
	}
}
