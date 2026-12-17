// Package toolmatch holds the one tool-name pattern matcher shared by the
// shell hooks (.gocode/hooks.json) and the plugin hooks (plugin.json).
package toolmatch

import (
	"path"
	"strings"
)

// Match reports whether a hook pattern selects the named tool.
//
// Tool identity is case-insensitive everywhere else in gocode — the tool
// registry, the executor, the permission deny lists and the trusted-tool
// store all fold case (and the trusted store also trims) — so a pattern
// folds the same way here: "BashTool", "bashtool" and " BASH* " all select
// the bash tool, whichever spelling the model or the config file used.
//
// The pattern is a glob in path.Match syntax: "*" matches any sequence of
// non-separator characters, "?" one character, and "[...]" a character
// class. A bare "*" matches every tool. Surrounding whitespace is ignored.
// An empty pattern matches nothing, and a malformed pattern (such as "[")
// matches nothing rather than falling back to a literal comparison.
func Match(pattern, name string) bool {
	pattern = strings.TrimSpace(pattern)
	if pattern == "" {
		return false
	}
	if pattern == "*" {
		return true
	}
	matched, err := path.Match(strings.ToLower(pattern), strings.ToLower(name))
	return err == nil && matched
}
