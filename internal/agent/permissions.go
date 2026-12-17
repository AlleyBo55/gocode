package agent

import (
	"sync/atomic"

	"github.com/AlleyBo55/gocode/internal/toolnames"
)

// PermissionMode governs what operations are allowed.
type PermissionMode int

const (
	// WorkspaceWrite allows read and write within the workspace.
	WorkspaceWrite PermissionMode = iota
	// DangerFullAccess allows all operations without prompting.
	DangerFullAccess
)

// PermissionPrompter asks the user for permission decisions.
type PermissionPrompter interface {
	Prompt(toolName string, operation string) (bool, error)
}

// PermissionPolicy determines whether a tool invocation is allowed.
type PermissionPolicy struct {
	Mode     PermissionMode
	Prompter PermissionPrompter
	Trusted  *TrustedToolStore
	// planMode blocks every tool that is not plan-read-only in the
	// toolnames catalog, whatever Mode says.
	planMode atomic.Bool
}

// SetPlanMode turns read-only plan mode on or off. Safe to call while a turn runs.
func (p *PermissionPolicy) SetPlanMode(on bool) { p.planMode.Store(on) }

// PlanMode reports whether read-only plan mode is on.
func (p *PermissionPolicy) PlanMode() bool { return p.planMode.Load() }

// Authorize checks if a tool invocation is allowed.
// Returns true if allowed, false if denied, and an optional denial reason.
func (p *PermissionPolicy) Authorize(toolName string, input string) (bool, string) {
	if p.planMode.Load() && !toolnames.IsPlanReadOnly(toolName) {
		return false, "plan mode is read-only: " + toolName + " is blocked. Finish the plan; the user runs /plan to leave plan mode."
	}
	if p.Mode == DangerFullAccess {
		return true, ""
	}
	// Check trusted tools store before prompting
	if p.Trusted != nil && p.Trusted.IsTrusted(toolName, input) {
		return true, ""
	}
	// In WorkspaceWrite mode, prompt the user if a prompter is available
	if p.Prompter != nil {
		allowed, err := p.Prompter.Prompt(toolName, input)
		if err != nil {
			return false, "permission prompt error: " + err.Error()
		}
		if !allowed {
			return false, "permission denied by user"
		}
	}
	return true, ""
}

// AllowAllPrompter always allows tool execution.
type AllowAllPrompter struct{}

func (AllowAllPrompter) Prompt(string, string) (bool, error) { return true, nil }
