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
	out := m.detailContent()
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
	out := m.detailContent()
	if strings.Contains(out, "account no longer exists") {
		t.Fatalf("live user must not show a deleted row: %q", out)
	}
}

func TestDialogDetailBodyShowsFields(t *testing.T) {
	d := tgc.Dialog{ID: 7, Name: "Ada", Type: tgc.DM, Username: "ada", Unread: 3}
	out := dialogDetailBody(d, 60)
	if !strings.Contains(out, "@ada") || !strings.Contains(out, "Telegram ID: 7") {
		t.Fatalf("detail body missing fields: %q", out)
	}
}

func TestDetailContentRendersCurrent(t *testing.T) {
	m := &Model{
		width: 100, height: 24,
		dialogs: []tgc.Dialog{{ID: 1, Name: "Zed", Type: tgc.DM}},
		mode:    modeDetail,
	}
	m.recomputeView()
	if !strings.Contains(m.detailContent(), "Zed") {
		t.Fatal("detailContent should render the current dialog")
	}
}
