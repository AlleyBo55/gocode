// Package envcheck holds the one environment report every frontend shows:
// which external tools are installed, which provider credentials are set, and
// which project config files exist. The CLI doctor, the CLI config command,
// the REPL /doctor and the TUI /doctor each used to hand-roll these checks,
// and the copies had drifted apart — the CLI doctor listed eleven credential
// variables while the other three listed four, none of them listed the
// ANTHROPIC_AUTH_TOKEN / GOOGLE_API_KEY alternates the provider layer accepts,
// a whitespace-only value counted as "set" here while the provider layer
// treats it as unset, and the TUI probed tools with LookPath while the CLI
// and REPL ran --version. One shared probe keeps every frontend answering
// the same question the same way; each frontend keeps its own formatting.
package envcheck

import (
	"os"
	"os/exec"
	"strings"
)

// CredentialEnvVars is every environment variable the provider layer accepts
// as a credential, in report order. It is the CLI doctor's old eleven plus
// the two alternates resolveAnthropicAuth / resolveGeminiAuth accept
// (ANTHROPIC_AUTH_TOKEN, GOOGLE_API_KEY), placed next to their primaries.
var CredentialEnvVars = []string{
	"ANTHROPIC_API_KEY",
	"ANTHROPIC_AUTH_TOKEN",
	"OPENAI_API_KEY",
	"GEMINI_API_KEY",
	"GOOGLE_API_KEY",
	"XAI_API_KEY",
	"OPENROUTER_API_KEY",
	"TOGETHER_API_KEY",
	"GROQ_API_KEY",
	"DEEPSEEK_API_KEY",
	"MISTRAL_API_KEY",
	"NOVITA_API_KEY",
	"AZURE_OPENAI_API_KEY",
}

// Credential is one credential variable and whether it is set. The value
// itself is never carried: a report only ever says set or not set.
type Credential struct {
	Name string
	Set  bool
}

// Credentials reports every credential variable in CredentialEnvVars order.
// A whitespace-only value counts as not set, matching the provider layer's
// readEnvNonEmpty: a key of spaces authenticates nothing, so the report must
// not claim it is set.
func Credentials() []Credential {
	out := make([]Credential, 0, len(CredentialEnvVars))
	for _, name := range CredentialEnvVars {
		out = append(out, Credential{Name: name, Set: strings.TrimSpace(os.Getenv(name)) != ""})
	}
	return out
}

// OpenAIBaseURL returns the OPENAI_BASE_URL override, trimmed, or "" when it
// is unset or whitespace-only.
func OpenAIBaseURL() string {
	return strings.TrimSpace(os.Getenv("OPENAI_BASE_URL"))
}

// Tool is one external tool the doctor checks for.
type Tool struct {
	Name string
	// Version is the trimmed --version output, empty when the tool is
	// missing or its version probe failed.
	Version string
	Found   bool
}

// toolProbes is the checked tool set, in report order, with the argument
// that makes each print its version.
var toolProbes = []struct{ name, versionArg string }{
	{"git", "--version"},
	{"go", "version"},
	{"tmux", "-V"},
	{"ast-grep", "--version"},
}

// lookPath and runVersion are vars so tests can stub the probe.
var (
	lookPath   = exec.LookPath
	runVersion = func(name, arg string) ([]byte, error) {
		return exec.Command(name, arg).Output()
	}
)

// Tools probes every checked tool. A tool counts as found when it is on
// PATH; its version is best-effort detail on top of that, so a binary whose
// --version fails is still reported found (the old CLI/REPL probe reported
// it "not found", the old TUI probe reported it found — this is the TUI's
// answer, with the CLI/REPL version string kept when it can be read).
func Tools() []Tool {
	out := make([]Tool, 0, len(toolProbes))
	for _, p := range toolProbes {
		tool := Tool{Name: p.name}
		if _, err := lookPath(p.name); err == nil {
			tool.Found = true
			if data, err := runVersion(p.name, p.versionArg); err == nil {
				tool.Version = strings.TrimSpace(string(data))
			}
		}
		out = append(out, tool)
	}
	return out
}

// ProjectConfigFiles is the project config file set the doctor reports, in
// report order. (Loading precedence is a separate question and lives with
// the loader; this is only "which of these exist".)
var ProjectConfigFiles = []string{"GOCODE.md", "CLAUDE.md"}

// statFile is a var so tests can stub the filesystem probe.
var statFile = os.Stat

// FoundProjectConfigs returns the ProjectConfigFiles present in the working
// directory, in ProjectConfigFiles order.
func FoundProjectConfigs() []string {
	var out []string
	for _, name := range ProjectConfigFiles {
		if _, err := statFile(name); err == nil {
			out = append(out, name)
		}
	}
	return out
}
