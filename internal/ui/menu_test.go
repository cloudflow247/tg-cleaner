package ui

import (
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	tgc "tg-cleaner/internal/tg"
)

var errTestLoad = errors.New("boom")

func key(s string) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
}

func keyType() tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyEsc}
}

func TestLoadingAllEscCancelsToMenu(t *testing.T) {
	m := &Model{mode: modeLoadingAll, pendingIntent: intentStats}
	m.updateLoadingAll(keyType())
	if m.mode != modeMenu {
		t.Fatalf("mode = %v, want modeMenu after esc", m.mode)
	}
	if m.pendingIntent != intentNone {
		t.Fatalf("pendingIntent = %v, want intentNone after cancel", m.pendingIntent)
	}
}

func TestLoadErrorWhileDrainingReturnsToMenu(t *testing.T) {
	m := &Model{mode: modeLoadingAll, pendingIntent: intentStats}
	m.Update(pageMsg{err: errTestLoad})
	if m.mode != modeMenu {
		t.Fatalf("mode = %v, want modeMenu after a drain load error", m.mode)
	}
	if !strings.Contains(m.status, "load error") {
		t.Fatalf("status = %q, want a load-error message", m.status)
	}
}

func TestMenuNavigationClamps(t *testing.T) {
	m := &Model{mode: modeMenu}
	m.updateMenu(key("k"))
	if m.menuCursor != 0 {
		t.Fatalf("cursor = %d, want 0", m.menuCursor)
	}
	m.updateMenu(key("j"))
	if m.menuCursor != 1 {
		t.Fatalf("cursor = %d, want 1", m.menuCursor)
	}
	last := len(menuEntries()) - 1
	m.updateMenu(tea.KeyMsg{Type: tea.KeyEnd})
	m.updateMenu(key("j"))
	if m.menuCursor != last {
		t.Fatalf("cursor = %d, want %d", m.menuCursor, last)
	}
}

func TestCleanDeletedNoneFound(t *testing.T) {
	m := &Model{
		mode:      modeMenu,
		allLoaded: true,
		dialogs:   []tgc.Dialog{{ID: 1}, {ID: 2}},
	}
	m.ensureLoadedThen(intentCleanDeleted)
	if m.mode != modeMenu {
		t.Fatalf("mode = %v, want modeMenu", m.mode)
	}
	if !strings.Contains(m.status, "no deleted") {
		t.Fatalf("status = %q, want a 'no deleted' message", m.status)
	}
}

func TestCleanDeletedFoundEntersConfirm(t *testing.T) {
	m := &Model{
		mode:      modeMenu,
		allLoaded: true,
		dialogs:   []tgc.Dialog{{ID: 1}, {ID: 2, Deleted: true}, {ID: 3, Deleted: true}},
	}
	m.ensureLoadedThen(intentCleanDeleted)
	if m.mode != modeConfirm {
		t.Fatalf("mode = %v, want modeConfirm", m.mode)
	}
	if len(m.pendingTargets) != 2 {
		t.Fatalf("targets = %d, want 2 deleted accounts", len(m.pendingTargets))
	}
	if m.pending.Verb != "delete" {
		t.Fatalf("pending verb = %q, want delete", m.pending.Verb)
	}
	if m.returnMode != modeMenu {
		t.Fatalf("returnMode = %v, want modeMenu", m.returnMode)
	}
}
