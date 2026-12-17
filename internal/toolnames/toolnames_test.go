package toolnames

import "testing"

// Every name constant must appear in the catalog exactly once, and the
// catalog must contain nothing else: registration sites use the constants,
// classification sites use the catalog, so a name in only one of the two
// would execute without being classified, or be classified without
// existing (the old skill list's "webtool"/"mcptool" failure).
func TestCatalogCoversEveryConstantOnce(t *testing.T) {
	constants := []string{
		Bash, FileRead, FileEdit, FileWrite, Glob, Grep, ListDirectory,
		WebFetch, WebSearch, NotebookEdit,
		TaskCreate, TaskGet, TaskList, TaskOutput, TaskStop, TaskUpdate,
		LSPRename, LSPGotoDefinition, LSPFindReferences, LSPDiagnostics,
		AstGrep, ScheduleCron,
		SendAgentMessage, ListAgents,
		OrchestratorDelegate, OrchestratorDelegateBG,
		TmuxCreate, TmuxSend, TmuxRead, TmuxKill,
		EnterWorktree, ExitWorktree,
	}
	if len(constants) != 32 {
		t.Fatalf("constants = %d, want 32", len(constants))
	}
	seen := map[string]int{}
	for _, tool := range Catalog() {
		seen[tool.Name]++
	}
	if len(seen) != len(constants) {
		t.Fatalf("catalog has %d distinct names, want %d", len(seen), len(constants))
	}
	for _, name := range constants {
		if seen[name] != 1 {
			t.Errorf("catalog contains %q %d times, want 1", name, seen[name])
		}
		if tool, ok := Lookup(name); !ok || tool.Name != name {
			t.Errorf("Lookup(%q) = %+v, %v", name, tool, ok)
		}
	}
}

func TestCatalogCopyIsolation(t *testing.T) {
	got := Catalog()
	got[0].Name = "mutated"
	got[0].PlanReadOnly = true
	if Catalog()[0].Name == "mutated" || IsPlanReadOnly(Bash) {
		t.Fatal("mutating the returned catalog changed the catalog")
	}
}

// The classification sets pin the lists the call sites used to spell out:
// the plan-mode allowlist, the simple-mode set, the write tools and the
// truncation hints. Positive controls first, then the near misses that
// must stay out (lsp_rename writes, ast_grep can rewrite, delegation and
// swarm tools spawn agents).
func TestClassifications(t *testing.T) {
	plan := []string{
		FileRead, Glob, Grep, ListDirectory, WebFetch, WebSearch,
		LSPDiagnostics, LSPFindReferences, LSPGotoDefinition,
	}
	for _, name := range plan {
		if !IsPlanReadOnly(name) {
			t.Errorf("IsPlanReadOnly(%q) = false, want true", name)
		}
	}
	for _, name := range []string{
		Bash, FileEdit, FileWrite, NotebookEdit, LSPRename, AstGrep,
		ScheduleCron, SendAgentMessage, ListAgents,
		OrchestratorDelegate, OrchestratorDelegateBG,
		TmuxCreate, EnterWorktree, TaskCreate,
	} {
		if IsPlanReadOnly(name) {
			t.Errorf("IsPlanReadOnly(%q) = true, want false", name)
		}
	}

	for _, name := range []string{Bash, FileRead, FileEdit} {
		if !IsSimple(name) {
			t.Errorf("IsSimple(%q) = false, want true", name)
		}
	}
	for _, name := range []string{FileWrite, Glob, Grep, WebFetch, AstGrep} {
		if IsSimple(name) {
			t.Errorf("IsSimple(%q) = true, want false", name)
		}
	}

	for _, name := range []string{FileWrite, FileEdit, NotebookEdit} {
		if !IsWriteFile(name) {
			t.Errorf("IsWriteFile(%q) = false, want true", name)
		}
	}
	for _, name := range []string{Bash, FileRead, LSPRename, AstGrep} {
		if IsWriteFile(name) {
			t.Errorf("IsWriteFile(%q) = true, want false", name)
		}
	}

	hints := map[string]string{
		Bash:     "Narrow the command (grep, head, tail, --quiet), or redirect output to a file and read the part you need.",
		FileRead: "Use start_line and end_line to read a specific range.",
		Grep:     "Use a more specific pattern or an include filter.",
		Glob:     "Use a narrower pattern or path.",
		WebFetch: "Fetch a more specific URL.",
	}
	for name, want := range hints {
		if got := TruncationHint(name); got != want {
			t.Errorf("TruncationHint(%q) = %q, want %q", name, got, want)
		}
	}
	for _, name := range []string{FileEdit, FileWrite, ListDirectory, WebSearch, NotebookEdit} {
		if got := TruncationHint(name); got != "" {
			t.Errorf("TruncationHint(%q) = %q, want empty", name, got)
		}
	}
}

// Matching is case-insensitive at every site, like the executor registry:
// "FileWriteTool" executes, so it is a write tool, and "BashTool" is the
// simple-mode bash tool but still blocked in plan mode. Names no registry
// contains — including the "webtool"/"mcptool" the skill list used to
// grant — classify as nothing.
func TestCaseInsensitiveAndUnknown(t *testing.T) {
	if !IsWriteFile("FileWriteTool") || !IsWriteFile("FILEEDITTOOL") {
		t.Error("write-tool matching must be case-insensitive")
	}
	if !IsSimple("BashTool") || IsPlanReadOnly("BashTool") {
		t.Error("BashTool must be simple-mode but not plan-read-only")
	}
	if !IsPlanReadOnly("FileReadTool") || !IsPlanReadOnly("LSP_DIAGNOSTICS") {
		t.Error("plan-mode matching must be case-insensitive")
	}
	if TruncationHint("BashTool") == "" {
		t.Error("truncation hint matching must be case-insensitive")
	}
	for _, name := range []string{"webtool", "mcptool", "", "mcp__server__tool", "unknowntool"} {
		if _, ok := Lookup(name); ok {
			t.Errorf("Lookup(%q) ok = true, want false", name)
		}
		if IsPlanReadOnly(name) || IsSimple(name) || IsWriteFile(name) || TruncationHint(name) != "" {
			t.Errorf("%q must not classify as any built-in tool", name)
		}
	}
}
