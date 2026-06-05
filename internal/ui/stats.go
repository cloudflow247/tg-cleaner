package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	tgc "tg-cleaner/internal/tg"
	"tg-cleaner/internal/theme"
)

func (m *Model) updateStats(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "esc", "enter":
		m.mode = modeMenu
	}
	return m, nil
}

func (m *Model) statsView() string {
	var dms, groups, channels, bots, saved, muted, unread, deleted int
	for _, d := range m.dialogs {
		switch d.Type {
		case tgc.DM:
			dms++
		case tgc.Group:
			groups++
		case tgc.Channel:
			channels++
		case tgc.Bot:
			bots++
		case tgc.Saved:
			saved++
		}
		if d.Muted {
			muted++
		}
		if d.Unread > 0 {
			unread++
		}
		if d.Deleted {
			deleted++
		}
	}

	var b strings.Builder
	fmt.Fprintf(&b, "%s\n\n", theme.Highlight.Render("Stats"))
	fmt.Fprintf(&b, "  Total            : %d\n", len(m.dialogs))
	fmt.Fprintf(&b, "  DMs              : %d\n", dms)
	fmt.Fprintf(&b, "  Groups           : %d\n", groups)
	fmt.Fprintf(&b, "  Channels         : %d\n", channels)
	fmt.Fprintf(&b, "  Bots             : %d\n", bots)
	fmt.Fprintf(&b, "  Saved            : %d\n", saved)
	fmt.Fprintf(&b, "  Muted            : %d\n", muted)
	fmt.Fprintf(&b, "  Unread           : %d\n", unread)
	fmt.Fprintf(&b, "  Deleted accounts : %d\n", deleted)
	fmt.Fprintf(&b, "\nPress esc to return.")
	return theme.Border.Width(min(m.width-4, 50)).Render(b.String())
}
