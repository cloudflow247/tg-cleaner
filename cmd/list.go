package cmd

import (
	"context"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

var (
	listType    string
	listFilter  string
	listDeleted bool
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List dialogs to stdout (pipeable)",
	RunE: func(cmd *cobra.Command, _ []string) error {
		ctx := cmd.Context()
		if ctx == nil {
			ctx = context.Background()
		}
		deleted := ""
		if listDeleted {
			deleted = "--deleted"
		}
		dialogs, err := loadDialogs(ctx, buildFilterString(listType, listFilter, deleted))
		if err != nil {
			return err
		}
		for _, d := range dialogs {
			preview := strings.ReplaceAll(d.LastMessage, "\n", " ")
			if len(preview) > 60 {
				preview = preview[:57] + "…"
			}
			fmt.Printf("%-7s\t%-14d\t%s\t%s\n", d.Type, d.ID, d.Name, preview)
		}
		return nil
	},
}

func init() {
	listCmd.Flags().StringVar(&listType, "type", "", "filter by type: dm|group|channel|bot")
	listCmd.Flags().StringVar(&listFilter, "filter", "", "filter expression (e.g. \"--muted joined Telegram\")")
	listCmd.Flags().BoolVar(&listDeleted, "deleted", false, "only deleted-account DMs (shortcut for --filter=\"--deleted\")")
	rootCmd.AddCommand(listCmd)
}
