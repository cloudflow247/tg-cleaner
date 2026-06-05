package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	tgc "tg-cleaner/internal/tg"
)

func keyModel() *Model {
	m := &Model{
		width: 100, height: 24,
		dialogs:  []tgc.Dialog{{ID: 1, Name: "A"}, {ID: 2, Name: "B"}, {ID: 3, Name: "C"}},
		selected: map[int64]bool{},
		mode:     modeList,
	}
	m.recomputeView()
	return m
}

func press(m *Model, s string) {
	m.updateList(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)})
}

func TestSortKeyCycles(t *testing.T) {
	m := keyModel()
	press(m, "s")
	if m.sort != sortName {
		t.Fatalf("after one 's' sort = %v, want sortName", m.sort)
	}
}

func TestSelectedOnlyKeyToggles(t *testing.T) {
	m := keyModel()
	press(m, "o")
	if !m.showSelectedOnly {
		t.Fatal("'o' should enable selected-only")
	}
}

func TestHelpKeyOpensOverlay(t *testing.T) {
	m := keyModel()
	press(m, "?")
	if m.mode != modeHelp || m.helpReturn != modeList {
		t.Fatalf("'?' should open help returning to list, got mode=%v return=%v", m.mode, m.helpReturn)
	}
}

func TestVisualRangeSelectsWhileMoving(t *testing.T) {
	m := keyModel()
	press(m, "v") // anchor at row 0, selects id 1
	m.updateList(tea.KeyMsg{Type: tea.KeyDown})
	m.updateList(tea.KeyMsg{Type: tea.KeyDown})
	if !m.selected[1] || !m.selected[2] || !m.selected[3] {
		t.Fatalf("visual range should select rows 0..2: %v", m.selected)
	}
	press(m, "v") // commit
	if m.rangeActive {
		t.Fatal("second 'v' should commit and exit visual mode")
	}
}

func TestInvertKey(t *testing.T) {
	m := keyModel()
	m.selected[1] = true
	press(m, "i")
	if m.selected[1] || !m.selected[2] || !m.selected[3] {
		t.Fatalf("'i' should invert selection: %v", m.selected)
	}
}

func TestSortExitsVisualRange(t *testing.T) {
	m := keyModel()
	press(m, "v")
	if !m.rangeActive {
		t.Fatal("'v' should start a visual range")
	}
	press(m, "s")
	if m.rangeActive {
		t.Fatal("'s' (sort) must exit visual range so the anchor can't dangle")
	}
}

func TestSelectedOnlyExitsVisualRange(t *testing.T) {
	m := keyModel()
	press(m, "v")
	press(m, "o")
	if m.rangeActive {
		t.Fatal("'o' (selected-only) must exit visual range so the anchor can't dangle")
	}
}

func TestCancelRangeRevertsToSnapshot(t *testing.T) {
	m := keyModel()
	m.selected[1] = true // pre-existing selection
	m.cursor = 1
	m.startRange() // anchor row 1 (id 2)
	m.cursor = 2
	m.reapplyRange() // now spans id 2..3 on top of snapshot {1}
	m.cancelRange()
	if !m.selected[1] || m.selected[2] || m.selected[3] {
		t.Fatalf("cancel should restore the {1} snapshot, got %v", m.selected)
	}
	if m.rangeActive {
		t.Fatal("cancel should exit visual range")
	}
}

func TestCommitRangeKeepsSelection(t *testing.T) {
	m := keyModel()
	m.startRange() // anchor row 0 (id 1)
	m.cursor = 2
	m.reapplyRange()
	m.commitRange()
	if !m.selected[1] || !m.selected[2] || !m.selected[3] {
		t.Fatalf("commit should keep the swept range, got %v", m.selected)
	}
	if m.rangeActive {
		t.Fatal("commit should exit visual range")
	}
}

func TestFilterModeRowsMatchRenderedWindow(t *testing.T) {
	// In filter mode rowsBlock renders contentHeight-filterBarHeight-4 rows
	// (border 2 + title 1 + column header 1); if rows() (used by
	// clampScroll/paging) disagrees, the cursor scrolls off-screen.
	m := &Model{width: 120, height: 24, mode: modeFilter, selected: map[int64]bool{}}
	rendered := m.contentHeight() - filterBarHeight - 4
	if m.rows() != rendered {
		t.Fatalf("filter-mode rows() = %d, rendered window = %d; cursor can scroll off", m.rows(), rendered)
	}
}
