package history

import "github.com/AlleyBo55/gocode/internal/report"

// HistoryEvent represents a single session history event.
type HistoryEvent struct {
	Title  string `json:"title"`
	Detail string `json:"detail"`
}

// HistoryLog is an ordered collection of history events.
type HistoryLog struct {
	Events []HistoryEvent `json:"events"`
}

// Append adds a new event to the history log.
func (h *HistoryLog) Append(title, detail string) {
	h.Events = append(h.Events, HistoryEvent{Title: title, Detail: detail})
}

// Render returns a Markdown-formatted timeline of all events.
func (h *HistoryLog) Render() string {
	b := report.New().Title("Session History")
	for _, e := range h.Events {
		b.Bulletf("%s: %s", e.Title, e.Detail)
	}
	return b.String()
}
