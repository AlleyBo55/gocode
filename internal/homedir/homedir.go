// Package homedir resolves paths under the user's home directory.
//
// Every caller used to call os.UserHomeDir itself and most discarded the
// error (`home, _ := os.UserHomeDir()`). When no home directory is known
// (HOME unset under systemd/cron/CI, a container user with no passwd
// entry, ...) UserHomeDir returns "", and filepath.Join("", ".codex",
// "auth.json") silently becomes the relative path ".codex/auth.json" —
// resolved against the current working directory. That made the Codex
// credential lookup read a repo-local .codex/auth.json, the doctor
// hardening check scan .bash_history/.zsh_history in the working
// directory, and the user-level command/memory directories collapse onto
// the project-level ones. A relative HOME had the same effect.
//
// Dir and Join report ok=false in those cases so callers skip the
// home-relative path instead of guessing one from the working directory.
package homedir

import (
	"os"
	"path/filepath"
)

// Dir returns the user's home directory, or ok=false when it is unknown
// or not an absolute path.
func Dir() (string, bool) {
	return dirFrom(os.UserHomeDir())
}

// Join returns filepath.Join(home, elem...), or ok=false when no home
// directory is known. It never returns a working-directory-relative
// fallback.
func Join(elem ...string) (string, bool) {
	return joinFrom(os.UserHomeDir(), elem...)
}

func dirFrom(home string, err error) (string, bool) {
	if err != nil || home == "" || !filepath.IsAbs(home) {
		return "", false
	}
	return filepath.Clean(home), true
}

func joinFrom(home string, err error, elem ...string) (string, bool) {
	dir, ok := dirFrom(home, err)
	if !ok {
		return "", false
	}
	return filepath.Join(append([]string{dir}, elem...)...), true
}
