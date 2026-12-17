package homedir

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

func TestDirFromKnownHome(t *testing.T) {
	home := filepath.Join(string(filepath.Separator), "home", "user")
	got, ok := dirFrom(home, nil)
	if !ok || got != home {
		t.Fatalf("dirFrom(%q, nil) = %q, %v; want %q, true", home, got, ok, home)
	}
}

func TestDirFromCleansHome(t *testing.T) {
	home := filepath.Join(string(filepath.Separator), "home", "user") + string(filepath.Separator)
	want := filepath.Join(string(filepath.Separator), "home", "user")
	got, ok := dirFrom(home, nil)
	if !ok || got != want {
		t.Fatalf("dirFrom(%q, nil) = %q, %v; want %q, true", home, got, ok, want)
	}
}

func TestDirFromUnknownHome(t *testing.T) {
	cases := []struct {
		name string
		home string
		err  error
	}{
		{"empty with error", "", errors.New("$HOME is not defined")},
		{"empty without error", "", nil},
		{"relative home", filepath.Join("relative", "home"), nil},
		{"dot home", ".", nil},
		{"error wins over value", filepath.Join(string(filepath.Separator), "home", "user"), errors.New("boom")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := dirFrom(tc.home, tc.err)
			if ok || got != "" {
				t.Fatalf("dirFrom(%q, %v) = %q, %v; want \"\", false", tc.home, tc.err, got, ok)
			}
		})
	}
}

func TestJoinFromKnownHome(t *testing.T) {
	home := filepath.Join(string(filepath.Separator), "home", "user")
	got, ok := joinFrom(home, nil, ".codex", "auth.json")
	want := filepath.Join(home, ".codex", "auth.json")
	if !ok || got != want {
		t.Fatalf("joinFrom = %q, %v; want %q, true", got, ok, want)
	}
	if !filepath.IsAbs(got) {
		t.Fatalf("joinFrom = %q, want an absolute path", got)
	}
}

func TestJoinFromNoSegmentsIsHome(t *testing.T) {
	home := filepath.Join(string(filepath.Separator), "home", "user")
	got, ok := joinFrom(home, nil)
	if !ok || got != home {
		t.Fatalf("joinFrom(%q, nil) = %q, %v; want %q, true", home, got, ok, home)
	}
}

// The regression this package exists for: with no known home, Join must
// not hand back a working-directory-relative path such as
// ".codex/auth.json" or ".gocode/commands".
func TestJoinFromUnknownHomeNeverRelative(t *testing.T) {
	for _, elem := range [][]string{
		{".codex", "auth.json"},
		{".gocode", "commands"},
		{".gocode", "memory"},
		{".bash_history"},
	} {
		got, ok := joinFrom("", errors.New("$HOME is not defined"), elem...)
		if ok || got != "" {
			t.Fatalf("joinFrom(\"\", err, %v) = %q, %v; want \"\", false", elem, got, ok)
		}
	}
}

func TestJoinFromRelativeHomeRejected(t *testing.T) {
	got, ok := joinFrom(filepath.Join("relative", "home"), nil, ".codex", "auth.json")
	if ok || got != "" {
		t.Fatalf("joinFrom(relative) = %q, %v; want \"\", false", got, ok)
	}
}

// Dir and Join agree with each other against the real environment,
// whichever way it is configured.
func TestDirAndJoinAgree(t *testing.T) {
	home, ok := Dir()
	joined, joinOK := Join(".codex", "auth.json")
	if ok != joinOK {
		t.Fatalf("Dir ok=%v but Join ok=%v", ok, joinOK)
	}
	if !ok {
		if home != "" || joined != "" {
			t.Fatalf("unknown home: Dir=%q Join=%q, want both empty", home, joined)
		}
		return
	}
	if !filepath.IsAbs(home) || !filepath.IsAbs(joined) {
		t.Fatalf("Dir=%q Join=%q, want absolute paths", home, joined)
	}
	if !strings.HasPrefix(joined, home+string(filepath.Separator)) {
		t.Fatalf("Join=%q, want it under Dir=%q", joined, home)
	}
}
