// Package walkskip is the one place that decides which directories a
// project-tree walk does not descend into.
//
// Every walk in the codebase used to answer that question on its own:
// initdeep kept a private skip list (node_modules, vendor, .git, dist),
// the glob/grep/list tools skipped only hidden directories, and the
// context and manifest scanners skipped nothing at all. A walk rooted at
// a project therefore descended into dependency and build-output trees:
// grep read its way through node_modules, glob and recursive list spent
// their result caps on vendored files, and the scanners counted vendored
// Go files as project files.
package walkskip

import "strings"

// generated names directories that hold dependencies, build output or VCS
// internals rather than project sources. This is the set initdeep already
// skipped; it now lives here so every walk skips the same trees.
var generated = map[string]bool{
	"node_modules": true,
	"vendor":       true,
	".git":         true,
	"dist":         true,
}

// Generated reports whether a directory with this base name holds
// dependencies, build output or VCS internals. Callers walking a tree
// should not descend into it — unless it is the walk root itself, which
// the caller named explicitly (searching inside node_modules on purpose
// must keep working).
func Generated(name string) bool {
	return generated[name]
}

// SkipDir reports whether the interactive search tools (glob, grep,
// recursive list) should skip a directory: generated trees as above,
// plus hidden directories, which those tools have always skipped.
func SkipDir(name string) bool {
	return Generated(name) || strings.HasPrefix(name, ".")
}
