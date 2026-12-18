package modes

import "fmt"

// modeKind selects which report shape a mode produces. The two shapes are
// kept as they were: runtime modes report connected/detail, direct modes
// report target/active.
type modeKind int

const (
	runtimeMode modeKind = iota
	directMode
)

// modeDef is the single definition of one connection mode: its mode name,
// its CLI command, and (for runtime modes) its detail template. Adding or
// renaming a mode is one row here; the constructors in direct.go/remote.go
// and the CLI registration in cmd/gocode both read this table.
type modeDef struct {
	mode   string
	use    string
	short  string
	detail string // fmt template taking the target; runtime modes only
	kind   modeKind
}

// modeDefs lists every connection mode in CLI registration order.
var modeDefs = []modeDef{
	{"remote", "remote-mode [target]", "Remote mode", "Remote control placeholder prepared for %s", runtimeMode},
	{"ssh", "ssh-mode [target]", "SSH mode", "SSH proxy placeholder prepared for %s", runtimeMode},
	{"teleport", "teleport-mode [target]", "Teleport mode", "Teleport resume/create placeholder prepared for %s", runtimeMode},
	{"direct-connect", "direct-connect [target]", "Direct connect", "", directMode},
	{"deep-link", "deep-link [target]", "Deep link", "", directMode},
}

// Indexes into modeDefs, in table order.
const (
	modeRemote = iota
	modeSSH
	modeTeleport
	modeDirect
	modeDeepLink
)

func (d modeDef) runtimeReport(target string) RuntimeModeReport {
	return RuntimeModeReport{
		Mode: d.mode, Connected: true,
		Detail: fmt.Sprintf(d.detail, target),
	}
}

func (d modeDef) directReport(target string) DirectModeReport {
	return DirectModeReport{Mode: d.mode, Target: target, Active: true}
}

// Command is one mode's CLI command: the cobra Use/Short strings and the
// run function producing the report text for a target.
type Command struct {
	Use   string
	Short string
	Run   func(target string) (string, error)
}

// Commands returns every mode's CLI command, in registration order, built
// from the same modeDefs table the constructors use.
func Commands() []Command {
	cmds := make([]Command, 0, len(modeDefs))
	for _, def := range modeDefs {
		def := def
		cmds = append(cmds, Command{
			Use:   def.use,
			Short: def.short,
			Run: func(target string) (string, error) {
				if def.kind == directMode {
					return def.directReport(target).AsText(), nil
				}
				return def.runtimeReport(target).AsText(), nil
			},
		})
	}
	return cmds
}
