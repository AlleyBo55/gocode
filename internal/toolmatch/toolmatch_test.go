package toolmatch

import "testing"

// Patterns and names that already matched under the old per-package copies
// must keep matching, and ones that did not must keep not matching.
func TestMatchPositiveControls(t *testing.T) {
	cases := []struct {
		pattern, name string
		want          bool
	}{
		{"bashtool", "bashtool", true},
		{"*", "bashtool", true},
		{"bash*", "bashtool", true},
		{"file*tool", "fileedittool", true},
		{"*tool", "bashtool", true},
		{"bashtool", "greptool", false},
		{"bash*", "greptool", false},
		{"", "bashtool", false},
		{"[", "bashtool", false},
	}
	for _, c := range cases {
		if got := Match(c.pattern, c.name); got != c.want {
			t.Errorf("Match(%q, %q) = %v, want %v", c.pattern, c.name, got, c.want)
		}
	}
}

// The regression: tool identity is case-insensitive everywhere else, so a
// hook written with the documented "BashTool" spelling must fire.
func TestMatchCaseInsensitive(t *testing.T) {
	cases := []struct{ pattern, name string }{
		{"BashTool", "bashtool"},
		{"BASH*", "bashtool"},
		{"File*Tool", "fileedittool"},
		{"bashtool", "BashTool"},
	}
	for _, c := range cases {
		if !Match(c.pattern, c.name) {
			t.Errorf("Match(%q, %q) = false, want true", c.pattern, c.name)
		}
	}
	if Match("BashTool", "greptool") {
		t.Error("Match(BashTool, greptool) = true, want false")
	}
}

// Glob syntax beyond "*": "?" and character classes used to fall through
// to a literal comparison because only "*" triggered glob matching.
func TestMatchGlobSyntax(t *testing.T) {
	cases := []struct {
		pattern, name string
		want          bool
	}{
		{"bashtoo?", "bashtool", true},
		{"bashtoo?", "bash", false},
		{"[Bb]ashtool", "bashtool", true},
		{"[^g]ashtool", "bashtool", true},
		{"[^b]ashtool", "bashtool", false},
	}
	for _, c := range cases {
		if got := Match(c.pattern, c.name); got != c.want {
			t.Errorf("Match(%q, %q) = %v, want %v", c.pattern, c.name, got, c.want)
		}
	}
}

func TestMatchTrimsPattern(t *testing.T) {
	if !Match(" bashtool ", "bashtool") {
		t.Error("Match with surrounding spaces = false, want true")
	}
	if Match("   ", "bashtool") {
		t.Error("Match with whitespace-only pattern = true, want false")
	}
}
