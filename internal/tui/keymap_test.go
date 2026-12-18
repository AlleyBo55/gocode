package tui

import (
	"strings"
	"testing"

	bubbletea "github.com/charmbracelet/bubbletea"
)

func TestDefaultKeybindsFromTable(t *testing.T) {
	want := KeybindConfig{Send: "enter", Mode: "tab", Diff: "ctrl+d", Cancel: "escape", Quit: "ctrl+c"}
	if got := DefaultKeybinds(); got != want {
		t.Errorf("DefaultKeybinds() = %+v, want %+v", got, want)
	}
}

func TestKeyDefsNoDuplicates(t *testing.T) {
	seenKeys := map[bubbletea.KeyType]bool{}
	seenNames := map[string]bool{}
	seenHelp := map[string]bool{}
	for _, d := range keyDefs {
		if seenKeys[d.key] {
			t.Errorf("duplicate key type %v in keyDefs", d.key)
		}
		seenKeys[d.key] = true
		if d.name != "" {
			if seenNames[d.name] {
				t.Errorf("duplicate config name %q in keyDefs", d.name)
			}
			seenNames[d.name] = true
		}
		if d.helpKey != "" {
			if seenHelp[d.helpKey] {
				t.Errorf("duplicate help label %q in keyDefs", d.helpKey)
			}
			seenHelp[d.helpKey] = true
		}
		// A configurable key must carry its default spelling, and a
		// non-configurable key must not pretend to have one.
		if (d.config == nil) != (d.name == "") {
			t.Errorf("keyDef %+v: config and name must be set together", d)
		}
	}
}

func TestKeyPredicates(t *testing.T) {
	cases := []struct {
		pred func(bubbletea.KeyMsg) bool
		key  bubbletea.KeyType
	}{
		{isEnter, bubbletea.KeyEnter},
		{isTab, bubbletea.KeyTab},
		{isCtrlC, bubbletea.KeyCtrlC},
		{isEscape, bubbletea.KeyEscape},
		{isBackspace, bubbletea.KeyBackspace},
		{isCtrlD, bubbletea.KeyCtrlD},
	}
	for _, c := range cases {
		if !c.pred(bubbletea.KeyMsg{Type: c.key}) {
			t.Errorf("predicate for %v did not match its own key", c.key)
		}
		for _, other := range cases {
			if other.key != c.key && c.pred(bubbletea.KeyMsg{Type: other.key}) {
				t.Errorf("predicate for %v also matched %v", c.key, other.key)
			}
		}
		if c.pred(bubbletea.KeyMsg{Type: bubbletea.KeyRunes, Runes: []rune{'x'}}) {
			t.Errorf("predicate for %v matched a rune key", c.key)
		}
	}
}

func TestHelpBarLabels(t *testing.T) {
	bar := helpBar(200)
	labels := []string{"Enter", "send", "Tab", "mode", "Ctrl+D", "diff", "Esc", "cancel", "Ctrl+C", "quit", "/help", "commands"}
	pos := -1
	for _, label := range labels {
		idx := strings.Index(bar[pos+1:], label)
		if idx < 0 {
			t.Fatalf("helpBar missing %q after offset %d: %q", label, pos, bar)
		}
		pos += 1 + idx
	}
}
