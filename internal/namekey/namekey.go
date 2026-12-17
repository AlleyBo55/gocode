// Package namekey holds the one normalization rule for names that act as
// lookup keys: tool, command, skill, plugin, style and theme names.
//
// Registries used to hand-roll this as strings.ToLower at each index and
// lookup site, and a few lookups (custom commands, plugins, skills,
// themes) compared names exactly, so "Deploy", "deploy" and " deploy "
// resolved in some registries and missed in others. Worse, the agent
// StaticExecutor stored handlers under the raw registered name while
// Execute looked them up lowercased, so a handler registered as "Bash"
// could never be dispatched at all. Normalize is the single rule every
// site now shares; Equal is its pairwise form for slice scans.
package namekey

import "strings"

// Normalize returns the canonical key for a name: surrounding whitespace
// removed, then lowercased. Inner whitespace and spelling are preserved,
// so distinct names stay distinct ("system prompt" != "systemprompt").
func Normalize(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

// Equal reports whether two names denote the same key under Normalize.
func Equal(a, b string) bool {
	return Normalize(a) == Normalize(b)
}
