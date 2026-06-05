package actions

import (
	"context"

	"github.com/gotd/td/tg"

	tgc "tg-cleaner/internal/tg"
)

// Clear wipes the message history of a dialog while keeping the dialog itself.
func Clear() Action {
	return Action{Name: "Clear History", Verb: "clear", Past: "cleared", Run: func(ctx context.Context, api *tg.Client, d tgc.Dialog, opts Options) error {
		if ch, ok := asInputChannel(d); ok {
			_, err := api.ChannelsDeleteHistory(ctx, &tg.ChannelsDeleteHistoryRequest{
				Channel: ch,
				MaxID:   0,
			})
			return err
		}
		_, err := api.MessagesDeleteHistory(ctx, &tg.MessagesDeleteHistoryRequest{
			Peer:      d.Peer,
			JustClear: true,
			Revoke:    opts.Revoke,
		})
		return err
	}}
}
