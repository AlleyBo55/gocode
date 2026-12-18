package tui

import bubbletea "github.com/charmbracelet/bubbletea"

// keyDef is the single definition of one TUI key: the KeybindConfig field
// it fills (nil when the key is not configurable), the config spelling of
// its default binding, the bubbletea key type the update loop matches, and
// its help-bar label (empty when the key is not shown in the help bar).
// DefaultKeybinds, the is* predicates and helpBar all read these rows, so
// rebinding or relabelling a key is a one-row change.
type keyDef struct {
	config   func(*KeybindConfig) *string
	name     string
	key      bubbletea.KeyType
	helpKey  string
	helpDesc string
}

var (
	sendKey   = keyDef{config: func(kb *KeybindConfig) *string { return &kb.Send }, name: "enter", key: bubbletea.KeyEnter, helpKey: "Enter", helpDesc: "send"}
	modeKey   = keyDef{config: func(kb *KeybindConfig) *string { return &kb.Mode }, name: "tab", key: bubbletea.KeyTab, helpKey: "Tab", helpDesc: "mode"}
	diffKey   = keyDef{config: func(kb *KeybindConfig) *string { return &kb.Diff }, name: "ctrl+d", key: bubbletea.KeyCtrlD, helpKey: "Ctrl+D", helpDesc: "diff"}
	cancelKey = keyDef{config: func(kb *KeybindConfig) *string { return &kb.Cancel }, name: "escape", key: bubbletea.KeyEscape, helpKey: "Esc", helpDesc: "cancel"}
	quitKey   = keyDef{config: func(kb *KeybindConfig) *string { return &kb.Quit }, name: "ctrl+c", key: bubbletea.KeyCtrlC, helpKey: "Ctrl+C", helpDesc: "quit"}
	// Backspace is an editing key: not configurable and not in the help bar.
	backspaceKey = keyDef{key: bubbletea.KeyBackspace}
)

// keyDefs lists every key the update loop matches, in help-bar order.
var keyDefs = []keyDef{sendKey, modeKey, diffKey, cancelKey, quitKey, backspaceKey}

func (d keyDef) matches(msg bubbletea.KeyMsg) bool {
	return msg.Type == d.key
}

func isEnter(msg bubbletea.KeyMsg) bool     { return sendKey.matches(msg) }
func isTab(msg bubbletea.KeyMsg) bool       { return modeKey.matches(msg) }
func isCtrlC(msg bubbletea.KeyMsg) bool     { return quitKey.matches(msg) }
func isEscape(msg bubbletea.KeyMsg) bool    { return cancelKey.matches(msg) }
func isBackspace(msg bubbletea.KeyMsg) bool { return backspaceKey.matches(msg) }
func isCtrlD(msg bubbletea.KeyMsg) bool     { return diffKey.matches(msg) }

func helpBar(width int) string {
	var parts []string
	for _, d := range keyDefs {
		if d.helpKey == "" {
			continue
		}
		parts = append(parts, helpKeyStyle.Render(d.helpKey)+" "+helpStyle.Render(d.helpDesc))
	}
	parts = append(parts, helpKeyStyle.Render("/help")+" "+helpStyle.Render("commands"))
	bar := ""
	for i, p := range parts {
		if i > 0 {
			bar += helpStyle.Render("  │  ")
		}
		bar += p
	}
	return helpStyle.Width(width).Render(bar)
}
