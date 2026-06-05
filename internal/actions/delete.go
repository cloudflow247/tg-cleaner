package actions

import (
	"context"

	"github.com/gotd/td/tg"

	tgc "tg-cleaner/internal/tg"
)

// Delete removes a dialog. For channels and supergroups, deleting the dialog
// means leaving it; for basic groups it means removing yourself; for DMs and
// bots it deletes the message history (which clears the dialog).
func Delete() Action {
	return Action{Name: "Delete", Verb: "delete", Past: "deleted", Run: func(ctx context.Context, api *tg.Client, d tgc.Dialog, opts Options) error {
		if ch, ok := asInputChannel(d); ok {
			_, err := api.ChannelsLeaveChannel(ctx, ch)
			return err
		}
		if id, ok := chatID(d); ok {
			_, err := api.MessagesDeleteChatUser(ctx, &tg.MessagesDeleteChatUserRequest{
				ChatID: id,
				UserID: &tg.InputUserSelf{},
			})
			return err
		}
		_, err := api.MessagesDeleteHistory(ctx, &tg.MessagesDeleteHistoryRequest{
			Peer:   d.Peer,
			Revoke: opts.Revoke,
		})
		return err
	}}
}
