# tg-cleaner — Menu-driven redesign + Deleted-Account cleanup

**Date:** 2026-06-05
**Status:** Approved (pending implementation plan)

## Goal

Three user-requested improvements, designed as one cohesive change:

1. **Delete chats from all "Deleted Account"s** — find every DM whose Telegram
   user has deleted their account and bulk-delete those dialogs.
2. **Menu-driven CLI** — running `tg-cleaner` with no arguments opens a top-level
   menu hub instead of dropping straight into the dialog list.
3. **Persistent ASCII branding** — the XLAB wordmark is present on every screen,
   full on the hub and as a slim header bar elsewhere; plus general UX,
   performance, visual, and code-quality polish.

## Background (current state)

- **Headless CLI** (cobra): `auth`, `logout`, `list`, `stats`, `export`, `clean`,
  `block`. Run with no subcommand → interactive TUI (`cmd/root.go: runTUI`).
- **TUI** (Bubble Tea): `internal/ui/model.go` is a mode-based state machine
  (`modeList`, `modeFilter`, `modeDetail`, `modeConfirm`, `modeRunning`,
  `modeSummary`). Dialogs load lazily through `tgc.Pager` (batches of 50).
- **Actions**: `internal/actions` exposes `Delete/Leave/Mute/Block/Clear/Report`
  behind a uniform `Action` interface; `RunBulk` drives dry-run, progress, and
  `FLOOD_WAIT` backoff.
- **Dialog model**: `internal/tg/dialogs.go` maps raw MTProto into the flat
  `tgc.Dialog`. It does **not** currently surface whether a user account is
  deleted. gotd's `tg.User` has a `Deleted bool` field.
- **Filter**: `internal/tg/filter.go` parses `--type/--service/--muted/--unread/
  --empty` plus bare fuzzy words; shared by the TUI filter bar and `--filter`.
- **Banner**: `theme.PrintBanner()` uses pterm BigText printed to stdout *before*
  the TUI starts. Because the TUI opens an alt-screen, that banner is wiped once
  the TUI takes over.

## Design

### 1. Deleted-account detection (`internal/tg`)

- Add `Deleted bool` to the `Dialog` struct.
- In `buildDialog`, the `*tg.PeerUser` branch sets `res.Deleted = u.Deleted`.
  When `Deleted` is true and the derived name is empty, label the dialog
  `"Deleted Account"`.
- Extend `Filter` with a `Deleted bool` predicate and parse a `--deleted` token
  in `ParseFilter`. `Matches` returns false when `f.Deleted && !d.Deleted`.
  This makes the capability work uniformly in the TUI filter bar, `list`, and
  `clean` with no per-command code.
- Add a convenience `--deleted` bool flag to the `clean` and `list` commands that
  injects the `--deleted` token into the filter string, so
  `clean --deleted --action=delete` reads cleanly (equivalent to
  `clean --filter="--deleted"`).

Deletion semantics: deleted accounts are DMs (`*tg.InputPeerUser`), so the
existing `Delete()` action already does the right thing
(`MessagesDeleteHistory`). No new action type is needed.

### 2. Menu hub (`internal/ui`)

New initial mode `modeMenu`. Running `tg-cleaner` lands here:

```
┌─ XLAB CLEANER ──────────────┐
│ ▸ Clean Deleted Accounts    │
│   Browse / Filter Chats     │
│   Stats                     │
│   Export all                │
│   Settings                  │
│   Quit                      │
└─────────────────────────────┘
```

**Navigation contract (consistent across every screen):**

- `↑`/`k`, `↓`/`j` — move
- `Enter` — select / drill in
- `Esc` — back up one level (sub-screen → menu; on the menu → quit-confirm)
- `q` / `Ctrl+C` — quit

**Menu items:**

- **Clean Deleted Accounts** — ensures all pages are loaded (drains the pager
  with a visible progress indicator), filters to `--deleted`, shows `found N`,
  then a confirm summary → runs `Delete()` via `RunBulk`. Reuses the existing
  confirm/running/summary modes.
- **Browse / Filter Chats** — the existing list view, now reachable as a
  sub-screen; `Esc` returns to the menu rather than quitting.
- **Stats** — counts by type, muted/unread, and a deleted-account count,
  rendered inside the TUI.
- **Export all** — writes `tg-cleaner-export.json` (reuses `actions.ExportDialogs`).
- **Settings** — in-session toggles for **dry-run** and **delete-for-everyone
  (revoke)**. Not persisted to disk.
- **Quit**.

New file `internal/ui/menu.go` holds the menu's state, key handling, and
rendering so `model.go` does not balloon.

### 3. Persistent banner (`internal/theme`)

- Add `theme.BannerArt` — a static multi-line ASCII wordmark string that can be
  rendered inside the Bubble Tea alt-screen (the current pterm BigText cannot, as
  it is wiped when the alt-screen opens).
- Add `theme.CompactBar(stats string) string` — the slim one-line branded header:

  ```
  ▒▓█ XLAB CLEANER █▓▒  · loaded: 312  · dry-run
  ```

- The **menu hub** renders the full `BannerArt`. **Every other TUI screen**
  (list, detail, confirm, running, summary, stats, settings) renders
  `CompactBar` pinned at the top, fed live stats (loaded count, dry-run state).
- Headless commands keep printing the full pterm banner as today.

Vertical-space note: `model.go: rows()` currently subtracts a fixed header
height. It must account for the compact header bar so the list height stays
correct.

### 4. Performance / "straightforward"

- Start lazy loading at `Init()` regardless of the starting mode, so dialogs
  stream in while the user reads the menu.
- Menu actions reuse the already-loaded `m.dialogs` — no redundant `FetchAll`.
  Actions needing the complete set (Clean Deleted, Stats) drain remaining pages
  with a visible progress indicator instead of silently blocking the UI.
- Confirmation screens show a clear, human summary, e.g.
  `Delete 37 chats (deleted accounts) — dry-run OFF`.

### 5. Code quality / tests

- New tests:
  - `Deleted` mapping in `buildDialog` (deleted user → `Deleted==true`, name
    `"Deleted Account"`).
  - `--deleted` token parsing and `Filter.Matches` behavior.
  - Menu navigation reducer (cursor movement, Enter routing, Esc back).
  - `theme.CompactBar` render (contains brand + stats).
- Existing tests must stay green; adjust any that assume the TUI starts in
  `modeList`.

## Out of scope (YAGNI)

- No config-file persistence of settings (session-only).
- No new destructive action types — reuses `Delete`.
- No restructuring of the cobra command tree beyond the two `--deleted` flags.

## Acceptance criteria

- `tg-cleaner` opens the menu hub with the full ASCII banner; every other screen
  shows the compact branded header.
- Selecting **Clean Deleted Accounts** loads all dialogs, reports the count of
  deleted accounts, and (on confirm, honoring dry-run) deletes them.
- `tg-cleaner clean --deleted --action=delete --dry-run` previews exactly those
  deleted-account DMs; `list --deleted` prints them.
- `--deleted` works inside the TUI filter bar.
- Navigation is consistent: Enter selects, Esc backs up, q quits.
- All tests pass; `go build` succeeds.
