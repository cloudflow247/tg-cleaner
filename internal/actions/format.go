package actions

import (
	"fmt"
	"strings"

	"tg-cleaner/internal/theme"
)

// FormatOutcome renders one bulk-run outcome as a single uncolored log line,
// shared by the CLI and TUI so both surfaces read identically:
//
//	"<sym> <label>  <name> (<type>)  [done/total]  <detail>"
//
// Styling is applied separately via StyleOutcome so the plain text stays testable.
func FormatOutcome(act Action, o Outcome, done, total int) string {
	var sym, label, detail string
	switch o.Status {
	case "ok":
		sym, label = "✓", act.Past
	case "skipped":
		sym, label = "–", "skipped"
		if o.Err != nil {
			detail = o.Err.Error()
		}
	case "failed":
		sym, label = "✗", "failed"
		if o.Err != nil {
			detail = o.Err.Error()
		}
	default: // "would-<verb>"
		sym, label = "~", "would "+act.Verb
	}

	line := fmt.Sprintf("%s %-13s %-32s (%s)  [%d/%d]",
		sym, label, truncateName(o.Dialog.Name, 32),
		strings.ToLower(o.Dialog.Type.String()), done, total)
	if detail != "" {
		line += "  " + detail
	}
	return line
}

// StyleOutcome applies the project's theme colors to a formatted line based on
// the outcome's status: green for success, red for failure, dim otherwise.
// Lip Gloss strips styling automatically when the output is not a terminal.
func StyleOutcome(o Outcome, line string) string {
	switch o.Status {
	case "ok":
		return theme.Highlight.Render(line)
	case "failed":
		return theme.Error.Render(line)
	default:
		return theme.Dim.Render(line)
	}
}

// truncateName shortens s to at most max runes, appending an ellipsis.
func truncateName(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	if max <= 1 {
		return "…"
	}
	return string(r[:max-1]) + "…"
}
