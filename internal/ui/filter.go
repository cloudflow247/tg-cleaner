package ui

import (
	tea "github.com/charmbracelet/bubbletea"

	tgc "tg-cleaner/internal/tg"
)

// updateFilter handles the live filter bar: every keystroke re-parses the query
// and recomputes the visible set. Enter/Esc returns to the list keeping the
// filter applied.
func (m *Model) updateFilter(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter", "esc":
		m.mode = modeList
		m.filterInput.Blur()
		return m, nil
	}

	var cmd tea.Cmd
	m.filterInput, cmd = m.filterInput.Update(msg)

	m.filterStr = m.filterInput.Value()
	m.filter = tgc.ParseFilter(m.filterStr)
	m.cursor = 0
	m.top = 0
	m.recomputeView()
	// A narrower filter may need more pages to surface enough matches.
	return m, tea.Batch(cmd, m.maybeLoadMore())
}
