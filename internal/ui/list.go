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
	// Rows reserve the last inner column for the scrollbar gutter; the header must
	// be solved at the same width so its columns line up with the data cells.
	rowW := inner - 1
	if rowW < 1 {
		rowW = 1
	}
	lay := solveColumns(rowW)
	title := m.listTitle(inner)
	header := m.columnHeader(lay)
	body := m.rowsBlock(inner, lay, height-4) // border(2) + title(1) + header(1)
	return theme.Pane.Width(inner).Height(height - 2).Render(title + "\n" + header + "\n" + body)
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

// listTitle renders the left pane's title row: selected-only + live position.
func (m *Model) listTitle(width int) string {
	left := " Dialogs"
	if m.showSelectedOnly {
		left += " · [selected]"
	}
	right := ""
	if len(m.view) > 0 {
		right = fmt.Sprintf("%d/%d · sel %d ", m.cursor+1, len(m.view), len(m.selected))
	}
	gap := width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		gap = 1
	}
	return theme.PaneTitle.Width(width).Render(truncate(left+strings.Repeat(" ", gap)+right, width))
}

// columnHeader renders the TYPE/NAME/UNRD/SEL header row with a ▲▼ arrow on the
// active sort column, sized to exactly l.total() columns.
func (m *Model) columnHeader(l colLayout) string {
	parts := []string{
		strings.Repeat(" ", l.cursor),
		fit("TYPE", l.typ),
		headerCell("NAME", sortIndicator(sortName, m.sort, m.sortDesc), l.name),
	}
	if l.showUnread {
		parts = append(parts, headerCell("UNRD", sortIndicator(sortUnread, m.sort, m.sortDesc), l.unread))
	}
	if l.showSel {
		parts = append(parts, fit("SEL", l.sel))
	}
	line := strings.Join(parts, " ")
	return theme.ColHeader.Width(l.total()).Render(truncate(line, l.total()))
}

// headerCell fits a column label plus its sort arrow into exactly w columns. When
// "label arrow" would overflow (e.g. UNRD has only 1 spare cell), the leading
// space of the arrow is dropped so the arrow itself stays visible.
func headerCell(label, arrow string, w int) string {
	if arrow == "" {
		return fit(label, w)
	}
	if lipgloss.Width(label+arrow) > w {
		arrow = strings.TrimPrefix(arrow, " ")
	}
	return fit(label+arrow, w)
}

// rowsBlock renders exactly n row lines (padded if fewer) with a scrollbar gutter.
func (m *Model) rowsBlock(width int, lay colLayout, n int) string {
	if n < 1 {
		n = 1
	}
	rowW := width - 1 // reserve last column for the scrollbar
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
			lines = append(lines, m.rowLine(vi, lay))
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

func (m *Model) rowLine(vi int, l colLayout) string {
	d := m.dialogs[m.view[vi]]
	selected := m.selected[d.ID]
	isCursor := vi == m.cursor

	cursor := "  "
	if isCursor {
		cursor = "▌ "
	}

	typ := theme.TypeStyle(d.Type.Short()).Render(fit(d.Type.Short(), l.typ))

	name := d.Name
	if d.Muted {
		name = "🔇 " + name
	}
	nameCell := fit(name, l.name)

	cells := []string{cursor, typ, nameCell}
	if l.showUnread {
		u := "·"
		if d.Unread > 0 {
			u = fmt.Sprintf("%d", d.Unread)
		}
		cells = append(cells, theme.UnreadStyle(d.Unread).Render(fitRight(u, l.unread)))
	}
	if l.showSel {
		mark := "   "
		if selected {
			mark = " ✓ "
		}
		cells = append(cells, fit(mark, l.sel))
	}
	text := strings.Join(cells, " ")

	switch {
	case selected:
		return theme.RowSelected.Width(l.total()).Render(truncate(text, l.total()))
	case isCursor:
		return theme.RowCursor.Width(l.total()).Render(text)
	default:
		return theme.Row.Width(l.total()).Render(text)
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

// fit truncates or right-pads s to exactly w columns.
func fit(s string, w int) string {
	if w < 1 {
		w = 1
	}
	s = truncate(s, w)
	for lipgloss.Width(s) < w {
		s += " "
	}
	return s
}

// fitRight truncates or left-pads s to exactly w columns (right-aligned).
func fitRight(s string, w int) string {
	if w < 1 {
		w = 1
	}
	s = truncate(s, w)
	for lipgloss.Width(s) < w {
		s = " " + s
	}
	return s
}
