package ui

import (
	"sort"
	"strings"
)

// sortMode controls the order of the visible dialog list.
type sortMode int

const (
	sortDefault sortMode = iota // pager order (no reordering)
	sortName
	sortUnread
	sortType
	sortMuted
)

func (s sortMode) String() string {
	switch s {
	case sortName:
		return "name"
	case sortUnread:
		return "unread"
	case sortType:
		return "type"
	case sortMuted:
		return "muted"
	default:
		return "default"
	}
}

// next cycles to the following sort mode.
func (s sortMode) next() sortMode { return (s + 1) % 5 }

// sortView stably reorders m.view (indices into m.dialogs) by the active mode.
func (m *Model) sortView() {
	d := m.dialogs
	less := func(a, b int) bool { return false }
	switch m.sort {
	case sortName:
		less = func(a, b int) bool {
			return strings.ToLower(d[m.view[a]].Name) < strings.ToLower(d[m.view[b]].Name)
		}
	case sortUnread:
		less = func(a, b int) bool { return d[m.view[a]].Unread > d[m.view[b]].Unread }
	case sortType:
		less = func(a, b int) bool { return d[m.view[a]].Type < d[m.view[b]].Type }
	case sortMuted:
		less = func(a, b int) bool { return d[m.view[a]].Muted && !d[m.view[b]].Muted }
	default:
		return // sortDefault: keep pager order, ignore direction
	}
	sort.SliceStable(m.view, func(a, b int) bool {
		if m.sortDesc {
			return less(b, a)
		}
		return less(a, b)
	})
}

// sortIndicator returns the ▲/▼ arrow for a column header: ▲ ascending, ▼
// descending, empty when the column is not the active sort key.
func sortIndicator(col, active sortMode, desc bool) string {
	if col != active {
		return ""
	}
	if desc {
		return " ▼"
	}
	return " ▲"
}

// invertSelection toggles the selected state of every dialog in the current view.
func (m *Model) invertSelection() {
	for _, i := range m.view {
		id := m.dialogs[i].ID
		if m.selected[id] {
			delete(m.selected, id)
		} else {
			m.selected[id] = true
		}
	}
}

// applyRange selects every dialog in the inclusive view span [a, b].
func (m *Model) applyRange(a, b int) {
	if a > b {
		a, b = b, a
	}
	for vi := a; vi <= b && vi < len(m.view); vi++ {
		if vi < 0 {
			continue
		}
		m.selected[m.dialogs[m.view[vi]].ID] = true
	}
}

// cloneSel returns a copy holding only the true entries of s.
func cloneSel(s map[int64]bool) map[int64]bool {
	c := make(map[int64]bool, len(s))
	for k, v := range s {
		if v {
			c[k] = true
		}
	}
	return c
}

// startRange begins a visual-range selection anchored at the cursor.
func (m *Model) startRange() {
	m.rangeActive = true
	m.rangeAnchor = m.cursor
	m.rangeSnapshot = cloneSel(m.selected)
	m.reapplyRange()
}

// reapplyRange recomputes the range selection from the snapshot for the current
// cursor, so moving back and forth never leaves stragglers selected.
func (m *Model) reapplyRange() {
	if !m.rangeActive {
		return
	}
	m.selected = cloneSel(m.rangeSnapshot)
	m.applyRange(m.rangeAnchor, m.cursor)
}

// commitRange keeps the current range selection and exits visual mode.
func (m *Model) commitRange() {
	m.rangeActive = false
	m.rangeSnapshot = nil
}

// cancelRange reverts to the pre-range selection and exits visual mode.
func (m *Model) cancelRange() {
	if m.rangeActive {
		m.selected = cloneSel(m.rangeSnapshot)
	}
	m.rangeActive = false
	m.rangeSnapshot = nil
}
