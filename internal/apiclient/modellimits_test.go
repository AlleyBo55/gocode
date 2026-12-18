package apiclient

import "testing"

// TestModelLimitRulesEveryFamily pins both limits for every family row in
// modelLimitRules, using a canonical id per family. The expected values are
// the ones the two parallel switches returned before the table replaced
// them, including codex, whose context window used to come from the
// switch default rather than a case of its own.
func TestModelLimitRulesEveryFamily(t *testing.T) {
	for _, tc := range []struct {
		model         string
		maxTokens     int
		contextWindow int
	}{
		{"gpt-5.4", 128000, 1000000},
		{"gpt-4o", 16384, 128000},
		{"claude-opus-4-6", 32000, 200000},
		{"claude-sonnet-4-6", 64000, 200000},
		{"claude-haiku-4-5-20251213", 8192, 200000},
		{"gemini-3.1-pro-preview", 65536, 1000000},
		{"gemini-2.5-pro", 65536, 1000000},
		{"grok-4.20-beta", 131072, 131072},
		{"o3", 100000, 200000},
		{"o4-mini", 100000, 200000},
		{"codex-mini-latest", 16384, 128000},
		{"deepseek-chat", 65536, 128000},
		{"mistral-large-latest", 131072, 128000},
		{"llama-3.3-70b-versatile", 131072, 128000},
		{"qwen2.5-72b-instruct-turbo", 131072, 128000},
	} {
		if got := MaxTokensForModel(tc.model); got != tc.maxTokens {
			t.Errorf("MaxTokensForModel(%q) = %d, want %d", tc.model, got, tc.maxTokens)
		}
		if got := ContextWindowForModel(tc.model); got != tc.contextWindow {
			t.Errorf("ContextWindowForModel(%q) = %d, want %d", tc.model, got, tc.contextWindow)
		}
	}
}

// TestModelLimitRulesAliasesAndDefaults checks alias resolution, case
// insensitivity, and the defaults for a model no family matches.
func TestModelLimitRulesAliasesAndDefaults(t *testing.T) {
	for _, tc := range []struct {
		model         string
		maxTokens     int
		contextWindow int
	}{
		{"opus", 32000, 200000},
		{"sonnet", 64000, 200000},
		{"haiku", 8192, 200000},
		{"gpt5", 128000, 1000000},
		{"gpt4o", 16384, 128000},
		{"gemini", 65536, 1000000},
		{"grok", 131072, 131072},
		{"codex", 16384, 128000},
		{"deepseek", 65536, 128000},
		{"CLAUDE-OPUS-4-6", 32000, 200000},
		{"something-unknown", 16384, 128000},
		{"", 16384, 128000},
	} {
		if got := MaxTokensForModel(tc.model); got != tc.maxTokens {
			t.Errorf("MaxTokensForModel(%q) = %d, want %d", tc.model, got, tc.maxTokens)
		}
		if got := ContextWindowForModel(tc.model); got != tc.contextWindow {
			t.Errorf("ContextWindowForModel(%q) = %d, want %d", tc.model, got, tc.contextWindow)
		}
	}
}

// TestModelLimitRulesFirstMatchWins pins row precedence for an id that
// contains two family substrings: the earlier row decides both limits,
// exactly as the earlier switch case used to.
func TestModelLimitRulesFirstMatchWins(t *testing.T) {
	for _, tc := range []struct {
		model         string
		maxTokens     int
		contextWindow int
	}{
		// gpt-5.4 precedes gpt-4o.
		{"gpt-5.4-gpt-4o", 128000, 1000000},
		// opus precedes sonnet and haiku.
		{"claude-opus-sonnet-haiku", 32000, 200000},
		// gemini precedes grok.
		{"gemini-3-grok", 65536, 1000000},
		// grok precedes o3/o4.
		{"grok-o3", 131072, 131072},
		// o3/o4 precedes codex.
		{"o3-codex", 100000, 200000},
		// codex precedes deepseek, llama and qwen; its context window
		// equals theirs, so only max tokens shows the precedence.
		{"codex-deepseek-llama-qwen", 16384, 128000},
		// deepseek precedes mistral-large, llama and qwen.
		{"deepseek-mistral-large-llama-qwen", 65536, 128000},
	} {
		if got := MaxTokensForModel(tc.model); got != tc.maxTokens {
			t.Errorf("MaxTokensForModel(%q) = %d, want %d", tc.model, got, tc.maxTokens)
		}
		if got := ContextWindowForModel(tc.model); got != tc.contextWindow {
			t.Errorf("ContextWindowForModel(%q) = %d, want %d", tc.model, got, tc.contextWindow)
		}
	}
}

// TestModelLimitRulesTableShape guards the table itself: every row names
// at least one substring, no substring is claimed by two rows, and every
// limit is positive, so a future row cannot silently shadow another.
func TestModelLimitRulesTableShape(t *testing.T) {
	seen := map[string]bool{}
	for i, rule := range modelLimitRules {
		if len(rule.match) == 0 {
			t.Errorf("row %d has no match substring", i)
		}
		if rule.maxTokens <= 0 || rule.contextWindow <= 0 {
			t.Errorf("row %d has a non-positive limit: %+v", i, rule)
		}
		for _, substr := range rule.match {
			if seen[substr] {
				t.Errorf("substring %q claimed by more than one row", substr)
			}
			seen[substr] = true
		}
	}
	if defaultModelLimits.maxTokens <= 0 || defaultModelLimits.contextWindow <= 0 {
		t.Errorf("default limits must be positive: %+v", defaultModelLimits)
	}
}
