package repl

import (
	"bufio"
	"io"
	"strings"

	"github.com/AlleyBo55/gocode/internal/slashcmd"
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

// ParseSlashCommand checks if input is a slash command. The command
// set itself lives in internal/slashcmd, shared with the suggestion
// list, both help texts, the banner and the TUI dispatcher.
func ParseSlashCommand(input string) SlashCommand {
	parsed, ok := slashcmd.Parse(input)
	if !ok {
		return CmdNone
	}
	switch parsed.Command.Name {
	case "exit":
		return CmdExit
	case "clear":
		return CmdClear
	case "cost":
		return CmdCost
	case "plan":
		return CmdPlan
	case "init-deep":
		return CmdInitDeep
	case "skill":
		return CmdSkill
	case "compact":
		return CmdCompact
	case "model":
		return CmdModel
	case "help":
		return CmdHelp
	case "diff":
		return CmdDiff
	case "undo":
		return CmdUndo
	case "status":
		return CmdStatus
	case "review":
		return CmdReview
	case "permissions":
		return CmdPermissions
	case "doctor":
		return CmdDoctor
	case "redo":
		return CmdRedo
	case "connect":
		return CmdConnect
	case "share":
		return CmdShare
	case "commit":
		return CmdCommit
	case "memory":
		return CmdMemory
	case "tasks":
		return CmdTasks
	case "worktree":
		return CmdWorktree
	case "voice":
		return CmdVoice
	case "ultraplan":
		return CmdUltraPlan
	case "vim":
		return CmdVim
	case "output-style":
		return CmdOutputStyle
	case "goal":
		return CmdGoal
	default:
		return CmdNone
	}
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
