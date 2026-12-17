package profiles

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/AlleyBo55/gocode/internal/apiclient"
)

// Profile represents a provider launch profile.
type Profile struct {
	Provider string `json:"provider"`
	Model    string `json:"model"`
	BaseURL  string `json:"base_url,omitempty"`
	APIKey   string `json:"api_key,omitempty"`
	Goal     string `json:"goal,omitempty"`
}

// DefaultProfilePath returns the default profile file path.
func DefaultProfilePath() string {
	return filepath.Join(".gocode", "profile.json")
}

// LoadProfile reads a profile from disk.
func LoadProfile(path string) (Profile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Profile{}, err
	}
	var p Profile
	if err := json.Unmarshal(data, &p); err != nil {
		return Profile{}, err
	}
	return p, nil
}

// SaveProfile writes a profile to disk.
func SaveProfile(path string, p Profile) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// profileModels are the default models per provider slug and goal, in
// coding / latency / balanced order. Which providers exist, which
// environment variables credential them, and the order they are tried
// in all come from the apiclient catalog; only the model choice is a
// profile concern.
var profileModels = map[string][3]string{
	"anthropic":  {"sonnet", "haiku", "gpt5"},
	"openai":     {"gpt5", "gpt4o", "gpt5"},
	"gemini":     {"gemini-pro", "gemini-flash", "gemini-pro"},
	"xai":        {"grok", "grok-mini", "grok"},
	"openrouter": {"anthropic/claude-sonnet-4-6", "meta-llama/llama-3.3-70b", "openai/gpt-5.4"},
	"together":   {"meta-llama/Meta-Llama-3.1-70B-Instruct-Turbo", "meta-llama/Meta-Llama-3.1-70B-Instruct-Turbo", "meta-llama/Meta-Llama-3.1-70B-Instruct-Turbo"},
	"groq":       {"llama-3.3-70b-versatile", "llama-3.3-70b-versatile", "llama-3.3-70b-versatile"},
	"deepseek":   {"deepseek-chat", "deepseek-chat", "deepseek-chat"},
	"mistral":    {"mistral-large-latest", "mistral-large-latest", "mistral-large-latest"},
	"novita":     {"meta-llama/llama-3.3-70b-instruct", "meta-llama/llama-3.3-70b-instruct", "meta-llama/llama-3.3-70b-instruct"},
	"azure":      {"gpt5", "gpt4o", "gpt5"},
}

// AutoDetect scans environment variables and returns the best profile.
// Providers are tried in catalog priority order; a custom
// OpenAI-compatible endpoint with no hosted credentials is a local
// profile.
func AutoDetect(goal string) Profile {
	p := Profile{Goal: goal}
	for _, info := range apiclient.ProviderCatalog() {
		models, ok := profileModels[info.Slug]
		if !info.Fallback || !ok || !info.HasCredentials() {
			continue
		}
		p.Provider = info.Slug
		p.Model = recommendForGoal(goal, models[0], models[1], models[2])
		return p
	}
	if envSet("OPENAI_BASE_URL") {
		p.Provider = "local"
		p.Model = "llama3.3:70b"
		p.BaseURL = os.Getenv("OPENAI_BASE_URL")
		return p
	}
	p.Provider = "anthropic"
	p.Model = "sonnet"
	return p
}

// Recommend returns a recommended profile for a goal without saving.
func Recommend(goal string) Profile {
	return AutoDetect(goal)
}

func recommendForGoal(goal, coding, latency, balanced string) string {
	switch goal {
	case "coding":
		return coding
	case "latency":
		return latency
	case "balanced":
		return balanced
	default:
		return coding
	}
}

func envSet(key string) bool {
	v := os.Getenv(key)
	return v != ""
}
