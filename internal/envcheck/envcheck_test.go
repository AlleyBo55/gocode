package envcheck

import (
	"errors"
	"os"
	"testing"
)

// clearCredentials unsets every credential variable for the test, so the
// host environment cannot leak into the report.
func clearCredentials(t *testing.T) {
	t.Helper()
	for _, name := range CredentialEnvVars {
		t.Setenv(name, "")
	}
}

func setByName(t *testing.T) map[string]bool {
	t.Helper()
	out := map[string]bool{}
	for _, c := range Credentials() {
		out[c.Name] = c.Set
	}
	return out
}

// Positive controls: the variables every frontend already listed still
// report exactly as before when set to a real value, and unset ones still
// report not set.
func TestCredentialsPositiveControls(t *testing.T) {
	clearCredentials(t)
	t.Setenv("ANTHROPIC_API_KEY", "sk-test")
	t.Setenv("OPENAI_API_KEY", "sk-test")
	got := setByName(t)
	if !got["ANTHROPIC_API_KEY"] || !got["OPENAI_API_KEY"] {
		t.Errorf("set keys reported unset: %v", got)
	}
	for _, name := range []string{"GEMINI_API_KEY", "XAI_API_KEY", "GROQ_API_KEY"} {
		if got[name] {
			t.Errorf("%s reported set but was never set", name)
		}
	}
	if len(Credentials()) != len(CredentialEnvVars) {
		t.Errorf("Credentials() returned %d entries, want %d", len(Credentials()), len(CredentialEnvVars))
	}
}

// The regression: credentials only some frontends listed — and the two
// alternates none of them listed — must all report set. Before this package,
// a GROQ-only user saw "not set" everywhere in the REPL/TUI/config reports,
// and an ANTHROPIC_AUTH_TOKEN / GOOGLE_API_KEY user saw it in every report,
// while the provider layer authenticated fine.
func TestCredentialsCoversEveryAcceptedVariable(t *testing.T) {
	for _, name := range CredentialEnvVars {
		clearCredentials(t)
		t.Setenv(name, "secret")
		if !setByName(t)[name] {
			t.Errorf("%s set but reported not set", name)
		}
	}
}

// A whitespace-only value authenticates nothing (the provider layer trims
// before deciding), so it must report not set.
func TestCredentialsWhitespaceOnlyIsNotSet(t *testing.T) {
	clearCredentials(t)
	t.Setenv("ANTHROPIC_API_KEY", "   ")
	t.Setenv("OPENAI_API_KEY", "\t\n")
	got := setByName(t)
	if got["ANTHROPIC_API_KEY"] || got["OPENAI_API_KEY"] {
		t.Errorf("whitespace-only values reported set: %v", got)
	}
}

func TestOpenAIBaseURL(t *testing.T) {
	t.Setenv("OPENAI_BASE_URL", "")
	if got := OpenAIBaseURL(); got != "" {
		t.Errorf("unset: got %q, want \"\"", got)
	}
	t.Setenv("OPENAI_BASE_URL", "  https://example.test/v1  ")
	if got := OpenAIBaseURL(); got != "https://example.test/v1" {
		t.Errorf("set: got %q, want trimmed URL", got)
	}
	t.Setenv("OPENAI_BASE_URL", "   ")
	if got := OpenAIBaseURL(); got != "" {
		t.Errorf("whitespace-only: got %q, want \"\"", got)
	}
}

func stubTools(t *testing.T, onPath map[string]bool, versions map[string]string, versionErr map[string]bool) {
	t.Helper()
	oldLook, oldRun := lookPath, runVersion
	t.Cleanup(func() { lookPath, runVersion = oldLook, oldRun })
	lookPath = func(name string) (string, error) {
		if onPath[name] {
			return "/usr/bin/" + name, nil
		}
		return "", errors.New("not found")
	}
	runVersion = func(name, arg string) ([]byte, error) {
		if versionErr[name] {
			return nil, errors.New("exit status 1")
		}
		return []byte(versions[name]), nil
	}
}

// Positive controls: an installed tool reports found with its version
// trimmed (as the CLI/REPL printed it), a missing one reports not found
// with no version, and order matches the old check lists.
func TestToolsPositiveControls(t *testing.T) {
	stubTools(t,
		map[string]bool{"git": true, "go": true},
		map[string]string{"git": "git version 2.43.0\n", "go": "go version go1.24.2 linux/amd64\n"},
		nil)
	tools := Tools()
	if len(tools) != 4 {
		t.Fatalf("Tools() returned %d entries, want 4", len(tools))
	}
	wantNames := []string{"git", "go", "tmux", "ast-grep"}
	for i, want := range wantNames {
		if tools[i].Name != want {
			t.Errorf("tools[%d].Name = %q, want %q", i, tools[i].Name, want)
		}
	}
	if !tools[0].Found || tools[0].Version != "git version 2.43.0" {
		t.Errorf("git = %+v, want found with trimmed version", tools[0])
	}
	if tools[2].Found || tools[2].Version != "" {
		t.Errorf("tmux = %+v, want not found, no version", tools[2])
	}
}

// A binary on PATH whose --version fails is still installed; the old
// CLI/REPL probe called it "not found" while the TUI called it found.
func TestToolsFoundWhenVersionProbeFails(t *testing.T) {
	stubTools(t,
		map[string]bool{"tmux": true},
		nil,
		map[string]bool{"tmux": true})
	for _, tool := range Tools() {
		if tool.Name == "tmux" && (!tool.Found || tool.Version != "") {
			t.Errorf("tmux = %+v, want found with empty version", tool)
		}
	}
}

func TestFoundProjectConfigs(t *testing.T) {
	oldStat := statFile
	t.Cleanup(func() { statFile = oldStat })

	statFile = func(name string) (os.FileInfo, error) {
		return nil, os.ErrNotExist
	}
	if got := FoundProjectConfigs(); len(got) != 0 {
		t.Errorf("none present: got %v, want empty", got)
	}

	statFile = func(name string) (os.FileInfo, error) {
		if name == "CLAUDE.md" {
			return nil, nil
		}
		return nil, os.ErrNotExist
	}
	if got := FoundProjectConfigs(); len(got) != 1 || got[0] != "CLAUDE.md" {
		t.Errorf("only CLAUDE.md: got %v, want [CLAUDE.md]", got)
	}

	statFile = func(name string) (os.FileInfo, error) { return nil, nil }
	if got := FoundProjectConfigs(); len(got) != 2 || got[0] != "GOCODE.md" || got[1] != "CLAUDE.md" {
		t.Errorf("both present: got %v, want [GOCODE.md CLAUDE.md]", got)
	}
}
