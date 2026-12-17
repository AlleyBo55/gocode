// Package dirlist is the one place that scans a directory for the files or
// subdirectories a loader cares about.
//
// Every loader used to hand-roll the same os.ReadDir loop and the copies had
// drifted: extension checks were exact-case, so "deploy.MD", "skill.JSON"
// and a hook saved as "guard.JSON" were silently skipped on case-sensitive
// filesystems while initdeep lowercased the extension and found them;
// dotfiles were loaded as content, so a ".DS_Store" in the styles directory
// became a user style and ".hidden.json" became a skill; the PDF page
// counter counted a directory named "x.jpg" as a page because it never
// checked IsDir; and the kiro loaders Stat'ed the directory first and then
// ReadDir'ed it, so a directory removed between the two calls errored
// instead of reading as empty. Missing-directory handling was also spelled
// three ways (os.IsNotExist, errors.Is(err, os.ErrNotExist), a pre-Stat).
//
// Files and Dirs apply one rule everywhere: dot-entries are skipped,
// extension matching is case-insensitive, and a missing directory is
// reported as missing=true with a nil error so each caller keeps its own
// "no directory yet" behaviour (empty result, built-ins only, or an error
// message) without re-deriving it. Any other read error is returned raw for
// the caller to wrap in its own wording. Entries come back in os.ReadDir
// order (sorted by filename), exactly as the hand-rolled loops saw them.
package dirlist

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Files returns the non-directory entries in dir whose extension matches one
// of exts, case-insensitively. Extensions may be given with or without the
// leading dot ("md" and ".md" are the same). With no exts, every
// non-directory, non-dot entry is returned. A missing dir yields
// missing=true and no error.
func Files(dir string, exts ...string) (entries []os.DirEntry, missing bool, err error) {
	want := make(map[string]bool, len(exts))
	for _, ext := range exts {
		ext = strings.ToLower(strings.TrimSpace(ext))
		if ext == "" {
			continue
		}
		if !strings.HasPrefix(ext, ".") {
			ext = "." + ext
		}
		want[ext] = true
	}
	return scan(dir, func(e os.DirEntry) bool {
		if e.IsDir() {
			return false
		}
		if len(want) == 0 {
			return true
		}
		return want[strings.ToLower(filepath.Ext(e.Name()))]
	})
}

// Dirs returns the subdirectory entries in dir, skipping dot-directories.
// A missing dir yields missing=true and no error.
func Dirs(dir string) (entries []os.DirEntry, missing bool, err error) {
	return scan(dir, func(e os.DirEntry) bool { return e.IsDir() })
}

func scan(dir string, keep func(os.DirEntry) bool) ([]os.DirEntry, bool, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, true, nil
		}
		return nil, false, err
	}
	var kept []os.DirEntry
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".") {
			continue
		}
		if keep(e) {
			kept = append(kept, e)
		}
	}
	return kept, false, nil
}

// Stem returns a filename without its final extension, whatever case the
// extension is in: Stem("deploy.MD") is "deploy", where
// strings.TrimSuffix(name, ".md") left the name untouched. A name with no
// extension is returned unchanged.
func Stem(name string) string {
	return strings.TrimSuffix(name, filepath.Ext(name))
}
