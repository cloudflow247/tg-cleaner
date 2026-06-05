package cmd

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"

	"tg-cleaner/internal/render"
	"tg-cleaner/internal/theme"
)

var (
	listType    string
	listFilter  string
	listDeleted bool
	listPlain   bool
	listJSON    bool
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List dialogs (rich table on a terminal, tab-separated when piped)",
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

		r := render.Detect(listPlain)

		if listJSON {
			type row struct {
				Type     string `json:"type"`
				ID       int64  `json:"id"`
				Name     string `json:"name"`
				Username string `json:"username"`
				Unread   int    `json:"unread"`
				Muted    bool   `json:"muted"`
				Preview  string `json:"preview"`
			}
			out := make([]row, 0, len(dialogs))
			for _, d := range dialogs {
				out = append(out, row{
					Type: d.Type.Short(), ID: d.ID, Name: d.Name,
					Username: d.Username, Unread: d.Unread, Muted: d.Muted,
					Preview: previewLine(d.LastMessage, 60),
				})
			}
			s, err := r.JSON(out)
			if err != nil {
				return err
			}
			fmt.Print(s)
			return nil
		}

		headers := []string{"TYPE", "ID", "NAME", "UNRD", "PREVIEW"}
		rows := make([][]string, 0, len(dialogs))
		shorts := make([]string, 0, len(dialogs))
		unreads := make([]int, 0, len(dialogs))
		for _, d := range dialogs {
			unread := "·"
			if d.Unread > 0 {
				unread = strconv.Itoa(d.Unread)
			}
			rows = append(rows, []string{
				d.Type.Short(), strconv.FormatInt(d.ID, 10),
				d.Name, unread, previewLine(d.LastMessage, 60),
			})
			shorts = append(shorts, d.Type.Short())
			unreads = append(unreads, d.Unread)
		}

		styleCell := func(rowIdx, col int) lipgloss.Style {
			switch col {
			case 0:
				return theme.TypeStyle(shorts[rowIdx])
			case 3:
				return theme.UnreadStyle(unreads[rowIdx])
			default:
				return lipgloss.NewStyle().Foreground(theme.Secondary)
			}
		}
		fmt.Print(r.Table(headers, rows, styleCell))
		return nil
	},
}

// previewLine collapses newlines and truncates to max runes with an ellipsis.
func previewLine(s string, max int) string {
	s = strings.ReplaceAll(strings.ReplaceAll(s, "\n", " "), "\r", " ")
	rs := []rune(s)
	if len(rs) <= max {
		return s
	}
	if max <= 1 {
		return "…"
	}
	return string(rs[:max-1]) + "…"
}

func init() {
	listCmd.Flags().StringVar(&listType, "type", "", "filter by type: dm|group|channel|bot")
	listCmd.Flags().StringVar(&listFilter, "filter", "", "filter expression (e.g. \"--muted joined Telegram\")")
	listCmd.Flags().BoolVar(&listDeleted, "deleted", false, "only deleted-account DMs (shortcut for --filter=\"--deleted\")")
	listCmd.Flags().BoolVar(&listPlain, "plain", false, "force plain tab-separated output even on a terminal")
	listCmd.Flags().BoolVar(&listJSON, "json", false, "emit a JSON array")
	rootCmd.AddCommand(listCmd)
}
