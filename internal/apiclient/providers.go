package apiclient

// ProviderInfo is the single definition of one LLM provider: how it is
// named, which environment variables carry its credentials, and where its
// API lives. Every consumer that needs one of those facts reads it from
// the catalog below instead of spelling it out again. The copies had
// drifted: the credential scan omitted Novita, the provider fallback
// omitted DeepSeek, Mistral and Azure (Azure could not be selected at
// all), and launch profiles omitted Azure and the Anthropic auth token.
type ProviderInfo struct {
	Kind ProviderKind
	// Name is the display name used in errors and provider configs.
	Name string
	// Slug is the short identifier stored in launch profiles.
	Slug string
	// AuthEnvs are the credential environment variables, in the order
	// they are tried.
	AuthEnvs []string
	// BaseEnv overrides the API base URL when set.
	BaseEnv string
	// DefaultBase is the API base URL used when BaseEnv is unset. It is
	// empty for Azure, whose endpoint is per-resource and must be set.
	DefaultBase string
	// Proxy reports whether the provider is served through the
	// OpenAI-compatible proxy path in ResolveProvider.
	Proxy bool
	// Fallback reports whether holding this provider's credentials is
	// enough to select it when the model name names no provider. Codex
	// is excluded: its OPENAI_API_KEY fallback would claim every OpenAI
	// user, and it is selected by model name instead.
	Fallback bool
}

// providerCatalog defines every provider in credential-fallback priority
// order: when several providers have credentials and the model name does
// not decide, the first entry with credentials wins. Adding a provider
// means adding one entry here; detection, credential scans, auth
// resolution and launch profiles all follow.
var providerCatalog = []ProviderInfo{
	{Kind: ProviderAnthropic, Name: "Anthropic", Slug: "anthropic",
		AuthEnvs: []string{"ANTHROPIC_API_KEY", "ANTHROPIC_AUTH_TOKEN"},
		BaseEnv: "ANTHROPIC_BASE_URL", DefaultBase: "https://api.anthropic.com",
		Fallback: true},
	{Kind: ProviderOpenAi, Name: "OpenAI", Slug: "openai",
		AuthEnvs: []string{"OPENAI_API_KEY"},
		BaseEnv: "OPENAI_BASE_URL", DefaultBase: "https://api.openai.com/v1",
		Fallback: true},
	{Kind: ProviderGemini, Name: "Google Gemini", Slug: "gemini",
		AuthEnvs: []string{"GEMINI_API_KEY", "GOOGLE_API_KEY"},
		BaseEnv: "GEMINI_BASE_URL", DefaultBase: "https://generativelanguage.googleapis.com/v1beta/openai",
		Fallback: true},
	{Kind: ProviderXai, Name: "xAI", Slug: "xai",
		AuthEnvs: []string{"XAI_API_KEY"},
		BaseEnv: "XAI_BASE_URL", DefaultBase: "https://api.x.ai/v1",
		Fallback: true},
	{Kind: ProviderOpenRouter, Name: "OpenRouter", Slug: "openrouter",
		AuthEnvs: []string{"OPENROUTER_API_KEY"},
		BaseEnv: "OPENROUTER_BASE_URL", DefaultBase: "https://openrouter.ai/api/v1",
		Proxy: true, Fallback: true},
	{Kind: ProviderTogether, Name: "Together AI", Slug: "together",
		AuthEnvs: []string{"TOGETHER_API_KEY"},
		BaseEnv: "TOGETHER_BASE_URL", DefaultBase: "https://api.together.xyz/v1",
		Proxy: true, Fallback: true},
	{Kind: ProviderGroq, Name: "Groq", Slug: "groq",
		AuthEnvs: []string{"GROQ_API_KEY"},
		BaseEnv: "GROQ_BASE_URL", DefaultBase: "https://api.groq.com/openai/v1",
		Proxy: true, Fallback: true},
	{Kind: ProviderDeepSeek, Name: "DeepSeek", Slug: "deepseek",
		AuthEnvs: []string{"DEEPSEEK_API_KEY"},
		BaseEnv: "DEEPSEEK_BASE_URL", DefaultBase: "https://api.deepseek.com/v1",
		Proxy: true, Fallback: true},
	{Kind: ProviderMistral, Name: "Mistral", Slug: "mistral",
		AuthEnvs: []string{"MISTRAL_API_KEY"},
		BaseEnv: "MISTRAL_BASE_URL", DefaultBase: "https://api.mistral.ai/v1",
		Proxy: true, Fallback: true},
	{Kind: ProviderNovita, Name: "Novita AI", Slug: "novita",
		AuthEnvs: []string{"NOVITA_API_KEY"},
		BaseEnv: "NOVITA_BASE_URL", DefaultBase: "https://api.novita.ai/v3/openai",
		Proxy: true, Fallback: true},
	{Kind: ProviderAzure, Name: "Azure OpenAI", Slug: "azure",
		AuthEnvs: []string{"AZURE_OPENAI_API_KEY"},
		BaseEnv: "AZURE_OPENAI_ENDPOINT", DefaultBase: "",
		Proxy: true, Fallback: true},
	// Codex credentials come from the Codex CLI cache first; the env var
	// is only the fallback resolveCodexAuth tries last.
	{Kind: ProviderCodex, Name: "Codex", Slug: "codex",
		AuthEnvs: []string{"OPENAI_API_KEY"},
		BaseEnv: "CODEX_BASE_URL", DefaultBase: "https://api.openai.com/v1"},
}

// ProviderCatalog returns every provider definition in
// credential-fallback priority order. The result is a copy; mutating it
// does not affect the catalog.
func ProviderCatalog() []ProviderInfo {
	out := make([]ProviderInfo, len(providerCatalog))
	for i, info := range providerCatalog {
		info.AuthEnvs = append([]string(nil), info.AuthEnvs...)
		out[i] = info
	}
	return out
}

// ProviderInfoFor returns the catalog definition of one provider kind.
func ProviderInfoFor(kind ProviderKind) (ProviderInfo, bool) {
	for _, info := range providerCatalog {
		if info.Kind == kind {
			info.AuthEnvs = append([]string(nil), info.AuthEnvs...)
			return info, true
		}
	}
	return ProviderInfo{}, false
}

// providerInfoByName returns the catalog definition with this display
// name, for configs built by hand with only a name set.
func providerInfoByName(name string) (ProviderInfo, bool) {
	for _, info := range providerCatalog {
		if info.Name == name {
			return info, true
		}
	}
	return ProviderInfo{}, false
}

// HasCredentials reports whether any of the provider's credential
// environment variables is set to a non-empty value.
func (info ProviderInfo) HasCredentials() bool {
	for _, env := range info.AuthEnvs {
		if envNonEmpty(env) {
			return true
		}
	}
	return false
}

// hasCredentials is HasCredentials for a kind known to be in the catalog.
func hasCredentials(kind ProviderKind) bool {
	info, ok := ProviderInfoFor(kind)
	return ok && info.HasCredentials()
}

// FirstCredentialedProvider returns the highest-priority provider whose
// credentials are present, for model names that name no provider.
func FirstCredentialedProvider() (ProviderInfo, bool) {
	for _, info := range providerCatalog {
		if info.Fallback && info.HasCredentials() {
			info.AuthEnvs = append([]string(nil), info.AuthEnvs...)
			return info, true
		}
	}
	return ProviderInfo{}, false
}

// AllProviderEnvVars returns every environment variable the catalog
// reads — credential and base-URL variables for every provider —
// deduplicated in catalog order.
func AllProviderEnvVars() []string {
	seen := make(map[string]bool)
	var out []string
	for _, info := range providerCatalog {
		for _, env := range append(append([]string(nil), info.AuthEnvs...), info.BaseEnv) {
			if env != "" && !seen[env] {
				seen[env] = true
				out = append(out, env)
			}
		}
	}
	return out
}

// compatConfig is the OpenAI-compatible config for this provider.
func (info ProviderInfo) compatConfig() OpenAiCompatConfig {
	return OpenAiCompatConfig{
		Kind:         info.Kind,
		ProviderName: info.Name,
		BaseURLEnv:   info.BaseEnv,
		DefaultBase:  info.DefaultBase,
	}
}
