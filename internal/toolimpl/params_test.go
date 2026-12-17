package toolimpl

import "testing"

func TestStringParam(t *testing.T) {
	params := map[string]interface{}{
		"path":    " /tmp/x ",
		"count":   float64(3),
		"enabled": true,
		"nothing": nil,
	}
	if got := StringParam(params, "path"); got != " /tmp/x " {
		t.Errorf("present value must be verbatim, got %q", got)
	}
	for _, name := range []string{"absent", "count", "enabled", "nothing"} {
		if got := StringParam(params, name); got != "" {
			t.Errorf("StringParam(%q) = %q, want empty", name, got)
		}
	}
	if got := StringParam(nil, "path"); got != "" {
		t.Errorf("nil params = %q, want empty", got)
	}
}

func TestRequireStringParam(t *testing.T) {
	// Present values pass through verbatim, including whitespace-only ones:
	// searching for a space is a legitimate grep pattern.
	for _, want := range []string{"hello", " ", "  padded  "} {
		got, _, ok := RequireStringParam(map[string]interface{}{"pattern": want}, "pattern")
		if !ok || got != want {
			t.Errorf("RequireStringParam(%q) = %q, ok=%v", want, got, ok)
		}
	}
	// Absent, empty and non-string values are all missing, and the error
	// names the parameter that is actually missing.
	for _, params := range []map[string]interface{}{
		{},
		{"old_text": ""},
		{"old_text": float64(1)},
		{"old_text": nil},
		nil,
	} {
		_, missing, ok := RequireStringParam(params, "old_text")
		if ok {
			t.Errorf("RequireStringParam(%v) ok, want missing", params)
		}
		if missing.Success || missing.Error != "missing required param: old_text" {
			t.Errorf("missing result = %+v", missing)
		}
	}
}
