package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestFooterLinesAlwaysTwoLinesWithinWidth(t *testing.T) {
	longA := "↑↓ move · space sel · v range · / filter · sel 1234567890"
	longB := "D L M B C R act · E export · s sort · o sel-only · i invert · ? keys · q"
	for _, w := range []int{10, 24, 40, 80, 200} {
		out := footerLines(longA, longB, w)
		lines := strings.Split(out, "\n")
		if len(lines) != 2 {
			t.Fatalf("width %d: got %d lines, want 2", w, len(lines))
		}
		for i, ln := range lines {
			if lipgloss.Width(ln) > w {
				t.Errorf("width %d: line %d width %d exceeds %d", w, i, lipgloss.Width(ln), w)
			}
		}
	}
}

func TestFooterViewShowsSelectionCount(t *testing.T) {
	m := &Model{width: 100, mode: modeList, selected: map[int64]bool{1: true, 2: true}}
	out := m.footerView()
	if !strings.Contains(out, "sel 2") {
		t.Fatalf("list footer should show selection count: %q", out)
	}
}

func TestFooterViewVisualMode(t *testing.T) {
	m := &Model{width: 100, mode: modeList, selected: map[int64]bool{}, rangeActive: true}
	if !strings.Contains(m.footerView(), "VISUAL") {
		t.Fatal("visual-range footer should say VISUAL")
	}
}

func TestHelpContentListsKeys(t *testing.T) {
	m := &Model{width: 100, height: 24}
	out := m.helpContent()
	if !strings.Contains(out, "invert") || !strings.Contains(out, "sort") {
		t.Fatalf("help overlay should list new keys: %q", out)
	}
}
