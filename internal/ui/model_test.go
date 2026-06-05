package ui

import (
	"strings"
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

func TestSummaryViewDryRunNeverSaysSucceeded(t *testing.T) {
	m := newModel(actions.Delete(), true)
	m.width, m.height = 80, 24
	m.result = &actions.Result{OK: 1466}

	out := m.summaryView()
	if strings.Contains(out, "succeeded") {
		t.Fatalf("dry-run summary must not say succeeded (the bug): %q", out)
	}
	if !strings.Contains(out, "DRY-RUN") || !strings.Contains(out, "would") {
		t.Fatalf("dry-run summary must flag a preview: %q", out)
	}
}

func TestSummaryViewRealRunSaysSucceeded(t *testing.T) {
	m := newModel(actions.Delete(), false)
	m.width, m.height = 80, 24
	m.result = &actions.Result{OK: 1466}

	out := m.summaryView()
	if !strings.Contains(out, "succeeded") {
		t.Fatalf("real-run summary should say succeeded: %q", out)
	}
	if strings.Contains(out, "DRY-RUN") {
		t.Fatalf("real-run summary must not mention dry-run: %q", out)
	}
}

func TestProgressMsgAppendsMultipleRunLines(t *testing.T) {
	m := &Model{progCh: make(chan progressMsg, 2)}
	o1 := actions.Outcome{Dialog: tgc.Dialog{Name: "Foo", Type: tgc.Group}, Status: "ok"}
	o2 := actions.Outcome{Dialog: tgc.Dialog{Name: "Bar", Type: tgc.Channel}, Status: "failed"}

	m.Update(progressMsg{done: 1, total: 2, outcome: o1})
	m.Update(progressMsg{done: 2, total: 2, outcome: o2})

	if len(m.runLog) != 2 {
		t.Fatalf("runLog len = %d, want 2", len(m.runLog))
	}
	if m.runLog[0].o.Dialog.Name != "Foo" || m.runLog[0].done != 1 {
		t.Fatalf("first line = %+v, want Foo/1", m.runLog[0])
	}
	if m.runLog[1].o.Dialog.Name != "Bar" || m.runLog[1].done != 2 {
		t.Fatalf("second line = %+v, want Bar/2", m.runLog[1])
	}
	if m.progDone != 2 || m.progTotal != 2 {
		t.Fatalf("progDone/progTotal = %d/%d, want 2/2", m.progDone, m.progTotal)
	}
}

func TestProgressMsgAppendsRunLog(t *testing.T) {
	m := &Model{progCh: make(chan progressMsg, 1)}
	o := actions.Outcome{Dialog: tgc.Dialog{Name: "Foo", Type: tgc.Group}, Status: "ok"}

	m.Update(progressMsg{done: 1, total: 3, outcome: o})

	if len(m.runLog) != 1 {
		t.Fatalf("runLog len = %d, want 1", len(m.runLog))
	}
	if m.runLog[0].done != 1 || m.runLog[0].total != 3 {
		t.Fatalf("runLine done/total = %d/%d, want 1/3", m.runLog[0].done, m.runLog[0].total)
	}
	if m.progDone != 1 || m.progTotal != 3 {
		t.Fatalf("progDone/progTotal = %d/%d, want 1/3", m.progDone, m.progTotal)
	}
}
