package ui

import (
	"testing"

	tgc "tg-cleaner/internal/tg"
)

func sortModel() *Model {
	m := &Model{
		dialogs: []tgc.Dialog{
			{ID: 1, Name: "Charlie", Type: tgc.Group, Unread: 0, Muted: false},
			{ID: 2, Name: "alice", Type: tgc.DM, Unread: 5, Muted: true},
			{ID: 3, Name: "Bob", Type: tgc.Channel, Unread: 2, Muted: false},
		},
		selected: map[int64]bool{},
	}
	m.recomputeView()
	return m
}

func viewIDs(m *Model) []int64 {
	out := make([]int64, len(m.view))
	for i, vi := range m.view {
		out[i] = m.dialogs[vi].ID
	}
	return out
}

func TestSortByNameCaseInsensitive(t *testing.T) {
	m := sortModel()
	m.sort = sortName
	m.recomputeView()
	if got := viewIDs(m); !(got[0] == 2 && got[1] == 3 && got[2] == 1) {
		t.Fatalf("name sort = %v, want [2 3 1] (alice, Bob, Charlie)", got)
	}
}

func TestSortByUnreadDescending(t *testing.T) {
	m := sortModel()
	m.sort = sortUnread
	m.recomputeView()
	if got := viewIDs(m); got[0] != 2 || got[1] != 3 || got[2] != 1 {
		t.Fatalf("unread sort = %v, want [2 3 1]", got)
	}
}

func TestSelectedOnlyRestrictsView(t *testing.T) {
	m := sortModel()
	m.selected[3] = true
	m.showSelectedOnly = true
	m.recomputeView()
	if got := viewIDs(m); len(got) != 1 || got[0] != 3 {
		t.Fatalf("selected-only view = %v, want [3]", got)
	}
}

func TestInvertSelection(t *testing.T) {
	m := sortModel()
	m.selected[1] = true
	m.invertSelection()
	if m.selected[1] {
		t.Error("id 1 should be deselected after invert")
	}
	if !m.selected[2] || !m.selected[3] {
		t.Error("ids 2 and 3 should be selected after invert")
	}
}

func TestApplyRangeSelectsSpan(t *testing.T) {
	m := sortModel()
	m.applyRange(0, 2)
	if !m.selected[1] || !m.selected[2] || !m.selected[3] {
		t.Fatalf("range 0..2 should select all three: %v", m.selected)
	}
}

func TestSortIndicator(t *testing.T) {
	if got := sortIndicator(sortUnread, sortUnread, false); got != " ▲" {
		t.Errorf("ascending active = %q, want ' ▲'", got)
	}
	if got := sortIndicator(sortUnread, sortUnread, true); got != " ▼" {
		t.Errorf("descending active = %q, want ' ▼'", got)
	}
	if got := sortIndicator(sortName, sortUnread, false); got != "" {
		t.Errorf("inactive column = %q, want ''", got)
	}
}
