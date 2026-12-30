package apitypes

import "testing"

func TestUsageAddAccumulatesEveryCounter(t *testing.T) {
	u := Usage{InputTokens: 10, CacheCreationInputTokens: 3, CacheReadInputTokens: 7, OutputTokens: 5}
	u.Add(Usage{InputTokens: 1, CacheCreationInputTokens: 2, CacheReadInputTokens: 4, OutputTokens: 8})
	want := Usage{InputTokens: 11, CacheCreationInputTokens: 5, CacheReadInputTokens: 11, OutputTokens: 13}
	if u != want {
		t.Errorf("Add = %+v, want %+v", u, want)
	}
	// Positive control: the cache counters accumulate too, not just the
	// input/output pair TotalTokens reports.
	if u.CacheCreationInputTokens == 3 || u.CacheReadInputTokens == 7 {
		t.Errorf("cache counters were not accumulated: %+v", u)
	}
}

func TestUsageMergedKeepsBaseWhereDeltaIsSilent(t *testing.T) {
	base := Usage{InputTokens: 25, OutputTokens: 1, CacheReadInputTokens: 7}
	got := base.Merged(Usage{OutputTokens: 15})
	want := Usage{InputTokens: 25, OutputTokens: 15, CacheReadInputTokens: 7}
	if got != want {
		t.Errorf("anthropic-style merge = %+v, want %+v", got, want)
	}
	got = Usage{}.Merged(Usage{InputTokens: 12, OutputTokens: 4})
	if got != (Usage{InputTokens: 12, OutputTokens: 4}) {
		t.Errorf("openai-style merge = %+v", got)
	}
	// Positive control: merging an empty delta is the identity, not a
	// zeroing — a delta that reports nothing must not erase the base.
	if got := base.Merged(Usage{}); got != base {
		t.Errorf("empty-delta merge = %+v, want base %+v", got, base)
	}
}
