package apiclient

import (
	"errors"
	"strings"
	"testing"

	"github.com/AlleyBo55/gocode/internal/apitypes"
)

func TestProviderCatalogCoversEveryKindOnce(t *testing.T) {
	kinds := []ProviderKind{
		ProviderAnthropic, ProviderXai, ProviderOpenAi, ProviderGemini,
		ProviderOpenRouter, ProviderTogether, ProviderGroq, ProviderMistral,
		ProviderAzure, ProviderDeepSeek, ProviderCodex, ProviderNovita,
	}
	catalog := ProviderCatalog()
	if len(catalog) != len(kinds) {
		t.Fatalf("catalog has %d entries, want %d", len(catalog), len(kinds))
	}
	slugs := make(map[string]bool)
	names := make(map[string]bool)
	for _, kind := range kinds {
		info, ok := ProviderInfoFor(kind)
		if !ok {
			t.Errorf("kind %v missing from catalog", kind)
			continue
		}
		if info.Name == "" || info.Slug == "" || len(info.AuthEnvs) == 0 || info.BaseEnv == "" {
			t.Errorf("kind %v incomplete: %+v", kind, info)
		}
		if slugs[info.Slug] || names[info.Name] {
			t.Errorf("duplicate slug or name: %+v", info)
		}
		slugs[info.Slug] = true
		names[info.Name] = true
		// Azure is the one provider with no default endpoint: the
		// resource name is part of the URL, so it must be configured.
		if kind != ProviderAzure && info.DefaultBase == "" {
			t.Errorf("%s has no default base URL", info.Name)
		}
	}
	if _, ok := ProviderInfoFor(ProviderKind(999)); ok {
		t.Error("unknown kind reported in catalog")
	}
}

func TestProviderCatalogReturnsACopy(t *testing.T) {
	catalog := ProviderCatalog()
	catalog[0].Name = "mutated"
	catalog[0].AuthEnvs[0] = "MUTATED"
	info, _ := ProviderInfoFor(catalog[0].Kind)
	if info.Name == "mutated" || info.AuthEnvs[0] == "MUTATED" {
		t.Error("mutating the returned catalog changed the original")
	}
}

func TestCredentialFallbackCoversEveryHostedProvider(t *testing.T) {
	// A model name nothing recognises routes to whichever provider the
	// user has credentials for. Every hosted provider must be reachable
	// this way; DeepSeek, Mistral and Azure previously were not, and a
	// Novita-only user was told they had no credentials at all.
	cases := []struct {
		env  string
		want ProviderKind
	}{
		{"ANTHROPIC_API_KEY", ProviderAnthropic},
		{"ANTHROPIC_AUTH_TOKEN", ProviderAnthropic},
		{"OPENAI_API_KEY", ProviderOpenAi},
		{"GEMINI_API_KEY", ProviderGemini},
		{"GOOGLE_API_KEY", ProviderGemini},
		{"XAI_API_KEY", ProviderXai},
		{"OPENROUTER_API_KEY", ProviderOpenRouter},
		{"TOGETHER_API_KEY", ProviderTogether},
		{"GROQ_API_KEY", ProviderGroq},
		{"DEEPSEEK_API_KEY", ProviderDeepSeek},
		{"MISTRAL_API_KEY", ProviderMistral},
		{"NOVITA_API_KEY", ProviderNovita},
		{"AZURE_OPENAI_API_KEY", ProviderAzure},
	}
	for _, tc := range cases {
		t.Run(tc.env, func(t *testing.T) {
			clearProviderEnv(t)
			if HasAnyProviderCredentials() {
				t.Fatal("clean env reported credentials")
			}
			t.Setenv(tc.env, "key")
			if !HasAnyProviderCredentials() {
				t.Errorf("%s not counted as credentials", tc.env)
			}
			if got := DetectProviderKind("mystery-model"); got != tc.want {
				t.Errorf("DetectProviderKind with only %s = %v, want %v", tc.env, got, tc.want)
			}
		})
	}
}

func TestCredentialFallbackPriorityOrder(t *testing.T) {
	// The established priority is preserved, with the newly covered
	// providers slotted where launch profiles already tried them:
	// DeepSeek and Mistral before Novita, Azure last.
	order := []struct {
		env  string
		want ProviderKind
	}{
		{"ANTHROPIC_API_KEY", ProviderAnthropic},
		{"OPENAI_API_KEY", ProviderOpenAi},
		{"GEMINI_API_KEY", ProviderGemini},
		{"XAI_API_KEY", ProviderXai},
		{"OPENROUTER_API_KEY", ProviderOpenRouter},
		{"TOGETHER_API_KEY", ProviderTogether},
		{"GROQ_API_KEY", ProviderGroq},
		{"DEEPSEEK_API_KEY", ProviderDeepSeek},
		{"MISTRAL_API_KEY", ProviderMistral},
		{"NOVITA_API_KEY", ProviderNovita},
		{"AZURE_OPENAI_API_KEY", ProviderAzure},
	}
	for i, tc := range order {
		t.Run(tc.env, func(t *testing.T) {
			clearProviderEnv(t)
			for _, later := range order[i:] {
				t.Setenv(later.env, "key")
			}
			if got := DetectProviderKind("mystery-model"); got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
			info, ok := FirstCredentialedProvider()
			if !ok || info.Kind != tc.want {
				t.Errorf("FirstCredentialedProvider = %+v, %v; want kind %v", info, ok, tc.want)
			}
		})
	}
	clearProviderEnv(t)
	if _, ok := FirstCredentialedProvider(); ok {
		t.Error("no credentials but a provider was reported")
	}
}

func TestResolveAuthSourceFromCatalog(t *testing.T) {
	clearProviderEnv(t)
	// Every non-Anthropic kind resolves its own catalog variables and
	// names itself when they are missing; proxy kinds previously fell
	// through to the Anthropic error.
	for _, info := range ProviderCatalog() {
		if info.Kind == ProviderAnthropic {
			continue
		}
		_, err := ResolveAuthSource(info.Kind, "")
		var apiErr *apitypes.ApiError
		if !errors.As(err, &apiErr) || apiErr.Kind != apitypes.ErrMissingCredentials {
			t.Errorf("%s without credentials: %v", info.Name, err)
			continue
		}
		if !strings.Contains(err.Error(), info.Name) {
			t.Errorf("%s error %q does not name the provider", info.Name, err)
		}
		for _, env := range info.AuthEnvs {
			if !strings.Contains(err.Error(), env) {
				t.Errorf("%s error %q does not name %s", info.Name, err, env)
			}
		}
		// The last listed variable alone is enough (GOOGLE_API_KEY for
		// Gemini), and the first listed wins when both are set.
		clearProviderEnv(t)
		t.Setenv(info.AuthEnvs[len(info.AuthEnvs)-1], "last")
		auth, err := ResolveAuthSource(info.Kind, "")
		if err != nil || auth.ApiKey != "last" {
			t.Errorf("%s last-env auth = %+v, %v", info.Name, auth, err)
		}
		clearProviderEnv(t)
	}
	// The flag still beats every environment variable.
	t.Setenv("DEEPSEEK_API_KEY", "env")
	auth, err := ResolveAuthSource(ProviderDeepSeek, "flag")
	if err != nil || auth.ApiKey != "flag" {
		t.Errorf("flag auth = %+v, %v", auth, err)
	}
}

func TestResolveProviderAzureAndDeepSeekByCredentialsAlone(t *testing.T) {
	clearProviderEnv(t)
	t.Setenv("AZURE_OPENAI_API_KEY", "az")
	t.Setenv("AZURE_OPENAI_ENDPOINT", "https://example.openai.azure.com")
	p, _, err := ResolveProvider("my-deployment", "")
	if err != nil {
		t.Fatal(err)
	}
	compat := p.(*OpenAiCompatProvider)
	if compat.Config.ProviderName != "Azure OpenAI" || compat.BaseURL != "https://example.openai.azure.com" ||
		compat.Auth.ApiKey != "az" || compat.Kind() != ProviderAzure {
		t.Errorf("azure: %+v base=%s kind=%v", compat.Config, compat.BaseURL, compat.Kind())
	}

	clearProviderEnv(t)
	t.Setenv("DEEPSEEK_API_KEY", "ds")
	p, _, err = ResolveProvider("mystery-model", "")
	if err != nil {
		t.Fatal(err)
	}
	compat = p.(*OpenAiCompatProvider)
	if compat.Config.ProviderName != "DeepSeek" || compat.BaseURL != "https://api.deepseek.com/v1" ||
		compat.Kind() != ProviderDeepSeek {
		t.Errorf("deepseek: %+v base=%s kind=%v", compat.Config, compat.BaseURL, compat.Kind())
	}
}

func TestAllProviderEnvVarsCoversCatalogWithoutDuplicates(t *testing.T) {
	vars := AllProviderEnvVars()
	seen := make(map[string]bool)
	for _, env := range vars {
		if seen[env] {
			t.Errorf("duplicate env var %s", env)
		}
		seen[env] = true
	}
	for _, info := range ProviderCatalog() {
		for _, env := range append(append([]string(nil), info.AuthEnvs...), info.BaseEnv) {
			if !seen[env] {
				t.Errorf("%s missing from AllProviderEnvVars", env)
			}
		}
	}
	// The variables the hand-written test list used to miss.
	for _, env := range []string{"NOVITA_API_KEY", "NOVITA_BASE_URL", "DEEPSEEK_BASE_URL", "MISTRAL_BASE_URL"} {
		if !seen[env] {
			t.Errorf("%s missing from AllProviderEnvVars", env)
		}
	}
}
