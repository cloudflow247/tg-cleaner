package cmd

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"tg-cleaner/internal/actions"
)

var exportFormat string

var exportCmd = &cobra.Command{
	Use:   "export",
	Short: "Export the full dialog list",
	RunE: func(cmd *cobra.Command, _ []string) error {
		ctx := cmd.Context()
		if ctx == nil {
			ctx = context.Background()
		}
		dialogs, err := loadDialogs(ctx, "")
		if err != nil {
			return err
		}
		out, err := actions.ExportDialogs(dialogs, exportFormat)
		if err != nil {
			return err
		}
		fmt.Print(out)
		return nil
	},
}

func init() {
	exportCmd.Flags().StringVar(&exportFormat, "format", "json", "export format: json|txt")
	rootCmd.AddCommand(exportCmd)
}
