// Package toolnames is the single catalog of gocode's built-in tool names.
//
// Every built-in tool was previously spelled out as a string literal in each
// place that needed one fact about it: the executor registrations in
// toolimpl and the per-package Register functions, the plan-mode read-only
// allowlist, the simple-mode set, the skill and sub-agent permission lists,
// the default plugin hook patterns, the file-modification tracker and the
// output-truncation hints. The copies had drifted: the skill permission
// list named "webtool" and "mcptool", which no registry has ever contained,
// so skills granted the full set silently got no web tool at all, and the
// file-modification tracker compared names case-sensitively while the
// registry, plan mode and the truncation hints all match case-insensitively,
// so a "FileWriteTool" call executed but was never recorded as a file
// modification.
//
// Registration, classification and permission code now all read from this
// catalog. Adding a built-in tool is one constant and one catalog entry;
// the classifications below then have to be decided in exactly one place.
package toolnames

import "strings"

// Built-in tool names, as registered in the executor registry and as the
// model sees them. Lookup is case-insensitive everywhere, matching
// toolimpl.Registry.Get.
const (
	Bash          = "bashtool"
	FileRead      = "filereadtool"
	FileEdit      = "fileedittool"
	FileWrite     = "filewritetool"
	Glob          = "globtool"
	Grep          = "greptool"
	ListDirectory = "listdirectorytool"
	WebFetch      = "webfetchtool"
	WebSearch     = "websearchtool"
	NotebookEdit  = "notebookedittool"

	TaskCreate = "taskcreatetool"
	TaskGet    = "taskgettool"
	TaskList   = "tasklisttool"
	TaskOutput = "taskoutputtool"
	TaskStop   = "taskstoptool"
	TaskUpdate = "taskupdatetool"

	LSPRename         = "lsp_rename"
	LSPGotoDefinition = "lsp_goto_definition"
	LSPFindReferences = "lsp_find_references"
	LSPDiagnostics    = "lsp_diagnostics"

	AstGrep      = "ast_grep"
	ScheduleCron = "schedule_cron"

	SendAgentMessage = "send_agent_message"
	ListAgents       = "list_agents"

	OrchestratorDelegate   = "orchestrator_delegate"
	OrchestratorDelegateBG = "orchestrator_delegate_bg"

	TmuxCreate = "tmux_create"
	TmuxSend   = "tmux_send"
	TmuxRead   = "tmux_read"
	TmuxKill   = "tmux_kill"

	EnterWorktree = "enterworktree"
	ExitWorktree  = "exitworktree"
)

// Tool is one catalog entry: a built-in tool and the classifications the
// rest of the program used to restate per call site.
type Tool struct {
	Name string
	// PlanReadOnly marks the tools allowed in read-only plan mode.
	// Everything else is blocked there: bash, file edits, MCP tools,
	// sub-agents, tmux, and ast_grep (it rewrites when given a
	// replacement). An allowlist means a tool added later stays blocked
	// until someone decides it is read-only.
	PlanReadOnly bool
	// Simple marks the tools available in simple mode.
	Simple bool
	// WritesFile marks the tools whose calls modify a file on disk, for
	// the structured-output file-modification tracker.
	WritesFile bool
	// TruncationHint tells the model how to get at the part of a
	// truncated tool result it needs. Empty means no specific hint.
	TruncationHint string
}

// catalog lists every built-in tool once. The classifications preserve the
// sets the call sites previously spelled out (plan-mode allowlist,
// simple-mode set, write tools, truncation hints).
var catalog = []Tool{
	{Name: Bash, Simple: true, TruncationHint: "Narrow the command (grep, head, tail, --quiet), or redirect output to a file and read the part you need."},
	{Name: FileRead, PlanReadOnly: true, Simple: true, TruncationHint: "Use start_line and end_line to read a specific range."},
	{Name: FileEdit, Simple: true, WritesFile: true},
	{Name: FileWrite, WritesFile: true},
	{Name: Glob, PlanReadOnly: true, TruncationHint: "Use a narrower pattern or path."},
	{Name: Grep, PlanReadOnly: true, TruncationHint: "Use a more specific pattern or an include filter."},
	{Name: ListDirectory, PlanReadOnly: true},
	{Name: WebFetch, PlanReadOnly: true, TruncationHint: "Fetch a more specific URL."},
	{Name: WebSearch, PlanReadOnly: true},
	{Name: NotebookEdit, WritesFile: true},

	{Name: TaskCreate},
	{Name: TaskGet},
	{Name: TaskList},
	{Name: TaskOutput},
	{Name: TaskStop},
	{Name: TaskUpdate},

	{Name: LSPRename},
	{Name: LSPGotoDefinition, PlanReadOnly: true},
	{Name: LSPFindReferences, PlanReadOnly: true},
	{Name: LSPDiagnostics, PlanReadOnly: true},

	{Name: AstGrep},
	{Name: ScheduleCron},

	{Name: SendAgentMessage},
	{Name: ListAgents},

	{Name: OrchestratorDelegate},
	{Name: OrchestratorDelegateBG},

	{Name: TmuxCreate},
	{Name: TmuxSend},
	{Name: TmuxRead},
	{Name: TmuxKill},

	{Name: EnterWorktree},
	{Name: ExitWorktree},
}

// Catalog returns every built-in tool, in catalog order. The slice is a
// copy; mutating it does not affect the catalog.
func Catalog() []Tool {
	out := make([]Tool, len(catalog))
	copy(out, catalog)
	return out
}

// Lookup returns the catalog entry for name, matched case-insensitively.
// ok is false for names no built-in tool has, including MCP tools and the
// "webtool"/"mcptool" names the skill permission list used to grant.
func Lookup(name string) (Tool, bool) {
	lower := strings.ToLower(name)
	for _, t := range catalog {
		if t.Name == lower {
			return t, true
		}
	}
	return Tool{}, false
}

// IsPlanReadOnly reports whether name may run in read-only plan mode.
func IsPlanReadOnly(name string) bool {
	t, ok := Lookup(name)
	return ok && t.PlanReadOnly
}

// IsSimple reports whether name is available in simple mode.
func IsSimple(name string) bool {
	t, ok := Lookup(name)
	return ok && t.Simple
}

// IsWriteFile reports whether a call to name modifies a file on disk.
// Matching is case-insensitive, like the registry that executes the call:
// a "FileWriteTool" call runs, so it is recorded as a modification too.
func IsWriteFile(name string) bool {
	t, ok := Lookup(name)
	return ok && t.WritesFile
}

// TruncationHint returns the hint shown when name's output is truncated,
// or "" when the tool has no specific hint.
func TruncationHint(name string) string {
	t, ok := Lookup(name)
	if !ok {
		return ""
	}
	return t.TruncationHint
}
