package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	tgc "tg-cleaner/internal/tg"
)

func viewModel(mode mode) *Model {
	m := &Model{
		width: 100, height: 24,
		dialogs:  []tgc.Dialog{{ID: 1, Name: "Alice", Type: tgc.DM}},
		selected: map[int64]bool{},
		mode:     mode,
	}
	m.recomputeView()
	return m
}

func TestViewAlwaysFillsHeightWithFooterPinned(t *testing.T) {
	for _, md := range []mode{modeMenu, modeList, modeDetail, modeStats, modeSettings, modeHelp} {
		m := viewModel(md)
		out := m.View()
		if got := lipgloss.Height(out); got != m.height {
			t.Errorf("mode %v: View height = %d, want %d", md, got, m.height)
		}
	}
}

func TestViewListFooterPinnedToBottom(t *testing.T) {
	m := viewModel(modeList)
	lines := strings.Split(m.View(), "\n")
	last := lines[len(lines)-1]
	if !strings.Contains(last, "quit") {
		t.Fatalf("bottom line should be the footer: %q", last)
	}
}
