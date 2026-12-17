// Package slashcmd is the single catalog of built-in slash commands.
//
// The command set used to be spelled out separately in the REPL parser,
// the REPL typo-suggestion list, the REPL /help text, the startup banner,
// the TUI dispatcher and the TUI /help text, and the copies had drifted:
// the TUI help advertised /share, which the TUI dispatcher did not
// implement (it answered "Unknown command"); the TUI matched /skill by
// raw prefix, so "/skillfoo" was treated as a skill named "foo" and the
// argument was lower-cased before lookup; an argument separated by a tab
// ("/skill\tfoo") parsed as no command at all in the REPL; and handlers
// re-derived the argument with strings.TrimPrefix(input, "/skill"), so
// "/SKILL foo" — which the parser accepts — handed the handler the whole
// "/SKILL foo" as its argument.
//
// Every frontend now parses through Parse and renders help from All, so
// a command exists in exactly one place: add it here and the parser, the
// suggestion list, both help texts and the banner agree by construction.
package slashcmd

import (
	"fmt"
	"sort"
	"strings"
	"unicode"
)

// Command is one built-in slash command.
type Command struct {
	// Name is the command word without the leading slash, lower-case.
	Name string
	// TakesArg reports whether text may follow the command word. A
	// command that takes no argument only matches bare ("/exit now" is
	// not /exit), matching the historical parser.
	TakesArg bool
	// Help is the one-line description in the REPL /help list.
	Help string
	// ExtraName and ExtraHelp, when set, render as an additional REPL
	// help line right after the command ("/undo N").
	ExtraName string
	ExtraHelp string
	// TUIHelp is the description in the TUI /help list. Empty means the
	// TUI does not implement the command; it is then absent from TUI
	// help and reported as REPL-only instead of unknown.
	TUIHelp string
	// BannerHelp and BannerPos place the command in the startup
	// banner's two-column summary (1-based position, 0 = not shown).
	BannerHelp string
	BannerPos  int
}

// InTUI reports whether the TUI implements the command.
func (c Command) InTUI() bool { return c.TUIHelp != "" }

// All is the catalog, in REPL /help order.
var All = []Command{
	{Name: "help", TakesArg: true, Help: "Show this help", TUIHelp: "Show this help", BannerHelp: "commands", BannerPos: 1},
	{Name: "exit", Help: "Quit session", TUIHelp: "Quit session"},
	{Name: "clear", Help: "Reset conversation", TUIHelp: "Reset conversation"},
	{Name: "compact", Help: "Compact conversation history", TUIHelp: "Compact history", BannerHelp: "compact history", BannerPos: 3},
	{Name: "cost", Help: "Show token usage and cost", TUIHelp: "Token usage & cost", BannerHelp: "token usage", BannerPos: 2},
	{Name: "model", TakesArg: true, Help: "Show or switch model", TUIHelp: "Show current model"},
	{Name: "skill", TakesArg: true, Help: "List or activate skills", TUIHelp: "List/activate skills", BannerHelp: "list skills", BannerPos: 5},
	{Name: "plan", Help: "Toggle read-only plan mode (investigate + plan, no edits)"},
	{Name: "init-deep", Help: "Generate AGENTS.md files"},
	{Name: "diff", Help: "Show git diff of changes", TUIHelp: "Toggle diff panel", BannerHelp: "show changes", BannerPos: 4},
	{Name: "undo", TakesArg: true, Help: "Undo changes (checkpoints or stash)", ExtraName: "/undo N", ExtraHelp: "Restore to checkpoint N", TUIHelp: "Stash changes", BannerHelp: "stash changes", BannerPos: 7},
	{Name: "redo", Help: "Restore stashed changes", TUIHelp: "Restore stash"},
	{Name: "status", Help: "Show session stats", TUIHelp: "Session info", BannerHelp: "session info", BannerPos: 6},
	{Name: "review", Help: "Ask agent to review changes", TUIHelp: "Review changes"},
	{Name: "permissions", Help: "Show permission mode", TUIHelp: "Permission mode"},
	{Name: "doctor", Help: "Check environment", TUIHelp: "Check environment", BannerHelp: "check env", BannerPos: 8},
	{Name: "connect", Help: "Show API key setup guide", TUIHelp: "Provider setup"},
	// /share is REPL-only: the TUI never implemented it, although its
	// help listed it. It stays out of TUIHelp so TUI help stops
	// advertising it and the dispatcher can say where it does work.
	{Name: "share", Help: "Export session / create gist"},
	{Name: "commit", Help: "Auto-commit changes with generated message"},
	{Name: "memory", TakesArg: true, Help: "Manage persistent memories"},
	{Name: "tasks", TakesArg: true, Help: "Manage task list"},
	{Name: "worktree", TakesArg: true, Help: "Manage git worktrees"},
	{Name: "voice", Help: "Toggle voice input"},
	{Name: "ultraplan", TakesArg: true, Help: "Deep planning with powerful model"},
	{Name: "goal", TakesArg: true, Help: "Set a persistent objective (pause/resume/clear, token budget)"},
	{Name: "vim", Help: "Toggle vim keybindings"},
	{Name: "output-style", TakesArg: true, Help: "Show or switch output style"},
}

var byName = func() map[string]Command {
	m := make(map[string]Command, len(All))
	for _, c := range All {
		m[c.Name] = c
	}
	return m
}()

// Lookup returns the command with the given name (no leading slash,
// case-insensitive).
func Lookup(name string) (Command, bool) {
	c, ok := byName[strings.ToLower(name)]
	return c, ok
}

// Names returns every command name, in catalog order. This is the set
// typo suggestions are matched against.
func Names() []string {
	names := make([]string, len(All))
	for i, c := range All {
		names[i] = c.Name
	}
	return names
}

// Parsed is a slash command split into its catalog entry and argument.
type Parsed struct {
	Command Command
	// Arg is everything after the command word, trimmed, with its
	// original case preserved.
	Arg string
}

// Parse splits input into a built-in slash command and its argument.
// It reports false when input is not a built-in command: no leading
// slash, an unknown name ("/skillfoo" is not /skill), or trailing text
// after a command that takes no argument. The command word is matched
// case-insensitively and may be separated from its argument by any
// whitespace, tabs included.
func Parse(input string) (Parsed, bool) {
	trimmed := strings.TrimSpace(input)
	if !strings.HasPrefix(trimmed, "/") {
		return Parsed{}, false
	}
	rest := trimmed[1:]
	name := rest
	arg := ""
	if i := strings.IndexFunc(rest, unicode.IsSpace); i >= 0 {
		name, arg = rest[:i], strings.TrimSpace(rest[i:])
	}
	cmd, ok := Lookup(name)
	if !ok {
		return Parsed{}, false
	}
	if arg != "" && !cmd.TakesArg {
		return Parsed{}, false
	}
	return Parsed{Command: cmd, Arg: arg}, true
}

// HelpLines renders the /help list: the REPL list (tui=false) with
// every command, or the TUI list (tui=true) with only the commands the
// TUI implements. Line format matches the hand-written lists this
// replaced.
func HelpLines(tui bool) []string {
	var lines []string
	for _, c := range All {
		if tui {
			if !c.InTUI() {
				continue
			}
			lines = append(lines, fmt.Sprintf("  %-11s %s", "/"+c.Name, c.TUIHelp))
			continue
		}
		lines = append(lines, fmt.Sprintf("  %-12s %s", "/"+c.Name, c.Help))
		if c.ExtraName != "" {
			lines = append(lines, fmt.Sprintf("  %-12s %s", c.ExtraName, c.ExtraHelp))
		}
	}
	return lines
}

// BannerCommands returns the commands shown in the startup banner, in
// banner order.
func BannerCommands() []Command {
	var cmds []Command
	for _, c := range All {
		if c.BannerPos > 0 {
			cmds = append(cmds, c)
		}
	}
	sort.Slice(cmds, func(i, j int) bool { return cmds[i].BannerPos < cmds[j].BannerPos })
	return cmds
}
