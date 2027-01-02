package repl

import (
	"bytes"
	"strings"
	"testing"
)

func TestParseSlashCommand_UltraPlan(t *testing.T) {
	tests := []struct {
		input string
		want  SlashCommand
	}{
		{"/goal", CmdGoal},
		{"/goal add tests to auth --budget 50000", CmdGoal},
		{"/goal pause", CmdGoal},
		{"/ultraplan", CmdUltraPlan},
		{"/ultraplan refactor the auth module", CmdUltraPlan},
		{"/ULTRAPLAN", CmdUltraPlan},
		{"/model\tgpt-x", CmdModel}, // a tab separates the argument too
		{"/ULTRAPLAN\trefactor auth", CmdUltraPlan},
		{"/modelx gpt-x", CmdNone}, // a longer word is not the command
		{"ultraplan", CmdNone},     // no slash = not a command
	}
	for _, tt := range tests {
		got := ParseSlashCommand(tt.input)
		if got != tt.want {
			t.Errorf("ParseSlashCommand(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

// ParseSlashCommand matches case-insensitively (see "/ULTRAPLAN" above), so
// the handlers must strip the command name case-insensitively too: otherwise
// "/MODEL gpt-x" is recognized as the model command but its argument becomes
// the whole input, command name included.
func TestHandleModelCommand_UppercaseCommandName(t *testing.T) {
	var buf bytes.Buffer
	r := &REPL{writer: &buf}
	r.handleModelCommand("/MODEL\tgpt-x")
	out := buf.String()
	if !strings.Contains(out, "gocode chat --model gpt-x") {
		t.Errorf("handleModelCommand(%q) output = %q, want it to name model %q", "/MODEL\tgpt-x", out, "gpt-x")
	}
}
