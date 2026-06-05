package ui

import (
	"fmt"
	"strings"

	"tg-cleaner/internal/theme"
)

// helpRows is the key-help overlay's content, grouped roughly by purpose.
var helpRows = [][2]string{
	{"↑↓ / k j", "move cursor"},
	{"pgup/pgdn", "page up / down"},
	{"home/end g/G", "jump to top / bottom"},
	{"space", "toggle selection"},
	{"v", "visual range select (esc cancel)"},
	{"shift+↑/↓", "extend range selection"},
	{"i", "invert selection"},
	{"a / A", "select all filtered / all loaded"},
	{"o", "toggle selected-only view"},
	{"s / S", "cycle sort / toggle asc-desc"},
	{"/", "filter (live match count)"},
	{": / ctrl+k", "command palette"},
	{"F1-F5", "presets: unread muted groups channels deleted"},
	{"enter", "open chat detail"},
	{"D L M B C R", "delete leave mute block clear report"},
	{"E", "export selection"},
	{"esc", "clear selection / back"},
	{"?", "toggle this help"},
	{"q", "quit"},
}

// helpContent renders the bordered key-help overlay body (no footer).
func (m *Model) helpContent() string {
	var b strings.Builder
	b.WriteString(theme.Highlight.Render("Keybindings"))
	b.WriteString("\n\n")
	for _, r := range helpRows {
		fmt.Fprintf(&b, "  %s  %s\n",
			theme.HelpKey.Render(fmt.Sprintf("%-14s", r[0])),
			theme.HelpDesc.Render(r[1]))
	}
	return theme.Border.Width(min(m.width-4, 60)).Render(b.String())
}

// helpFooter is the overlay's two-line footer.
func (m *Model) helpFooter() string {
	return footerLines("", "? / esc close · q quit", m.width)
}
