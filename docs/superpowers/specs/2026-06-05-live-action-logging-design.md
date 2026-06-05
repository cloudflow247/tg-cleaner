# Live per-action logging for bulk runs

**Date:** 2026-06-05
**Status:** Approved (design)

## Problem

When running a bulk clean — either headless (`clean` CLI) or interactive (TUI) —
the user gets no live, per-chat visibility into what is happening. The CLI shows
a single in-place updating progress line (`\r … done/total …`) and a summary
table only at the end; the TUI shows a progress bar plus the name of the dialog
currently being processed. Neither streams a durable, scrolling record of each
action as it completes ("✓ deleted Foo Group", "✗ failed Old Channel", running
totals).

The user wants every action logged on screen as it happens, with status and
totals, on **both** surfaces, and including `--dry-run` (preview lines).

## Goal

A live, scrolling, one-line-per-action log during bulk runs that shows, for each
dialog as it completes: a status symbol, an action label, the chat name and
type, a `[done/total]` counter, and (on failure/skip) the reason. Dry-run streams
the same lines as previews. Works in both the `clean` CLI and the TUI.

## Non-goals

- Changing what the final summary table/view shows (kept as-is).
- Fixing the FLOOD_WAIT stderr-vs-altscreen issue (see Known limitations).
- Persisting the log to a file (on-screen only).

## Root cause of the current limitation

`actions.RunBulk` (`internal/actions/actions.go`) calls its progress callback
**before** performing each action:

```go
if progress != nil {
    progress(i+1, len(ds), d)   // fires pre-action: outcome not yet known
}
```

So the callback knows *which* dialog is next but not whether it succeeded. To log
per-action **status**, the callback must report the `Outcome` **after** each item
is processed.

## Approach (chosen: Approach 1)

Change `RunBulk`'s callback to fire after each item with the full `Outcome`. One
`Outcome` type drives both surfaces. Both call sites are internal, so the
signature change is contained.

## Design

### 1. `internal/actions/actions.go` — outcome-reporting callback

- Change the callback type from
  `func(done, total int, d tgc.Dialog)` to
  `func(done, total int, o Outcome)`.
- Build each `Outcome` first, then call the callback with `done = i+1` and the
  outcome, for **every** branch (dry-run, ok, skipped, failed). One callback
  invocation per item, after it is decided.
- Add `Past string` to the `Action` struct — a past-tense label for human
  output. Values: delete→`deleted`, leave→`left`, mute→`muted`,
  block→`blocked`, clear→`cleared`, report→`reported`. Set in each action
  constructor (`delete.go`, `leave.go`, `mute.go`, `block.go`, `clear.go`,
  `report.go`).

### 2. Shared one-line formatter

A single function formats one outcome into a plain (uncolored) line so both
surfaces render identically. Proposed:

```go
// FormatOutcome renders one bulk-run outcome as a single log line:
//   "<sym> <label>  <name> (<type>)  [done/total]  <detail>"
func FormatOutcome(act Action, o Outcome, done, total int) string
```

Symbol + label by `Outcome.Status`:

| Status         | Symbol | Label              | Trailing detail        |
|----------------|--------|--------------------|------------------------|
| `ok`           | `✓`    | `act.Past`         | —                      |
| `would-<verb>` | `~`    | `would <act.Verb>` | —                      |
| `skipped`      | `–`    | `skipped`          | reason (`o.Err`)       |
| `failed`       | `✗`    | `failed`           | error (`o.Err`)        |

Name is truncated; type rendered via the existing `Dialog.Type` (matching the
summary table). Color is **not** applied here — each surface styles the line
itself.

Home of the helper: `internal/actions`, since it already owns `Action` and
`Outcome` and both surfaces import the package.

### 3. `cmd/clean.go` — CLI streaming log

- Replace the in-place `\r` progress callback with one that prints
  `FormatOutcome(...)` per outcome to **stderr**, one line each (newline
  terminated, no carriage return).
- Apply color via the `theme` package by status (green ✓, red ✗, dim ~/–).
  lipgloss strips styling automatically when stderr is not a TTY, so piping
  stays clean.
- Keep the final `printSummary` table on **stdout** unchanged. Rationale:
  log/progress on stderr, machine-readable results on stdout preserves
  pipe-ability.

Example output:

```
✓ deleted      Foo Group        (group)    [1/3]
~ would delete Bar Channel      (channel)  [2/3]
✗ failed       Old Channel      (channel)  [3/3]  PEER_FLOOD
```

### 4. `internal/ui/` — TUI scrolling log pane

- `progressMsg` (`confirm.go`) carries an `actions.Outcome` plus `done/total`
  instead of just `name`.
- `Model` (`model.go`) gains `runLog []actions.Outcome`, reset to empty in
  `startAction`, appended to on each non-final `progressMsg`.
- `runningView` (`confirm.go`) renders the progress bar **and** a scrolling tail
  of the most recent outcome lines (count sized to `m.height`), formatted via
  `FormatOutcome` with theme styling applied per status.
- `summaryView` unchanged.

### 5. Data flow

```
RunBulk
  └─ per item: build Outcome ─► callback(done, total, Outcome)
        ├─ CLI: FormatOutcome ─► styled line ─► stderr
        └─ TUI: progressMsg{outcome,done,total} ─► channel ─► Update
                 └─ append runLog ─► runningView renders tail + bar
  └─ returns Result ─► printSummary (CLI) / summaryView (TUI)
```

## Error handling

- Failed/skipped items still produce an `Outcome` and therefore a log line; the
  reason (`o.Err`) is shown inline. They continue to be tallied in `Result` and
  appear in the final summary as today.
- FLOOD_WAIT retries inside `runWithRetry` are transparent to the callback (one
  outcome per item regardless of retries), as today.

## Testing

- `actions_test.go`: callback fires exactly once per item with the correct
  `Outcome` and monotonically increasing `done`; cover ok / failed / skipped /
  dry-run paths. Update existing tests for the new callback signature.
- Formatter table test: each `Status` → expected line (symbol, label, counter,
  detail).
- CLI: capture stderr, assert one line per target and correct symbols.
- TUI: assert `runLog` accumulates one entry per `progressMsg` and resets on a
  new run.

## Known limitations (out of scope)

The FLOOD_WAIT middleware's "Telegram rate limit hit — waiting …" notice
(`internal/tg/floodwait.go`, `notifyFloodWait`) writes to `os.Stderr`. In the
TUI's alt-screen mode this corrupts the rendered UI. This is **pre-existing** and
not addressed here. Follow-up option: route that notice into the TUI log channel
(or suppress the stderr notify when running under the TUI).

## Call sites changed

- `internal/actions/actions.go` — callback signature + call placement; `Action.Past`.
- `internal/actions/{delete,leave,mute,block,clear,report}.go` — set `Past`.
- `cmd/clean.go` — streaming stderr log callback.
- `internal/ui/confirm.go` — `progressMsg` payload, `startAction`, `runningView`.
- `internal/ui/model.go` — `runLog` field, `progressMsg` handling.
