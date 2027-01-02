package repl

import (
	"bufio"
	"io"
	"strings"
)

// SlashCommand represents a parsed slash command.
type SlashCommand int

const (
	CmdNone SlashCommand = iota
	CmdExit
	CmdClear
	CmdCost
	CmdPlan
	CmdInitDeep
	CmdSkill
	CmdCompact
	CmdModel
	CmdHelp
	CmdDiff
	CmdUndo
	CmdStatus
	CmdReview
	CmdPermissions
	CmdDoctor
	CmdRedo
	CmdConnect
	CmdShare
	CmdCommit
	CmdMemory
	CmdTasks
	CmdWorktree
	CmdVoice
	CmdUltraPlan
	CmdVim
	CmdOutputStyle
	CmdGoal
)

// ParseSlashCommand checks if input is a slash command. The command name
// matches case-insensitively and may be separated from its argument by any
// whitespace (a pasted "/model\tgpt-x" is the model command, not prose).
func ParseSlashCommand(input string) SlashCommand {
	fields := strings.Fields(strings.ToLower(strings.TrimSpace(input)))
	if len(fields) == 0 {
		return CmdNone
	}
	// Commands that may have arguments.
	switch fields[0] {
	case "/skill":
		return CmdSkill
	case "/model":
		return CmdModel
	case "/memory":
		return CmdMemory
	case "/tasks":
		return CmdTasks
	case "/worktree":
		return CmdWorktree
	case "/ultraplan":
		return CmdUltraPlan
	case "/output-style":
		return CmdOutputStyle
	case "/help":
		return CmdHelp
	case "/undo":
		return CmdUndo
	case "/goal":
		return CmdGoal
	}
	if len(fields) > 1 {
		return CmdNone
	}
	switch fields[0] {
	case "/exit":
		return CmdExit
	case "/clear":
		return CmdClear
	case "/cost":
		return CmdCost
	case "/plan":
		return CmdPlan
	case "/init-deep":
		return CmdInitDeep
	case "/compact":
		return CmdCompact
	case "/diff":
		return CmdDiff
	case "/redo":
		return CmdRedo
	case "/status":
		return CmdStatus
	case "/review":
		return CmdReview
	case "/permissions":
		return CmdPermissions
	case "/doctor":
		return CmdDoctor
	case "/connect":
		return CmdConnect
	case "/share":
		return CmdShare
	case "/commit":
		return CmdCommit
	case "/voice":
		return CmdVoice
	case "/vim":
		return CmdVim
	default:
		return CmdNone
	}
}

// commandArg returns the argument text after a slash command name, stripping
// the name case-insensitively to match ParseSlashCommand: "/MODEL gpt-x" is
// recognized as the model command, so its argument is "gpt-x", not the whole
// input. The argument's own case is preserved.
func commandArg(input, name string) string {
	trimmed := strings.TrimSpace(input)
	if len(trimmed) >= len(name) && strings.EqualFold(trimmed[:len(name)], name) {
		return strings.TrimSpace(trimmed[len(name):])
	}
	return trimmed
}

// ReadInput reads a potentially multi-line input from the reader.
// Lines ending with backslash are treated as continuations.
func ReadInput(scanner *bufio.Scanner) (string, error) {
	var lines []string
	for {
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				return "", err
			}
			// EOF
			if len(lines) > 0 {
				return joinContinuation(lines), nil
			}
			return "", io.EOF
		}
		line := scanner.Text()
		if strings.HasSuffix(line, "\\") {
			lines = append(lines, strings.TrimSuffix(line, "\\"))
			continue
		}
		lines = append(lines, line)
		return joinContinuation(lines), nil
	}
}

func joinContinuation(lines []string) string {
	return strings.Join(lines, "\n")
}
