package walkskip

import "testing"

func TestGenerated(t *testing.T) {
	for _, name := range []string{"node_modules", "vendor", ".git", "dist"} {
		if !Generated(name) {
			t.Errorf("Generated(%q) = false, want true", name)
		}
	}
	// Positive controls: ordinary project directories are walked.
	for _, name := range []string{"src", "internal", "pkg", "cmd", "testdata", ".hidden", "distribution", "vendors"} {
		if Generated(name) {
			t.Errorf("Generated(%q) = true, want false", name)
		}
	}
}

func TestSkipDir(t *testing.T) {
	for _, name := range []string{"node_modules", "vendor", "dist", ".git", ".hidden", ".gocode"} {
		if !SkipDir(name) {
			t.Errorf("SkipDir(%q) = false, want true", name)
		}
	}
	for _, name := range []string{"src", "internal", "pkg"} {
		if SkipDir(name) {
			t.Errorf("SkipDir(%q) = true, want false", name)
		}
	}
}
