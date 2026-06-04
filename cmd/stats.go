package cmd

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	tgc "tg-cleaner/internal/tg"
)

var statsCmd = &cobra.Command{
	Use:   "stats",
	Short: "Show dialog counts by type",
	RunE: func(cmd *cobra.Command, _ []string) error {
		ctx := cmd.Context()
		if ctx == nil {
			ctx = context.Background()
		}
		dialogs, err := loadDialogs(ctx, "")
		if err != nil {
			return err
		}

		var dms, groups, channels, bots, saved, muted, unread int
		for _, d := range dialogs {
			switch d.Type {
			case tgc.DM:
				dms++
			case tgc.Group:
				groups++
			case tgc.Channel:
				channels++
			case tgc.Bot:
				bots++
			case tgc.Saved:
				saved++
			}
			if d.Muted {
				muted++
			}
			if d.Unread > 0 {
				unread++
			}
		}

		fmt.Printf("Total    : %d\n", len(dialogs))
		fmt.Printf("DMs      : %d\n", dms)
		fmt.Printf("Groups   : %d\n", groups)
		fmt.Printf("Channels : %d\n", channels)
		fmt.Printf("Bots     : %d\n", bots)
		fmt.Printf("Saved    : %d\n", saved)
		fmt.Printf("Muted    : %d\n", muted)
		fmt.Printf("Unread   : %d\n", unread)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(statsCmd)
}
