package dirlist

import (
	"os"
	"path/filepath"
	"testing"
)

func write(t *testing.T, dir, name string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func names(entries []os.DirEntry) []string {
	var out []string
	for _, e := range entries {
		out = append(out, e.Name())
	}
	return out
}

func equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestFilesExtensionCaseAndDotfiles(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{"a.md", "deploy.MD", "notes.txt", ".hidden.md", ".DS_Store"} {
		write(t, dir, n)
	}
	if err := os.Mkdir(filepath.Join(dir, "sub.md"), 0o755); err != nil {
		t.Fatal(err)
	}
	got, missing, err := Files(dir, ".md")
	if err != nil || missing {
		t.Fatalf("Files: missing=%v err=%v", missing, err)
	}
	if want := []string{"a.md", "deploy.MD"}; !equal(names(got), want) {
		t.Fatalf("Files(.md) = %v, want %v", names(got), want)
	}
	// Extension without the dot, in any case, means the same thing.
	got, _, err = Files(dir, "MD")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"a.md", "deploy.MD"}; !equal(names(got), want) {
		t.Fatalf("Files(MD) = %v, want %v", names(got), want)
	}
	// No extensions: every visible file, still no directories or dotfiles.
	got, _, err = Files(dir)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"a.md", "deploy.MD", "notes.txt"}; !equal(names(got), want) {
		t.Fatalf("Files() = %v, want %v", names(got), want)
	}
}

func TestDirsSkipsDotDirsAndFiles(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "plugin.json")
	for _, n := range []string{"alpha", "beta", ".hidden"} {
		if err := os.Mkdir(filepath.Join(dir, n), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	got, missing, err := Dirs(dir)
	if err != nil || missing {
		t.Fatalf("Dirs: missing=%v err=%v", missing, err)
	}
	if want := []string{"alpha", "beta"}; !equal(names(got), want) {
		t.Fatalf("Dirs = %v, want %v", names(got), want)
	}
}

func TestMissingDirIsNotAnError(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "does-not-exist")
	for _, scan := range []func() ([]os.DirEntry, bool, error){
		func() ([]os.DirEntry, bool, error) { return Files(dir, ".json") },
		func() ([]os.DirEntry, bool, error) { return Dirs(dir) },
	} {
		entries, missing, err := scan()
		if err != nil || !missing || entries != nil {
			t.Fatalf("missing dir: entries=%v missing=%v err=%v", entries, missing, err)
		}
	}
}

func TestStem(t *testing.T) {
	for in, want := range map[string]string{
		"deploy.MD":    "deploy",
		"a.md":         "a",
		"archive.tar":  "archive",
		"noextension":  "noextension",
		"session.JSON": "session",
	} {
		if got := Stem(in); got != want {
			t.Errorf("Stem(%q) = %q, want %q", in, got, want)
		}
	}
}
