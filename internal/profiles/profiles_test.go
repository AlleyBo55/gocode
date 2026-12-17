package profiles

import (
	"testing"

	"github.com/AlleyBo55/gocode/internal/apiclient"
)

func clearProviderEnv(t *testing.T) {
	t.Helper()
	for _, env := range apiclient.AllProviderEnvVars() {
		t.Setenv(env, "")
	}
}

func TestAutoDetectPerProvider(t *testing.T) {
	cases := []struct {
		env          string
		wantProvider string
		wantModel    string
	}{
		{"ANTHROPIC_API_KEY", "anthropic", "sonnet"},
		{"ANTHROPIC_AUTH_TOKEN", "anthropic", "sonnet"},
		{"OPENAI_API_KEY", "openai", "gpt5"},
		{"GEMINI_API_KEY", "gemini", "gemini-pro"},
		{"GOOGLE_API_KEY", "gemini", "gemini-pro"},
		{"XAI_API_KEY", "xai", "grok"},
		{"OPENROUTER_API_KEY", "openrouter", "anthropic/claude-sonnet-4-6"},
		{"TOGETHER_API_KEY", "together", "meta-llama/Meta-Llama-3.1-70B-Instruct-Turbo"},
		{"GROQ_API_KEY", "groq", "llama-3.3-70b-versatile"},
		{"DEEPSEEK_API_KEY", "deepseek", "deepseek-chat"},
		{"MISTRAL_API_KEY", "mistral", "mistral-large-latest"},
		{"NOVITA_API_KEY", "novita", "meta-llama/llama-3.3-70b-instruct"},
		{"AZURE_OPENAI_API_KEY", "azure", "gpt5"},
	}
	for _, tc := range cases {
		t.Run(tc.env, func(t *testing.T) {
			clearProviderEnv(t)
			t.Setenv(tc.env, "key")
			p := AutoDetect("coding")
			if p.Provider != tc.wantProvider || p.Model != tc.wantModel || p.Goal != "coding" {
				t.Errorf("AutoDetect with only %s = %+v, want %s/%s", tc.env, p, tc.wantProvider, tc.wantModel)
			}
		})
	}
}

func TestAutoDetectGoalsAndPriority(t *testing.T) {
	clearProviderEnv(t)
	t.Setenv("ANTHROPIC_API_KEY", "key")
	t.Setenv("OPENAI_API_KEY", "key")
	if p := AutoDetect("latency"); p.Provider != "anthropic" || p.Model != "haiku" {
		t.Errorf("anthropic latency = %+v", p)
	}
	if p := AutoDetect("balanced"); p.Provider != "anthropic" || p.Model != "gpt5" {
		t.Errorf("anthropic balanced = %+v", p)
	}
	if p := AutoDetect(""); p.Provider != "anthropic" || p.Model != "sonnet" {
		t.Errorf("anthropic default goal = %+v", p)
	}

	// Catalog priority: Groq before DeepSeek before Novita before Azure.
	clearProviderEnv(t)
	t.Setenv("AZURE_OPENAI_API_KEY", "key")
	t.Setenv("NOVITA_API_KEY", "key")
	t.Setenv("DEEPSEEK_API_KEY", "key")
	if p := AutoDetect("coding"); p.Provider != "deepseek" {
		t.Errorf("priority = %+v, want deepseek", p)
	}
	t.Setenv("GROQ_API_KEY", "key")
	if p := AutoDetect("coding"); p.Provider != "groq" {
		t.Errorf("priority = %+v, want groq", p)
	}
}

func TestAutoDetectLocalAndDefault(t *testing.T) {
	clearProviderEnv(t)
	if p := AutoDetect("coding"); p.Provider != "anthropic" || p.Model != "sonnet" || p.BaseURL != "" {
		t.Errorf("no credentials = %+v, want anthropic/sonnet default", p)
	}
	t.Setenv("OPENAI_BASE_URL", "http://localhost:11434/v1")
	p := AutoDetect("coding")
	if p.Provider != "local" || p.Model != "llama3.3:70b" || p.BaseURL != "http://localhost:11434/v1" {
		t.Errorf("local endpoint = %+v", p)
	}
	// A hosted credential beats the local endpoint.
	t.Setenv("GROQ_API_KEY", "key")
	if p := AutoDetect("coding"); p.Provider != "groq" || p.BaseURL != "" {
		t.Errorf("hosted over local = %+v", p)
	}
}
