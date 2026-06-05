package ui

import (
	"strings"
	"testing"

	tgc "tg-cleaner/internal/tg"
)

func TestStatsViewCountsDeleted(t *testing.T) {
	m := &Model{
		width: 80, height: 24,
		dialogs: []tgc.Dialog{
			{Type: tgc.DM},
			{Type: tgc.DM, Deleted: true},
			{Type: tgc.Group, Muted: true},
		},
	}
	out := m.statsView()
	if !strings.Contains(out, "Deleted accounts : 1") {
		t.Fatalf("stats view missing deleted count: %q", out)
	}
	if !strings.Contains(out, "Total            : 3") {
		t.Fatalf("stats view wrong total: %q", out)
	}
}
