package queryengine

import (
	"reflect"
	"testing"

	"github.com/AlleyBo55/gocode/internal/models"
	"github.com/AlleyBo55/gocode/internal/session"
)

func TestSubmitMessageCompleted(t *testing.T) {
	qe := FromWorkspace(NewDefaultConfig(), nil)
	denied := []models.PermissionDenial{{ToolName: "bash", Reason: "no"}}
	got := qe.SubmitMessage("hello world", []string{"help"}, []string{"read"}, denied)
	want := TurnResult{
		Prompt:            "hello world",
		Output:            "Processed: hello world | Commands: help | Tools: read",
		MatchedCommands:   []string{"help"},
		MatchedTools:      []string{"read"},
		PermissionDenials: denied,
		Usage:             models.UsageSummary{InputTokens: 2, OutputTokens: 9},
		StopReason:        "completed",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("SubmitMessage = %+v, want %+v", got, want)
	}
	if len(qe.Messages) != 2 || qe.Messages[0] != "hello world" || qe.Messages[1] != want.Output {
		t.Fatalf("Messages = %v", qe.Messages)
	}
	if len(qe.PermissionDenials) != 1 || qe.turnCount != 1 {
		t.Fatalf("denials=%v turnCount=%d", qe.PermissionDenials, qe.turnCount)
	}
}

func TestSubmitMessageMaxTurns(t *testing.T) {
	config := NewDefaultConfig()
	config.MaxTurns = 1
	qe := FromWorkspace(config, nil)
	first := qe.SubmitMessage("hi", nil, nil, nil)
	got := qe.SubmitMessage("again", []string{"x"}, nil, nil)
	if got.StopReason != "max_turns_reached" || got.Output != "Maximum turns reached." {
		t.Fatalf("got %+v", got)
	}
	if got.Prompt != "again" || !reflect.DeepEqual(got.MatchedCommands, []string{"x"}) {
		t.Fatalf("got %+v", got)
	}
	if got.Usage != first.Usage {
		t.Fatalf("usage changed past max turns: %+v vs %+v", got.Usage, first.Usage)
	}
	if len(qe.Messages) != 2 {
		t.Fatalf("Messages = %v", qe.Messages)
	}
}

func TestSubmitMessageMaxBudget(t *testing.T) {
	config := NewDefaultConfig()
	config.MaxBudgetTokens = 1
	qe := FromWorkspace(config, nil)
	got := qe.SubmitMessage("hi there", nil, nil, nil)
	if got.StopReason != "max_budget_reached" {
		t.Fatalf("got %+v", got)
	}
	if got.Output != "Processed: hi there" {
		t.Fatalf("output = %q", got.Output)
	}
	if got.Usage != (models.UsageSummary{InputTokens: 2, OutputTokens: 3}) {
		t.Fatalf("usage = %+v", got.Usage)
	}
}

func TestStreamSubmitMessageEvents(t *testing.T) {
	qe := FromWorkspace(NewDefaultConfig(), nil)
	denied := []models.PermissionDenial{{ToolName: "bash", Reason: "no"}}
	var events []StreamEvent
	for ev := range qe.StreamSubmitMessage("hello world",
		[]string{"help"}, []string{"read"}, denied) {
		events = append(events, ev)
	}
	wantTypes := []string{"message_start", "command_match", "tool_match",
		"permission_denial", "message_delta", "message_stop"}
	if len(events) != len(wantTypes) {
		t.Fatalf("events = %+v", events)
	}
	for i, want := range wantTypes {
		if events[i].Type != want {
			t.Fatalf("event %d type = %q, want %q", i, events[i].Type, want)
		}
	}
	if events[0].Data["prompt"] != "hello world" ||
		events[0].Data["session_id"] != qe.SessionID {
		t.Fatalf("message_start data = %v", events[0].Data)
	}
	if events[1].Data["command"] != "help" || events[2].Data["tool"] != "read" {
		t.Fatalf("match data = %v / %v", events[1].Data, events[2].Data)
	}
	if events[3].Data["tool_name"] != "bash" || events[3].Data["reason"] != "no" {
		t.Fatalf("denial data = %v", events[3].Data)
	}
	if events[4].Data["content"] !=
		"Processed: hello world | Commands: help | Tools: read" {
		t.Fatalf("delta data = %v", events[4].Data)
	}
	if events[5].Data["stop_reason"] != "completed" {
		t.Fatalf("stop data = %v", events[5].Data)
	}
	usage, ok := events[5].Data["usage"].(map[string]interface{})
	if !ok || usage["input_tokens"] != 2 || usage["output_tokens"] != 9 {
		t.Fatalf("stop usage = %v", events[5].Data["usage"])
	}
}

func TestFromWorkspaceDefaults(t *testing.T) {
	store := session.NewSessionStore(t.TempDir())
	qe := FromWorkspace(NewDefaultConfig(), store)
	if qe.SessionID == "" {
		t.Fatal("empty SessionID")
	}
	if qe.Messages == nil || len(qe.Messages) != 0 {
		t.Fatalf("Messages = %v", qe.Messages)
	}
	if qe.PermissionDenials == nil || len(qe.PermissionDenials) != 0 {
		t.Fatalf("PermissionDenials = %v", qe.PermissionDenials)
	}
	if qe.TotalUsage != (models.UsageSummary{}) || qe.turnCount != 0 {
		t.Fatalf("usage=%+v turnCount=%d", qe.TotalUsage, qe.turnCount)
	}
	if qe.Transcript == nil || qe.SessionStore != store {
		t.Fatal("transcript/store not wired")
	}
}

func TestFromSavedSessionRestores(t *testing.T) {
	store := session.NewSessionStore(t.TempDir())
	stored := session.StoredSession{
		SessionID: "s1",
		Messages: []session.Message{
			{Role: "user", Content: "hi"},
			{Role: "assistant", Content: "yo"},
			{Role: "user", Content: "again"},
		},
		InputTokens:  7,
		OutputTokens: 9,
	}
	if _, err := store.Save(stored); err != nil {
		t.Fatal(err)
	}
	qe, err := FromSavedSession("s1", NewDefaultConfig(), store)
	if err != nil {
		t.Fatal(err)
	}
	if qe.SessionID != "s1" ||
		!reflect.DeepEqual(qe.Messages, []string{"hi", "yo", "again"}) {
		t.Fatalf("session=%q messages=%v", qe.SessionID, qe.Messages)
	}
	if qe.TotalUsage != (models.UsageSummary{InputTokens: 7, OutputTokens: 9}) {
		t.Fatalf("usage = %+v", qe.TotalUsage)
	}
	if qe.turnCount != 1 {
		t.Fatalf("turnCount = %d, want 1", qe.turnCount)
	}
	if qe.PermissionDenials == nil || qe.Transcript == nil || qe.SessionStore != store {
		t.Fatal("defaults not wired")
	}
	if _, err := FromSavedSession("missing", NewDefaultConfig(), store); err == nil {
		t.Fatal("expected error for missing session")
	}
}

func TestPersistSessionWithoutStore(t *testing.T) {
	qe := FromWorkspace(NewDefaultConfig(), nil)
	if _, err := qe.PersistSession(); err == nil {
		t.Fatal("expected error without session store")
	}
}
