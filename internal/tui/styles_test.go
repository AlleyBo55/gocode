package tui

import (
	"testing"

	"github.com/charmbracelet/lipgloss"
)

// wantStyle pins one style's derived view under the default palette.
type wantStyle struct {
	fg, bg     string // 256-color codes; "" means unset
	bold       bool
	italic     bool
	padH, padV int // horizontal / vertical padding per side
}

func checkStyle(t *testing.T, name string, s lipgloss.Style, want wantStyle) {
	t.Helper()
	fg := lipgloss.TerminalColor(lipgloss.NoColor{})
	if want.fg != "" {
		fg = lipgloss.Color(want.fg)
	}
	if got := s.GetForeground(); got != fg {
		t.Errorf("%s foreground = %v, want %v", name, got, fg)
	}
	bg := lipgloss.TerminalColor(lipgloss.NoColor{})
	if want.bg != "" {
		bg = lipgloss.Color(want.bg)
	}
	if got := s.GetBackground(); got != bg {
		t.Errorf("%s background = %v, want %v", name, got, bg)
	}
	if got := s.GetBold(); got != want.bold {
		t.Errorf("%s bold = %v, want %v", name, got, want.bold)
	}
	if got := s.GetItalic(); got != want.italic {
		t.Errorf("%s italic = %v, want %v", name, got, want.italic)
	}
	if got := s.GetHorizontalPadding(); got != 2*want.padH {
		t.Errorf("%s horizontal padding = %d, want %d", name, got, 2*want.padH)
	}
	if got := s.GetVerticalPadding(); got != 2*want.padV {
		t.Errorf("%s vertical padding = %d, want %d", name, got, 2*want.padV)
	}
}

// TestDefaultStyles pins every style rebuildStyles derives from the default
// palette, plus the once-defined styles ApplyTheme does not rebuild.
func TestDefaultStyles(t *testing.T) {
	checkStyle(t, "header", headerStyle, wantStyle{fg: "16", bg: "38", bold: true, padH: 1})
	checkStyle(t, "statusBar", statusBarStyle, wantStyle{fg: "245", bg: "234", padH: 1})
	checkStyle(t, "modeBuild", modeBuildStyle, wantStyle{fg: "16", bg: "38", bold: true, padH: 1})
	checkStyle(t, "modePlan", modePlanStyle, wantStyle{fg: "16", bg: "178", bold: true, padH: 1})
	checkStyle(t, "user", userStyle, wantStyle{fg: "37", bold: true})
	checkStyle(t, "assistant", assistantStyle, wantStyle{fg: "38", bold: true})
	checkStyle(t, "tool", toolStyle, wantStyle{fg: "245"})
	checkStyle(t, "thinking", thinkingStyle, wantStyle{fg: "245", italic: true})
	checkStyle(t, "error", errorStyle, wantStyle{fg: "168"})
	checkStyle(t, "inputPrompt", inputPromptStyle, wantStyle{fg: "37", bold: true})
	checkStyle(t, "input", inputStyle, wantStyle{fg: "255"})
	checkStyle(t, "help", helpStyle, wantStyle{fg: "245"})
	checkStyle(t, "helpKey", helpKeyStyle, wantStyle{fg: "38", bold: true})
	checkStyle(t, "diffAdd", diffAddStyle, wantStyle{fg: "114"})
	checkStyle(t, "diffRemove", diffRemoveStyle, wantStyle{fg: "203"})
	checkStyle(t, "diffHeader", diffHeaderStyle, wantStyle{fg: "38", bold: true})
}

// TestApplyThemeRecolorsThemedStyles checks a non-default theme reaches the
// themed styles through the same rebuild, the fixed styles stay put, and
// re-applying the default theme restores the pinned defaults.
func TestApplyThemeRecolorsThemedStyles(t *testing.T) {
	defer ApplyTheme(BuiltinThemes["golang"])
	ApplyTheme(BuiltinThemes["monokai"])
	checkStyle(t, "header", headerStyle, wantStyle{fg: "16", bg: "208", bold: true, padH: 1})
	checkStyle(t, "statusBar", statusBarStyle, wantStyle{fg: "245", bg: "235", padH: 1})
	checkStyle(t, "user", userStyle, wantStyle{fg: "114", bold: true})
	checkStyle(t, "error", errorStyle, wantStyle{fg: "203"})
	checkStyle(t, "input", inputStyle, wantStyle{fg: "255"})
	// Not themed: fixed amber plan badge and diff colors.
	checkStyle(t, "modePlan", modePlanStyle, wantStyle{fg: "16", bg: "178", bold: true, padH: 1})
	checkStyle(t, "diffAdd", diffAddStyle, wantStyle{fg: "114"})
	checkStyle(t, "diffRemove", diffRemoveStyle, wantStyle{fg: "203"})

	ApplyTheme(BuiltinThemes["golang"])
	checkStyle(t, "header", headerStyle, wantStyle{fg: "16", bg: "38", bold: true, padH: 1})
	checkStyle(t, "assistant", assistantStyle, wantStyle{fg: "38", bold: true})
}
