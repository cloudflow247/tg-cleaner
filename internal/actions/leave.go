package actions

import (
	"context"

	"github.com/gotd/td/tg"

	tgc "tg-cleaner/internal/tg"
)

// Leave leaves a channel, supergroup, or basic group. DMs/bots are skipped.
func Leave() Action {
	return Action{Name: "Leave", Verb: "leave", Past: "left", Run: func(ctx context.Context, api *tg.Client, d tgc.Dialog, opts Options) error {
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
		return notApplicable("leave", d)
	}}
}
