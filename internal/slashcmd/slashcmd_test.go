package slashcmd

import (
	"strings"
	"testing"
)

func TestParseKnownCommands(t *testing.T) {
	for _, c := range All {
		p, ok := Parse("/" + c.Name)
		if !ok || p.Command.Name != c.Name || p.Arg != "" {
			t.Errorf("Parse(/%s) = %+v, %v; want the command with no argument", c.Name, p, ok)
		}
	}
}

func TestParseArgument(t *testing.T) {
	tests := []struct {
		input string
		name  string
		arg   string
		ok    bool
	}{
		{"/goal add tests --budget 50000", "goal", "add tests --budget 50000", true},
		{"/ULTRAPLAN Refactor Auth", "ultraplan", "Refactor Auth", true}, // arg case preserved
		{"/SKILL MySkill", "skill", "MySkill", true},
		{"/skill\tfoo", "skill", "foo", true}, // tab separator
		{"  /model  gpt-5  ", "model", "gpt-5", true},
		{"/undo 3", "undo", "3", true},
		{"/help skill", "help", "skill", true},
		{"/exit", "exit", "", true},
		{"/exit now", "", "", false},   // no-argument command with trailing text
		{"/voice on", "", "", false},   // ditto
		{"/skillfoo", "", "", false},   // prefix is not the command
		{"/share", "share", "", true},  // known, REPL-only
		{"/stauts", "", "", false},     // typo stays unknown
		{"status", "", "", false},      // no slash
		{"/etc/passwd is the file", "", "", false},
		{"/", "", "", false},
		{"", "", "", false},
	}
	for _, tt := range tests {
		p, ok := Parse(tt.input)
		if ok != tt.ok || (ok && (p.Command.Name != tt.name || p.Arg != tt.arg)) {
			t.Errorf("Parse(%q) = %+v, %v; want name=%q arg=%q ok=%v",
				tt.input, p, ok, tt.name, tt.arg, tt.ok)
		}
	}
}

func TestCatalogIsConsistent(t *testing.T) {
	seen := map[string]bool{}
	banner := map[int]bool{}
	for _, c := range All {
		if c.Name == "" || c.Name != strings.ToLower(c.Name) || strings.Contains(c.Name, "/") {
			t.Errorf("bad command name %q", c.Name)
		}
		if seen[c.Name] {
			t.Errorf("duplicate command %q", c.Name)
		}
		seen[c.Name] = true
		if c.Help == "" {
			t.Errorf("/%s has no REPL help text", c.Name)
		}
		if c.BannerPos > 0 {
			if c.BannerHelp == "" {
				t.Errorf("/%s is in the banner without banner text", c.Name)
			}
			if banner[c.BannerPos] {
				t.Errorf("banner position %d used twice", c.BannerPos)
			}
			banner[c.BannerPos] = true
		}
	}
	if len(Names()) != len(All) {
		t.Errorf("Names() has %d entries, catalog has %d", len(Names()), len(All))
	}
}

func TestHelpLines(t *testing.T) {
	repl := HelpLines(false)
	// Every command once, plus the "/undo N" extra line.
	if len(repl) != len(All)+1 {
		t.Errorf("REPL help has %d lines, want %d", len(repl), len(All)+1)
	}
	for _, want := range []string{
		"  /help        Show this help",
		"  /undo N      Restore to checkpoint N",
		"  /permissions Show permission mode",
		"  /output-style Show or switch output style",
		"  /share       Export session / create gist",
	} {
		found := false
		for _, line := range repl {
			if line == want {
				found = true
			}
		}
		if !found {
			t.Errorf("REPL help missing %q", want)
		}
	}

	tui := HelpLines(true)
	for _, line := range tui {
		if strings.Contains(line, "/share") {
			t.Errorf("TUI help advertises /share, which the TUI does not implement: %q", line)
		}
	}
	// TUI help lists exactly the commands the TUI implements, so the
	// help text and the dispatcher cannot drift apart again.
	implemented := 0
	for _, c := range All {
		if c.InTUI() {
			implemented++
		}
	}
	if len(tui) != implemented {
		t.Errorf("TUI help has %d lines, %d commands are implemented", len(tui), implemented)
	}
	for _, want := range []string{
		"  /help       Show this help",
		"  /compact    Compact history",
		"  /permissions Permission mode",
	} {
		found := false
		for _, line := range tui {
			if line == want {
				found = true
			}
		}
		if !found {
			t.Errorf("TUI help missing %q", want)
		}
	}
}

func TestBannerCommands(t *testing.T) {
	cmds := BannerCommands()
	want := []string{"help", "cost", "compact", "diff", "skill", "status", "undo", "doctor"}
	if len(cmds) != len(want) {
		t.Fatalf("banner has %d commands, want %d", len(cmds), len(want))
	}
	for i, name := range want {
		if cmds[i].Name != name {
			t.Errorf("banner[%d] = %q, want %q", i, cmds[i].Name, name)
		}
	}
}

func TestShareIsReplOnly(t *testing.T) {
	c, ok := Lookup("share")
	if !ok {
		t.Fatal("share missing from catalog")
	}
	if c.InTUI() {
		t.Error("/share marked as implemented in the TUI, but no TUI handler exists")
	}
}
