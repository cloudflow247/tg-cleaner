package ui

import (
	"strings"
	"testing"

	tgc "tg-cleaner/internal/tg"
)

func TestDetailViewShowsDeletedFlag(t *testing.T) {
	m := &Model{
		width: 80, height: 24,
		dialogs: []tgc.Dialog{{ID: 1, Name: "Deleted Account", Type: tgc.DM, Deleted: true}},
		mode:    modeDetail,
	}
	m.recomputeView()
	out := m.detailView()
	if !strings.Contains(out, "account no longer exists") {
		t.Fatalf("detail view should show the deleted flag: %q", out)
	}
}

func TestDetailViewLiveUserNoDeletedRow(t *testing.T) {
	m := &Model{
		width: 80, height: 24,
		dialogs: []tgc.Dialog{{ID: 2, Name: "Ada", Type: tgc.DM}},
		mode:    modeDetail,
	}
	m.recomputeView()
	out := m.detailView()
	if strings.Contains(out, "account no longer exists") {
		t.Fatalf("live user must not show a deleted row: %q", out)
	}
}
