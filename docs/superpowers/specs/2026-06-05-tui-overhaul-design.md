# TUI Overhaul — sticky footer, two-pane layout, selection & sort functions

Date: 2026-06-05

## Problem

The list screen's help/status bar is unreliable:

1. **It floats instead of sticking.** `View()` returns `brandBar + "\n" + body`, and
   `body` (`list.go: listView`) ends with the status bar immediately after the rows.
   When there aren't enough rows to fill the screen (during loading, with few
   dialogs, or under a narrow filter), the footer rides up into the middle of the
   screen instead of sitting at the bottom.
2. **It wraps and clips.** `rows()` (`model.go:151`) reserves only one line for the
   footer (`height - 5`), but the long key-hint string in `statusView`
   (`list.go:120`) wraps to two lines on narrow terminals. The extra line is not in
   the height budget, so the row list overflows and the footer is pushed off / out
   of the visible area.

Beyond the footer, the screen is a single flat list. The user asked for a full
visual/UX overhaul: a two-pane layout, a reliable sticky footer, and a set of
selection/sort functions that make bulk review of thousands of chats practical.

## Goals

- A footer that is **always exactly two lines** and **always the bottom two rows**
  of the screen, at any terminal width, on every screen.
- A **two-pane** list layout: dialog list on the left, live detail of the
  highlighted chat on the right, with a graceful single-pane collapse on narrow
  terminals.
- New functions: key-help overlay, sort, selected-only view, range select, invert
  select, and a scroll indicator with live selection counts.
- Stay within the existing hacker-green-on-black theme tokens.

## Non-goals

- No change to the Telegram client, actions, pager, or any destructive operation
  semantics.
- No mouse support.
- No new color tokens beyond the existing palette in `theme.go`.

## Architecture

### Layout frame (`internal/ui/layout.go`, new)

A single composition helper used by every full-screen mode:

```
frame(top, content, footer) string
```

Vertical structure, for a terminal of `height` rows:

```
+-- brand bar -----------------------------------+  1 line
| content area (panes / menu / stats / overlay)  |  height-3 lines, padded to fill
|                                                |
+-- footer --------------------------------------+  2 lines, always the last 2 rows
+------------------------------------------------+
```

- `top` is the brand bar (`brandBar()`), exactly 1 line.
- `content` is rendered/clamped to **exactly** `height - 3` lines: if shorter, it is
  padded with blank lines; if longer, it is truncated. This is what pins the footer.
- `footer` is exactly 2 lines (see below) and is appended last.
- `frame` output is always exactly `height` lines.

`rows()` (the number of visible dialog rows) is redefined in terms of the same
budget so the arithmetic has one source of truth:
`contentHeight = height - 1 (brand) - 2 (footer)`, and within the left pane the
border consumes a further 2 lines (top/bottom) plus 1 title line.

### Footer (`internal/ui/footer.go`, new)

`footerView(mode, state) string` returns a **deterministic two-line** block:

- Hints are split into two fixed groups; each group is rendered on its own line and
  **truncated to `width`** (never wrapped by the terminal).
  - Line A: movement / selection / filter / sort hints.
  - Line B: actions / export / help / quit hints.
- The footer is **context-sensitive** — list, detail, filter, and visual-select
  modes each supply their own two hint groups.
- The footer carries **live state**: selected count, scroll position (`row X/Y`),
  active sort, selected-only indicator, and `DRY-RUN`. Example:
  `sel 14 · row 32/812 · sort:unread · DRY-RUN`.
- When `m.status` is set (transient message), it replaces line A and the hints fall
  to line B, so a status message never adds a third line.

A unit test asserts: for widths from very narrow to very wide, the footer is always
exactly 2 lines and each line's display width is `<= width`.

### Two-pane list (`internal/ui/list.go`, modified)

When `width >= paneThreshold` (≈ 90 columns):

- **Left pane** (≈ 55% width): the dialog rows, plus a 1-column **scrollbar gutter**
  on its inner-right edge (track + thumb sized to `top/len(view)` and
  `rows()/len(view)`). Pane title bar shows `Dialogs  sort:<mode>` and, when
  selected-only is on, a `[selected]` marker.
- **Right pane** (remaining width): a **read-only live detail** of the highlighted
  chat, produced by a factored `dialogDetailBody(d, innerWidth)` helper. Shows name,
  type, id, unread, muted, deleted-account flag, and the last message. This helper
  is **shared** with the full-screen detail mode.
- The two panes are joined with `lipgloss.JoinHorizontal`, each rendered to the same
  inner height (`contentHeight`), each wrapped in a rounded green border.
- `enter` still opens the full-screen `modeDetail` (where copy-id lives); the right
  pane is a preview, not a replacement.

When `width < paneThreshold`: **collapse to single-pane** — left pane only (rows +
scrollbar), detail reached via `enter`. The frame and footer are unchanged, so
narrow terminals stay fully usable.

### Functions

| Key | Mode | Function |
|-----|------|----------|
| `?` | any list/detail | **Help overlay** — new `modeHelp`, full-screen keybinding cheat-sheet grouped by category. `?`/`esc`/`q` dismiss. (`help.go`) |
| `s` | list | **Sort** cycle: `default -> name -> unread -> type -> muted`. Reorders `view` only (not `dialogs`); applied inside `recomputeView` after filtering. Shown in pane title + footer. (`sort.go`) |
| `o` | list | **Selected-only** view toggle — a `showSelectedOnly` flag that restricts `view` to selected IDs. Indicator in pane title + footer. |
| `v` | list | **Visual range** — sets an anchor at the cursor and enters a transient range state; moving the cursor selects every row between anchor and cursor; `space`/`v` commits, `esc` cancels. `shift+up`/`shift+down` are mapped to the same range logic where the terminal emits them. |
| `i` | list | **Invert** selection across the current `view`. |
| —   | list | **Scroll indicator** (`row X/Y` + scrollbar gutter) and **live selected count**, surfaced in the footer and pane. |

These keys (`s o v i ?`) do not collide with any existing binding
(`q ctrl+c up/k down/j pgup pgdown home/g end/G space a A/ctrl+a esc / enter D L M B C R E`).

### Sort & selection logic (`internal/ui/sort.go`, new)

- `sortMode` enum and a `sortView()` that orders the `view` index slice by the
  active mode (stable sort; `default` preserves pager order).
- `recomputeView()` is extended: filter -> selected-only restriction -> sort.
- Range-select: `applyRange(anchor, cursor)` selects all dialog IDs in the inclusive
  view span.
- Invert: `invertSelection()` toggles every ID currently in `view`.

### Theme additions (`internal/theme/theme.go`, modified)

New styles built from existing tokens (`Primary`, `Secondary`, `Background`,
`SelectedFG`, `Danger`):

- `Pane` / `PaneActive` — rounded border for the two panes.
- `PaneTitle` — pane title bar.
- `ScrollThumb` / `ScrollTrack` — scrollbar gutter glyphs.
- `Footer` — the two-line footer block.
- `HelpKey` / `HelpDesc` — help-overlay columns.

## State changes (`internal/ui/model.go`)

Added to `Model`:

- `modeHelp` mode constant.
- `sort sortMode`
- `showSelectedOnly bool`
- `rangeActive bool` and `rangeAnchor int` for visual-range selection.

New key handling in `updateList` for `? s o v i` and `shift+up`/`shift+down`; a new
`updateHelp` handler; `recomputeView` extended for selected-only + sort.

## File plan

- New: `internal/ui/layout.go` — `frame`, pane join, scrollbar rendering.
- New: `internal/ui/footer.go` — context-sensitive two-line footer.
- New: `internal/ui/help.go` — `modeHelp` overlay + `updateHelp`.
- New: `internal/ui/sort.go` — sort modes, selected-only, invert, range helpers.
- Modified: `internal/ui/model.go` — new modes/state/keys, `rows()`/budget, wire
  `frame` into `View()`.
- Modified: `internal/ui/list.go` — two-pane layout + responsive collapse + scrollbar.
- Modified: `internal/ui/detail.go` — factor `dialogDetailBody(d, width)` shared by
  the right pane and full-screen detail.
- Modified: `internal/theme/theme.go` — pane/scrollbar/footer/help styles.
- Other screens (`menu.go`, `settings.go`, `stats.go`, `confirm.go`) adopt the
  shared `frame`/footer so spacing is consistent across the app.

## Testing (TDD)

- `frame` always returns exactly `height` lines, with the footer on the final 2.
- Footer is always exactly 2 lines and each line's width `<= width`, swept across a
  range of widths.
- `sortView` orderings for each mode (name/unread/type/muted/default).
- `recomputeView` with `showSelectedOnly` restricts to selected IDs.
- `invertSelection` and `applyRange` span correctness.
- Scrollbar thumb position/size math.
- Two-pane vs single-pane selection at the `paneThreshold` boundary.
- Existing `summaryView` tests continue to pass.

## Risks / decisions

- **Pane threshold ≈ 90 cols** is a chosen default; if it feels wrong in practice it
  is a one-constant change.
- Truncating the footer to two fixed groups means very narrow terminals show fewer
  hints — acceptable, and the `?` overlay always shows the full set.
- `shift+arrow` is terminal-dependent; the `v` visual-range path is the reliable
  primary mechanism, with `shift+arrow` as a convenience alias.
