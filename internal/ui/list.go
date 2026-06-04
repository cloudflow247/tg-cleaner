package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"tg-cleaner/internal/theme"
)

// listView renders the sticky header, the paginated dialog rows, and the status
// bar (or the filter bar when in filter mode).
func (m *Model) listView() string {
	var b strings.Builder
	b.WriteString(m.headerView())
	b.WriteByte('\n')
	b.WriteString(m.rowsView())
	b.WriteByte('\n')
	if m.mode == modeFilter {
		b.WriteString(theme.FilterBar.Render(m.filterInput.View()))
	} else {
		b.WriteString(m.statusView())
	}
	return b.String()
}

func (m *Model) headerView() string {
	dry := ""
	if m.dryRun {
		dry = "  [DRY-RUN]"
	}
	filt := "all"
	if m.filterStr != "" {
		filt = m.filterStr
	}
	loaded := fmt.Sprintf("%d", len(m.dialogs))
	if m.loading {
		loaded += "+…"
	} else if m.allLoaded {
		loaded += " (all)"
	}
	left := fmt.Sprintf(" XLAB.CODES  filter: %s%s", filt, dry)
	right := fmt.Sprintf("selected: %d  •  loaded: %s ", len(m.selected), loaded)
	gap := m.width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		gap = 1
	}
	return theme.Header.Width(m.width).Render(left + strings.Repeat(" ", gap) + right)
}

func (m *Model) rowsView() string {
	if len(m.view) == 0 {
		if m.loading || !m.allLoaded {
			return theme.Dim.Render("  loading dialogs…")
		}
		return theme.Dim.Render("  no dialogs match the current filter")
	}
	var lines []string
	end := m.top + m.rows()
	if end > len(m.view) {
		end = len(m.view)
	}
	for vi := m.top; vi < end; vi++ {
		lines = append(lines, m.rowLine(vi))
	}
	return strings.Join(lines, "\n")
}

func (m *Model) rowLine(vi int) string {
	d := m.dialogs[m.view[vi]]

	cursor := "  "
	if vi == m.cursor {
		cursor = "▌ "
	}
	check := "[ ]"
	if m.selected[d.ID] {
		check = "[x]"
	}

	badges := ""
	if d.Unread > 0 {
		badges += fmt.Sprintf(" (%d)", d.Unread)
	}
	if d.Muted {
		badges += " 🔇"
	}

	// Reserve room for fixed columns; truncate name + preview to fit width.
	fixed := lipgloss.Width(cursor + check + " " + d.Type.Icon() + "  " + badges)
	avail := m.width - fixed - 2
	if avail < 10 {
		avail = 10
	}
	name := truncate(d.Name, avail/2)
	preview := truncate(oneLine(d.LastMessage), avail-lipgloss.Width(name)-3)

	// Keep the row text unstyled: a single row-level style is applied below so
	// the whole line (including the selected green background) renders uniformly.
	// Nesting an inner style here would leave its colors stuck mid-row.
	text := fmt.Sprintf("%s %s  %s %s — %s%s",
		cursor, check, d.Type.Icon(), name, preview, badges)

	switch {
	case m.selected[d.ID]:
		return theme.RowSelected.Width(m.width).Render(text)
	case vi == m.cursor:
		return theme.RowCursor.Width(m.width).Render(text)
	default:
		return theme.Row.Width(m.width).Render(text)
	}
}

func (m *Model) statusView() string {
	if m.status != "" {
		return theme.StatusBar.Width(m.width).Render(m.status +
			"  ·  ?:keys  q:quit")
	}
	keys := "↑↓ move · space select · a all-filtered · A all · / filter · enter detail · D L M B C R act · E export · esc clear · q quit"
	return theme.StatusBar.Width(m.width).Render(keys)
}

// --- text helpers ------------------------------------------------------------

func truncate(s string, max int) string {
	if max < 1 {
		max = 1
	}
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	if max <= 1 {
		return "…"
	}
	return string(r[:max-1]) + "…"
}

func oneLine(s string) string {
	s = strings.ReplaceAll(s, "\n", " ")
	return strings.ReplaceAll(s, "\r", " ")
}
