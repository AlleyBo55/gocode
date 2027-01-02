package repl

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// RenderToolOutput is what the operator actually reads after a tool call. Its
// previews are capped at 80 runes per line and 200 runes for an error, so
// non-ASCII output must still come out as valid text at the full budget.
func TestRenderToolOutputKeepsMultibytePreviewValid(t *testing.T) {
	line := strings.Repeat("中文输出", 40) // 160 characters, 480 bytes
	got := RenderToolOutput("Bash", line, false)

	if !utf8.ValidString(got) {
		t.Fatalf("RenderToolOutput returned invalid UTF-8: %q", got)
	}
	if strings.ContainsRune(got, utf8.RuneError) {
		t.Fatalf("RenderToolOutput contains U+FFFD: %q", got)
	}

	// The 80-rune budget must survive: the old byte slice kept only 26 of them.
	want := strings.Repeat("中文输出", 19) + "中" + "..."
	if !strings.Contains(got, want) {
		t.Fatalf("RenderToolOutput did not keep the 80-rune preview\n got: %q\nwant to contain: %q", got, want)
	}
}

func TestRenderToolOutputKeepsErrorPreviewValid(t *testing.T) {
	msg := strings.Repeat("命令失败：找不到文件。", 30)
	got := RenderToolOutput("Read", msg, true)

	if !utf8.ValidString(got) {
		t.Fatalf("RenderToolOutput returned invalid UTF-8: %q", got)
	}
	if strings.ContainsRune(got, utf8.RuneError) {
		t.Fatalf("RenderToolOutput contains U+FFFD: %q", got)
	}
	if !strings.Contains(got, "...") {
		t.Fatalf("RenderToolOutput did not mark the cut: %q", got)
	}
}

// A model reply can contain a short line that merely starts with a digit,
// such as a version fragment "1.5" or "10.". RenderMarkdown is called on
// every assistant text block, so such a line must render as a paragraph
// instead of panicking, and a real numbered item with three digits must
// still be recognised as a list item.
func TestRenderMarkdownShortDigitLineDoesNotPanic(t *testing.T) {
	for _, line := range []string{"1.5", "10.", "9x"} {
		got := RenderMarkdown(line)
		if !strings.Contains(got, line) {
			t.Fatalf("RenderMarkdown(%q) = %q, want the line preserved", line, got)
		}
	}
}

func TestRenderMarkdownThreeDigitNumberedItem(t *testing.T) {
	got := RenderMarkdown("123. ship it")
	if !strings.Contains(got, "123.") || !strings.Contains(got, "ship it") {
		t.Fatalf("RenderMarkdown three-digit item = %q", got)
	}
	// List rendering puts the number in colour; a plain paragraph would
	// contain the untouched "123. ship it" text.
	if strings.Contains(got, "123. ship it") {
		t.Fatalf("RenderMarkdown left three-digit item as a paragraph: %q", got)
	}
}
