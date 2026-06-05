package actions

import (
	"context"

	"github.com/gotd/td/tg"

	tgc "tg-cleaner/internal/tg"
)

// permanentMute is the far-future timestamp Telegram clients use for an
// indefinite mute (max int32 / "year 2038").
const permanentMute = 2147483647

// Mute mutes a dialog indefinitely.
func Mute() Action {
	return Action{Name: "Mute", Verb: "mute", Past: "muted", Run: func(ctx context.Context, api *tg.Client, d tgc.Dialog, opts Options) error {
		var settings tg.InputPeerNotifySettings
		settings.SetMuteUntil(permanentMute)
		_, err := api.AccountUpdateNotifySettings(ctx, &tg.AccountUpdateNotifySettingsRequest{
			Peer:     &tg.InputNotifyPeer{Peer: d.Peer},
			Settings: settings,
		})
		return err
	}}
}
