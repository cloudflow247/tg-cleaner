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
