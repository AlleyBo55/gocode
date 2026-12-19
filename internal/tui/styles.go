package tui

import "github.com/charmbracelet/lipgloss"

// Go brand colors
// Primary: #00ADD8 (Go blue) → closest 256-color: 38
// Secondary: #00A29C (Go teal) → closest: 37
// Dark: #1A1A2E (deep navy) → closest: 234
// Accent: #CE3262 (Go pink from logo) → closest: 168
// Light: #E0EBF5 (light blue tint) → closest: 153

var (
	// Go Blue — the signature color
	goBlue = lipgloss.Color("38")  // #00ADD8
	goTeal = lipgloss.Color("37")  // #00A29C
	goPink = lipgloss.Color("168") // #CE3262
	goDark = lipgloss.Color("234") // deep navy bg
	goGray = lipgloss.Color("245") // neutral gray
	goLight = lipgloss.Color("153") // light blue tint
	goWhite = lipgloss.Color("255")
	goBlack = lipgloss.Color("16")

	// Themed styles, built by rebuildStyles from the colors above so the
	// initial definitions and ApplyTheme can never drift apart.
	headerStyle lipgloss.Style
	statusBarStyle lipgloss.Style
	modeBuildStyle lipgloss.Style
	userStyle lipgloss.Style
	assistantStyle lipgloss.Style
	toolStyle lipgloss.Style
	thinkingStyle lipgloss.Style
	errorStyle lipgloss.Style
	inputPromptStyle lipgloss.Style
	inputStyle lipgloss.Style
	helpStyle lipgloss.Style
	helpKeyStyle lipgloss.Style
	diffHeaderStyle lipgloss.Style

	// Plan-mode badge: fixed amber, not themed
	modePlanStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("178")). // amber/yellow for plan
			Foreground(goBlack).
			Bold(true).
			Padding(0, 1)

	// Diff panel styles
	diffPanelStyle = lipgloss.NewStyle().
			BorderLeft(true).
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(goGray).
			Padding(0, 1)

	diffAddStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("114")) // green

	diffRemoveStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("203")) // red

	// Gopher ASCII art for empty state
	_ = gopherArt // unused placeholder
	gopherArt = string(goBlue)
)

// rebuildStyles (re)builds every themed style from the current colors.
// It is the single definition of each style: init uses it for the default
// palette and ApplyTheme uses it after swapping the colors.
func rebuildStyles() {
	headerStyle = lipgloss.NewStyle().Background(goBlue).Foreground(goBlack).Bold(true).Padding(0, 1)
	statusBarStyle = lipgloss.NewStyle().Background(goDark).Foreground(goGray).Padding(0, 1)
	modeBuildStyle = lipgloss.NewStyle().Background(goBlue).Foreground(goBlack).Bold(true).Padding(0, 1)
	userStyle = lipgloss.NewStyle().Foreground(goTeal).Bold(true)
	assistantStyle = lipgloss.NewStyle().Foreground(goBlue).Bold(true)
	toolStyle = lipgloss.NewStyle().Foreground(goGray)
	thinkingStyle = lipgloss.NewStyle().Foreground(goGray).Italic(true)
	errorStyle = lipgloss.NewStyle().Foreground(goPink)
	inputPromptStyle = lipgloss.NewStyle().Foreground(goTeal).Bold(true)
	inputStyle = lipgloss.NewStyle().Foreground(goWhite)
	helpStyle = lipgloss.NewStyle().Foreground(goGray)
	helpKeyStyle = lipgloss.NewStyle().Foreground(goBlue).Bold(true)
	diffHeaderStyle = lipgloss.NewStyle().Foreground(goBlue).Bold(true)
}

func init() {
	rebuildStyles()
}

// ApplyTheme updates all style variables to use the given theme's colors.
func ApplyTheme(t Theme) {
	goBlue = lipgloss.Color(t.Primary)
	goTeal = lipgloss.Color(t.Secondary)
	goPink = lipgloss.Color(t.Accent)
	goDark = lipgloss.Color(t.Background)
	goWhite = lipgloss.Color(t.Text)
	goGray = lipgloss.Color(t.Dim)

	rebuildStyles()
}

// GopherWelcome returns the GOCODE ASCII art welcome for empty chat state.
func GopherWelcome() string {
	logo := lipgloss.NewStyle().Foreground(goBlue).Bold(true).Render(
		"   ██████   ██████   ██████  ██████  ██████  ███████\n" +
			"  ██       ██    ██ ██      ██    ██ ██   ██ ██     \n" +
			"  ██   ███ ██    ██ ██      ██    ██ ██   ██ █████  \n" +
			"  ██    ██ ██    ██ ██      ██    ██ ██   ██ ██     \n" +
			"   ██████   ██████   ██████  ██████  ██████  ███████")

	subtitle := lipgloss.NewStyle().
		Foreground(goGray).
		Render("  Type a message to start. /help for commands.")

	return "\n" + logo + "\n\n" + subtitle
}
