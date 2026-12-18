package deferred

import "fmt"

// DeferredInitResult captures the outcome of each deferred initialization step.
// This is the single definition of the deferred-init family: internal/setup
// used to carry its own copy of this type, AsLines and RunDeferredInit, and
// the two had drifted (see RunDeferredInit).
type DeferredInitResult struct {
	Trusted      bool   `json:"trusted"`
	PluginInit   bool   `json:"plugin_init"`
	SkillInit    bool   `json:"skill_init"`
	MCPPrefetch  bool   `json:"mcp_prefetch"`
	SessionHooks bool   `json:"session_hooks"`
	Error        string `json:"error,omitempty"`
}

// initStep is one deferred initialization step: its report name (the JSON
// field name) and how to read/write the matching DeferredInitResult field.
type initStep struct {
	name string
	set  func(*DeferredInitResult, bool)
	get  func(DeferredInitResult) bool
}

// initSteps is every deferred initialization step, in report order. Adding a
// step means adding one row here (plus its struct field); RunDeferredInit and
// AsLines both read this table, so the steps that run and the steps that are
// reported cannot drift apart.
var initSteps = []initStep{
	{"plugin_init",
		func(d *DeferredInitResult, v bool) { d.PluginInit = v },
		func(d DeferredInitResult) bool { return d.PluginInit }},
	{"skill_init",
		func(d *DeferredInitResult, v bool) { d.SkillInit = v },
		func(d DeferredInitResult) bool { return d.SkillInit }},
	{"mcp_prefetch",
		func(d *DeferredInitResult, v bool) { d.MCPPrefetch = v },
		func(d DeferredInitResult) bool { return d.MCPPrefetch }},
	{"session_hooks",
		func(d *DeferredInitResult, v bool) { d.SessionHooks = v },
		func(d DeferredInitResult) bool { return d.SessionHooks }},
}

// AsLines returns a formatted summary of each deferred init field.
func (d DeferredInitResult) AsLines() []string {
	lines := make([]string, 0, len(initSteps))
	for _, step := range initSteps {
		lines = append(lines, fmt.Sprintf("- %s=%v", step.name, step.get(d)))
	}
	return lines
}

// RunDeferredInit performs deferred initialization steps.
// Each step runs independently; errors are captured per-step.
// Deferred init happens after the trust gate, so no step runs for an
// untrusted workspace: every step reports false when trusted is false.
func RunDeferredInit(trusted bool) DeferredInitResult {
	result := DeferredInitResult{Trusted: trusted}
	for _, step := range initSteps {
		step.set(&result, trusted)
	}
	return result
}
