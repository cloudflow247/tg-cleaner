package cmd

import (
	"context"
	"fmt"
	"strconv"

	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"

	"tg-cleaner/internal/render"
	tgc "tg-cleaner/internal/tg"
	"tg-cleaner/internal/theme"
)

var (
	statsPlain bool
	statsJSON  bool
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

		r := render.Detect(statsPlain)

		if statsJSON {
			s, err := r.JSON(map[string]int{
				"total": len(dialogs), "dm": dms, "group": groups,
				"channel": channels, "bot": bots, "saved": saved,
				"muted": muted, "unread": unread,
			})
			if err != nil {
				return err
			}
			fmt.Print(s)
			return nil
		}

		pairs := [][2]string{
			{"Total", strconv.Itoa(len(dialogs))},
			{"DMs", strconv.Itoa(dms)},
			{"Groups", strconv.Itoa(groups)},
			{"Channels", strconv.Itoa(channels)},
			{"Bots", strconv.Itoa(bots)},
			{"Saved", strconv.Itoa(saved)},
			{"Muted", strconv.Itoa(muted)},
			{"Unread", strconv.Itoa(unread)},
		}

		if !r.ColorEnabled() {
			fmt.Print(r.KeyVals(pairs))
			return nil
		}

		chips := theme.TypeChips(map[string]int{
			"dm": dms, "grp": groups, "ch": channels, "bot": bots, "saved": saved,
		})
		body := r.KeyVals(pairs)
		panel := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(theme.Primary).
			Padding(0, 1).
			Render(theme.Highlight.Render("Stats") + "\n\n" + chips + "\n\n" + body)
		fmt.Println(panel)
		return nil
	},
}

func init() {
	statsCmd.Flags().BoolVar(&statsPlain, "plain", false, "force plain key:value output")
	statsCmd.Flags().BoolVar(&statsJSON, "json", false, "emit a JSON object")
	rootCmd.AddCommand(statsCmd)
}
