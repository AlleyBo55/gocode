// Package pathguard joins a caller-supplied name onto a directory only when
// the name is a single path component, so the result always names one entry
// directly inside that directory.
package pathguard

import (
	"fmt"
	"path/filepath"
	"strings"
)

// Join returns filepath.Join(dir, name) if name is a single path component.
// Names arrive from outside the process — a plugin.json being installed, a
// CLI argument, a stored memory entry's ID — so an empty name, a dot
// segment, or a name carrying a path separator is refused instead of
// naming a file or directory outside dir. Both separators are refused on
// every platform, so a name crafted on one OS cannot traverse on another.
func Join(dir, name string) (string, error) {
	if name == "" || name == "." || name == ".." || strings.ContainsAny(name, `/\`) {
		return "", fmt.Errorf("invalid name %q: must be a single path component", name)
	}
	return filepath.Join(dir, name), nil
}
