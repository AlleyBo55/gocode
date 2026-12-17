package apiclient

import (
	"net/http"
	"os"
	"strings"

	"github.com/AlleyBo55/gocode/internal/apitypes"
)

// ResolveAuthSource resolves credentials from CLI flags, env vars, and provider type.
// apiKeyFlag takes precedence over environment variables.
func ResolveAuthSource(providerKind ProviderKind, apiKeyFlag string) (apitypes.AuthSource, error) {
	// CLI flag takes highest precedence
	if apiKeyFlag != "" {
		return apitypes.AuthApiKey(apiKeyFlag), nil
	}

	// Anthropic is the one provider with two credential forms (API key
	// and bearer token, possibly both); every other provider takes the
	// first set variable from its catalog entry.
	if providerKind == ProviderAnthropic {
		return resolveAnthropicAuth()
	}
	info, ok := ProviderInfoFor(providerKind)
	if !ok {
		return resolveAnthropicAuth()
	}
	for _, env := range info.AuthEnvs {
		if key := readEnvNonEmpty(env); key != "" {
			return apitypes.AuthApiKey(key), nil
		}
	}
	return apitypes.AuthSource{}, apitypes.NewMissingCredentials(info.Name, info.AuthEnvs...)
}

// resolveAnthropicAuth resolves Anthropic credentials from env vars.
func resolveAnthropicAuth() (apitypes.AuthSource, error) {
	apiKey := readEnvNonEmpty("ANTHROPIC_API_KEY")
	authToken := readEnvNonEmpty("ANTHROPIC_AUTH_TOKEN")

	switch {
	case apiKey != "" && authToken != "":
		return apitypes.AuthApiKeyAndBearer(apiKey, authToken), nil
	case apiKey != "":
		return apitypes.AuthApiKey(apiKey), nil
	case authToken != "":
		return apitypes.AuthBearer(authToken), nil
	default:
		return apitypes.AuthSource{}, apitypes.NewMissingCredentials("Anthropic", "ANTHROPIC_AUTH_TOKEN", "ANTHROPIC_API_KEY")
	}
}

// ApplyAuth sets authentication headers on an HTTP request based on the AuthSource.
func ApplyAuth(req *http.Request, auth apitypes.AuthSource) {
	if auth.ApiKey != "" {
		req.Header.Set("x-api-key", auth.ApiKey)
	}
	if auth.BearerToken != "" {
		req.Header.Set("Authorization", "Bearer "+auth.BearerToken)
	}
}

// readEnvNonEmpty reads an env var and returns "" if not set or empty.
func readEnvNonEmpty(key string) string {
	val := os.Getenv(key)
	if strings.TrimSpace(val) == "" {
		return ""
	}
	return val
}

// envNonEmpty returns true if the env var is set and non-empty.
func envNonEmpty(key string) bool {
	return readEnvNonEmpty(key) != ""
}
