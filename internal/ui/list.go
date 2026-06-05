package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"tg-cleaner/internal/theme"
)

// listContent renders the two-pane list (or a single pane when narrow), sized to
// exactly contentHeight lines. A footer is added by frame() in View().
func (m *Model) listContent() string {
	ch := m.contentHeight()
	var head string
	if m.mode == modeFilter {
		head = theme.FilterBar.Width(m.width).Render(m.filterInput.View())
		ch -= filterBarHeight // keep in lock-step with rows()
		if ch < 1 {
			ch = 1
		}
	}

	var panes string
	if m.width < paneThreshold {
		panes = m.leftPane(m.width, ch)
	} else {
		leftW := m.width * 55 / 100
		panes = lipgloss.JoinHorizontal(lipgloss.Top,
			m.leftPane(leftW, ch), m.rightPane(m.width-leftW, ch))
	}
	if head != "" {
		return head + "\n" + panes
	}
	return panes
}

// leftPane renders the bordered dialog list: a title row plus the visible rows
// with a scrollbar gutter, sized to the given total width and height.
func (m *Model) leftPane(width, height int) string {
	inner := width - 2
	if inner < 1 {
		inner = 1
	}
	title := m.listTitle(inner)
	body := m.rowsBlock(inner, height-3) // border(2) + title(1)
	return theme.Pane.Width(inner).Height(height - 2).Render(title + "\n" + body)
}

// rightPane renders the bordered live detail of the highlighted chat.
func (m *Model) rightPane(width, height int) string {
	inner := width - 2
	if inner < 1 {
		inner = 1
	}
	title := theme.PaneTitle.Width(inner).Render(" Detail")
	var body string
	if d, ok := m.currentDialog(); ok {
		body = dialogDetailBody(d, inner)
	} else {
		body = theme.Dim.Render("  no chat selected")
	}
	return theme.Pane.Width(inner).Height(height - 2).Render(title + "\n" + body)
}

// listTitle renders the left pane's title row: sort + selected-only + position.
func (m *Model) listTitle(width int) string {
	left := " Dialogs · sort:" + m.sort.String()
	if m.showSelectedOnly {
		left += " · [selected]"
	}
	right := ""
	if len(m.view) > 0 {
		right = fmt.Sprintf("%d/%d ", m.cursor+1, len(m.view))
	}
	gap := width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		gap = 1
	}
	return theme.PaneTitle.Width(width).Render(
		truncate(left+strings.Repeat(" ", gap)+right, width))
}

// rowsBlock renders exactly n row lines (padded if fewer) with a scrollbar gutter.
func (m *Model) rowsBlock(width, n int) string {
	if n < 1 {
		n = 1
	}
	rowW := width - 1 // reserve the last column for the scrollbar
	if rowW < 1 {
		rowW = 1
	}
	var lines []string
	if len(m.view) == 0 {
		msg := "  no dialogs match the current filter"
		if m.loading || !m.allLoaded {
			msg = "  loading dialogs…"
		}
		lines = append(lines, theme.Dim.Width(rowW).Render(truncate(msg, rowW)))
	} else {
		end := m.top + n
		if end > len(m.view) {
			end = len(m.view)
		}
		for vi := m.top; vi < end; vi++ {
			lines = append(lines, m.rowLine(vi, rowW))
		}
	}
	for len(lines) < n {
		lines = append(lines, theme.Row.Width(rowW).Render(""))
	}
	if len(lines) > n {
		lines = lines[:n]
	}
	bars := scrollbar(len(m.view), n, m.top, n)
	for i := range lines {
		lines[i] += bars[i]
	}
	return strings.Join(lines, "\n")
}

func (m *Model) rowLine(vi, width int) string {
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

	fixed := lipgloss.Width(cursor + check + " " + d.Type.Icon() + "  " + badges)
	avail := width - fixed - 2
	if avail < 10 {
		avail = 10
	}
	name := truncate(d.Name, avail/2)
	preview := truncate(oneLine(d.LastMessage), avail-lipgloss.Width(name)-3)

	text := fmt.Sprintf("%s %s  %s %s — %s%s",
		cursor, check, d.Type.Icon(), name, preview, badges)

	switch {
	case m.selected[d.ID]:
		return theme.RowSelected.Width(width).Render(text)
	case vi == m.cursor:
		return theme.RowCursor.Width(width).Render(text)
	default:
		return theme.Row.Width(width).Render(text)
	}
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
