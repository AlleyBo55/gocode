package systeminit

import (
	"github.com/AlleyBo55/gocode/internal/commands"
	"github.com/AlleyBo55/gocode/internal/report"
	"github.com/AlleyBo55/gocode/internal/setup"
	"github.com/AlleyBo55/gocode/internal/tools"
)

// BuildSystemInitMessage assembles the system initialization message for a new session.
func BuildSystemInitMessage(cmdReg *commands.CommandRegistry, toolReg *tools.ToolRegistry, trusted bool) string {
	setupReport := setup.RunSetup(".", trusted)
	cmds := cmdReg.GetCommands(true, true)
	allTools := toolReg.GetTools(false, true, nil)
	builtins := cmdReg.BuiltInCommandNames()

	b := report.New().
		Title("System Init").
		Linef("Trusted: %v", setupReport.Trusted).
		Linef("Built-in command names: %d", len(builtins)).
		Linef("Loaded command entries: %d", len(cmds)).
		Linef("Loaded tool entries: %d", len(allTools)).
		Blank().
		Linef("Startup steps:")
	for _, step := range setupReport.Setup.StartupSteps() {
		b.Bulletf("%s", step)
	}
	return b.String()
}
