package actions

import (
	"context"

	"github.com/gotd/td/tg"

	tgc "tg-cleaner/internal/tg"
)

// Report reports a dialog/user to Telegram as spam.
func Report() Action {
	return Action{Name: "Report", Verb: "report", Past: "reported", Run: func(ctx context.Context, api *tg.Client, d tgc.Dialog, opts Options) error {
		_, err := api.AccountReportPeer(ctx, &tg.AccountReportPeerRequest{
			Peer:    d.Peer,
			Reason:  &tg.InputReportReasonSpam{},
			Message: "",
		})
		return err
	}}
}
