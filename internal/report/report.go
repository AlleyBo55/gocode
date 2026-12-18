// Package report builds the plain-text and Markdown reports that several
// packages render for the CLI (bootstrap graph, command graph, workspace
// context, session history, port manifest, memories, tasks, tool pool,
// goal status and the system-init message). Each of those reports used to
// hand-roll the same shapes -- a "# Title" heading followed by a blank
// line, "- item" bullets and "Label: value" lines -- with its own mix of
// string concatenation, strings.Builder and fmt.Sprintf. Builder is the
// one definition of those shapes; the reports keep their exact wording
// and layout.
package report

import (
	"fmt"
	"strings"
)

// Builder accumulates one report. The zero value is not used directly;
// call New. Every method returns the builder so calls can be chained, and
// String returns the finished report.
type Builder struct {
	b strings.Builder
}

// New returns an empty report builder.
func New() *Builder {
	return &Builder{}
}

// Title writes a level-1 heading: "# text" followed by a blank line.
func (r *Builder) Title(text string) *Builder {
	return r.Heading(1, text)
}

// Heading writes a Markdown heading of the given level ("# text" for 1,
// "## text" for 2, and so on) followed by a blank line. Levels outside
// 1-6 are clamped to that range, matching Markdown.
func (r *Builder) Heading(level int, text string) *Builder {
	if level < 1 {
		level = 1
	}
	if level > 6 {
		level = 6
	}
	fmt.Fprintf(&r.b, "%s %s\n\n", strings.Repeat("#", level), text)
	return r
}

// Linef writes one formatted line, terminated by a newline.
func (r *Builder) Linef(format string, args ...any) *Builder {
	fmt.Fprintf(&r.b, format+"\n", args...)
	return r
}

// Bulletf writes one formatted bullet line: "- text" plus a newline.
func (r *Builder) Bulletf(format string, args ...any) *Builder {
	fmt.Fprintf(&r.b, "- "+format+"\n", args...)
	return r
}

// Blank writes a single blank line.
func (r *Builder) Blank() *Builder {
	r.b.WriteString("\n")
	return r
}

// String returns the finished report.
func (r *Builder) String() string {
	return r.b.String()
}
