package initdeep

import "testing"

// TestIsGitignored pins the gitignore(5) forms the root .gitignore matcher
// must honour: last-match-wins negation, slash anchoring, "**" segments and
// escaped leading "!" / "#", alongside the unanchored component matching
// that already worked.
func TestIsGitignored(t *testing.T) {
	cases := []struct {
		rel      string
		patterns []string
		want     bool
	}{
		// Anchored patterns: a leading or middle slash pins the pattern
		// to the .gitignore's directory.
		{"build", []string{"/build"}, true},
		{"a/build", []string{"/build"}, false},
		{"build/sub", []string{"/build"}, true},
		{"src/generated", []string{"src/generated"}, true},
		{"a/src/generated", []string{"src/generated"}, false},
		{"src/other/generated", []string{"src/generated"}, false},
		{"src/generated/sub", []string{"src/generated"}, true},

		// Negation: the last matching pattern decides.
		{"build", []string{"build/", "!build/"}, false},
		{"keep", []string{"*", "!keep"}, false},
		{"other", []string{"*", "!keep"}, true},

		// "**" as a whole segment matches zero or more directories; a
		// trailing "/**" matches inside the directory, not itself.
		{"a/b/generated", []string{"**/generated"}, true},
		{"generated", []string{"**/generated"}, true},
		{"src/a/b/gen", []string{"src/**/gen"}, true},
		{"src/gen", []string{"src/**/gen"}, true},
		{"src", []string{"src/**"}, false},
		{"src/a/b", []string{"src/**"}, true},

		// Escaped leading characters are literal names.
		{"!important", []string{`\!important`}, true},
		{"#hash", []string{`\#hash`}, true},

		// Unanchored patterns still match a component at any depth, and
		// "*" still does not cross a separator.
		{"a/build", []string{"build"}, true},
		{"a/build/sub", []string{"build/"}, true},
		{"x/y.gen", []string{"*.gen"}, true},
		{"docs", []string{"build"}, false},
		{"a/b", []string{"a/*"}, true},
		{"a/b/c", []string{"a/*"}, true},
	}
	for _, tc := range cases {
		if got := isGitignored(tc.rel, tc.patterns); got != tc.want {
			t.Errorf("isGitignored(%q, %q) = %v, want %v", tc.rel, tc.patterns, got, tc.want)
		}
	}
}
