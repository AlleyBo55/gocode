package toolimpl

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/AlleyBo55/gocode/internal/pdf"
	"github.com/AlleyBo55/gocode/internal/textutil"
)

// ToolResult is the outcome of executing a tool.
type ToolResult struct {
	Success bool   `json:"success"`
	Output  string `json:"output"`
	Error   string `json:"error,omitempty"`
}

// ToolExecutor is implemented by all concrete tool implementations.
type ToolExecutor interface {
	Execute(params map[string]interface{}) ToolResult
}

// Registry maps tool names to their implementations.
type Registry struct {
	executors map[string]ToolExecutor
}

// NewRegistry creates a Registry with all built-in tool implementations.
func NewRegistry() *Registry {
	r := &Registry{executors: make(map[string]ToolExecutor)}
	r.executors["bashtool"] = &BashTool{}
	r.executors["filereadtool"] = &FileReadTool{}
	r.executors["fileedittool"] = &FileEditTool{}
	r.executors["filewritetool"] = &FileWriteTool{}
	r.executors["globtool"] = &GlobTool{}
	r.executors["greptool"] = &GrepTool{}
	r.executors["listdirectorytool"] = &ListDirectoryTool{}
	r.executors["webfetchtool"] = &WebFetchTool{}
	r.executors["websearchtool"] = &WebSearchTool{}
	r.executors["notebookedittool"] = &FileEditTool{} // .ipynb files are JSON
	return r
}

// Set registers (or replaces) the executor for the given tool name.
func (r *Registry) Set(name string, executor ToolExecutor) {
	r.executors[strings.ToLower(name)] = executor
}

// Get returns the executor for the given tool name (case-insensitive), or nil.
func (r *Registry) Get(name string) ToolExecutor {
	return r.executors[strings.ToLower(name)]
}

// ExecuteTool parses a JSON payload string and dispatches to the named tool.
func (r *Registry) ExecuteTool(name, payload string) ToolResult {
	executor := r.Get(name)
	if executor == nil {
		return ToolResult{Success: false, Error: fmt.Sprintf("tool not implemented: %s", name)}
	}
	var params map[string]interface{}
	if payload != "" {
		if err := json.Unmarshal([]byte(payload), &params); err != nil {
			return ToolResult{Success: false, Error: fmt.Sprintf("invalid JSON params: %v", err)}
		}
	}
	if params == nil {
		params = make(map[string]interface{})
	}
	result := executor.Execute(params)
	result.Output = TruncateOutput(name, result.Output)
	return result
}

// MaxToolOutputBytes caps what one tool result may put into the model's
// context. Beyond it the head and the tail are kept and the middle is
// replaced by a marker: the tail is where test failures and stack traces
// live, the head is where the model learns what it was looking at. The cap
// is roughly 10k tokens, and it is paid again on every later turn, which is
// why it is not larger.
const MaxToolOutputBytes = 40_000

// truncationHints tell the model how to get at the part it needs, per tool.
var truncationHints = map[string]string{
	"bashtool":     "Narrow the command (grep, head, tail, --quiet), or redirect output to a file and read the part you need.",
	"filereadtool": "Use start_line and end_line to read a specific range.",
	"greptool":     "Use a more specific pattern or an include filter.",
	"globtool":     "Use a narrower pattern or path.",
	"webfetchtool": "Fetch a more specific URL.",
}

// TruncateOutput bounds a tool result to MaxToolOutputBytes, preferring to
// cut on line boundaries and telling the model what was dropped and how to
// ask for it.
func TruncateOutput(toolName, out string) string {
	if len(out) <= MaxToolOutputBytes {
		return out
	}
	headBudget := MaxToolOutputBytes * 2 / 3
	tailBudget := MaxToolOutputBytes - headBudget

	head := out[:headBudget]
	if i := strings.LastIndexByte(head, '\n'); i > headBudget/2 {
		head = head[:i+1]
	}
	head = trimPartialRuneSuffix(head)
	tail := out[len(out)-tailBudget:]
	if i := strings.IndexByte(tail, '\n'); i >= 0 && i < tailBudget/2 {
		tail = tail[i+1:]
	}
	tail = trimPartialRunePrefix(tail)
	omitted := out[len(head) : len(out)-len(tail)]

	hint := truncationHints[strings.ToLower(toolName)]
	if hint != "" {
		hint = " " + hint
	}
	marker := fmt.Sprintf("\n[gocode: output truncated. %d bytes (%d lines) omitted here; showing the first %d and last %d bytes of %d.%s]\n",
		len(omitted), strings.Count(omitted, "\n"), len(head), len(tail), len(out), hint)
	return head + marker + tail	
}

// trimPartialRuneSuffix drops a trailing incomplete UTF-8 sequence, so a
// byte cut does not leave a split multibyte character behind.
func trimPartialRuneSuffix(s string) string {
	for len(s) > 0 && s[len(s)-1] >= utf8.RuneSelf {
		if r, size := utf8.DecodeLastRuneInString(s); r != utf8.RuneError || size != 1 {
			break
			}
		s = s[:len(s)-1]
		}
	return s
}

// trimPartialRunePrefix drops a leading incomplete UTF-8 sequence, so a
// byte cut does not leave a split multibyte character behind.
func trimPartialRunePrefix(s string) string {
	for len(s) > 0 && s[0] >= utf8.RuneSelf {
		if r, size := utf8.DecodeRuneInString(s); r != utf8.RuneError || size != 1 {
			break
			}
		s = s[1:]
		}
	return s
}

// --- BashTool ---

// BashTool executes shell commands.
type BashTool struct{}

func (t *BashTool) Execute(params map[string]interface{}) ToolResult {
	command, _ := params["command"].(string)
	if command == "" {
		return ToolResult{Success: false, Error: "missing required param: command"}
	}

	timeoutMs := 30000
	if v, ok := params["timeout_ms"]; ok {
		switch tv := v.(type) {
		case float64:
			timeoutMs = int(tv)
		case json.Number:
			if n, err := tv.Int64(); err == nil {
				timeoutMs = int(n)
			}
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeoutMs)*time.Millisecond)
	defer cancel()

	cmd := exec.CommandContext(ctx, "sh", "-c", command)
	// A child that keeps stdout open (a dev server, "cmd &") must not hold
	// the tool past its timeout.
	cmd.WaitDelay = time.Second
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()

	var sb strings.Builder
	if stdout.Len() > 0 {
		sb.WriteString(stdout.String())
	}
	if stderr.Len() > 0 {
		if sb.Len() > 0 {
			sb.WriteString("\n")
		}
		sb.WriteString("STDERR:\n")
		sb.WriteString(stderr.String())
	}

	if err != nil {
		exitCode := -1
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		}
		if ctx.Err() == context.DeadlineExceeded {
			return ToolResult{
				Success: false,
				Output:  sb.String(),
				Error:   fmt.Sprintf("command timed out after %dms", timeoutMs),
			}
		}
		return ToolResult{
			Success: false,
			Output:  sb.String(),
			Error:   fmt.Sprintf("exit code %d: %v", exitCode, err),
		}
	}

	return ToolResult{Success: true, Output: sb.String()}
}

// --- FileReadTool ---

// FileReadTool reads file contents with optional line range.
type FileReadTool struct{}

func (t *FileReadTool) Execute(params map[string]interface{}) ToolResult {
	path, _ := params["path"].(string)
	if path == "" {
		return ToolResult{Success: false, Error: "missing required param: path"}
	}

	// Handle PDF files via the pdf package.
	if strings.EqualFold(filepath.Ext(path), ".pdf") {
		result, err := pdf.ReadPDF(path)
		if err != nil {
			return ToolResult{Success: false, Error: fmt.Sprintf("reading PDF: %v", err)}
		}
		return ToolResult{
			Success: true,
			Output:  fmt.Sprintf("[PDF base64-encoded, %d bytes original]\n%s", result.OriginalSize, result.Base64),
		}
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return ToolResult{Success: false, Error: fmt.Sprintf("reading file: %v", err)}
	}

	lines := strings.Split(string(data), "\n")
	// A trailing newline yields an empty final element that is not a line.
	if n := len(lines); n > 0 && lines[n-1] == "" {
		lines = lines[:n-1]
	}
	total := len(lines)

	startLine := 0
	endLine := total
	endGiven := false

	if v, ok := params["start_line"]; ok {
		if n, err := toInt(v); err == nil && n > 0 {
			startLine = n - 1 // convert 1-indexed to 0-indexed
		}
	}
	if v, ok := params["end_line"]; ok {
		if n, err := toInt(v); err == nil && n > 0 {
			endLine = n // 1-indexed inclusive → 0-indexed exclusive
			endGiven = true
		}
	}

	if startLine < 0 {
		startLine = 0
	}
	if endLine > total {
		endLine = total
	}
	// Without an explicit end, a large file is read in pages. The model is told
	// where the page ends and how to ask for the next one; an explicit range is
	// honoured as asked.
	capped := false
	if !endGiven && endLine-startLine > DefaultReadLines {
		endLine = startLine + DefaultReadLines
		capped = true
	}
	if startLine >= endLine {
		return ToolResult{Success: true, Output: ""}
	}

	// Add line numbers
	var sb strings.Builder
	for i := startLine; i < endLine; i++ {
		sb.WriteString(fmt.Sprintf("%d: %s\n", i+1, lines[i]))
	}
	if capped {
		fmt.Fprintf(&sb, "\n[gocode: file has %d lines; showing %d-%d. Pass start_line=%d to continue, or start_line and end_line for a specific range.]\n",
			total, startLine+1, endLine, endLine+1)
	}
	return ToolResult{Success: true, Output: sb.String()}
}

// DefaultReadLines is how much of a file FileReadTool returns when no end_line
// is given. Two thousand lines of typical source is on the order of 20k
// tokens, already a large share of a turn; whole files beyond that are read
// in pages on request rather than dumped into context unasked.
const DefaultReadLines = 2000

// --- FileEditTool ---

// FileEditTool edits files via exact string replacement.
type FileEditTool struct{}

func (t *FileEditTool) Execute(params map[string]interface{}) ToolResult {
	path, _ := params["path"].(string)
	oldText, _ := params["old_text"].(string)
	// new_text is required by the schema, but an explicit "" is a deliberate
	// deletion. Absent or non-string must not fall through to "" and delete
	// old_text while reporting success.
	newText, ok := params["new_text"].(string)
	if !ok {
		return ToolResult{Success: false, Error: "missing required param: new_text"}
	}

	if path == "" || oldText == "" {
		return ToolResult{Success: false, Error: "missing required params: path, old_text"}
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return ToolResult{Success: false, Error: fmt.Sprintf("reading file: %v", err)}
	}

	content := string(data)
	count := strings.Count(content, oldText)
	if count == 0 {
		return ToolResult{Success: false, Error: "old_text not found in file"}
	}
	if count > 1 {
		return ToolResult{Success: false, Error: fmt.Sprintf("old_text found %d times; must be unique", count)}
	}

	newContent := strings.Replace(content, oldText, newText, 1)
	if err := os.WriteFile(path, []byte(newContent), 0o644); err != nil {
		return ToolResult{Success: false, Error: fmt.Sprintf("writing file: %v", err)}
	}

	FormatFile(path)

	return ToolResult{Success: true, Output: fmt.Sprintf("Edited %s: replaced 1 occurrence", path)}
}

// --- FileWriteTool ---

// FileWriteTool creates or overwrites files.
type FileWriteTool struct{}

func (t *FileWriteTool) Execute(params map[string]interface{}) ToolResult {
	path, _ := params["path"].(string)
	// content is required by the schema, but an explicit "" is a deliberate
	// empty file. Absent or non-string must not fall through to "" and
	// truncate an existing file while reporting success.
	content, ok := params["content"].(string)
	if !ok {
		return ToolResult{Success: false, Error: "missing required param: content"}
	}

	if path == "" {
		return ToolResult{Success: false, Error: "missing required param: path"}
	}

	// Create parent directories
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return ToolResult{Success: false, Error: fmt.Sprintf("creating directories: %v", err)}
	}

	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return ToolResult{Success: false, Error: fmt.Sprintf("writing file: %v", err)}
	}

	FormatFile(path)

	return ToolResult{Success: true, Output: fmt.Sprintf("Wrote %d bytes to %s", len(content), path)}
}

// --- GlobTool ---

// GlobTool finds files matching a glob pattern.
type GlobTool struct{}

func (t *GlobTool) Execute(params map[string]interface{}) ToolResult {
	pattern, _ := params["pattern"].(string)
	if pattern == "" {
		return ToolResult{Success: false, Error: "missing required param: pattern"}
	}

	basePath, _ := params["path"].(string)
	if basePath == "" {
		basePath = "."
	}
	// A malformed pattern is a caller error, not an empty result: without
	// this check the walk swallows ErrBadPattern per file and reports
	// "No files matched" for a pattern that could never match anything.
	if err := validateGlobPattern(pattern); err != nil {
		return ToolResult{Success: false, Error: fmt.Sprintf("invalid pattern %q: %v", pattern, err)}
	}

	var matches []string
	err := filepath.WalkDir(basePath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // skip errors
		}
		if d.IsDir() {
			// Skip hidden directories
			if strings.HasPrefix(d.Name(), ".") && path != basePath {
				return filepath.SkipDir
			}
			return nil
		}
		rel, err := filepath.Rel(basePath, path)
		if err != nil {
			rel = d.Name()
		}
		matched, err := matchGlob(pattern, rel, d.Name())
		if err != nil {
			return nil
		}
		if matched {
			matches = append(matches, path)
		}
		return nil
	})
	if err != nil {
		return ToolResult{Success: false, Error: fmt.Sprintf("walking directory: %v", err)}
	}

	if len(matches) == 0 {
		return ToolResult{Success: true, Output: "No files matched the pattern."}
	}

	// Cap output
	output := strings.Join(matches, "\n")
	if len(matches) > 200 {
		output = strings.Join(matches[:200], "\n")
		output += fmt.Sprintf("\n... and %d more files", len(matches)-200)
	}
	return ToolResult{Success: true, Output: output}
}

// matchGlob reports whether a walked file matches a GlobTool pattern.
// A pattern with no slash (for example "*.go") is matched against the
// file's base name, so it still finds files at any depth. A pattern that
// includes a slash, including the documented "**/*.go" and "src/**/*.ts",
// is matched against the slash-separated path relative to the search root.
// "**" matches zero or more directories.
// validateGlobPattern reports whether every slash-separated segment of a
// GlobTool pattern is a well-formed filepath.Match pattern ("**" segments
// are the doublestar wildcard and always well-formed).
func validateGlobPattern(pattern string) error {
	for _, segment := range strings.Split(filepath.ToSlash(pattern), "/") {
		if segment == "**" {
			continue
		}
		if _, err := filepath.Match(segment, ""); err != nil {
			return err
		}
	}
	return nil
}

func matchGlob(pattern, rel, name string) (bool, error) {
	pattern = filepath.ToSlash(pattern)
	if !strings.Contains(pattern, "/") {
		return filepath.Match(pattern, name)
	}
	return matchPathGlob(pattern, filepath.ToSlash(rel))
}

func matchPathGlob(pattern, rel string) (bool, error) {
	return matchPathGlobParts(strings.Split(pattern, "/"), strings.Split(rel, "/"))
}

func matchPathGlobParts(pat, name []string) (bool, error) {
	for {
		if len(pat) == 0 {
			return len(name) == 0, nil
		}
		if pat[0] == "**" {
			if len(pat) == 1 {
				return true, nil
			}
			for i := 0; i <= len(name); i++ {
				ok, err := matchPathGlobParts(pat[1:], name[i:])
				if err != nil || ok {
					return ok, err
				}
			}
			return false, nil
		}
		if len(name) == 0 {
			return false, nil
		}
		ok, err := filepath.Match(pat[0], name[0])
		if err != nil || !ok {
			return ok, err
		}
		pat = pat[1:]
		name = name[1:]
	}
}

// --- GrepTool ---

// GrepTool searches file contents for a pattern.
type GrepTool struct{}

func (t *GrepTool) Execute(params map[string]interface{}) ToolResult {
	pattern, _ := params["pattern"].(string)
	if pattern == "" {
		return ToolResult{Success: false, Error: "missing required param: pattern"}
	}

	searchPath, _ := params["path"].(string)
	if searchPath == "" {
		searchPath = "."
	}

	include, _ := params["include"].(string)
	if include != "" {
		if _, err := filepath.Match(include, ""); err != nil {
			return ToolResult{Success: false, Error: fmt.Sprintf("invalid include pattern %q: %v", include, err)}
		}
	}
	patternLower := strings.ToLower(pattern)

	var results []string
	maxResults := 100

	err := filepath.WalkDir(searchPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			if d != nil && d.IsDir() && strings.HasPrefix(d.Name(), ".") && path != searchPath {
				return filepath.SkipDir
			}
			return nil
		}
		if len(results) >= maxResults {
			return filepath.SkipAll
		}

		// Apply include filter
		if include != "" {
			matched, _ := filepath.Match(include, d.Name())
			if !matched {
				return nil
			}
		}

		// Skip binary-ish files
		info, _ := d.Info()
		if info != nil && info.Size() > 1024*1024 { // skip files > 1MB
			return nil
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}

		lines := strings.Split(string(data), "\n")
		for i, line := range lines {
			if len(results) >= maxResults {
				break
			}
			if strings.Contains(strings.ToLower(line), patternLower) {
				results = append(results, fmt.Sprintf("%s:%d: %s", path, i+1, strings.TrimSpace(line)))
			}
		}
		return nil
	})
	if err != nil {
		return ToolResult{Success: false, Error: fmt.Sprintf("searching: %v", err)}
	}

	if len(results) == 0 {
		return ToolResult{Success: true, Output: "No matches found."}
	}

	output := strings.Join(results, "\n")
	if len(results) >= maxResults {
		output += fmt.Sprintf("\n... (showing first %d results)", maxResults)
	}
	return ToolResult{Success: true, Output: output}
}

// --- ListDirectoryTool ---

// ListDirectoryTool lists directory contents.
type ListDirectoryTool struct{}

func (t *ListDirectoryTool) Execute(params map[string]interface{}) ToolResult {
	path, _ := params["path"].(string)
	if path == "" {
		path = "."
	}

	recursive := false
	if v, ok := params["recursive"]; ok {
		switch rv := v.(type) {
		case bool:
			recursive = rv
		case string:
			recursive = rv == "true"
		}
	}

	if recursive {
		return t.listRecursive(path)
	}
	return t.listFlat(path)
}

func (t *ListDirectoryTool) listFlat(path string) ToolResult {
	entries, err := os.ReadDir(path)
	if err != nil {
		return ToolResult{Success: false, Error: fmt.Sprintf("reading directory: %v", err)}
	}

	var sb strings.Builder
	for _, entry := range entries {
		info, _ := entry.Info()
		if entry.IsDir() {
			sb.WriteString(fmt.Sprintf("[DIR]  %s/\n", entry.Name()))
		} else if info != nil {
			sb.WriteString(fmt.Sprintf("[FILE] %s (%d bytes)\n", entry.Name(), info.Size()))
		} else {
			sb.WriteString(fmt.Sprintf("[FILE] %s\n", entry.Name()))
		}
	}
	if sb.Len() == 0 {
		return ToolResult{Success: true, Output: "Directory is empty."}
	}
	return ToolResult{Success: true, Output: sb.String()}
}

func (t *ListDirectoryTool) listRecursive(basePath string) ToolResult {
	var sb strings.Builder
	count := 0
	maxEntries := 500

	err := filepath.WalkDir(basePath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if count >= maxEntries {
			return filepath.SkipAll
		}
		// Skip hidden directories (except root)
		if d.IsDir() && strings.HasPrefix(d.Name(), ".") && path != basePath {
			return filepath.SkipDir
		}

		rel, _ := filepath.Rel(basePath, path)
		if rel == "." {
			return nil
		}

		if d.IsDir() {
			sb.WriteString(fmt.Sprintf("[DIR]  %s/\n", rel))
		} else {
			info, _ := d.Info()
			if info != nil {
				sb.WriteString(fmt.Sprintf("[FILE] %s (%d bytes)\n", rel, info.Size()))
			} else {
				sb.WriteString(fmt.Sprintf("[FILE] %s\n", rel))
			}
		}
		count++
		return nil
	})
	if err != nil {
		return ToolResult{Success: false, Error: fmt.Sprintf("walking directory: %v", err)}
	}
	if count >= maxEntries {
		sb.WriteString(fmt.Sprintf("\n... truncated (showing first %d entries)\n", maxEntries))
	}
	if sb.Len() == 0 {
		return ToolResult{Success: true, Output: "Directory is empty."}
	}
	return ToolResult{Success: true, Output: sb.String()}
}

// --- WebFetchTool ---

// WebFetchTool fetches a URL and returns the body text.
type WebFetchTool struct{}

func (t *WebFetchTool) Execute(params map[string]interface{}) ToolResult {
	url, _ := params["url"].(string)
	if url == "" {
		return ToolResult{Success: false, Error: "missing required param: url"}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return ToolResult{Success: false, Error: fmt.Sprintf("creating request: %v", err)}
	}
	req.Header.Set("User-Agent", "gocode/1.0")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return ToolResult{Success: false, Error: fmt.Sprintf("fetching URL: %v", err)}
	}
	defer resp.Body.Close()
	// Read until EOF or the cap: a single Read may return only the first
	// chunk the server flushed, truncating pages well under the cap.
	body, err := io.ReadAll(io.LimitReader(resp.Body, 10240)) // 10KB max
	if err != nil {
		return ToolResult{Success: false, Error: fmt.Sprintf("reading response body: %v", err)}
	}
	return ToolResult{Success: true, Output: string(body)}
}

// --- WebSearchTool ---

// WebSearchTool searches Wikipedia, GitHub, and Reddit in parallel. No API key required.
type WebSearchTool struct{}

func (t *WebSearchTool) Execute(params map[string]interface{}) ToolResult {
	query, _ := params["query"].(string)
	if query == "" {
		return ToolResult{Success: false, Error: "missing required param: query. You MUST provide a search query string. Example: {\"query\": \"president of Indonesia 2024\"}"}
	}

	encodedQuery := strings.ReplaceAll(query, " ", "+")
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()

	type sourceResult struct {
		name    string
		content string
		err     error
	}

	ch := make(chan sourceResult, 5)

	// Wikipedia search + summary
	go func() {
		content, err := searchWikipedia(ctx, encodedQuery)
		ch <- sourceResult{"Wikipedia", content, err}
	}()

	// GitHub search
	go func() {
		content, err := searchGitHub(ctx, encodedQuery)
		ch <- sourceResult{"GitHub", content, err}
	}()

	// Reddit search
	go func() {
		content, err := searchReddit(ctx, encodedQuery)
		ch <- sourceResult{"Reddit", content, err}
	}()

	// Hacker News search
	go func() {
		content, err := searchHackerNews(ctx, encodedQuery)
		ch <- sourceResult{"Hacker News", content, err}
	}()

	// StackExchange search
	go func() {
		content, err := searchStackExchange(ctx, encodedQuery)
		ch <- sourceResult{"StackOverflow", content, err}
	}()

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Search results for: %s\n\n", query))

	for i := 0; i < 5; i++ {
		r := <-ch
		if r.err == nil && r.content != "" {
			sb.WriteString(fmt.Sprintf("--- %s ---\n%s\n\n", r.name, r.content))
		}
	}

	result := sb.String()
	if len(result) < 50 {
		return ToolResult{Success: true, Output: fmt.Sprintf("No results found for %q across Wikipedia, GitHub, Reddit, Hacker News, and StackOverflow.", query)}
	}
	return ToolResult{Success: true, Output: result}
}

func searchWikipedia(ctx context.Context, query string) (string, error) {
	searchURL := fmt.Sprintf("https://en.wikipedia.org/w/api.php?action=query&list=search&srsearch=%s&format=json&srlimit=5", query)
	req, err := http.NewRequestWithContext(ctx, "GET", searchURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "gocode/1.0 (https://github.com/AlleyBo55/gocode)")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body := make([]byte, 32768)
	n, _ := resp.Body.Read(body)

	var sr struct {
		Query struct {
			Search []struct {
				Title   string `json:"title"`
				Snippet string `json:"snippet"`
			} `json:"search"`
		} `json:"query"`
	}
	if err := json.Unmarshal(body[:n], &sr); err != nil || len(sr.Query.Search) == 0 {
		return "", fmt.Errorf("no results")
	}

	var result strings.Builder

	// Get summaries + infobox data for top 2 results
	limit := 2
	if len(sr.Query.Search) < limit {
		limit = len(sr.Query.Search)
	}
	// Also try the base article title (e.g. "List of presidents of X" → also try "President of X")
	titlesToFetch := make([]string, 0, limit+2)
	for i := 0; i < limit; i++ {
		titlesToFetch = append(titlesToFetch, sr.Query.Search[i].Title)
	}
	// Derive related titles: strip "List of" prefix, strip year suffixes
	for _, t := range sr.Query.Search {
		if strings.HasPrefix(t.Title, "List of ") {
			base := strings.TrimPrefix(t.Title, "List of ")
			// "presidents of Indonesia" → "President of Indonesia"
			if strings.HasPrefix(base, "presidents") {
				base = "President" + strings.TrimPrefix(base, "presidents")
			}
			if strings.HasPrefix(base, "vice presidents") {
				base = "Vice President" + strings.TrimPrefix(base, "vice presidents")
			}
			titlesToFetch = append(titlesToFetch, base)
		}
	}

	for _, rawTitle := range titlesToFetch {
		title := strings.ReplaceAll(rawTitle, " ", "_")

		// Get page summary
		sumURL := fmt.Sprintf("https://en.wikipedia.org/api/rest_v1/page/summary/%s", title)
		sumReq, _ := http.NewRequestWithContext(ctx, "GET", sumURL, nil)
		sumReq.Header.Set("User-Agent", "gocode/1.0 (https://github.com/AlleyBo55/gocode)")
		if sumResp, err := http.DefaultClient.Do(sumReq); err == nil {
			sumBody := make([]byte, 32768)
			sn, _ := sumResp.Body.Read(sumBody)
			sumResp.Body.Close()
			var summary struct {
				Title   string `json:"title"`
				Extract string `json:"extract"`
			}
			if json.Unmarshal(sumBody[:sn], &summary) == nil && summary.Extract != "" {
				result.WriteString(fmt.Sprintf("%s\n%s\nhttps://en.wikipedia.org/wiki/%s\n", summary.Title, summary.Extract, title))
			}
		}

		// Also get infobox data from raw wikitext (has current incumbent, dates, etc.)
		infobox := fetchWikiInfobox(ctx, title)
		if infobox != "" {
			result.WriteString(fmt.Sprintf("Infobox data: %s\n", infobox))
		}
	}

	// Include search snippets
	for _, r := range sr.Query.Search {
		snippet := stripHTML(r.Snippet)
		if snippet != "" {
			result.WriteString(fmt.Sprintf("- %s: %s\n", r.Title, snippet))
		}
	}

	if result.Len() == 0 {
		return "", fmt.Errorf("no results")
	}
	return result.String(), nil
}

// fetchWikiInfobox extracts key-value pairs from a Wikipedia article's infobox.
// This gets dynamic data like current incumbent, population, dates, etc.
func fetchWikiInfobox(ctx context.Context, title string) string {
	url := fmt.Sprintf("https://en.wikipedia.org/w/api.php?action=query&titles=%s&prop=revisions&rvprop=content&rvsection=0&rvslots=main&format=json", title)
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return ""
	}
	req.Header.Set("User-Agent", "gocode/1.0 (https://github.com/AlleyBo55/gocode)")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()

	body := make([]byte, 65536)
	n, _ := resp.Body.Read(body)

	var wr struct {
		Query struct {
			Pages map[string]struct {
				Revisions []struct {
					Slots struct {
						Main struct {
							Content string `json:"*"`
						} `json:"main"`
					} `json:"slots"`
				} `json:"revisions"`
			} `json:"pages"`
		} `json:"query"`
	}
	if json.Unmarshal(body[:n], &wr) != nil {
		return ""
	}

	// Extract useful infobox fields
	var parts []string
	interestingFields := []string{
		"incumbent", "officeholder", "leader_name", "leader_title",
		"incumbentsince", "president", "vice_president", "vicepresident",
		"capital", "population_estimate", "area_km2", "gdp_nominal",
		"established", "founded", "winner", "champion", "gold",
	}

	for _, page := range wr.Query.Pages {
		if len(page.Revisions) == 0 {
			continue
		}
		content := page.Revisions[0].Slots.Main.Content
		for _, field := range interestingFields {
			// Match patterns like: | incumbent = [[Prabowo Subianto]]
			patterns := []string{
				fmt.Sprintf(`(?i)\|\s*%s\s*=\s*\[\[(.*?)\]\]`, field),
				fmt.Sprintf(`(?i)\|\s*%s\s*=\s*([^\n|]+)`, field),
			}
			for _, pat := range patterns {
				re := regexp.MustCompile(pat)
				if m := re.FindStringSubmatch(content); len(m) > 1 {
					val := strings.TrimSpace(m[1])
					// Clean up wiki markup
					val = strings.ReplaceAll(val, "[[", "")
					val = strings.ReplaceAll(val, "]]", "")
					val = strings.ReplaceAll(val, "{{", "")
					val = strings.ReplaceAll(val, "}}", "")
					if val != "" && len(val) < 200 {
						parts = append(parts, fmt.Sprintf("%s: %s", field, val))
					}
					break
				}
			}
		}
	}

	return strings.Join(parts, "; ")
}

func searchGitHub(ctx context.Context, query string) (string, error) {
	url := fmt.Sprintf("https://api.github.com/search/repositories?q=%s&per_page=5&sort=stars", query)
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "application/vnd.github.v3+json")
	req.Header.Set("User-Agent", "gocode/1.0")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body := make([]byte, 32768)
	n, _ := resp.Body.Read(body)

	var gr struct {
		TotalCount int `json:"total_count"`
		Items      []struct {
			FullName    string `json:"full_name"`
			Description string `json:"description"`
			Stars       int    `json:"stargazers_count"`
			HTMLURL     string `json:"html_url"`
			Language    string `json:"language"`
		} `json:"items"`
	}
	if err := json.Unmarshal(body[:n], &gr); err != nil || len(gr.Items) == 0 {
		return "", fmt.Errorf("no results")
	}

	var sb strings.Builder
	for _, item := range gr.Items {
		// Truncate by rune, not byte: descriptions are arbitrary text.
		desc := textutil.Truncate(item.Description, 120)
		lang := ""
		if item.Language != "" {
			lang = fmt.Sprintf(" [%s]", item.Language)
		}
		sb.WriteString(fmt.Sprintf("⭐ %d  %s%s\n  %s\n  %s\n", item.Stars, item.FullName, lang, desc, item.HTMLURL))
	}
	return sb.String(), nil
}

func searchReddit(ctx context.Context, query string) (string, error) {
	url := fmt.Sprintf("https://www.reddit.com/search.json?q=%s&limit=5&sort=relevance", query)
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "gocode/1.0 (https://github.com/AlleyBo55/gocode)")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body := make([]byte, 32768)
	n, _ := resp.Body.Read(body)

	var rr struct {
		Data struct {
			Children []struct {
				Data struct {
					Title     string  `json:"title"`
					Subreddit string  `json:"subreddit_name_prefixed"`
					Score     int     `json:"score"`
					URL       string  `json:"url"`
					Selftext  string  `json:"selftext"`
					NumComments int   `json:"num_comments"`
				} `json:"data"`
			} `json:"children"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body[:n], &rr); err != nil || len(rr.Data.Children) == 0 {
		return "", fmt.Errorf("no results")
	}

	var sb strings.Builder
	for _, child := range rr.Data.Children {
		d := child.Data
		// Truncate by rune, not byte: post bodies are arbitrary text.
		selftext := textutil.Truncate(d.Selftext, 150)
									sb.WriteString(fmt.Sprintf("↑%d 💬%d  %s  %s\n", d.Score, d.NumComments, d.Subreddit, d.Title))
		if selftext != "" {
			sb.WriteString(fmt.Sprintf("  %s\n", selftext))
		}
		sb.WriteString(fmt.Sprintf("  %s\n", d.URL))
	}
	return sb.String(), nil
}

func searchHackerNews(ctx context.Context, query string) (string, error) {
	url := fmt.Sprintf("https://hn.algolia.com/api/v1/search?query=%s&tags=story&hitsPerPage=5", query)
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "gocode/1.0")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body := make([]byte, 32768)
	n, _ := resp.Body.Read(body)

	var hn struct {
		Hits []struct {
			Title    string `json:"title"`
			URL      string `json:"url"`
			Points   int    `json:"points"`
			NumComments int `json:"num_comments"`
			ObjectID string `json:"objectID"`
		} `json:"hits"`
	}
	if err := json.Unmarshal(body[:n], &hn); err != nil || len(hn.Hits) == 0 {
		return "", fmt.Errorf("no results")
	}

	var sb strings.Builder
	for _, h := range hn.Hits {
		link := h.URL
		if link == "" {
			link = fmt.Sprintf("https://news.ycombinator.com/item?id=%s", h.ObjectID)
		}
		sb.WriteString(fmt.Sprintf("▲%d 💬%d  %s\n  %s\n", h.Points, h.NumComments, h.Title, link))
	}
	return sb.String(), nil
}

func searchStackExchange(ctx context.Context, query string) (string, error) {
	url := fmt.Sprintf("https://api.stackexchange.com/2.3/search/advanced?order=desc&sort=relevance&q=%s&site=stackoverflow&pagesize=5&filter=default", query)
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "gocode/1.0")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body := make([]byte, 32768)
	n, _ := resp.Body.Read(body)

	var se struct {
		Items []struct {
			Title string `json:"title"`
			Link  string `json:"link"`
			Score int    `json:"score"`
			AnswerCount int `json:"answer_count"`
			IsAnswered bool `json:"is_answered"`
		} `json:"items"`
	}
	if err := json.Unmarshal(body[:n], &se); err != nil || len(se.Items) == 0 {
		return "", fmt.Errorf("no results")
	}

	var sb strings.Builder
	for _, item := range se.Items {
		answered := "○"
		if item.IsAnswered {
			answered = "✓"
		}
		title := stripHTML(item.Title)
		sb.WriteString(fmt.Sprintf("%s ↑%d  %s\n  %s\n", answered, item.Score, title, item.Link))
	}
	return sb.String(), nil
}

// stripHTML removes HTML tags from a string.
func stripHTML(s string) string {
	for strings.Contains(s, "<") {
		start := strings.Index(s, "<")
		end := strings.Index(s, ">")
		if end > start {
			s = s[:start] + s[end+1:]
		} else {
			break
		}
	}
	return s
}

// --- helpers ---

func toInt(v interface{}) (int, error) {
	switch n := v.(type) {
	case float64:
		return int(n), nil
	case int:
		return n, nil
	case json.Number:
		i, err := n.Int64()
		return int(i), err
	case string:
		return strconv.Atoi(n)
	}
	return 0, fmt.Errorf("cannot convert %T to int", v)
}

// FormatFile runs the appropriate code formatter for the given file path.
// It is best-effort: if the formatter binary is not found, it silently skips.
func FormatFile(path string) {
	ext := strings.ToLower(filepath.Ext(path))
	var cmd *exec.Cmd
	switch ext {
	case ".go":
		if p, err := exec.LookPath("goimports"); err == nil {
			cmd = exec.Command(p, "-w", path)
		} else if p, err := exec.LookPath("gofmt"); err == nil {
			cmd = exec.Command(p, "-w", path)
		}
	case ".js", ".ts", ".jsx", ".tsx":
		if p, err := exec.LookPath("prettier"); err == nil {
			cmd = exec.Command(p, "--write", path)
		}
	case ".py":
		if p, err := exec.LookPath("black"); err == nil {
			cmd = exec.Command(p, path)
		}
	case ".rs":
		if p, err := exec.LookPath("rustfmt"); err == nil {
			cmd = exec.Command(p, path)
		}
	}
	if cmd != nil {
		_ = cmd.Run()
	}
}
