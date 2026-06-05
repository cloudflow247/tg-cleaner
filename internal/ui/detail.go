package ui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/atotto/clipboard"
	tea "github.com/charmbracelet/bubbletea"

	"tg-cleaner/internal/actions"
	tgc "tg-cleaner/internal/tg"
	"tg-cleaner/internal/theme"
)

// updateDetail handles keys while a single chat's detail panel is open.
func (m *Model) updateDetail(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "q", "enter":
		m.mode = modeList
	case "?":
		m.helpReturn = modeDetail
		m.mode = modeHelp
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
	case "y", "c":
		if d, ok := m.currentDialog(); ok {
			id := strconv.FormatInt(d.ID, 10)
			if err := clipboard.WriteAll(id); err != nil {
				m.status = "ID " + id + " (clipboard unavailable: " + err.Error() + ")"
			} else {
				m.status = "copied ID " + id + " to clipboard"
			}
		}
	}
	return m, nil
}

// confirmFromDetail acts on just the focused dialog, ignoring any multi-selection.
func (m *Model) confirmFromDetail(a actions.Action) (tea.Model, tea.Cmd) {
	d, ok := m.currentDialog()
	if !ok {
		return m, nil
	}
	m.pending = a
	m.pendingTargets = []tgc.Dialog{d}
	m.returnMode = modeList
	m.mode = modeConfirm
	return m, nil
}

// dialogDetailBody renders the field list for a single dialog, wrapped to width.
// Shared by the full-screen detail view and the two-pane right preview.
func dialogDetailBody(d tgc.Dialog, width int) string {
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
	fmt.Fprintf(&b, "%s  %s\n\n", d.Type.Icon(), theme.Highlight.Render(truncate(d.Name, max(width-4, 8))))
	fmt.Fprintf(&b, "Username   : %s\n", user)
	fmt.Fprintf(&b, "Telegram ID: %d\n", d.ID)
	fmt.Fprintf(&b, "Type       : %s\n", d.Type)
	fmt.Fprintf(&b, "Members    : %s\n", dashIfZero(d.Members))
	fmt.Fprintf(&b, "Unread     : %d\n", d.Unread)
	fmt.Fprintf(&b, "Muted      : %t\n", d.Muted)
	if d.Deleted {
		fmt.Fprintf(&b, "Deleted    : true (account no longer exists)\n")
	}
	fmt.Fprintf(&b, "Last msg   : %s", truncate(last, max(width-13, 10)))
	return b.String()
}

// detailContent renders the full-screen detail panel body (no footer).
func (m *Model) detailContent() string {
	d, ok := m.currentDialog()
	if !ok {
		m.mode = modeList
		return m.listContent()
	}
	w := min(m.width-4, 70)
	return theme.Border.Width(w).Render(dialogDetailBody(d, w))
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

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
