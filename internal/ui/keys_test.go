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
