package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"tg-cleaner/internal/actions"
	"tg-cleaner/internal/theme"
)

// updateDetail handles keys while a single chat's detail panel is open.
func (m *Model) updateDetail(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "q", "enter":
		m.mode = modeList
	case "D":
		return m.confirmFromDetail(actions.Delete())
	case "L":
		return m.confirmFromDetail(actions.Leave())
	case "M":
		return m.confirmFromDetail(actions.Mute())
	case "B":
		return m.confirmFromDetail(actions.Block())
	case "C":
		return m.confirmFromDetail(actions.Clear())
	case "R":
		return m.confirmFromDetail(actions.Report())
	case "y":
		if d, ok := m.currentDialog(); ok {
			m.status = fmt.Sprintf("id %d", d.ID) // "copy ID" surrogate: shows the ID
		}
	}
	return m, nil
}

// confirmFromDetail acts on just the focused dialog regardless of selection.
func (m *Model) confirmFromDetail(a actions.Action) (tea.Model, tea.Cmd) {
	if _, ok := m.currentDialog(); !ok {
		return m, nil
	}
	m.pending = a
	m.mode = modeConfirm
	return m, nil
}

func (m *Model) detailView() string {
	d, ok := m.currentDialog()
	if !ok {
		m.mode = modeList
		return m.listView()
	}
	user := d.Username
	if user == "" {
		user = "—"
	} else {
		user = "@" + user
	}
	last := oneLine(d.LastMessage)
	if last == "" {
		last = "—"
	}

	var b strings.Builder
	fmt.Fprintf(&b, "%s  %s\n\n", d.Type.Icon(), theme.Highlight.Render(d.Name))
	fmt.Fprintf(&b, "Username   : %s\n", user)
	fmt.Fprintf(&b, "Telegram ID: %d\n", d.ID)
	fmt.Fprintf(&b, "Type       : %s\n", d.Type)
	fmt.Fprintf(&b, "Members    : %s\n", dashIfZero(d.Members))
	fmt.Fprintf(&b, "Unread     : %d\n", d.Unread)
	fmt.Fprintf(&b, "Muted      : %t\n", d.Muted)
	fmt.Fprintf(&b, "Last msg   : %s\n", truncate(last, 60))

	body := theme.Border.Width(min(m.width-4, 70)).Render(b.String())
	help := theme.StatusBar.Width(m.width).Render(
		"D delete · L leave · M mute · B block · C clear · R report · y copy-id · esc back")
	return body + "\n" + help
}

func dashIfZero(n int) string {
	if n == 0 {
		return "—"
	}
	return fmt.Sprintf("%d", n)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
