# tg-cleaner — Design

> Telegram Chat Manager CLI · by **XLAB.CODES** · 2026-06-04

This design realizes `tg-cleaner-prompt.md`. The prompt is the product spec; this
document records the technical decisions it leaves implicit and the architecture
that ties the pieces together. Decisions confirmed with the user: **full
implementation**, Go module name **`tg-cleaner`**, repository under git.

## Goal

A single Go binary, `tg-cleaner`, that logs in as a Telegram **user account**
over MTProto (`gotd/td`) and lets the user list, filter, and bulk-manage
thousands of dialogs from a hacker-green TUI (`bubbletea`/`lipgloss`) or via
headless Cobra subcommands. Destructive operations support `--dry-run` and
require confirmation unless `--yes`.

## Architecture

```
main.go ─► cmd (cobra)
              root.go      persistent flags, banner, theme bootstrap
              auth/logout  internal/tg/auth + session
              list/stats/export/clean/block  headless, print to stdout
              (no subcommand) ─► launches TUI
internal/
  tg/      client.go   gotd client construction + Run(ctx) wrapper
           auth.go     phone → code → 2FA flow (auth.Flow)
           session.go  AES-GCM encrypted session.Storage, key in OS keyring
           dialogs.go  paginated fetch (query.GetDialogs iterator) → []Dialog
  actions/ delete/leave/block/mute/clear/report  one verb per file
  ui/      model.go list.go detail.go filter.go confirm.go  bubbletea
  theme/   theme.go   all lipgloss styles + color tokens (single source)
```

### Client lifecycle (key decision)

`gotd`'s `client.Run(ctx, fn)` owns the connection and blocks until `fn`
returns. **Everything that needs the API runs inside `fn`.** For the TUI this
means: connect → ensure authorized → start the bubbletea program inside the Run
callback, passing it the live `*tg.Client` (gotd API). Headless commands do the
same but run their logic instead of the TUI and then return. A shared helper
`tg.WithClient(ctx, func(api) error)` centralizes connect + auth-check + Run.

### Session storage (key decision)

The spec says "encrypted local file via go-keyring or AES file." Decision: store
the gotd session JSON in an **AES-256-GCM** encrypted file at
`~/.config/tg-cleaner/session.enc`; the 32-byte key is generated once and kept in
the **OS keyring** via `go-keyring` (service `tg-cleaner`, user = TG account
phone hash / `default`). If the keyring is unavailable (headless Linux), fall
back to a key file at `~/.config/tg-cleaner/key` with `0600` perms and warn.
Implemented as a `session.Storage` so gotd reads/writes through it transparently.
`logout` deletes both the session file and the keyring entry.

### API credentials

`TG_API_ID` (int) and `TG_API_HASH` (string) from environment. Missing/invalid →
friendly error pointing at my.telegram.org. README documents acquisition.

### Dialog model

`internal/tg/dialogs.go` defines a flat `Dialog` struct decoupled from gotd
types so the UI never imports `gotd`:

```go
type Dialog struct {
    ID          int64
    Peer        tg.InputPeerClass // retained for actions
    Type        DialogType        // DM, Group, Channel, Bot, Saved
    Name        string
    LastMessage string
    Unread      int
    Muted       bool
    IsService   bool   // last message is a service/system message
    Empty       bool   // no messages exchanged
    Members     int    // groups/channels, 0 if unknown
    Username    string
}
```

Fetching uses gotd's `query.GetDialogs(api).BatchSize(50)` iterator, mapping each
entity to a `Dialog`. Pagination is lazy: the TUI requests more pages as the user
scrolls; headless commands drain the iterator.

### Filtering

A single `Filter` value parsed from the filter-bar string powers both the TUI and
the `--filter`/`--type` flags. Tokens: `--type=dm|group|channel|bot`,
`--service`, `--muted`, `--unread`, `--empty`; any bare word is a fuzzy
name/last-message match (case-insensitive substring; subsequence fuzzy for
names). `internal/ui/filter.go` parses and applies; headless commands reuse the
same `Filter.Matches(Dialog) bool`.

### Actions → MTProto mapping

| Action | gotd call |
|---|---|
| Delete chat | `messages.deleteHistory` (revoke, not just-clear) / channel: leave+`channels.deleteHistory` |
| Leave | `channels.leaveChannel` (channel/supergroup) · `messages.deleteChatUser` (legacy group) |
| Mute | `account.updateNotifySettings` with `MuteUntil` = far future |
| Block | `contacts.block` (+ optional delete) |
| Clear history | `messages.deleteHistory` with `JustClear=true` |
| Report | `messages.report` / `account.reportPeer` reason = spam |

Each action function has signature `func(ctx, api, Dialog, opts) error` and is
called by both the TUI bulk runner and the headless `clean` command. A shared
`runBulk` helper drives a progress callback, handles `FLOOD_WAIT_X` by sleeping
the requested seconds and retrying, and accumulates a `Result{ok,failed,skipped}`
summary.

### Dry run

`--dry-run` short-circuits before any API call and records the action as
`would-…` in the summary; the bulk runner prints the `Action | Chat | Type |
Status` table. The TUI confirmation prompt offers a dry-run preview path too.

### Theme

`internal/theme/theme.go` exports lipgloss `Style` values and the color tokens
from the spec table. No other file constructs a `lipgloss.Color`. The boot banner
(`XLAB.CODES`, figlet-style) and `connecting…` spinner use `pterm`, colored to
the same primary green.

### Error handling

No silent failures. Library errors are wrapped with user-facing context. TUI
shows errors in a status line / modal; headless commands print to stderr and exit
non-zero. `FLOOD_WAIT` is handled, not surfaced as a crash.

## Testing strategy

Live MTProto can't run in CI without real credentials and a phone, so tests cover
the pure logic that doesn't need the network:

- `Filter` parsing and `Matches` (table-driven).
- Dialog classification (entity → `DialogType`, service/empty detection).
- Session encrypt/decrypt round-trip (AES-GCM) with an in-memory key.
- `runBulk` summary accounting and FLOOD_WAIT backoff (using a fake action fn).
- Export formatting (json/txt) golden output.

Manual verification (documented in README): real `auth`, `list`, `stats`, then a
`--dry-run clean` before any destructive run. Built with TDD where the logic is
unit-testable; the gotd glue is thin and exercised manually.

## Out of scope (YAGNI)

No config file beyond session/key; no multi-account switching; no message search
beyond last-message text; no scheduling. These aren't in the prompt.
