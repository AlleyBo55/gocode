package main

import "github.com/spf13/cobra"

// agentFlags is the single definition of the flags shared by the two
// agent entry points, `gocode chat` and `gocode prompt`: the model and
// its limits, credentials, and the hashline/skill/print/verbose toggles.
// addAgentFlags registers them and readAgentFlags reads them back, so
// adding or retuning a shared flag is a one-place change instead of an
// edit to both commands that can drift apart. Command-specific flags
// (chat's --goal/--tui/--theme, prompt's --no-stream/--output-format,
// and so on) stay registered on their own command.
type agentFlags struct {
	Model     string
	MaxTurns  int
	MaxTokens int
	MaxCost   float64
	APIKey    string
	Hashline  bool
	Skill     string
	Print     bool
	Verbose   bool
}

// addAgentFlags registers every shared agent flag on cmd. The --max-cost
// help text is the only wording that differs between the commands
// ("session" for chat, "run" for prompt), so the caller passes it in;
// every name, type and default is defined here exactly once.
func addAgentFlags(cmd *cobra.Command, maxCostUsage string) {
	f := cmd.Flags()
	f.String("model", "sonnet", "Model name or alias")
	f.Int("max-turns", 30, "Maximum agent loop iterations")
	f.Int("max-tokens", 8192, "Maximum output tokens per request")
	f.Float64("max-cost", 0, maxCostUsage)
	f.String("api-key", "", "API key (overrides env vars)")
	f.Bool("hashline", false, "Enable hashline mode for hash-anchored file I/O")
	f.String("skill", "", "Activate a skill by name (prepends skill system prompt)")
	f.Bool("print", false, "Print system prompt and exit")
	f.Bool("verbose", false, "Log API request/response sizes")
}

// readAgentFlags reads every shared agent flag back from cmd, mirroring
// addAgentFlags name for name.
func readAgentFlags(cmd *cobra.Command) agentFlags {
	f := cmd.Flags()
	model, _ := f.GetString("model")
	maxTurns, _ := f.GetInt("max-turns")
	maxTokens, _ := f.GetInt("max-tokens")
	maxCost, _ := f.GetFloat64("max-cost")
	apiKey, _ := f.GetString("api-key")
	hashline, _ := f.GetBool("hashline")
	skill, _ := f.GetString("skill")
	printPrompt, _ := f.GetBool("print")
	verbose, _ := f.GetBool("verbose")
	return agentFlags{
		Model:     model,
		MaxTurns:  maxTurns,
		MaxTokens: maxTokens,
		MaxCost:   maxCost,
		APIKey:    apiKey,
		Hashline:  hashline,
		Skill:     skill,
		Print:     printPrompt,
		Verbose:   verbose,
	}
}
