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
