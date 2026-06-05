package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestFrameIsExactlyHeightAndPinsFooter(t *testing.T) {
	out := frame("BRAND", "a\nb\nc", "f1\nf2", 10)
	if got := lipgloss.Height(out); got != 10 {
		t.Fatalf("frame height = %d, want 10", got)
	}
	lines := strings.Split(out, "\n")
	if lines[0] != "BRAND" {
		t.Errorf("first line = %q, want BRAND", lines[0])
	}
	if lines[len(lines)-2] != "f1" || lines[len(lines)-1] != "f2" {
		t.Errorf("footer not pinned: last two = %q, %q", lines[len(lines)-2], lines[len(lines)-1])
	}
}

func TestFrameTruncatesTallContent(t *testing.T) {
	tall := strings.Repeat("x\n", 50)
	out := frame("B", tall, "f1\nf2", 8)
	if got := lipgloss.Height(out); got != 8 {
		t.Fatalf("frame height = %d, want 8", got)
	}
}

func TestScrollbarMask(t *testing.T) {
	// 100 items, window of 10, 10-row gutter.
	top0 := scrollbarMask(100, 10, 0, 10)
	if !top0[0] || top0[1] {
		t.Errorf("at top, thumb should start at row 0: %v", top0)
	}
	bottom := scrollbarMask(100, 10, 90, 10)
	if !bottom[9] || bottom[8] {
		t.Errorf("at bottom, thumb should end at last row: %v", bottom)
	}
	// Everything visible -> no thumb (all track/false).
	none := scrollbarMask(5, 10, 0, 10)
	for i, v := range none {
		if v {
			t.Errorf("no scroll needed but thumb at %d: %v", i, none)
		}
	}
}

func TestFrameNeverExceedsHeight(t *testing.T) {
	for _, h := range []int{1, 2, 3, 4} {
		out := frame("BRAND", "x\ny\nz", "f1\nf2", h)
		if got := lipgloss.Height(out); got > h {
			t.Errorf("height %d: frame produced %d lines (exceeds height)", h, got)
		}
	}
	// Even when too short for content, the footer's last line stays at the bottom.
	out := frame("BRAND", "x\ny", "f1\nf2", 2)
	lines := strings.Split(out, "\n")
	if lines[len(lines)-1] != "f2" {
		t.Errorf("footer not pinned at tiny height: %q", lines)
	}
}
