package cmd

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/gotd/td/tg"
	"github.com/spf13/cobra"

	"tg-cleaner/internal/actions"
	"tg-cleaner/internal/render"
	"tg-cleaner/internal/theme"
	tgc "tg-cleaner/internal/tg"
)

var (
	cleanType    string
	cleanFilter  string
	cleanAction  string
	cleanDeleted bool
	cleanPlain   bool
)

var cleanCmd = &cobra.Command{
	Use:   "clean",
	Short: "Headless bulk clean of dialogs matching a filter",
	Long: "Bulk-apply an action (delete, leave, mute, block, clear, report) to every\n" +
		"dialog matching --filter/--type. Always preview with --dry-run first.",
	RunE: func(cmd *cobra.Command, _ []string) error {
		ctx := cmd.Context()
		if ctx == nil {
			ctx = context.Background()
		}
		act, err := resolveAction(cleanAction)
		if err != nil {
			return err
		}
		deleted := ""
		if cleanDeleted {
			deleted = "--deleted"
		}
		filter := tgc.ParseFilter(buildFilterString(cleanType, cleanFilter, deleted))

		return tgc.WithClient(ctx, true, func(ctx context.Context, api *tg.Client) error {
			selfID, err := tgc.Self(ctx, api)
			if err != nil {
				return err
			}
			all, err := tgc.FetchAll(ctx, api, selfID)
			if err != nil {
				return err
			}
			var targets []tgc.Dialog
			for _, d := range all {
				if filter.Matches(d) {
					targets = append(targets, d)
				}
			}
			if len(targets) == 0 {
				fmt.Println("No dialogs match the filter.")
				return nil
			}

			r := render.Detect(cleanPlain)
			header := fmt.Sprintf("%s %d dialog(s)", act.Name, len(targets))
			if flagDryRun {
				if r.ColorEnabled() {
					header += "  " + theme.Badge.Render(" DRY-RUN ")
				} else {
					header += "  [DRY-RUN]"
				}
			} else if r.ColorEnabled() {
				header = theme.Error.Render(header + "  — cannot be undone")
			}
			fmt.Println(header)

			if !flagDryRun && !flagYes {
				if !confirm(fmt.Sprintf("Proceed to %s %d dialog(s)? This cannot be undone.", act.Verb, len(targets))) {
					fmt.Println("Aborted.")
					return nil
				}
			}

			result := actions.RunBulk(ctx, api, act, targets, actions.Options{DryRun: flagDryRun},
				func(done, total int, o actions.Outcome) {
					fmt.Fprintln(os.Stderr, actions.StyleOutcome(o, actions.FormatOutcome(act, o, done, total)))
				})

			printSummary(r, act, result, flagDryRun)
			return nil
		})
	},
}

// resolveAction maps a verb name to its Action.
func resolveAction(name string) (actions.Action, error) {
	switch strings.ToLower(name) {
	case "", "delete":
		return actions.Delete(), nil
	case "leave":
		return actions.Leave(), nil
	case "mute":
		return actions.Mute(), nil
	case "block":
		return actions.Block(), nil
	case "clear":
		return actions.Clear(), nil
	case "report":
		return actions.Report(), nil
	default:
		return actions.Action{}, fmt.Errorf("unknown action %q (delete|leave|mute|block|clear|report)", name)
	}
}

func confirm(prompt string) bool {
	fmt.Printf("%s [y/N]: ", prompt)
	s := bufio.NewScanner(os.Stdin)
	if !s.Scan() {
		return false
	}
	ans := strings.ToLower(strings.TrimSpace(s.Text()))
	return ans == "y" || ans == "yes"
}

func printSummary(r render.Renderer, act actions.Action, res actions.Result, dryRun bool) {
	headers := []string{"ACTION", "CHAT", "TYPE", "STATUS"}
	rows := make([][]string, 0, len(res.Outcomes))
	statuses := make([]string, 0, len(res.Outcomes))
	for _, o := range res.Outcomes {
		status := o.Status
		if o.Err != nil && o.Status == "failed" {
			status = "failed: " + o.Err.Error()
		}
		rows = append(rows, []string{act.Verb, truncate(o.Dialog.Name, 30), o.Dialog.Type.Short(), status})
		statuses = append(statuses, o.Status)
	}
	styleCell := func(rowIdx, col int) lipgloss.Style {
		if col == 3 {
			switch statuses[rowIdx] {
			case "ok":
				return lipgloss.NewStyle().Foreground(theme.Primary)
			case "failed":
				return lipgloss.NewStyle().Foreground(theme.Danger)
			}
		}
		return lipgloss.NewStyle().Foreground(theme.Secondary)
	}
	fmt.Println()
	fmt.Print(r.Table(headers, rows, styleCell))
	fmt.Printf("\n%s\n", bulkSummaryLine(act, res, dryRun))
}

// bulkSummaryLine renders the final tally. In dry-run it must NOT read as a
// completed run: nothing was sent to Telegram, so "Succeeded" would be a lie.
func bulkSummaryLine(act actions.Action, r actions.Result, dryRun bool) string {
	if dryRun {
		return fmt.Sprintf("Would %s: %d   Failed: %d   Skipped: %d   (DRY-RUN — nothing was changed)",
			act.Verb, r.OK, r.Failed, r.Skipped)
	}
	return fmt.Sprintf("Succeeded: %d   Failed: %d   Skipped: %d", r.OK, r.Failed, r.Skipped)
}

func truncate(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	if max <= 1 {
		return "…"
	}
	return string(r[:max-1]) + "…"
}

func init() {
	cleanCmd.Flags().StringVar(&cleanType, "type", "", "filter by type: dm|group|channel|bot")
	cleanCmd.Flags().StringVar(&cleanFilter, "filter", "", "filter expression")
	cleanCmd.Flags().StringVar(&cleanAction, "action", "delete", "action: delete|leave|mute|block|clear|report")
	cleanCmd.Flags().BoolVar(&cleanDeleted, "deleted", false, "only deleted-account DMs (shortcut for --filter=\"--deleted\")")
	cleanCmd.Flags().BoolVar(&cleanPlain, "plain", false, "force plain summary output")
	rootCmd.AddCommand(cleanCmd)
}
