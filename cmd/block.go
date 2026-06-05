package cmd

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/gotd/td/tg"
	"github.com/spf13/cobra"

	"tg-cleaner/internal/render"
	tgc "tg-cleaner/internal/tg"
	"tg-cleaner/internal/theme"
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
			r := render.Detect(false)
			if flagDryRun {
				line := fmt.Sprintf("~ would block @%s", uname)
				if r.ColorEnabled() {
					line = theme.Dim.Render(line)
				}
				fmt.Println(line)
				return nil
			}
			if _, err := api.ContactsBlock(ctx, &tg.ContactsBlockRequest{ID: peer}); err != nil {
				return err
			}
			line := fmt.Sprintf("✓ Blocked @%s", uname)
			if r.ColorEnabled() {
				line = theme.Highlight.Render(line)
			}
			fmt.Println(line)
			return nil
		})
	},
}

func init() {
	blockCmd.Flags().StringVar(&blockUser, "user", "", "username to block, e.g. @spammer")
	rootCmd.AddCommand(blockCmd)
}
