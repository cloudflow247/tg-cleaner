// Package theme is the single source of truth for tg-cleaner's colors and
// Lip Gloss styles. No other package should construct a lipgloss.Color — the
// hacker-green-on-black aesthetic lives here and nowhere else.
package theme

import "github.com/charmbracelet/lipgloss"

// Color tokens from the spec.
const (
	Primary    = lipgloss.Color("#00FF41") // banner, selection, borders, highlights
	Secondary  = lipgloss.Color("#00A32A") // dim text, subtitles, inactive rows
	Background = lipgloss.Color("#000000") // pure black everywhere
	SelectedFG = lipgloss.Color("#000000") // black text on selected green row
	Danger     = lipgloss.Color("#FF3B30") // destructive confirmations / errors
)

// Styles used across the TUI and CLI. Construct everything from the tokens above.
var (
	Banner = lipgloss.NewStyle().
		Foreground(Primary).
		Background(Background).
		Bold(true)

	Subtitle = lipgloss.NewStyle().
			Foreground(Secondary).
			Background(Background)

	Header = lipgloss.NewStyle().
		Foreground(SelectedFG).
		Background(Primary).
		Bold(true).
		Padding(0, 1)

	StatusBar = lipgloss.NewStyle().
			Foreground(Secondary).
			Background(Background).
			Padding(0, 1)

	Row = lipgloss.NewStyle().
		Foreground(Secondary).
		Background(Background)

	RowCursor = lipgloss.NewStyle().
			Foreground(Primary).
			Background(Background).
			Bold(true)

	RowSelected = lipgloss.NewStyle().
			Foreground(SelectedFG).
			Background(Primary).
			Bold(true)

	Border = lipgloss.NewStyle().
		Foreground(Primary).
		Background(Background).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(Primary)

	FilterBar = lipgloss.NewStyle().
			Foreground(Primary).
			Background(Background).
			Border(lipgloss.NormalBorder(), false, false, true, false).
			BorderForeground(Primary)

	Error = lipgloss.NewStyle().
		Foreground(Danger).
		Background(Background).
		Bold(true)

	Dim = lipgloss.NewStyle().
		Foreground(Secondary).
		Background(Background)

	Highlight = lipgloss.NewStyle().
			Foreground(Primary).
			Background(Background).
			Bold(true)

	Badge = lipgloss.NewStyle().
		Foreground(SelectedFG).
		Background(Primary).
		Bold(true).
		Padding(0, 1)

	Mute = lipgloss.NewStyle().
		Foreground(Secondary).
		Background(Background)

	// Pane is the rounded border around the list / detail panes.
	Pane = lipgloss.NewStyle().
		Foreground(Secondary).
		Background(Background).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(Primary)

	// PaneTitle is the inverted title row at the top of a pane.
	PaneTitle = lipgloss.NewStyle().
			Foreground(SelectedFG).
			Background(Primary).
			Bold(true)

	// ScrollThumb / ScrollTrack draw the 1-column scrollbar gutter.
	ScrollThumb = lipgloss.NewStyle().
			Foreground(Primary).
			Background(Background)

	ScrollTrack = lipgloss.NewStyle().
			Foreground(Secondary).
			Background(Background)

	// Footer is the sticky two-line status/help bar at the bottom of every screen.
	Footer = lipgloss.NewStyle().
		Foreground(Secondary).
		Background(Background)

	// HelpKey / HelpDesc are the two columns of the key-help overlay.
	HelpKey = lipgloss.NewStyle().
		Foreground(Primary).
		Background(Background).
		Bold(true)

	HelpDesc = lipgloss.NewStyle().
			Foreground(Secondary).
			Background(Background)
)
