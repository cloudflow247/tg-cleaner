package tg

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/gotd/td/bin"
	"github.com/gotd/td/telegram"
	"github.com/gotd/td/tg"
	"github.com/gotd/td/tgerr"
)

// maxFloodWait caps how long the client transparently waits out a FLOOD_WAIT
// before giving up and surfacing the error. Telegram can demand very long
// waits after aggressive bulk operations; rather than appear hung indefinitely,
// we surface anything past this so the caller can decide.
const maxFloodWait = 5 * time.Minute

// notifyFloodWaitThreshold is the shortest wait worth telling the user about.
// Below this a brief pause is invisible; above it a silent command looks frozen.
const notifyFloodWaitThreshold = 10 * time.Second

// floodSleep is overridable in tests so backoff can be verified instantly. It
// respects context cancellation so a long wait can still be interrupted.
var floodSleep = func(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// floodWaitWaiter returns a gotd middleware that transparently absorbs
// FLOOD_WAIT errors on every RPC: it sleeps for the server-requested duration
// and retries, covering the dialog-fetch path as well as destructive actions.
// Waits longer than maxFloodWait are surfaced as errors instead of hanging the
// process; each wait is reported through notify (may be nil) so a paused
// command does not look frozen.
func floodWaitWaiter(notify func(d time.Duration)) telegram.Middleware {
	return telegram.MiddlewareFunc(func(next tg.Invoker) telegram.InvokeFunc {
		return func(ctx context.Context, input bin.Encoder, output bin.Decoder) error {
			for {
				err := next.Invoke(ctx, input, output)
				wait, ok := tgerr.AsFloodWait(err)
				if !ok {
					return err // success or a non-flood error: nothing to do.
				}
				if wait > maxFloodWait {
					return err // too long to wait out silently; let the caller decide.
				}
				if notify != nil {
					notify(wait)
				}
				if serr := floodSleep(ctx, wait); serr != nil {
					return serr
				}
			}
		}
	})
}

// notifyFloodWait prints a one-line notice when a flood-wait pause is long
// enough to look like a hang.
func notifyFloodWait(d time.Duration) {
	if d >= notifyFloodWaitThreshold {
		fmt.Fprintf(os.Stderr, "Telegram rate limit hit — waiting %s before retrying…\n", d.Round(time.Second))
	}
}
