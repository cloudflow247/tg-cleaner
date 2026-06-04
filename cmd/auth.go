package cmd

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	tgc "tg-cleaner/internal/tg"
	"tg-cleaner/internal/theme"
)

var authCmd = &cobra.Command{
	Use:   "auth",
	Short: "Log in / re-authenticate with Telegram",
	RunE: func(cmd *cobra.Command, _ []string) error {
		theme.PrintBanner()
		ctx := cmd.Context()
		if ctx == nil {
			ctx = context.Background()
		}
		return tgc.Login(ctx)
	},
}

var logoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Clear the saved session",
	RunE: func(_ *cobra.Command, _ []string) error {
		if err := tgc.Logout(); err != nil {
			return err
		}
		fmt.Println("✓ Session cleared.")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(authCmd, logoutCmd)
}
