package actions

import (
	"context"

	"github.com/gotd/td/tg"

	tgc "tg-cleaner/internal/tg"
)

// Block blocks a user or bot, optionally deleting the chat afterward. Groups
// and channels are skipped.
func Block() Action {
	return Action{Name: "Block", Verb: "block", Past: "blocked", Run: func(ctx context.Context, api *tg.Client, d tgc.Dialog, opts Options) error {
		if d.Type != tgc.DM && d.Type != tgc.Bot {
			return notApplicable("block", d)
		}
		if _, err := api.ContactsBlock(ctx, &tg.ContactsBlockRequest{ID: d.Peer}); err != nil {
			return err
		}
		if opts.AlsoDelete {
			_, err := api.MessagesDeleteHistory(ctx, &tg.MessagesDeleteHistoryRequest{
				Peer:   d.Peer,
				Revoke: opts.Revoke,
			})
			return err
		}
		return nil
	}}
}
