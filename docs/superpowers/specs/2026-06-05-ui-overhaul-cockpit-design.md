# UI Overhaul — Data Cockpit + Semantic Accents

**Date:** 2026-06-05
**Status:** Approved (brainstorming) — pending implementation plan
**Scope:** Presentation layer only. No changes to MTProto, action semantics, flood-wait, or session handling.

## Goal

Make the "Browse / Filter Chats" TUI screen and **all** CLI subcommands more
professional and more powerful. Lock the visual identity to a **Data Cockpit**
columnar layout with **semantic color accents** on a black background, keeping
the XLAB hacker-green as the brand color.

## Approach

Extend the existing Bubble Tea + lipgloss + Bubbles + Cobra layers in place.
Do **not** rewrite. The current `internal/ui`, `internal/theme`, and `cmd`
structure is sound but under-uses its tooling. Every change below is
presentation-only and reuses the existing test patterns under `*_test.go`.

Libraries already present and reused: `charmbracelet/bubbletea`,
`charmbracelet/bubbles` (textinput), `charmbracelet/lipgloss` (+ `lipgloss/table`
for CLI tables), `spf13/cobra`, `pterm` (banner), `golang.org/x/term` (TTY
detection), `atotto/clipboard`.

## 1. Theme & Palette (`internal/theme`)

Keep the existing brand tokens (`Primary #00FF41`, `Secondary #00A32A`,
`Background #000000`, `Danger #FF3B30`). Add semantic accent tokens:

| Token           | Hex       | Meaning                          |
|-----------------|-----------|----------------------------------|
| `AccentDM`      | `#22D3EE` | direct-message chats (cyan)      |
| `AccentGroup`   | `#FFB020` | groups (amber)                   |
| `AccentChannel` | `#A78BFA` | channels (violet)                |
| `AccentBot`     | `#00FF41` | bots (green, reuses Primary)     |
| `Neutral`       | `#7D8A82` | muted/inactive gray              |

New style helpers:

- `TypeStyle(kind string) lipgloss.Style` — maps a dialog type to its accent.
- `UnreadStyle(count int) lipgloss.Style` — green at low counts, red when high
  (threshold constant, e.g. ≥10), neutral dot when zero.
- `ColHeader`, `TableBorder`, `StatusChip` styles for the columnar layout.
- `BrandBar(stats)` extended to render **type-count chips**
  (`⬤145 dm  ⬤89 grp  ⬤42 ch  ⬤21 bot`) using the accent tokens.

`NO_COLOR` (env) and a `--no-color` flag must disable all ANSI. When color is
off, the layout must still be unambiguous (selection/cursor shown structurally,
not only by color).

## 2. Browse / Filter Screen (`internal/ui`)

### 2.1 Columnar list

Replace the freeform row string with a column model. Columns:

```
TYPE │ NAME │ UNREAD │ SEL
```

- `TYPE` — 3–4 char accent-colored tag (`dm`, `grp`, `ch`, `bot`).
- `NAME` — flexible width, truncated with ellipsis; cursor bar `▌` prefix.
- `UNREAD` — right-aligned count, `UnreadStyle`; `·` when zero.
- `SEL` — check glyph `✓` when selected; muted icon `🔇` folded into the row
  (e.g. trailing indicator) so muting stays visible.

Members and last-message preview move to the **detail pane** (§2.6) rather than
the table, keeping the table scannable.

**Responsive widths:** define column min/ideal widths; on narrow terminals drop
`UNREAD`/`SEL` to indicators or collapse `TYPE` to a single glyph. Below the
two-pane threshold (current 90 cols) show the table only.

**Virtualization:** keep the existing visible-window rendering + scrollbar
gutter so 1000+ dialogs stay performant. `lipgloss/table` is **not** used here
(it renders whole tables); rows are rendered manually against the column model.

### 2.2 Sortable headers

Extend `sort.go`: sort by any column (`type`, `name`, `unread`, `muted`, and
keep `default`). Track direction (asc/desc) and render `▲`/`▼` on the active
column header. `s` cycles the sort key; a direction toggle (e.g. `S` or repeat)
flips order. Header row uses `ColHeader` style with the active column emphasized.

### 2.3 Live incremental filter

Filtering applies **as the user types** in the filter bar — no Enter required.
The filter input shows a live match count (`42/312`). Reuse the existing
predicate parser in `internal/tg/filter.go` (`--type=`, `--muted`, `--unread`,
`--service`, `--empty`, plus name substring). Enter commits/closes; Esc keeps
the current result. Debounce only if profiling shows a need.

### 2.4 Filter presets

One-key quick filters applied without opening the filter bar:

- unread-only, muted-only, groups, channels, deleted-accounts.

Bound to a small, documented key set (shown in help + footer). Also allow
**saving** the current filter expression as a named preset (in-memory for this
spec; persistence is out of scope unless trivial via existing settings).

### 2.5 Command palette

New `modePalette` + `internal/ui/palette.go`. Opened with `:` or `Ctrl-K`.
A textinput drives **fuzzy matching** over a command registry covering: every
bulk action (delete/leave/mute/block/clear/report), every filter preset, every
sort key, and navigation (stats, export, settings, help, quit). Enter executes
the highlighted command; Esc cancels. The registry is a single source of truth
that the help overlay and footer can also read from.

### 2.6 Detail pane, footer, help

- Right detail pane retained on wide terminals (table left / detail right);
  narrow terminals show the table and open detail on Enter. Detail shows
  username, ID, type, members, unread, muted, last message.
- Footer and help overlay updated to advertise: sort direction, filter presets,
  command palette, live filter. Help reads command labels from the §2.5
  registry to stay in sync.

## 3. All CLI Subcommands (`cmd` + shared renderer)

New shared rendering helper (e.g. `internal/render` or extend `theme`) with:

- **TTY detection** via `term.IsTerminal(os.Stdout.Fd())`.
- Rich output (accent tables/panels via `lipgloss/table`) when interactive.
- Clean machine output when piped/redirected.
- Flags: `--plain` (force plain), `--json` (where structured output fits),
  `--no-color`. Honor `NO_COLOR`.
- The TTY check is injectable (a bool/func) so tests force either path.

Per command:

- **`list`** — accent table (`TYPE/ID/NAME/UNREAD/PREVIEW`) when TTY;
  current tab-separated format when piped; `--json` emits an array.
- **`stats`** — panel with a horizontal type-breakdown bar + count chips when
  TTY; `key : value` lines when piped; `--json` emits an object.
- **`clean`** — live progress bar + color-coded per-action log + summary table
  when TTY (reusing `internal/actions/format.go` semantics); plain
  one-line-per-action when piped. Honors `-y`/`--yes` and `--dry-run`; dry-run
  is visually distinct (label/color), never just text.
- **`block`** / **`auth`** — consistent colored status lines (`✓`/`✗`).
- **`export`** — JSON output unchanged; only TTY status messaging tidied.
- **root banner** — keep `pterm.BigText`; render plainly when not a TTY.

## 4. Testing

Follow existing `*_test.go` style:

- Responsive column width math (column drop/merge at boundary widths).
- Sort key + direction (asc/desc, header indicator).
- Live-filter match counts for representative predicates.
- Command-palette fuzzy matching + registry execution dispatch.
- CLI rich-vs-plain selection via injected `isTTY` and `--plain`; assert piped
  output contains **no** ANSI escape codes; assert `--json` parses.
- `NO_COLOR` disables ANSI across TUI styles and CLI.

## 5. Error Handling / Degradation

- Terminal too narrow → columns degrade gracefully; never panic or overflow.
- Piped output → never emits ANSI.
- `NO_COLOR` / `--no-color` → structural cues replace color cues.
- Color thresholds (unread "high") are named constants, easy to tune.

## Out of Scope

- Any change to action behavior, MTProto calls, flood-wait, or session storage.
- Persisting saved filter presets to disk (in-memory only this round).
- New chart libraries beyond `lipgloss`/`lipgloss/table`.
