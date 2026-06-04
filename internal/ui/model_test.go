package ui

import (
	"testing"

	"tg-cleaner/internal/actions"
	tgc "tg-cleaner/internal/tg"
)

func newModel(verb actions.Action, dryRun bool) *Model {
	m := &Model{
		dialogs:  []tgc.Dialog{{ID: 1}, {ID: 2}, {ID: 3}},
		selected: map[int64]bool{1: true, 2: true},
		pending:  verb,
		dryRun:   dryRun,
	}
	m.recomputeView()
	return m
}

func ids(ds []tgc.Dialog) []int64 {
	out := make([]int64, len(ds))
	for i, d := range ds {
		out[i] = d.ID
	}
	return out
}

func TestApplyResultRemovesDeletedAndClearsSelection(t *testing.T) {
	m := newModel(actions.Delete(), false)
	m.applyResult(actions.Result{Outcomes: []actions.Outcome{
		{Dialog: tgc.Dialog{ID: 1}, Status: "ok"},
		{Dialog: tgc.Dialog{ID: 2}, Status: "failed"},
	}})

	// Succeeded delete (1) is pruned; failed (2) stays in the list.
	if got := ids(m.dialogs); len(got) != 2 || got[0] != 2 || got[1] != 3 {
		t.Fatalf("dialogs = %v, want [2 3]", got)
	}
	// The whole selection is cleared after every run.
	if len(m.selected) != 0 {
		t.Errorf("selection should be empty after a run, got %v", m.selected)
	}
}

func TestApplyResultMuteKeepsDialogs(t *testing.T) {
	m := newModel(actions.Mute(), false)
	m.applyResult(actions.Result{Outcomes: []actions.Outcome{
		{Dialog: tgc.Dialog{ID: 1}, Status: "ok"},
	}})

	if len(m.dialogs) != 3 {
		t.Fatalf("mute must not remove dialogs, got %v", ids(m.dialogs))
	}
	if m.selected[1] {
		t.Error("acted dialog should be deselected after mute")
	}
}

func TestApplyResultDryRunChangesNothing(t *testing.T) {
	m := newModel(actions.Delete(), true)
	m.applyResult(actions.Result{Outcomes: []actions.Outcome{
		{Dialog: tgc.Dialog{ID: 1}, Status: "would-delete"},
	}})

	if len(m.dialogs) != 3 {
		t.Fatalf("dry-run must keep all dialogs, got %v", ids(m.dialogs))
	}
	if !m.selected[1] || !m.selected[2] {
		t.Error("dry-run must preserve selection")
	}
}
