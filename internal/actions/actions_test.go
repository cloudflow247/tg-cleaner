package actions

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/gotd/td/tg"
	"github.com/gotd/td/tgerr"

	tgc "tg-cleaner/internal/tg"
)

func dialogs(n int) []tgc.Dialog {
	ds := make([]tgc.Dialog, n)
	for i := range ds {
		ds[i] = tgc.Dialog{ID: int64(i), Name: "chat", Type: tgc.DM}
	}
	return ds
}

func TestRunBulkCountsOKAndFailed(t *testing.T) {
	calls := 0
	act := Action{Name: "Test", Verb: "test", Run: func(_ context.Context, _ *tg.Client, d tgc.Dialog, _ Options) error {
		calls++
		if d.ID%2 == 0 {
			return nil
		}
		return errors.New("boom")
	}}

	res := RunBulk(context.Background(), nil, act, dialogs(4), Options{}, nil)
	if calls != 4 {
		t.Fatalf("expected 4 calls, got %d", calls)
	}
	if res.OK != 2 || res.Failed != 2 {
		t.Fatalf("OK=%d Failed=%d, want 2/2", res.OK, res.Failed)
	}
}

func TestRunBulkDryRunNeverCallsRun(t *testing.T) {
	called := false
	act := Action{Name: "Test", Verb: "delete", Run: func(context.Context, *tg.Client, tgc.Dialog, Options) error {
		called = true
		return nil
	}}

	res := RunBulk(context.Background(), nil, act, dialogs(3), Options{DryRun: true}, nil)
	if called {
		t.Fatal("dry-run must not call Run")
	}
	if res.OK != 3 {
		t.Fatalf("OK=%d, want 3", res.OK)
	}
	for _, o := range res.Outcomes {
		if o.Status != "would-delete" {
			t.Fatalf("status=%q, want would-delete", o.Status)
		}
	}
}

func TestRunBulkSkip(t *testing.T) {
	act := Action{Name: "Leave", Verb: "leave", Run: func(context.Context, *tg.Client, tgc.Dialog, Options) error {
		return notApplicable("leave", tgc.Dialog{Type: tgc.DM})
	}}
	res := RunBulk(context.Background(), nil, act, dialogs(2), Options{}, nil)
	if res.Skipped != 2 {
		t.Fatalf("Skipped=%d, want 2", res.Skipped)
	}
}

func TestRunBulkFloodWaitBackoffAndRetry(t *testing.T) {
	var slept []time.Duration
	orig := sleep
	sleep = func(d time.Duration) { slept = append(slept, d) }
	defer func() { sleep = orig }()

	attempts := 0
	act := Action{Name: "Test", Verb: "test", Run: func(context.Context, *tg.Client, tgc.Dialog, Options) error {
		attempts++
		if attempts == 1 {
			return tgerr.New(420, "FLOOD_WAIT_3")
		}
		return nil
	}}

	res := RunBulk(context.Background(), nil, act, dialogs(1), Options{}, nil)
	if res.OK != 1 {
		t.Fatalf("OK=%d, want 1 after retry", res.OK)
	}
	if len(slept) != 1 || slept[0] != 3*time.Second {
		t.Fatalf("expected one 3s sleep, got %v", slept)
	}
}

func TestRunBulkReportsOutcomePerItem(t *testing.T) {
	act := Action{Name: "Test", Verb: "test", Past: "tested", Run: func(_ context.Context, _ *tg.Client, d tgc.Dialog, _ Options) error {
		if d.ID == 1 {
			return errors.New("boom")
		}
		return nil
	}}

	var got []Outcome
	var dones []int
	RunBulk(context.Background(), nil, act, dialogs(3), Options{}, func(done, total int, o Outcome) {
		got = append(got, o)
		dones = append(dones, done)
		if total != 3 {
			t.Fatalf("total=%d, want 3", total)
		}
	})

	if len(got) != 3 {
		t.Fatalf("callback fired %d times, want 3", len(got))
	}
	if dones[0] != 1 || dones[1] != 2 || dones[2] != 3 {
		t.Fatalf("done sequence = %v, want [1 2 3]", dones)
	}
	if got[0].Status != "ok" || got[1].Status != "failed" || got[2].Status != "ok" {
		t.Fatalf("statuses = %q/%q/%q", got[0].Status, got[1].Status, got[2].Status)
	}
}

func TestExportFormats(t *testing.T) {
	ds := []tgc.Dialog{{ID: 7, Type: tgc.Bot, Name: "SpamBot", Username: "spambot", Unread: 2}}

	txt, err := ExportDialogs(ds, "txt")
	if err != nil {
		t.Fatal(err)
	}
	if want := "7\tBot\tSpamBot\t@spambot\n"; txt != want {
		t.Fatalf("txt=%q want %q", txt, want)
	}

	js, err := ExportDialogs(ds, "json")
	if err != nil {
		t.Fatal(err)
	}
	if !contains(js, `"username": "spambot"`) || !contains(js, `"type": "Bot"`) {
		t.Fatalf("json missing fields: %s", js)
	}

	if _, err := ExportDialogs(ds, "xml"); err == nil {
		t.Fatal("expected error for unknown format")
	}
}

func contains(s, sub string) bool { return len(s) >= len(sub) && (indexOf(s, sub) >= 0) }

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
