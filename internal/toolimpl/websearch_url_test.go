package toolimpl

import (
	"net/url"
	"strings"
	"testing"
)

// The web-search sources interpolated the raw query into the request URL,
// with only spaces pre-encoded as "+". Any "&", "#", "+" or "%" in the
// search term then changed the request itself instead of being searched
// for: "rock & roll" split into a second parameter, "C++" decoded back
// as "C  ", "a#b" turned the fixed parameters after it into a fragment
// the server never sees, and "x&per_page=100" injected a parameter.
// Article titles had the same problem in both the summary path segment
// ("C#_(programming_language)") and the infobox titles parameter
// ("Tom_&_Jerry").
//
// Every builder must round-trip: parsing the URL it returns yields the
// user's value exactly once, the fixed parameters intact, no fragment.

type queryCase struct {
	name  string
	build func(string) string
	param string
	fixed map[string]string
}

func queryCases() []queryCase {
	return []queryCase{
		{"wikipedia search", wikipediaSearchURL, "srsearch",
			map[string]string{"action": "query", "list": "search", "format": "json", "srlimit": "5"}},
		{"wikipedia infobox", wikipediaInfoboxURL, "titles",
			map[string]string{"action": "query", "prop": "revisions", "format": "json"}},
		{"github", githubSearchURL, "q",
			map[string]string{"per_page": "5", "sort": "stars"}},
		{"reddit", redditSearchURL, "q",
			map[string]string{"limit": "5", "sort": "relevance"}},
		{"hacker news", hackerNewsSearchURL, "query",
			map[string]string{"tags": "story", "hitsPerPage": "5"}},
		{"stack exchange", stackExchangeSearchURL, "q",
			map[string]string{"site": "stackoverflow", "pagesize": "5", "filter": "default"}},
	}
}

func TestWebSearchURLsEscapeTheQuery(t *testing.T) {
	queries := []string{
		"rock & roll",
		"C++ templates",
		"a#b",
		"x&per_page=100",
		"100% coverage",
		"what is a=b?",
		"president of Indonesia 2024",
		"日本語 テスト",
		"a+b=c&d=e#f",
		"",
	}
	for _, qc := range queryCases() {
		for _, query := range queries {
			raw := qc.build(query)
			u, err := url.Parse(raw)
			if err != nil {
				t.Errorf("%s query %q: built URL %q does not parse: %v", qc.name, query, raw, err)
				continue
			}
			if u.Fragment != "" {
				t.Errorf("%s query %q: URL %q has fragment %q; fixed parameters after # never reach the server",
					qc.name, query, raw, u.Fragment)
			}
			values := u.Query()
			got := values[qc.param]
			if len(got) != 1 || got[0] != query {
				t.Errorf("%s query %q: %s = %q, want exactly [%q] (url %q)",
					qc.name, query, qc.param, got, query, raw)
			}
			for key, want := range qc.fixed {
				if got := values.Get(key); got != want {
					t.Errorf("%s query %q: fixed parameter %s = %q, want %q (url %q)",
						qc.name, query, key, got, want, raw)
				}
			}
			// No parameter beyond the user value and the fixed set may
			// appear: an unescaped "&" in the query invents one.
			for key := range values {
				if key == qc.param {
					continue
				}
				if _, ok := qc.fixed[key]; !ok {
					// wikipedia infobox carries extra fixed keys not
					// asserted above; allow only its known set.
					switch key {
					case "rvprop", "rvsection", "rvslots", "order", "sort":
						continue
					}
					t.Errorf("%s query %q: unexpected parameter %q in %q; the query leaked into the parameter list",
						qc.name, query, key, raw)
				}
			}
		}
	}
}

// Positive control: a plain query keeps the exact URL shape the sources
// had before escaping, so nothing about ordinary searches changes.
func TestWebSearchURLsPlainQueryUnchanged(t *testing.T) {
	if got, want := githubSearchURL("golang"),
		"https://api.github.com/search/repositories?q=golang&per_page=5&sort=stars"; got != want {
		t.Errorf("githubSearchURL(plain) = %q, want %q", got, want)
	}
	if got, want := wikipediaSearchURL("golang"),
		"https://en.wikipedia.org/w/api.php?action=query&list=search&srsearch=golang&format=json&srlimit=5"; got != want {
		t.Errorf("wikipediaSearchURL(plain) = %q, want %q", got, want)
	}
	// Spaces still travel as "+", as the old pre-encoding sent them.
	if got := githubSearchURL("president of Indonesia"); !strings.Contains(got, "q=president+of+Indonesia&") {
		t.Errorf("githubSearchURL(spaces) = %q, want q=president+of+Indonesia", got)
	}
}

func TestWikipediaSummaryURLEscapesTheTitlePath(t *testing.T) {
	titles := []string{
		"C#_(programming_language)",
		"Tom_&_Jerry",
		"AC/DC",
		"What?",
		"100%_coverage",
		"President_of_Indonesia",
	}
	for _, title := range titles {
		raw := wikipediaSummaryURL(title)
		u, err := url.Parse(raw)
		if err != nil {
			t.Errorf("title %q: built URL %q does not parse: %v", title, raw, err)
			continue
		}
		if u.Fragment != "" || u.RawQuery != "" {
			t.Errorf("title %q: URL %q leaked into fragment/query", title, raw)
		}
		const prefix = "/api/rest_v1/page/summary/"
		if !strings.HasPrefix(u.EscapedPath(), prefix) {
			t.Errorf("title %q: path %q lost the summary prefix", title, u.EscapedPath())
			continue
		}
		segment := strings.TrimPrefix(u.EscapedPath(), prefix)
		if strings.Contains(segment, "/") {
			t.Errorf("title %q: escaped segment %q contains a path separator", title, segment)
		}
		got, err := url.PathUnescape(segment)
		if err != nil || got != title {
			t.Errorf("title %q: path segment round-trips to %q (err %v), want the title", title, got, err)
		}
	}
	// Positive control: an ordinary underscored title is untouched.
	if got, want := wikipediaSummaryURL("President_of_Indonesia"),
		"https://en.wikipedia.org/api/rest_v1/page/summary/President_of_Indonesia"; got != want {
		t.Errorf("wikipediaSummaryURL(plain) = %q, want %q", got, want)
	}
}
