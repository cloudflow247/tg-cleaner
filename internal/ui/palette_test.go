package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestFuzzyMatchSubsequence(t *testing.T) {
	if !fuzzyMatch("dl", "delete") {
		t.Error("dl should match delete")
	}
	if !fuzzyMatch("", "anything") {
		t.Error("empty query matches everything")
	}
	if fuzzyMatch("xz", "delete") {
		t.Error("xz should not match delete")
	}
	if !fuzzyMatch("MUTE", "mute chat") {
		t.Error("match should be case-insensitive")
	}
}

func TestCommandRegistryHasCoreActions(t *testing.T) {
	cmds := paletteCommands()
	want := map[string]bool{"delete": false, "leave": false, "mute": false, "sort: name": false, "filter: unread": false}
	for _, c := range cmds {
		if _, ok := want[c.title]; ok {
			want[c.title] = true
		}
	}
	for title, found := range want {
		if !found {
			t.Errorf("registry missing command %q", title)
		}
	}
}

func TestFilterCommandsNarrows(t *testing.T) {
	all := paletteCommands()
	got := filterCommands(all, "mute")
	if len(got) == 0 || len(got) >= len(all) {
		t.Errorf("filterCommands(mute) returned %d of %d", len(got), len(all))
	}
}

func TestPaletteCursorStaysInBounds(t *testing.T) {
	m := &Model{}
	m.openPalette() // empty query → all commands match
	n := len(paletteCommands())
	down := tea.KeyMsg{Type: tea.KeyDown}
	for i := 0; i < n+5; i++ { // press down well past the end
		m.updatePalette(down)
	}
	if m.paletteCursor != n-1 {
		t.Errorf("cursor ran past the last command: got %d, want %d", m.paletteCursor, n-1)
	}
	up := tea.KeyMsg{Type: tea.KeyUp}
	for i := 0; i < n+5; i++ { // and back up past the start
		m.updatePalette(up)
	}
	if m.paletteCursor != 0 {
		t.Errorf("cursor ran past the first command: got %d, want 0", m.paletteCursor)
	}
}
