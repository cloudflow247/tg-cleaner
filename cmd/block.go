package cmd

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/gotd/td/tg"
	"github.com/spf13/cobra"

	tgc "tg-cleaner/internal/tg"
)

var blockUser string

var blockCmd = &cobra.Command{
	Use:   "block",
	Short: "Block a specific user by username",
	RunE: func(cmd *cobra.Command, _ []string) error {
		if blockUser == "" {
			return errors.New("--user is required (e.g. --user=@spammer)")
		}
		uname := strings.TrimPrefix(blockUser, "@")
		ctx := cmd.Context()
		if ctx == nil {
			ctx = context.Background()
		}

		return tgc.WithClient(ctx, true, func(ctx context.Context, api *tg.Client) error {
			res, err := api.ContactsResolveUsername(ctx, &tg.ContactsResolveUsernameRequest{Username: uname})
			if err != nil {
				return fmt.Errorf("resolve @%s: %w", uname, err)
			}
			var peer tg.InputPeerClass
			for _, u := range res.Users {
				if user, ok := u.(*tg.User); ok {
					ah, _ := user.GetAccessHash()
					peer = &tg.InputPeerUser{UserID: user.ID, AccessHash: ah}
					break
				}
			}
			if peer == nil {
				return fmt.Errorf("@%s is not a user", uname)
			}
			if flagDryRun {
				fmt.Printf("[DRY-RUN] would block @%s\n", uname)
				return nil
			}
			if _, err := api.ContactsBlock(ctx, &tg.ContactsBlockRequest{ID: peer}); err != nil {
				return err
			}
			fmt.Printf("✓ Blocked @%s\n", uname)
			return nil
		})
	},
}

func init() {
	blockCmd.Flags().StringVar(&blockUser, "user", "", "username to block, e.g. @spammer")
	rootCmd.AddCommand(blockCmd)
}
