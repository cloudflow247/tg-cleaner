// Package cmd wires up the tg-cleaner Cobra command tree.
package cmd

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/gotd/td/tg"
	"github.com/spf13/cobra"

	tgc "tg-cleaner/internal/tg"
	"tg-cleaner/internal/theme"
	"tg-cleaner/internal/ui"
)

var (
	flagDryRun bool
	flagYes    bool
)

var rootCmd = &cobra.Command{
	Use:   "tg-cleaner",
	Short: "Telegram Chat Manager CLI — by XLAB.CODES",
	Long: "tg-cleaner manages, filters, and bulk-cleans your Telegram chats from the terminal.\n" +
		"Run with no subcommand to open the interactive TUI.",
	SilenceUsage:  true,
	SilenceErrors: true,
	RunE:          runTUI,
}

// Execute runs the root command and exits non-zero with a friendly message on error.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, theme.Error.Render("error: ")+err.Error())
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().BoolVar(&flagDryRun, "dry-run", false, "preview destructive actions without making changes")
	rootCmd.PersistentFlags().BoolVarP(&flagYes, "yes", "y", false, "skip confirmation prompts")
}

func runTUI(cmd *cobra.Command, _ []string) error {
	theme.PrintBanner()
	ctx := cmd.Context()
	if ctx == nil {
		ctx = context.Background()
	}

	return tgc.WithClient(ctx, true, func(ctx context.Context, api *tg.Client) error {
		var selfID int64
		err := theme.Connecting("connecting", func() error {
			id, err := tgc.Self(ctx, api)
			if err != nil {
				return err
			}
			selfID = id
			return nil
		})
		if err != nil {
			return err
		}
		// Dialogs load lazily inside the TUI, so it opens immediately.
		return ui.Run(ctx, api, selfID, flagDryRun)
	})
}

// buildFilterString combines the --type and --filter flags (plus any extra
// tokens such as --deleted) into a single filter expression understood by
// tgc.ParseFilter. Empty parts are skipped.
func buildFilterString(typeFlag, filterFlag string, extra ...string) string {
	var parts []string
	if typeFlag != "" {
		parts = append(parts, "--type="+typeFlag)
	}
	if filterFlag != "" {
		parts = append(parts, filterFlag)
	}
	for _, e := range extra {
		if e != "" {
			parts = append(parts, e)
		}
	}
	return strings.Join(parts, " ")
}

// loadDialogs connects (requiring auth) and returns the filtered dialog list.
func loadDialogs(ctx context.Context, filterStr string) ([]tgc.Dialog, error) {
	filter := tgc.ParseFilter(filterStr)
	var out []tgc.Dialog
	err := tgc.WithClient(ctx, true, func(ctx context.Context, api *tg.Client) error {
		selfID, err := tgc.Self(ctx, api)
		if err != nil {
			return err
		}
		all, err := tgc.FetchAll(ctx, api, selfID)
		if err != nil {
			return err
		}
		for _, d := range all {
			if filter.Matches(d) {
				out = append(out, d)
			}
		}
		return nil
	})
	return out, err
}
