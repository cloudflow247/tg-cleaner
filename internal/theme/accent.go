package theme

import (
	"fmt"
	"sort"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Semantic accent tokens. Type tags and status cells are colored by meaning so a
// 300-row list is scannable at a glance, while the XLAB green stays the brand.
const (
	AccentDM      = lipgloss.Color("#22D3EE") // direct messages (cyan)
	AccentGroup   = lipgloss.Color("#FFB020") // groups (amber)
	AccentChannel = lipgloss.Color("#A78BFA") // channels (violet)
	AccentBot     = Primary                   // bots (brand green)
	Neutral       = lipgloss.Color("#7D8A82") // muted / inactive / unknown (gray)
)

// UnreadHot is the unread count at or above which the count turns Danger red.
const UnreadHot = 10

// ColHeader is the column-header row of the cockpit list and CLI tables.
var ColHeader = lipgloss.NewStyle().
	Foreground(Primary).
	Background(Background).
	Bold(true)

// ColHeaderActive emphasizes the column currently being sorted on.
var ColHeaderActive = lipgloss.NewStyle().
	Foreground(SelectedFG).
	Background(Primary).
	Bold(true)

// TableBorder colors lipgloss/table borders in the CLI.
var TableBorder = lipgloss.NewStyle().Foreground(Secondary)

// TypeStyle maps a DialogType.Short() tag to its accent style.
func TypeStyle(short string) lipgloss.Style {
	base := lipgloss.NewStyle().Background(Background)
	switch short {
	case "dm":
		return base.Foreground(AccentDM)
	case "grp":
		return base.Foreground(AccentGroup)
	case "ch":
		return base.Foreground(AccentChannel)
	case "bot":
		return base.Foreground(AccentBot)
	default:
		return base.Foreground(Neutral)
	}
}

// UnreadStyle colors an unread count: neutral at zero, green when present, red
// once it reaches UnreadHot.
func UnreadStyle(count int) lipgloss.Style {
	base := lipgloss.NewStyle().Background(Background)
	switch {
	case count <= 0:
		return base.Foreground(Neutral)
	case count >= UnreadHot:
		return base.Foreground(Danger).Bold(true)
	default:
		return base.Foreground(Primary)
	}
}

// TypeChips renders accent-colored count chips for the brand bar / stats header,
// e.g. "⬤5 dm  ⬤2 grp". Keys are DialogType.Short() tags; order is stable.
func TypeChips(counts map[string]int) string {
	order := []string{"dm", "grp", "ch", "bot", "saved"}
	seen := map[string]bool{}
	var keys []string
	for _, k := range order {
		if _, ok := counts[k]; ok {
			keys = append(keys, k)
			seen[k] = true
		}
	}
	var extra []string
	for k := range counts {
		if !seen[k] {
			extra = append(extra, k)
		}
	}
	sort.Strings(extra)
	keys = append(keys, extra...)

	var chips []string
	for _, k := range keys {
		chips = append(chips, TypeStyle(k).Render(fmt.Sprintf("⬤%d %s", counts[k], k)))
	}
	return strings.Join(chips, "  ")
}
