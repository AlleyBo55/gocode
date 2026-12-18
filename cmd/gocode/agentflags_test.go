package main

import (
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// The defaults and help text below pin the values `gocode chat` and
// `gocode prompt` each registered separately before the consolidation;
// only the --max-cost wording differs between the two commands.
func TestAddAgentFlagsDefaults(t *testing.T) {
	for _, maxCostUsage := range []string{
		"Stop when the session's estimated cost reaches this many USD (0 = unlimited)",
		"Stop when the run's estimated cost reaches this many USD (0 = unlimited)",
	} {
		cmd := &cobra.Command{Use: "test"}
		addAgentFlags(cmd, maxCostUsage)

		want := map[string]struct{ typ, def, usage string }{
			"model":      {"string", "sonnet", "Model name or alias"},
			"max-turns":  {"int", "30", "Maximum agent loop iterations"},
			"max-tokens": {"int", "8192", "Maximum output tokens per request"},
			"max-cost":   {"float64", "0", maxCostUsage},
			"api-key":    {"string", "", "API key (overrides env vars)"},
			"hashline":   {"bool", "false", "Enable hashline mode for hash-anchored file I/O"},
			"skill":      {"string", "", "Activate a skill by name (prepends skill system prompt)"},
			"print":      {"bool", "false", "Print system prompt and exit"},
			"verbose":    {"bool", "false", "Log API request/response sizes"},
		}
		if got := cmd.Flags().NFlag(); got != 0 {
			t.Fatalf("NFlag before parse = %d, want 0", got)
		}
		count := 0
		cmd.Flags().VisitAll(func(f *pflag.Flag) { count++ })
		if count != len(want) {
			t.Fatalf("registered %d flags, want %d", count, len(want))
		}
		for name, w := range want {
			f := cmd.Flags().Lookup(name)
			if f == nil {
				t.Fatalf("flag %q not registered", name)
			}
			if f.Value.Type() != w.typ || f.DefValue != w.def || f.Usage != w.usage {
				t.Errorf("flag %q = type %q default %q usage %q, want type %q default %q usage %q",
					name, f.Value.Type(), f.DefValue, f.Usage, w.typ, w.def, w.usage)
			}
		}

		got := readAgentFlags(cmd)
		wantFlags := agentFlags{Model: "sonnet", MaxTurns: 30, MaxTokens: 8192}
		if got != wantFlags {
			t.Errorf("readAgentFlags defaults = %+v, want %+v", got, wantFlags)
		}
	}
}

func TestReadAgentFlagsExplicitValues(t *testing.T) {
	cmd := &cobra.Command{Use: "test"}
	addAgentFlags(cmd, "max cost usage")
	err := cmd.Flags().Parse([]string{
		"--model", "opus",
		"--max-turns", "7",
		"--max-tokens", "1024",
		"--max-cost", "1.5",
		"--api-key", "secret",
		"--hashline",
		"--skill", "review",
		"--print",
		"--verbose",
	})
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	got := readAgentFlags(cmd)
	want := agentFlags{
		Model: "opus", MaxTurns: 7, MaxTokens: 1024, MaxCost: 1.5,
		APIKey: "secret", Hashline: true, Skill: "review",
		Print: true, Verbose: true,
	}
	if got != want {
		t.Errorf("readAgentFlags = %+v, want %+v", got, want)
	}
}

func TestAddAgentFlagsRejectsUnknownFlag(t *testing.T) {
	cmd := &cobra.Command{Use: "test"}
	addAgentFlags(cmd, "max cost usage")
	if err := cmd.Flags().Parse([]string{"--no-such-flag"}); err == nil {
		t.Fatal("Parse of unknown flag succeeded, want error")
	}
}
