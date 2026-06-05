# UI Overhaul — Data Cockpit + Semantic Accents Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Upgrade the "Browse / Filter Chats" TUI screen to a columnar "data cockpit" with semantic color accents, sortable headers, live-filter match counts, one-key filter presets, and a fuzzy command palette — and make every CLI subcommand TTY-aware (rich when interactive, clean when piped).

**Architecture:** Presentation-layer only — no MTProto, action, flood-wait, or session changes. A new semantic-accent layer in `internal/theme` is the shared source of truth. A new `internal/render` package gives the Cobra commands TTY detection + table/JSON helpers. The TUI's `internal/ui` list rendering is refactored from a freeform string into a column model; new modes add a command palette and filter presets.

**Tech Stack:** Go 1.25, charmbracelet/bubbletea v1.3.10, charmbracelet/bubbles (textinput), charmbracelet/lipgloss v1.1.0 (+ `lipgloss/table`), spf13/cobra, golang.org/x/term (TTY detection), pterm (banner).

**Module path:** `tg-cleaner`. Run all tests with `go test ./...`. This sandbox has a flaky Go proxy — if `go test`/`go build` fails fetching deps, retry sequentially (deps are already vendored in the module cache, so no fetch should be needed).

---

## File Structure

**Created:**
- `internal/theme/accent.go` — semantic accent tokens + `TypeStyle`, `UnreadStyle`, column/chip styles, `TypeChips`.
- `internal/theme/accent_test.go`
- `internal/render/render.go` — `IsTTY` (injectable), `ColorEnabled`, `Table`, `KeyVals`, `JSON` helpers.
- `internal/render/render_test.go`
- `internal/ui/columns.go` — column model + responsive width solver for the list.
- `internal/ui/columns_test.go`
- `internal/ui/palette.go` — command palette mode (`modePalette`), command registry, fuzzy match.
- `internal/ui/palette_test.go`
- `internal/ui/presets.go` — one-key filter presets.
- `internal/ui/presets_test.go`

**Modified:**
- `internal/tg/dialogs.go` — add `DialogType.Short()`.
- `internal/ui/sort.go` — add sort direction (asc/desc).
- `internal/ui/list.go` — columnar header + rows from the column model.
- `internal/ui/filter.go` — match-count status while typing.
- `internal/ui/model.go` — `modePalette` constant, palette state, key wiring, dispatch.
- `internal/ui/footer.go` / `internal/ui/help.go` — advertise new keys.
- `cmd/list.go`, `cmd/stats.go`, `cmd/clean.go`, `cmd/block.go` — TTY-aware output + `--plain`/`--json` flags.

---

## Task 1: Semantic accent tokens & type/unread style helpers

**Files:**
- Create: `internal/theme/accent.go`
- Create: `internal/theme/accent_test.go`
- Modify: `internal/tg/dialogs.go` (add `Short()`)

- [ ] **Step 1: Add `DialogType.Short()` in `internal/tg/dialogs.go`**

Insert after the existing `String()` method (after line 55):

```go
// Short returns the compact lower-case tag used in the cockpit TYPE column and
// CLI tables: dm, grp, ch, bot, saved.
func (t DialogType) Short() string {
	switch t {
	case DM:
		return "dm"
	case Group:
		return "grp"
	case Channel:
		return "ch"
	case Bot:
		return "bot"
	case Saved:
		return "saved"
	default:
		return "?"
	}
}
```

- [ ] **Step 2: Write the failing test `internal/theme/accent_test.go`**

```go
package theme

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestTypeStyleColors(t *testing.T) {
	cases := map[string]lipgloss.Color{
		"dm":    AccentDM,
		"grp":   AccentGroup,
		"ch":    AccentChannel,
		"bot":   AccentBot,
		"saved": Neutral,
		"???":   Neutral, // unknown falls back to neutral
	}
	for short, want := range cases {
		if got := TypeStyle(short).GetForeground(); got != want {
			t.Errorf("TypeStyle(%q) fg = %v, want %v", short, got, want)
		}
	}
}

func TestUnreadStyleThreshold(t *testing.T) {
	if got := UnreadStyle(0).GetForeground(); got != Neutral {
		t.Errorf("UnreadStyle(0) fg = %v, want Neutral", got)
	}
	if got := UnreadStyle(3).GetForeground(); got != Primary {
		t.Errorf("UnreadStyle(3) fg = %v, want Primary", got)
	}
	if got := UnreadStyle(UnreadHot).GetForeground(); got != Danger {
		t.Errorf("UnreadStyle(%d) fg = %v, want Danger", UnreadHot, got)
	}
}

func TestTypeChipsRendersAllCounts(t *testing.T) {
	out := TypeChips(map[string]int{"dm": 5, "grp": 2})
	for _, want := range []string{"5", "dm", "2", "grp"} {
		if !strings.Contains(out, want) {
			t.Errorf("TypeChips output %q missing %q", out, want)
		}
	}
}
```

- [ ] **Step 3: Run the test to verify it fails**

Run: `go test ./internal/theme/ -run 'TypeStyle|UnreadStyle|TypeChips' -v`
Expected: FAIL — `undefined: AccentDM` / `undefined: TypeStyle`.

- [ ] **Step 4: Create `internal/theme/accent.go`**

```go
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
```

- [ ] **Step 5: Run the test to verify it passes**

Run: `go test ./internal/theme/ -v`
Expected: PASS (existing theme tests still pass).

- [ ] **Step 6: Commit**

```bash
git add internal/theme/accent.go internal/theme/accent_test.go internal/tg/dialogs.go
git commit -m "theme: semantic accent tokens, type/unread styles, type chips"
```

---

## Task 2: CLI render helpers (TTY detection, table, key-vals, JSON)

**Files:**
- Create: `internal/render/render.go`
- Create: `internal/render/render_test.go`

- [ ] **Step 1: Write the failing test `internal/render/render_test.go`**

```go
package render

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestColorEnabledForcedOff(t *testing.T) {
	r := Renderer{TTY: true, NoColor: true}
	if r.ColorEnabled() {
		t.Fatal("NoColor must disable color even on a TTY")
	}
	if !(Renderer{TTY: true}).ColorEnabled() {
		t.Fatal("a plain TTY should enable color")
	}
	if (Renderer{TTY: false}).ColorEnabled() {
		t.Fatal("a pipe should disable color")
	}
}

func TestTablePlainHasNoANSI(t *testing.T) {
	r := Renderer{TTY: false}
	out := r.Table([]string{"A", "B"}, [][]string{{"1", "2"}}, nil)
	if strings.Contains(out, "\x1b[") {
		t.Errorf("piped table must not contain ANSI escapes: %q", out)
	}
	if !strings.Contains(out, "1") || !strings.Contains(out, "2") {
		t.Errorf("table missing cell data: %q", out)
	}
}

func TestJSONRoundTrips(t *testing.T) {
	r := Renderer{}
	out, err := r.JSON(map[string]int{"n": 3})
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]int
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("not valid JSON: %v (%q)", err, out)
	}
	if got["n"] != 3 {
		t.Errorf("got %v", got)
	}
}
```

- [ ] **Step 2: Run the test to verify it fails**

Run: `go test ./internal/render/ -v`
Expected: FAIL — package/`Renderer` undefined.

- [ ] **Step 3: Create `internal/render/render.go`**

```go
// Package render gives the CLI subcommands TTY-aware output: rich, colored
// tables when attached to a terminal; clean, ANSI-free text when piped. The
// Renderer's TTY/NoColor fields are plain bools so tests can force either path.
package render

import (
	"encoding/json"
	"os"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
	"golang.org/x/term"

	"tg-cleaner/internal/theme"
)

// Renderer decides how command output is formatted.
type Renderer struct {
	TTY     bool // stdout is an interactive terminal
	NoColor bool // --no-color or NO_COLOR was set
}

// Detect builds a Renderer from the real stdout plus a forced-plain override
// (from a --plain flag). NO_COLOR (any value) disables color per the standard.
func Detect(forcePlain bool) Renderer {
	tty := term.IsTerminal(int(os.Stdout.Fd())) && !forcePlain
	_, noColor := os.LookupEnv("NO_COLOR")
	return Renderer{TTY: tty, NoColor: noColor || forcePlain}
}

// ColorEnabled reports whether ANSI styling should be emitted.
func (r Renderer) ColorEnabled() bool { return r.TTY && !r.NoColor }

// Table renders headers + rows. On a color terminal it draws a bordered,
// accent-styled table; otherwise it emits tab-separated rows with no ANSI so the
// output stays pipe- and grep-friendly. styleCell may be nil; when set it is
// called with (rowIndex, colIndex) and returns a style for that cell (rowIndex
// -1 is the header row).
func (r Renderer) Table(headers []string, rows [][]string, styleCell func(row, col int) lipgloss.Style) string {
	if !r.ColorEnabled() {
		var b []byte
		for _, row := range rows {
			for i, cell := range row {
				if i > 0 {
					b = append(b, '\t')
				}
				b = append(b, cell...)
			}
			b = append(b, '\n')
		}
		return string(b)
	}
	t := table.New().
		Border(lipgloss.RoundedBorder()).
		BorderStyle(theme.TableBorder).
		Headers(headers...).
		Rows(rows...).
		StyleFunc(func(row, col int) lipgloss.Style {
			if row == table.HeaderRow {
				return theme.ColHeader.Padding(0, 1)
			}
			if styleCell != nil {
				return styleCell(row, col).Padding(0, 1)
			}
			return lipgloss.NewStyle().Padding(0, 1)
		})
	return t.Render()
}

// KeyVals renders aligned "key : value" lines (used by stats in plain mode and
// as the body of a panel in rich mode).
func (r Renderer) KeyVals(pairs [][2]string) string {
	width := 0
	for _, p := range pairs {
		if len(p[0]) > width {
			width = len(p[0])
		}
	}
	var b []byte
	for _, p := range pairs {
		b = append(b, p[0]...)
		for i := len(p[0]); i < width; i++ {
			b = append(b, ' ')
		}
		b = append(b, " : "...)
		b = append(b, p[1]...)
		b = append(b, '\n')
	}
	return string(b)
}

// JSON marshals v as indented JSON with a trailing newline.
func (r Renderer) JSON(v any) (string, error) {
	out, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return "", err
	}
	return string(out) + "\n", nil
}
```

- [ ] **Step 4: Run the test to verify it passes**

Run: `go test ./internal/render/ -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/render/
git commit -m "render: TTY-aware table/keyvals/JSON helpers for the CLI"
```

---

## Task 3: `list` command — rich table / plain / --json

**Files:**
- Modify: `cmd/list.go`

- [ ] **Step 1: Rewrite the `list` command body and flags**

Replace the entire contents of `cmd/list.go` with:

```go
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
```

- [ ] **Step 2: Verify it builds**

Run: `go build ./...`
Expected: success, no errors.

- [ ] **Step 3: Manually confirm piped output is unchanged-shape & ANSI-free**

Run: `go vet ./cmd/`
Expected: no errors. (Live Telegram output can't be unit-tested here; the renderer logic is covered in Task 2. `previewLine` is exercised by Task 2's package indirectly — see note.)

- [ ] **Step 4: Commit**

```bash
git add cmd/list.go
git commit -m "cmd/list: TTY-aware accent table + --plain/--json"
```

---

## Task 4: `stats` command — panel + type chips / plain / --json

**Files:**
- Modify: `cmd/stats.go`

- [ ] **Step 1: Rewrite the `stats` command**

Replace the entire contents of `cmd/stats.go` with:

```go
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
```

- [ ] **Step 2: Verify it builds**

Run: `go build ./...`
Expected: success.

- [ ] **Step 3: Commit**

```bash
git add cmd/stats.go
git commit -m "cmd/stats: rich panel with type chips + --plain/--json"
```

---

## Task 5: `clean` command — TTY-aware summary + dry-run prominence

**Files:**
- Modify: `cmd/clean.go`

The per-action progress log already reuses `actions.FormatOutcome`/`StyleOutcome` (lipgloss strips color when stderr is not a terminal), so leave it. Upgrade the header and summary table to be TTY-aware and make dry-run visually distinct.

- [ ] **Step 1: Add the plain flag to the `clean` flags `init()`**

In `cmd/clean.go` `init()` (after the `--deleted` flag line, before `rootCmd.AddCommand(cleanCmd)`), add:

```go
	cleanCmd.Flags().BoolVar(&cleanPlain, "plain", false, "force plain summary output")
```

And add `cleanPlain bool` to the `var (...)` block at the top (after `cleanDeleted`).

- [ ] **Step 2: Replace the header print and `printSummary` call inside `RunE`**

Replace these lines:

```go
			fmt.Printf("%s %d dialog(s)", act.Name, len(targets))
			if flagDryRun {
				fmt.Print("  [DRY-RUN]")
			}
			fmt.Println()
```

with:

```go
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
```

And change the `printSummary(act, result, flagDryRun)` call to:

```go
			printSummary(r, act, result, flagDryRun)
```

- [ ] **Step 3: Rewrite `printSummary` to take a Renderer**

Replace the existing `printSummary` function with:

```go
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
```

- [ ] **Step 4: Fix imports in `cmd/clean.go`**

Ensure the import block includes `"github.com/charmbracelet/lipgloss"`, `"tg-cleaner/internal/render"`, and `"tg-cleaner/internal/theme"`. The `"strings"` import is still used by `resolveAction`/`confirm`; keep it.

- [ ] **Step 5: Verify it builds**

Run: `go build ./...`
Expected: success.

- [ ] **Step 6: Commit**

```bash
git add cmd/clean.go
git commit -m "cmd/clean: TTY-aware summary table, prominent dry-run badge"
```

---

## Task 6: `block` command — consistent colored status

**Files:**
- Modify: `cmd/block.go`

- [ ] **Step 1: Color the success/dry-run lines**

In `cmd/block.go`, replace:

```go
			if flagDryRun {
				fmt.Printf("[DRY-RUN] would block @%s\n", uname)
				return nil
			}
			if _, err := api.ContactsBlock(ctx, &tg.ContactsBlockRequest{ID: peer}); err != nil {
				return err
			}
			fmt.Printf("✓ Blocked @%s\n", uname)
			return nil
```

with:

```go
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
```

Add `"tg-cleaner/internal/render"` and `"tg-cleaner/internal/theme"` to the imports.

- [ ] **Step 2: Verify it builds**

Run: `go build ./...`
Expected: success.

- [ ] **Step 3: Commit**

```bash
git add cmd/block.go
git commit -m "cmd/block: consistent colored status lines"
```

---

## Task 7: List column model + responsive width solver

**Files:**
- Create: `internal/ui/columns.go`
- Create: `internal/ui/columns_test.go`

- [ ] **Step 1: Write the failing test `internal/ui/columns_test.go`**

```go
package ui

import "testing"

func TestColumnLayoutWideKeepsAllColumns(t *testing.T) {
	lay := solveColumns(80)
	if !lay.showUnread || !lay.showSel {
		t.Fatalf("at width 80 unread+sel columns should show: %+v", lay)
	}
	if lay.name < 10 {
		t.Errorf("name column too narrow: %d", lay.name)
	}
}

func TestColumnLayoutNarrowDropsColumns(t *testing.T) {
	lay := solveColumns(24)
	if lay.showUnread {
		t.Errorf("at width 24 the unread column should be dropped: %+v", lay)
	}
	if lay.name < 1 {
		t.Errorf("name column must stay >= 1: %d", lay.name)
	}
}

func TestColumnLayoutTotalFits(t *testing.T) {
	for _, w := range []int{12, 24, 40, 60, 100, 200} {
		lay := solveColumns(w)
		if lay.total() > w {
			t.Errorf("width %d: columns total %d exceeds width", w, lay.total())
		}
	}
}
```

- [ ] **Step 2: Run the test to verify it fails**

Run: `go test ./internal/ui/ -run TestColumnLayout -v`
Expected: FAIL — `undefined: solveColumns`.

- [ ] **Step 3: Create `internal/ui/columns.go`**

```go
package ui

// colLayout holds the resolved per-column widths for the cockpit list, derived
// from the available inner width. Columns drop out as the terminal narrows:
// SEL drops first, then UNREAD, leaving cursor+TYPE+NAME always present.
type colLayout struct {
	cursor     int // leading cursor/▌ gutter (always 2)
	typ        int // TYPE tag column
	name       int // flexible NAME column (gets the slack)
	unread     int // UNREAD column (0 when hidden)
	sel        int // SEL column (0 when hidden)
	showUnread bool
	showSel    bool
}

const (
	colCursorW = 2
	colTypeW   = 4 // "grp" + pad
	colUnreadW = 5 // up to 4 digits + pad
	colSelW    = 4 // " ✓ " + pad
	colGapW    = 1 // single space between columns
)

// total is the sum of all visible column widths plus inter-column gaps.
func (l colLayout) total() int {
	w := l.cursor + colGapW + l.typ + colGapW + l.name
	if l.showUnread {
		w += colGapW + l.unread
	}
	if l.showSel {
		w += colGapW + l.sel
	}
	return w
}

// solveColumns fits the columns into inner width w. NAME absorbs the remaining
// space; below thresholds the optional columns are dropped so NAME stays usable.
func solveColumns(w int) colLayout {
	if w < 1 {
		w = 1
	}
	l := colLayout{cursor: colCursorW, typ: colTypeW, showUnread: true, showSel: true, unread: colUnreadW, sel: colSelW}

	// Minimum NAME width we want before sacrificing optional columns.
	const nameMin = 10

	fixed := func(ll colLayout) int { return ll.total() - ll.name }

	l.name = w - fixed(l)
	if l.name < nameMin {
		l.showSel = false
		l.sel = 0
		l.name = w - fixed(l)
	}
	if l.name < nameMin {
		l.showUnread = false
		l.unread = 0
		l.name = w - fixed(l)
	}
	if l.name < 1 {
		l.name = 1
	}
	return l
}
```

- [ ] **Step 4: Run the test to verify it passes**

Run: `go test ./internal/ui/ -run TestColumnLayout -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/ui/columns.go internal/ui/columns_test.go
git commit -m "ui: responsive column-layout solver for the cockpit list"
```

---

## Task 8: Sort direction (asc/desc) on the column model

**Files:**
- Modify: `internal/ui/sort.go`
- Modify: `internal/ui/model.go` (the `"s"` and `"S"` key cases)

- [ ] **Step 1: Write the failing test (append to `internal/ui/sort_test.go`)**

```go
func TestSortDirectionToggle(t *testing.T) {
	m := &Model{
		dialogs: []tgcDialogForTest(), // see helper note below
	}
	_ = m
}
```

NOTE: `internal/ui/sort_test.go` already exists with helpers. Instead of the stub above, add this focused test that exercises only the new `desc` flag and indicator (no Telegram types needed):

```go
func TestSortIndicator(t *testing.T) {
	if got := sortIndicator(sortUnread, sortUnread, false); got != " ▲" {
		t.Errorf("ascending active = %q, want ' ▲'", got)
	}
	if got := sortIndicator(sortUnread, sortUnread, true); got != " ▼" {
		t.Errorf("descending active = %q, want ' ▼'", got)
	}
	if got := sortIndicator(sortName, sortUnread, false); got != "" {
		t.Errorf("inactive column = %q, want ''", got)
	}
}
```

- [ ] **Step 2: Run the test to verify it fails**

Run: `go test ./internal/ui/ -run TestSortIndicator -v`
Expected: FAIL — `undefined: sortIndicator`.

- [ ] **Step 3: Add the `desc` field and `sortIndicator` helper**

In `internal/ui/model.go`, add a `sortDesc bool` field to the `Model` struct right after the `sort sortMode` field (line 62):

```go
	sort     sortMode
	sortDesc bool
```

In `internal/ui/sort.go`, add at the end of the file:

```go
// sortIndicator returns the ▲/▼ arrow for a column header: ▲ ascending, ▼
// descending, empty when the column is not the active sort key.
func sortIndicator(col, active sortMode, desc bool) string {
	if col != active {
		return ""
	}
	if desc {
		return " ▼"
	}
	return " ▲"
}
```

Update `sortView` to honor `m.sortDesc`: wrap each comparison result. Replace the body of `sortView` with:

```go
func (m *Model) sortView() {
	d := m.dialogs
	less := func(a, b int) bool { return false }
	switch m.sort {
	case sortName:
		less = func(a, b int) bool {
			return strings.ToLower(d[m.view[a]].Name) < strings.ToLower(d[m.view[b]].Name)
		}
	case sortUnread:
		less = func(a, b int) bool { return d[m.view[a]].Unread > d[m.view[b]].Unread }
	case sortType:
		less = func(a, b int) bool { return d[m.view[a]].Type < d[m.view[b]].Type }
	case sortMuted:
		less = func(a, b int) bool { return d[m.view[a]].Muted && !d[m.view[b]].Muted }
	default:
		return // sortDefault: keep pager order, ignore direction
	}
	sort.SliceStable(m.view, func(a, b int) bool {
		if m.sortDesc {
			return less(b, a)
		}
		return less(a, b)
	})
}
```

- [ ] **Step 4: Wire the `S` key in `internal/ui/model.go`**

In `updateList`, change the existing `"s"` case and add an `"S"` case:

```go
	case "s":
		m.commitRange()
		m.sort = m.sort.next()
		m.sortDesc = false
		m.recomputeView()
		m.status = "sort: " + m.sort.String()
	case "S":
		m.commitRange()
		m.sortDesc = !m.sortDesc
		m.recomputeView()
		dir := "asc"
		if m.sortDesc {
			dir = "desc"
		}
		m.status = "sort: " + m.sort.String() + " " + dir
```

- [ ] **Step 5: Run the tests to verify they pass**

Run: `go test ./internal/ui/ -run 'TestSort' -v`
Expected: PASS (existing sort tests + `TestSortIndicator`).

- [ ] **Step 6: Commit**

```bash
git add internal/ui/sort.go internal/ui/model.go
git commit -m "ui: sort direction toggle (S) with ▲▼ header indicator"
```

---

## Task 9: Columnar accent rows + header

**Files:**
- Modify: `internal/ui/list.go`

This replaces the freeform `rowLine` and the title with a columnar header + accent-styled cells, using `solveColumns` (Task 7) and the theme accents (Task 1).

- [ ] **Step 1: Write the failing test (append to `internal/ui/list_test.go`)**

```go
func TestColumnHeaderShowsActiveSortArrow(t *testing.T) {
	m := &Model{sort: sortUnread, sortDesc: true}
	h := m.columnHeader(solveColumns(80))
	if !strings.Contains(stripANSI(h), "UNRD") {
		t.Errorf("header missing UNRD column: %q", h)
	}
	if !strings.Contains(h, "▼") {
		t.Errorf("header missing descending arrow: %q", h)
	}
}
```

NOTE: `internal/ui/list_test.go` already imports `strings` and defines a `stripANSI` helper used by other row tests; reuse it. If it does not, add this helper to the test file:

```go
import "regexp"

var ansiRe = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func stripANSI(s string) string { return ansiRe.ReplaceAllString(s, "") }
```

- [ ] **Step 2: Run the test to verify it fails**

Run: `go test ./internal/ui/ -run TestColumnHeader -v`
Expected: FAIL — `undefined: m.columnHeader`.

- [ ] **Step 3: Replace `listTitle`, `rowsBlock`, and `rowLine` in `internal/ui/list.go`**

Replace `leftPane` to render the new header, and replace `listTitle`/`rowLine` with column-aware versions. Concretely:

Change `leftPane` (lines 41-49) to:

```go
func (m *Model) leftPane(width, height int) string {
	inner := width - 2
	if inner < 1 {
		inner = 1
	}
	lay := solveColumns(inner)
	title := m.listTitle(inner)
	header := m.columnHeader(lay)
	body := m.rowsBlock(inner, lay, height-4) // border(2) + title(1) + header(1)
	return theme.Pane.Width(inner).Height(height - 2).Render(title + "\n" + header + "\n" + body)
}
```

Keep `listTitle` but simplify its right side to the live position + selection count (replace lines 68-83):

```go
func (m *Model) listTitle(width int) string {
	left := " Dialogs"
	if m.showSelectedOnly {
		left += " · [selected]"
	}
	right := ""
	if len(m.view) > 0 {
		right = fmt.Sprintf("%d/%d · sel %d ", m.cursor+1, len(m.view), len(m.selected))
	}
	gap := width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		gap = 1
	}
	return theme.PaneTitle.Width(width).Render(truncate(left+strings.Repeat(" ", gap)+right, width))
}
```

Add `columnHeader` after `listTitle`:

```go
// columnHeader renders the TYPE/NAME/UNRD/SEL header row with a ▲▼ arrow on the
// active sort column.
func (m *Model) columnHeader(l colLayout) string {
	pad := func(s string, w int) string { return fit(s, w) }
	parts := []string{
		strings.Repeat(" ", l.cursor),
		pad("TYPE", l.typ),
		pad("NAME"+sortIndicator(sortName, m.sort, m.sortDesc), l.name),
	}
	if l.showUnread {
		parts = append(parts, pad("UNRD"+sortIndicator(sortUnread, m.sort, m.sortDesc), l.unread))
	}
	if l.showSel {
		parts = append(parts, pad("SEL", l.sel))
	}
	line := strings.Join(parts, " ")
	return theme.ColHeader.Width(l.cursor + l.typ + l.name + l.unread + l.sel + 4).Render(truncate(line, l.total()))
}
```

Change `rowsBlock` signature to accept the layout (replace lines 86-121):

```go
func (m *Model) rowsBlock(width int, lay colLayout, n int) string {
	if n < 1 {
		n = 1
	}
	rowW := width - 1 // reserve last column for the scrollbar
	if rowW < 1 {
		rowW = 1
	}
	var lines []string
	if len(m.view) == 0 {
		msg := "  no dialogs match the current filter"
		if m.loading || !m.allLoaded {
			msg = "  loading dialogs…"
		}
		lines = append(lines, theme.Dim.Width(rowW).Render(truncate(msg, rowW)))
	} else {
		end := m.top + n
		if end > len(m.view) {
			end = len(m.view)
		}
		for vi := m.top; vi < end; vi++ {
			lines = append(lines, m.rowLine(vi, solveColumns(rowW)))
		}
	}
	for len(lines) < n {
		lines = append(lines, theme.Row.Width(rowW).Render(""))
	}
	if len(lines) > n {
		lines = lines[:n]
	}
	bars := scrollbar(len(m.view), n, m.top, n)
	for i := range lines {
		lines[i] += bars[i]
	}
	return strings.Join(lines, "\n")
}
```

Replace `rowLine` (lines 123-162) with the columnar version:

```go
func (m *Model) rowLine(vi int, l colLayout) string {
	d := m.dialogs[m.view[vi]]
	selected := m.selected[d.ID]
	isCursor := vi == m.cursor

	cursor := "  "
	if isCursor {
		cursor = "▌ "
	}

	typ := theme.TypeStyle(d.Type.Short()).Render(fit(d.Type.Short(), l.typ))

	name := d.Name
	if d.Muted {
		name = "🔇 " + name
	}
	nameCell := fit(name, l.name)

	cells := []string{cursor, typ, nameCell}
	if l.showUnread {
		u := "·"
		if d.Unread > 0 {
			u = fmt.Sprintf("%d", d.Unread)
		}
		cells = append(cells, theme.UnreadStyle(d.Unread).Render(fitRight(u, l.unread)))
	}
	if l.showSel {
		mark := "   "
		if selected {
			mark = " ✓ "
		}
		cells = append(cells, fit(mark, l.sel))
	}
	text := strings.Join(cells, " ")

	switch {
	case selected:
		return theme.RowSelected.Width(l.total()).Render(truncate(text, l.total()))
	case isCursor:
		return theme.RowCursor.Width(l.total()).Render(text)
	default:
		return theme.Row.Width(l.total()).Render(text)
	}
}
```

Add the `fit`/`fitRight` helpers near `truncate` (after line 178):

```go
// fit truncates or left-pads s to exactly w columns.
func fit(s string, w int) string {
	if w < 1 {
		w = 1
	}
	s = truncate(s, w)
	for lipgloss.Width(s) < w {
		s += " "
	}
	return s
}

// fitRight truncates or right-aligns s to exactly w columns.
func fitRight(s string, w int) string {
	if w < 1 {
		w = 1
	}
	s = truncate(s, w)
	for lipgloss.Width(s) < w {
		s = " " + s
	}
	return s
}
```

- [ ] **Step 4: Update `rows()`/`leftPane` height budget**

The header adds one line. In `internal/ui/model.go` `rows()` (line 184), change `r := m.contentHeight() - 3` to `r := m.contentHeight() - 4` so scrolling math matches the extra header line in `leftPane`.

- [ ] **Step 5: Run the tests to verify they pass**

Run: `go test ./internal/ui/ -v`
Expected: PASS. If existing `list_test.go` asserts old freeform row text (e.g. `[x]` checkbox or `(5)` unread), update those assertions to the new column output (`✓` for selection, bare unread number under the UNRD column). Adjust the assertions to match the new format; do not weaken them to trivial checks.

- [ ] **Step 6: Build & smoke-run**

Run: `go build -o tg-cleaner . && ./tg-cleaner --help`
Expected: builds; help prints.

- [ ] **Step 7: Commit**

```bash
git add internal/ui/list.go internal/ui/model.go internal/ui/list_test.go
git commit -m "ui: columnar cockpit list with accent type/unread cells + sortable header"
```

---

## Task 10: Live-filter match count

**Files:**
- Modify: `internal/ui/filter.go`
- Modify: `internal/ui/footer.go` (filter-mode footer)

- [ ] **Step 1: Write the failing test (append to `internal/ui/filter_test.go` — create if absent)**

```go
package ui

import "testing"

func TestFilterStatusShowsMatchCount(t *testing.T) {
	m := &Model{}
	m.view = []int{0, 0, 0}      // 3 matches
	m.dialogs = make([]struct{}, 0) // not used by filterStatus
	if got := m.filterStatus(7); got == "" {
		t.Fatal("filterStatus returned empty")
	}
	got := m.filterStatus(7)
	if want := "3/7"; !contains(got, want) {
		t.Errorf("filterStatus = %q, want it to contain %q", got, want)
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || indexOf(s, sub) >= 0)
}
func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
```

NOTE: `m.dialogs` is typed `[]tgc.Dialog`; the stub assignment above won't compile. Use this compiling version instead:

```go
package ui

import (
	"strings"
	"testing"
)

func TestFilterStatusShowsMatchCount(t *testing.T) {
	m := &Model{view: []int{0, 1, 2}} // 3 matches
	got := m.filterStatus(7)
	if !strings.Contains(got, "3/7") {
		t.Errorf("filterStatus = %q, want it to contain %q", got, "3/7")
	}
}
```

- [ ] **Step 2: Run the test to verify it fails**

Run: `go test ./internal/ui/ -run TestFilterStatus -v`
Expected: FAIL — `undefined: m.filterStatus`.

- [ ] **Step 3: Add `filterStatus` and set it while typing**

In `internal/ui/filter.go`, add:

```go
import "fmt"

// filterStatus describes the live filter result: matches over total loaded.
func (m *Model) filterStatus(total int) string {
	return fmt.Sprintf("filter · %d/%d match · enter apply · esc keep", len(m.view), total)
}
```

(Merge the new `fmt` import with the existing import block.)

At the end of `updateFilter`, before the `return`, set the status:

```go
	m.status = m.filterStatus(len(m.dialogs))
```

- [ ] **Step 4: Show it in the filter footer**

In `internal/ui/footer.go`, the `modeFilter` case already prefers `m.status` when set, so no change is required — confirm the `modeFilter` branch reads `if m.status != "" { a = m.status }`. It does. Leave as-is.

- [ ] **Step 5: Run the test to verify it passes**

Run: `go test ./internal/ui/ -run TestFilterStatus -v`
Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add internal/ui/filter.go internal/ui/filter_test.go
git commit -m "ui: live filter shows match/total count while typing"
```

---

## Task 11: One-key filter presets

**Files:**
- Create: `internal/ui/presets.go`
- Create: `internal/ui/presets_test.go`
- Modify: `internal/ui/model.go` (key wiring)

- [ ] **Step 1: Write the failing test `internal/ui/presets_test.go`**

```go
package ui

import "testing"

func TestPresetExpressions(t *testing.T) {
	cases := map[string]string{
		"unread":  "--unread",
		"muted":   "--muted",
		"groups":  "--type=group",
		"channels": "--type=channel",
		"deleted": "--deleted",
	}
	for key, want := range cases {
		if got := presetExpr(key); got != want {
			t.Errorf("presetExpr(%q) = %q, want %q", key, got, want)
		}
	}
	if presetExpr("nope") != "" {
		t.Error("unknown preset should return empty string")
	}
}
```

- [ ] **Step 2: Run the test to verify it fails**

Run: `go test ./internal/ui/ -run TestPreset -v`
Expected: FAIL — `undefined: presetExpr`.

- [ ] **Step 3: Create `internal/ui/presets.go`**

```go
package ui

// presetExpr maps a quick-filter preset name to a filter expression understood
// by tgc.ParseFilter. Returns "" for an unknown name.
func presetExpr(name string) string {
	switch name {
	case "unread":
		return "--unread"
	case "muted":
		return "--muted"
	case "groups":
		return "--type=group"
	case "channels":
		return "--type=channel"
	case "deleted":
		return "--deleted"
	default:
		return ""
	}
}

// applyPreset sets the filter to a preset expression and rebuilds the view.
func (m *Model) applyPreset(name string) {
	expr := presetExpr(name)
	if expr == "" {
		return
	}
	m.commitRange()
	m.filterStr = expr
	m.filter = tgcParse(expr)
	m.cursor, m.top = 0, 0
	m.recomputeView()
	m.status = "preset: " + name + " (" + expr + ")"
}
```

NOTE: add the small indirection `tgcParse` so the test file does not need the tg import. In `internal/ui/filter.go`, add:

```go
// tgcParse is a thin alias so non-filter files can build a filter without
// importing the tg package directly.
func tgcParse(s string) tgc.Filter { return tgc.ParseFilter(s) }
```

- [ ] **Step 4: Wire preset keys in `internal/ui/model.go` `updateList`**

Add these cases (use Function keys to avoid clashing with existing letters):

```go
	case "f1":
		m.applyPreset("unread")
	case "f2":
		m.applyPreset("muted")
	case "f3":
		m.applyPreset("groups")
	case "f4":
		m.applyPreset("channels")
	case "f5":
		m.applyPreset("deleted")
```

- [ ] **Step 5: Run the tests to verify they pass**

Run: `go test ./internal/ui/ -run TestPreset -v`
Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add internal/ui/presets.go internal/ui/presets_test.go internal/ui/model.go internal/ui/filter.go
git commit -m "ui: one-key filter presets (F1-F5)"
```

---

## Task 12: Command palette (fuzzy command registry)

**Files:**
- Create: `internal/ui/palette.go`
- Create: `internal/ui/palette_test.go`
- Modify: `internal/ui/model.go` (`modePalette`, state, dispatch, key wiring, View)

- [ ] **Step 1: Write the failing test `internal/ui/palette_test.go`**

```go
package ui

import "testing"

func TestFuzzyMatchSubsequence(t *testing.T) {
	if !fuzzyMatch("dl", "delete") {
		t.Error("dl should match delete")
	}
	if !fuzzyMatch("", "anything") {
		t.Error("empty query matches everything")
	}
	if fuzzyMatch("xz", "delete") {
		t.Error("xz should not match delete")
	}
	if !fuzzyMatch("MUTE", "mute chat") {
		t.Error("match should be case-insensitive")
	}
}

func TestCommandRegistryHasCoreActions(t *testing.T) {
	cmds := paletteCommands()
	want := map[string]bool{"delete": false, "leave": false, "mute": false, "sort: name": false, "filter: unread": false}
	for _, c := range cmds {
		if _, ok := want[c.title]; ok {
			want[c.title] = true
		}
	}
	for title, found := range want {
		if !found {
			t.Errorf("registry missing command %q", title)
		}
	}
}

func TestFilterCommandsNarrows(t *testing.T) {
	all := paletteCommands()
	got := filterCommands(all, "mute")
	if len(got) == 0 || len(got) >= len(all) {
		t.Errorf("filterCommands(mute) returned %d of %d", len(got), len(all))
	}
}
```

- [ ] **Step 2: Run the test to verify it fails**

Run: `go test ./internal/ui/ -run 'TestFuzzy|TestCommandRegistry|TestFilterCommands' -v`
Expected: FAIL — `undefined: fuzzyMatch`.

- [ ] **Step 3: Create `internal/ui/palette.go`**

```go
package ui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/bubbles/textinput"

	"tg-cleaner/internal/actions"
	"tg-cleaner/internal/theme"
)

// paletteCmd is one entry in the command palette. run mutates the model and may
// return a tea.Cmd (e.g. to start a confirm flow).
type paletteCmd struct {
	title string
	run   func(m *Model) (tea.Model, tea.Cmd)
}

// paletteCommands is the single registry of everything the palette can do:
// bulk actions, sorts, and filter presets. The help overlay reads from it too.
func paletteCommands() []paletteCmd {
	actionCmds := []struct {
		title string
		act   actions.Action
	}{
		{"delete", actions.Delete()},
		{"leave", actions.Leave()},
		{"mute", actions.Mute()},
		{"block", actions.Block()},
		{"clear", actions.Clear()},
		{"report", actions.Report()},
	}
	var out []paletteCmd
	for _, a := range actionCmds {
		act := a.act
		out = append(out, paletteCmd{title: a.title, run: func(m *Model) (tea.Model, tea.Cmd) {
			return m.confirmAction(act)
		}})
	}
	sorts := []struct {
		title string
		mode  sortMode
	}{
		{"sort: default", sortDefault},
		{"sort: name", sortName},
		{"sort: unread", sortUnread},
		{"sort: type", sortType},
		{"sort: muted", sortMuted},
	}
	for _, s := range sorts {
		mode := s.mode
		out = append(out, paletteCmd{title: s.title, run: func(m *Model) (tea.Model, tea.Cmd) {
			m.commitRange()
			m.sort = mode
			m.sortDesc = false
			m.recomputeView()
			m.status = "sort: " + m.sort.String()
			return m, nil
		}})
	}
	for _, p := range []string{"unread", "muted", "groups", "channels", "deleted"} {
		name := p
		out = append(out, paletteCmd{title: "filter: " + name, run: func(m *Model) (tea.Model, tea.Cmd) {
			m.applyPreset(name)
			return m, nil
		}})
	}
	out = append(out,
		paletteCmd{title: "export selection", run: func(m *Model) (tea.Model, tea.Cmd) {
			m.exportSelected()
			return m, nil
		}},
		paletteCmd{title: "clear filter", run: func(m *Model) (tea.Model, tea.Cmd) {
			m.filterStr = ""
			m.filter = tgcParse("")
			m.recomputeView()
			m.status = "filter cleared"
			return m, nil
		}},
	)
	return out
}

// fuzzyMatch reports whether query is a (case-insensitive) subsequence of s.
func fuzzyMatch(query, s string) bool {
	query = strings.ToLower(query)
	s = strings.ToLower(s)
	qi := 0
	for i := 0; i < len(s) && qi < len(query); i++ {
		if s[i] == query[qi] {
			qi++
		}
	}
	return qi == len(query)
}

// filterCommands keeps only commands whose title fuzzy-matches query.
func filterCommands(cmds []paletteCmd, query string) []paletteCmd {
	if query == "" {
		return cmds
	}
	var out []paletteCmd
	for _, c := range cmds {
		if fuzzyMatch(query, c.title) {
			out = append(out, c)
		}
	}
	return out
}

// openPalette enters palette mode with a focused, empty input.
func (m *Model) openPalette() tea.Cmd {
	ti := textinput.New()
	ti.Prompt = ": "
	ti.Placeholder = "type a command… (delete, sort, filter: unread)"
	ti.Focus()
	m.paletteInput = ti
	m.paletteCursor = 0
	m.mode = modePalette
	return textinput.Blink
}

// updatePalette handles keys while the palette is open.
func (m *Model) updatePalette(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "ctrl+c":
		m.mode = modeList
		return m, nil
	case "up", "ctrl+k":
		if m.paletteCursor > 0 {
			m.paletteCursor--
		}
		return m, nil
	case "down", "ctrl+j":
		m.paletteCursor++
		return m, nil
	case "enter":
		matches := filterCommands(paletteCommands(), m.paletteInput.Value())
		if len(matches) == 0 {
			m.mode = modeList
			return m, nil
		}
		if m.paletteCursor >= len(matches) {
			m.paletteCursor = len(matches) - 1
		}
		m.mode = modeList
		return matches[m.paletteCursor].run(m)
	}
	var cmd tea.Cmd
	m.paletteInput, cmd = m.paletteInput.Update(msg)
	m.paletteCursor = 0
	return m, cmd
}

// paletteContent renders the palette overlay: input + filtered command list.
func (m *Model) paletteContent() string {
	matches := filterCommands(paletteCommands(), m.paletteInput.Value())
	if m.paletteCursor >= len(matches) && len(matches) > 0 {
		m.paletteCursor = len(matches) - 1
	}
	var b strings.Builder
	b.WriteString(theme.Highlight.Render("Command Palette"))
	b.WriteString("\n")
	b.WriteString(m.paletteInput.View())
	b.WriteString("\n\n")
	shown := matches
	const maxShown = 12
	if len(shown) > maxShown {
		shown = shown[:maxShown]
	}
	for i, c := range shown {
		if i == m.paletteCursor {
			b.WriteString(theme.Highlight.Render(" ▸ " + c.title))
		} else {
			b.WriteString(theme.Dim.Render("   " + c.title))
		}
		b.WriteString("\n")
	}
	if len(matches) == 0 {
		b.WriteString(theme.Dim.Render("   no matching command"))
	}
	return theme.Border.Width(min(m.width-4, 60)).Render(b.String())
}
```

- [ ] **Step 4: Add palette state + mode to `internal/ui/model.go`**

Add the `modePalette` constant to the `const (...)` mode block (after `modeHelp`):

```go
	modeHelp
	modePalette
)
```

Add palette fields to the `Model` struct (after `helpReturn mode`, line 67):

```go
	paletteInput  textinput.Model
	paletteCursor int
```

Add the dispatch in `Update`'s `tea.KeyMsg` switch (after the `modeHelp` case):

```go
		case modePalette:
			return m.updatePalette(msg)
```

Add to `View`'s switch (after the `modeHelp` case):

```go
	case modePalette:
		content, footer = m.paletteContent(), m.simpleFooter("↑↓ move · enter run · esc cancel")
```

Wire the open keys in `updateList` (add cases):

```go
	case ":", "ctrl+k":
		return m, m.openPalette()
```

- [ ] **Step 5: Run the tests to verify they pass**

Run: `go test ./internal/ui/ -run 'TestFuzzy|TestCommandRegistry|TestFilterCommands' -v`
Expected: PASS.

- [ ] **Step 6: Build & smoke-run**

Run: `go build -o tg-cleaner . && go test ./...`
Expected: builds; all tests pass.

- [ ] **Step 7: Commit**

```bash
git add internal/ui/palette.go internal/ui/palette_test.go internal/ui/model.go
git commit -m "ui: fuzzy command palette (: / ctrl+k) over a shared registry"
```

---

## Task 13: Footer & help reflect the new keys

**Files:**
- Modify: `internal/ui/footer.go`
- Modify: `internal/ui/help.go`

- [ ] **Step 1: Update the list footer line B**

In `internal/ui/footer.go`, in `footerView`'s `default` case, change line B to advertise the palette, sort direction, and presets:

```go
		b := "D L M B C R act · : palette · / filter · s/S sort · F1-5 presets · ? keys · q quit"
```

- [ ] **Step 2: Update the help overlay rows**

In `internal/ui/help.go`, replace the `helpRows` slice with the expanded set:

```go
var helpRows = [][2]string{
	{"↑↓ / k j", "move cursor"},
	{"pgup/pgdn", "page up / down"},
	{"home/end g/G", "jump to top / bottom"},
	{"space", "toggle selection"},
	{"v", "visual range select (esc cancel)"},
	{"shift+↑/↓", "extend range selection"},
	{"i", "invert selection"},
	{"a / A", "select all filtered / all loaded"},
	{"o", "toggle selected-only view"},
	{"s / S", "cycle sort / toggle asc-desc"},
	{"/", "filter (live match count)"},
	{": / ctrl+k", "command palette"},
	{"F1-F5", "presets: unread muted groups channels deleted"},
	{"enter", "open chat detail"},
	{"D L M B C R", "delete leave mute block clear report"},
	{"E", "export selection"},
	{"esc", "clear selection / back"},
	{"?", "toggle this help"},
	{"q", "quit"},
}
```

- [ ] **Step 3: Update any footer test**

Run: `go test ./internal/ui/ -run 'Footer|Help|Keys' -v`
Expected: PASS. If `footer_test.go` asserts the old line-B string, update the expected string to the new one above (keep the assertion specific, not weakened).

- [ ] **Step 4: Full test sweep**

Run: `go test ./...`
Expected: PASS across all packages.

- [ ] **Step 5: Commit**

```bash
git add internal/ui/footer.go internal/ui/help.go internal/ui/footer_test.go
git commit -m "ui: footer + help advertise palette, sort direction, presets"
```

---

## Task 14: README + final verification

**Files:**
- Modify: `README.md`

- [ ] **Step 1: Update the keybindings + CLI sections in `README.md`**

Add the new keys (`:`/`ctrl+k` palette, `S` sort direction, `F1-F5` presets, live-filter count) to the TUI keybindings table, and document the new CLI flags (`--plain`, `--json` on `list`/`stats`, `--plain` on `clean`). Match the existing README formatting (find the current keybinds table and the per-command sections, and edit in place).

- [ ] **Step 2: Final build, vet, and test**

Run: `go build -o tg-cleaner . && go vet ./... && go test ./...`
Expected: all succeed.

- [ ] **Step 3: Manual smoke check of CLI plain vs rich**

Run: `./tg-cleaner stats --help && ./tg-cleaner list --help`
Expected: the new `--plain`/`--json` flags appear in help output.

- [ ] **Step 4: Commit**

```bash
git add README.md
git commit -m "docs: document cockpit keys + CLI --plain/--json flags"
```

---

## Self-Review Notes (resolved)

- **Spec coverage:** accents+chips (T1), TTY renderer (T2), list/stats/clean/block CLI (T3-T6), columnar list+header (T7,T9), sort direction (T8), live-filter count (T10), presets (T11), command palette (T12), footer/help (T13), README (T14). All spec sections map to a task.
- **Type consistency:** `Renderer{TTY,NoColor}`, `Renderer.Table/KeyVals/JSON/ColorEnabled`, `colLayout` fields, `solveColumns`, `sortIndicator(col,active,desc)`, `m.sortDesc`, `presetExpr`/`applyPreset`, `paletteCmd{title,run}`, `paletteCommands`/`fuzzyMatch`/`filterCommands`, `m.paletteInput`/`m.paletteCursor`, `modePalette`, `fit`/`fitRight`, `tgcParse`, `DialogType.Short()` — all defined once and reused consistently.
- **No behavior change:** every action still routes through the existing `confirmAction`/`RunBulk` path; only presentation changed.
- **Degradation:** `solveColumns` drops columns and clamps NAME ≥ 1; piped CLI output is ANSI-free (Task 2 test asserts it); `NO_COLOR`/`--plain` honored.
