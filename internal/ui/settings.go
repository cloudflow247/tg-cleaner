package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"tg-cleaner/internal/theme"
)

func (m *Model) updateSettings(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "esc", "enter":
		m.mode = modeMenu
	case "d":
		m.dryRun = !m.dryRun
	case "r":
		m.revoke = !m.revoke
	}
	return m, nil
}

func (m *Model) settingsView() string {
	onoff := func(b bool) string {
		if b {
			return "ON"
		}
		return "OFF"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n\n", theme.Highlight.Render("Settings"))
	fmt.Fprintf(&b, "  [d] Dry-run (preview only)       : %s\n", onoff(m.dryRun))
	fmt.Fprintf(&b, "  [r] Delete for everyone (revoke) : %s\n", onoff(m.revoke))
	fmt.Fprintf(&b, "\nToggle with d / r · esc to return.")
	return theme.Border.Width(min(m.width-4, 50)).Render(b.String())
}
