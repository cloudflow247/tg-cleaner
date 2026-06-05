// Package actions implements the destructive Telegram operations (delete, leave,
// mute, block, clear, report) behind a uniform Action interface, plus the bulk
// runner that drives progress, dry-run, and FLOOD_WAIT backoff.
package actions

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/gotd/td/tg"
	"github.com/gotd/td/tgerr"

	tgc "tg-cleaner/internal/tg"
)

// ErrSkip marks a dialog the action does not apply to (e.g. leaving a DM). It is
// counted as "skipped" rather than "failed".
var ErrSkip = errors.New("not applicable")

// sleep is overridable in tests so FLOOD_WAIT backoff can be verified instantly.
var sleep = time.Sleep

// maxFloodRetries bounds how many times a single dialog is retried on FLOOD_WAIT.
const maxFloodRetries = 5

// Options modulate an action's behavior.
type Options struct {
	DryRun     bool // preview only; never calls the API
	Revoke     bool // delete for everyone, where applicable
	AlsoDelete bool // for block: also delete the chat afterward
}

// Action is a named destructive operation over a single dialog.
type Action struct {
	Name string // human label, e.g. "Delete"
	Verb string // lowercase verb for status strings, e.g. "delete"
	Past string // past-tense label for completed-action logs, e.g. "deleted"
	Run  func(ctx context.Context, api *tg.Client, d tgc.Dialog, opts Options) error
}

// Outcome is the per-dialog result of a bulk run.
type Outcome struct {
	Dialog tgc.Dialog
	Status string // ok | failed | skipped | would-<verb>
	Err    error
}

// Result aggregates a bulk run.
type Result struct {
	OK       int
	Failed   int
	Skipped  int
	Outcomes []Outcome
}

// RunBulk applies act to every dialog, reporting progress and tallying results.
// FLOOD_WAIT errors pause and retry transparently; dry-run records intentions
// without touching the API.
func RunBulk(ctx context.Context, api *tg.Client, act Action, ds []tgc.Dialog, opts Options, progress func(done, total int, d tgc.Dialog)) Result {
	res := Result{}
	for i, d := range ds {
		if progress != nil {
			progress(i+1, len(ds), d)
		}

		if opts.DryRun {
			res.OK++
			res.Outcomes = append(res.Outcomes, Outcome{Dialog: d, Status: "would-" + act.Verb})
			continue
		}

		err := runWithRetry(ctx, api, act, d, opts)
		switch {
		case err == nil:
			res.OK++
			res.Outcomes = append(res.Outcomes, Outcome{Dialog: d, Status: "ok"})
		case errors.Is(err, ErrSkip):
			res.Skipped++
			res.Outcomes = append(res.Outcomes, Outcome{Dialog: d, Status: "skipped", Err: err})
		default:
			res.Failed++
			res.Outcomes = append(res.Outcomes, Outcome{Dialog: d, Status: "failed", Err: err})
		}
	}
	return res
}

func runWithRetry(ctx context.Context, api *tg.Client, act Action, d tgc.Dialog, opts Options) error {
	for attempt := 0; ; attempt++ {
		err := act.Run(ctx, api, d, opts)
		if err == nil {
			return nil
		}
		if wait, ok := tgerr.AsFloodWait(err); ok && attempt < maxFloodRetries {
			sleep(wait)
			continue
		}
		return err
	}
}

// --- shared peer converters --------------------------------------------------

func asInputChannel(d tgc.Dialog) (*tg.InputChannel, bool) {
	if p, ok := d.Peer.(*tg.InputPeerChannel); ok {
		return &tg.InputChannel{ChannelID: p.ChannelID, AccessHash: p.AccessHash}, true
	}
	return nil, false
}

func asInputUser(d tgc.Dialog) (*tg.InputUser, bool) {
	if p, ok := d.Peer.(*tg.InputPeerUser); ok {
		return &tg.InputUser{UserID: p.UserID, AccessHash: p.AccessHash}, true
	}
	return nil, false
}

func chatID(d tgc.Dialog) (int64, bool) {
	if p, ok := d.Peer.(*tg.InputPeerChat); ok {
		return p.ChatID, true
	}
	return 0, false
}

func notApplicable(verb string, d tgc.Dialog) error {
	return fmt.Errorf("%w: cannot %s a %s", ErrSkip, verb, d.Type)
}
