package theme

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestTypeStyleColors(t *testing.T) {
	cases := map[string]lipgloss.Color{
		"dm":    AccentDM,
		"grp":   AccentGroup,
		"ch":    AccentChannel,
		"bot":   AccentBot,
		"saved": Neutral,
		"???":   Neutral, // unknown falls back to neutral
	}
	for short, want := range cases {
		if got := TypeStyle(short).GetForeground(); got != want {
			t.Errorf("TypeStyle(%q) fg = %v, want %v", short, got, want)
		}
	}
}

func TestUnreadStyleThreshold(t *testing.T) {
	if got := UnreadStyle(0).GetForeground(); got != Neutral {
		t.Errorf("UnreadStyle(0) fg = %v, want Neutral", got)
	}
	if got := UnreadStyle(3).GetForeground(); got != Primary {
		t.Errorf("UnreadStyle(3) fg = %v, want Primary", got)
	}
	if got := UnreadStyle(UnreadHot).GetForeground(); got != Danger {
		t.Errorf("UnreadStyle(%d) fg = %v, want Danger", UnreadHot, got)
	}
}

func TestTypeChipsRendersAllCounts(t *testing.T) {
	out := TypeChips(map[string]int{"dm": 5, "grp": 2})
	for _, want := range []string{"5", "dm", "2", "grp"} {
		if !strings.Contains(out, want) {
			t.Errorf("TypeChips output %q missing %q", out, want)
		}
	}
}
