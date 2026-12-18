package toolpool

import (
	"github.com/AlleyBo55/gocode/internal/models"
	"github.com/AlleyBo55/gocode/internal/permissions"
	"github.com/AlleyBo55/gocode/internal/report"
	"github.com/AlleyBo55/gocode/internal/tools"
)

// ToolPool holds the assembled set of tools available for a session,
// filtered by mode flags and permissions.
type ToolPool struct {
	Tools      []models.PortingModule
	SimpleMode bool
	IncludeMCP bool
}

// Render returns a Markdown-formatted summary of the tool pool,
// showing mode flags, tool count, and up to the first 15 tools.
func (tp *ToolPool) Render() string {
	b := report.New().
		Title("Tool Pool").
		Bulletf("Simple Mode: %v", tp.SimpleMode).
		Bulletf("Include MCP: %v", tp.IncludeMCP).
		Bulletf("Tool Count: %d", len(tp.Tools)).
		Blank()

	if len(tp.Tools) == 0 {
		return b.Linef("No tools in pool.").String()
	}

	limit := len(tp.Tools)
	if limit > 15 {
		limit = 15
	}

	for _, t := range tp.Tools[:limit] {
		b.Bulletf("**%s** — %s (source: %s)", t.Name, t.Responsibility, t.SourceHint)
	}

	if len(tp.Tools) > 15 {
		b.Blank().Linef("... and %d more tools", len(tp.Tools)-15)
	}

	return b.String()
}

// AssembleToolPool builds a ToolPool by retrieving tools from the registry
// filtered by the given mode flags and permission checker.
func AssembleToolPool(registry *tools.ToolRegistry, simpleMode, includeMCP bool, pc permissions.PermissionChecker) *ToolPool {
	filtered := registry.GetTools(simpleMode, includeMCP, pc)
	return &ToolPool{
		Tools:      filtered,
		SimpleMode: simpleMode,
		IncludeMCP: includeMCP,
	}
}
