# Live Per-Action Logging Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Stream a live, one-line-per-action log during bulk runs (CLI and TUI), showing each chat's status, name, type, and a running `[done/total]` counter, including dry-run previews.

**Architecture:** `actions.RunBulk` reports each `Outcome` to its callback *after* the item completes (instead of a dialog *before* it runs). A shared `actions.FormatOutcome` + `actions.StyleOutcome` render one log line identically on both surfaces. The `clean` CLI streams styled lines to stderr; the TUI accumulates outcomes into a scrolling log pane in `runningView`.

**Tech Stack:** Go, Cobra (CLI), Bubble Tea + Lip Gloss (TUI), gotd (Telegram).

**Spec:** `docs/superpowers/specs/2026-06-05-live-action-logging-design.md`

---

## File Structure

- `internal/actions/actions.go` — MODIFY: `RunBulk` callback signature + post-outcome call placement; add `Past` field to `Action`.
- `internal/actions/{delete,leave,mute,block,clear,report}.go` — MODIFY: set `Past`.
- `internal/actions/format.go` — CREATE: `FormatOutcome`, `StyleOutcome`, local `truncateName`.
- `internal/actions/format_test.go` — CREATE: formatter table tests.
- `internal/actions/actions_test.go` — MODIFY: add outcome-callback test.
- `cmd/clean.go` — MODIFY: streaming stderr log callback.
- `internal/ui/confirm.go` — MODIFY: `progressMsg` payload, `runLine` type, `startAction`, `runningView`.
- `internal/ui/model.go` — MODIFY: `runLog` field replaces `progName`; `progressMsg` handling.
- `internal/ui/model_test.go` — MODIFY: add `progressMsg` append test.

---

## Task 1: Add past-tense labels to `Action`

**Files:**
- Modify: `internal/actions/actions.go:35-40` (Action struct)
- Modify: `internal/actions/delete.go`, `leave.go`, `mute.go`, `block.go`, `clear.go`, `report.go`

- [ ] **Step 1: Add the `Past` field to the `Action` struct**

In `internal/actions/actions.go`, change the struct:

```go
// Action is a named destructive operation over a single dialog.
type Action struct {
	Name string // human label, e.g. "Delete"
	Verb string // lowercase verb for status strings, e.g. "delete"
	Past string // past-tense label for completed-action logs, e.g. "deleted"
	Run  func(ctx context.Context, api *tg.Client, d tgc.Dialog, opts Options) error
}
```

- [ ] **Step 2: Set `Past` in every action constructor**

Add the `Past` field to the returned `Action` literal in each file:

- `delete.go`: `Action{Name: "Delete", Verb: "delete", Past: "deleted", Run: ...}`
- `leave.go`: `Action{Name: "Leave", Verb: "leave", Past: "left", Run: ...}`
- `mute.go`: `Action{Name: "Mute", Verb: "mute", Past: "muted", Run: ...}`
- `block.go`: `Action{Name: "Block", Verb: "block", Past: "blocked", Run: ...}`
- `clear.go`: `Action{Name: "Clear", Verb: "clear", Past: "cleared", Run: ...}`
- `report.go`: `Action{Name: "Report", Verb: "report", Past: "reported", Run: ...}`

(Open each file and insert `Past: "<word>",` immediately after the `Verb:` field. Leave the `Run:` closure untouched.)

- [ ] **Step 3: Verify the package compiles**

Run: `go build ./internal/actions/`
Expected: no output (success).

- [ ] **Step 4: Commit**

```bash
git add internal/actions/
git commit -m "Add past-tense Past label to Action"
```

---

## Task 2: Make `RunBulk` report outcomes after each item

**Files:**
- Modify: `internal/actions/actions.go:57-87` (`RunBulk`)
- Modify: `internal/actions/actions_test.go` (add test)
- Modify: `cmd/clean.go:72-76` (call site, minimal)
- Modify: `internal/ui/confirm.go:62-64` (call site, minimal)

- [ ] **Step 1: Write the failing test**

Add to `internal/actions/actions_test.go`:

```go
func TestRunBulkReportsOutcomePerItem(t *testing.T) {
	act := Action{Name: "Test", Verb: "test", Past: "tested", Run: func(_ context.Context, _ *tg.Client, d tgc.Dialog, _ Options) error {
		if d.ID == 1 {
			return errors.New("boom")
		}
		return nil
	}}

	var got []Outcome
	var dones []int
	RunBulk(context.Background(), nil, act, dialogs(3), Options{}, func(done, total int, o Outcome) {
		got = append(got, o)
		dones = append(dones, done)
		if total != 3 {
			t.Fatalf("total=%d, want 3", total)
		}
	})

	if len(got) != 3 {
		t.Fatalf("callback fired %d times, want 3", len(got))
	}
	if dones[0] != 1 || dones[1] != 2 || dones[2] != 3 {
		t.Fatalf("done sequence = %v, want [1 2 3]", dones)
	}
	if got[0].Status != "ok" || got[1].Status != "failed" || got[2].Status != "ok" {
		t.Fatalf("statuses = %q/%q/%q", got[0].Status, got[1].Status, got[2].Status)
	}
}
```

- [ ] **Step 2: Run the test to verify it fails to compile**

Run: `go test ./internal/actions/ -run TestRunBulkReportsOutcomePerItem`
Expected: build failure — the current callback type is `func(done, total int, d tgc.Dialog)`, so passing `func(done, total int, o Outcome)` does not compile.

- [ ] **Step 3: Rewrite `RunBulk` with the new callback and post-outcome reporting**

Replace the whole `RunBulk` function in `internal/actions/actions.go` with:

```go
// RunBulk applies act to every dialog, reporting each Outcome to progress AFTER
// the item is processed and tallying results. FLOOD_WAIT errors pause and retry
// transparently; dry-run records intentions without touching the API.
func RunBulk(ctx context.Context, api *tg.Client, act Action, ds []tgc.Dialog, opts Options, progress func(done, total int, o Outcome)) Result {
	res := Result{}
	for i, d := range ds {
		var o Outcome
		switch {
		case opts.DryRun:
			o = Outcome{Dialog: d, Status: "would-" + act.Verb}
			res.OK++
		default:
			err := runWithRetry(ctx, api, act, d, opts)
			switch {
			case err == nil:
				o = Outcome{Dialog: d, Status: "ok"}
				res.OK++
			case errors.Is(err, ErrSkip):
				o = Outcome{Dialog: d, Status: "skipped", Err: err}
				res.Skipped++
			default:
				o = Outcome{Dialog: d, Status: "failed", Err: err}
				res.Failed++
			}
		}
		res.Outcomes = append(res.Outcomes, o)
		if progress != nil {
			progress(i+1, len(ds), o)
		}
	}
	return res
}
```

- [ ] **Step 4: Update the CLI call site so the package compiles (minimal — full styling comes in Task 4)**

In `cmd/clean.go`, replace the `RunBulk` call block (lines ~72-76):

```go
		result := actions.RunBulk(ctx, api, act, targets, actions.Options{DryRun: flagDryRun},
			func(done, total int, o tgc.Dialog) {
				fmt.Fprintf(os.Stderr, "\r%s %d/%d %-40s", act.Name, done, total, truncate(d.Name, 38))
			})
		fmt.Fprintln(os.Stderr)
```

with:

```go
		result := actions.RunBulk(ctx, api, act, targets, actions.Options{DryRun: flagDryRun},
			func(done, total int, o actions.Outcome) {
				fmt.Fprintf(os.Stderr, "\r%s %d/%d %-40s", act.Name, done, total, truncate(o.Dialog.Name, 38))
			})
		fmt.Fprintln(os.Stderr)
```

(Only the callback parameter and `d.Name` → `o.Dialog.Name` change here. The streaming rewrite happens in Task 4.)

- [ ] **Step 5: Update the TUI call site so the package compiles (minimal — full log comes in Task 5)**

In `internal/ui/confirm.go`, inside `startAction`, change the callback (lines ~62-64):

```go
		res := actions.RunBulk(m.ctx, m.api, act, targets, opts, func(done, total int, d tgc.Dialog) {
			ch <- progressMsg{done: done, total: total, name: d.Name}
		})
```

to:

```go
		res := actions.RunBulk(m.ctx, m.api, act, targets, opts, func(done, total int, o actions.Outcome) {
			ch <- progressMsg{done: done, total: total, name: o.Dialog.Name}
		})
```

- [ ] **Step 6: Run tests and build to verify green**

Run: `go test ./internal/actions/ && go build ./...`
Expected: tests PASS (including the new test and all existing ones — they pass `nil` for progress, which is assignable to the new type), build succeeds.

- [ ] **Step 7: Commit**

```bash
git add internal/actions/ cmd/clean.go internal/ui/confirm.go
git commit -m "Report each Outcome from RunBulk after the item completes"
```

---

## Task 3: Shared outcome formatter and styler

**Files:**
- Create: `internal/actions/format.go`
- Create: `internal/actions/format_test.go`

- [ ] **Step 1: Write the failing test**

Create `internal/actions/format_test.go`:

```go
package actions

import (
	"errors"
	"strings"
	"testing"

	tgc "tg-cleaner/internal/tg"
)

func TestFormatOutcome(t *testing.T) {
	act := Action{Name: "Delete", Verb: "delete", Past: "deleted"}
	d := tgc.Dialog{Name: "Foo Group", Type: tgc.Group}

	cases := []struct {
		name      string
		o         Outcome
		wantSym   string
		wantLabel string
		wantTail  string // substring that must appear (empty = none required)
	}{
		{"ok", Outcome{Dialog: d, Status: "ok"}, "✓", "deleted", ""},
		{"dry", Outcome{Dialog: d, Status: "would-delete"}, "~", "would delete", ""},
		{"failed", Outcome{Dialog: d, Status: "failed", Err: errors.New("PEER_FLOOD")}, "✗", "failed", "PEER_FLOOD"},
		{"skipped", Outcome{Dialog: d, Status: "skipped", Err: errors.New("not applicable")}, "–", "skipped", "not applicable"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			line := FormatOutcome(act, c.o, 2, 5)
			if !strings.HasPrefix(line, c.wantSym+" ") {
				t.Fatalf("line %q must start with symbol %q", line, c.wantSym)
			}
			if !strings.Contains(line, c.wantLabel) {
				t.Fatalf("line %q must contain label %q", line, c.wantLabel)
			}
			if !strings.Contains(line, "Foo Group") {
				t.Fatalf("line %q must contain the name", line)
			}
			if !strings.Contains(line, "(group)") {
				t.Fatalf("line %q must contain lowercased type", line)
			}
			if !strings.Contains(line, "[2/5]") {
				t.Fatalf("line %q must contain the counter", line)
			}
			if c.wantTail != "" && !strings.Contains(line, c.wantTail) {
				t.Fatalf("line %q must contain detail %q", line, c.wantTail)
			}
		})
	}
}
```

- [ ] **Step 2: Run the test to verify it fails**

Run: `go test ./internal/actions/ -run TestFormatOutcome`
Expected: build failure — `FormatOutcome` undefined.

- [ ] **Step 3: Implement the formatter and styler**

Create `internal/actions/format.go`:

```go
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
```

- [ ] **Step 4: Run the test to verify it passes**

Run: `go test ./internal/actions/ -run TestFormatOutcome -v`
Expected: PASS (all four subtests).

- [ ] **Step 5: Run the full actions suite and build**

Run: `go test ./internal/actions/ && go build ./...`
Expected: PASS, build succeeds.

- [ ] **Step 6: Commit**

```bash
git add internal/actions/format.go internal/actions/format_test.go
git commit -m "Add shared FormatOutcome/StyleOutcome for bulk-run logging"
```

---

## Task 4: CLI streaming log

**Files:**
- Modify: `cmd/clean.go` (imports + callback)

- [ ] **Step 1: Ensure `theme` is imported in `cmd/clean.go`**

The CLI no longer needs to style lines itself (it delegates to `actions.StyleOutcome`), so no new import is required. Confirm the existing import block already has `"tg-cleaner/internal/actions"`, `tgc "tg-cleaner/internal/tg"`, `"fmt"`, and `"os"` (it does). No change in this step if so.

- [ ] **Step 2: Replace the callback with the streaming log**

In `cmd/clean.go`, replace the `RunBulk` call block:

```go
		result := actions.RunBulk(ctx, api, act, targets, actions.Options{DryRun: flagDryRun},
			func(done, total int, o actions.Outcome) {
				fmt.Fprintf(os.Stderr, "\r%s %d/%d %-40s", act.Name, done, total, truncate(o.Dialog.Name, 38))
			})
		fmt.Fprintln(os.Stderr)
```

with:

```go
		result := actions.RunBulk(ctx, api, act, targets, actions.Options{DryRun: flagDryRun},
			func(done, total int, o actions.Outcome) {
				fmt.Fprintln(os.Stderr, actions.StyleOutcome(o, actions.FormatOutcome(act, o, done, total)))
			})
```

(The trailing `fmt.Fprintln(os.Stderr)` is removed — each outcome now prints its own newline-terminated line. `printSummary` already begins with a blank line.)

- [ ] **Step 3: Build to verify**

Run: `go build ./...`
Expected: success. If the compiler reports `truncate` is now unused in `cmd/clean.go`, leave it — `printSummary` still calls `truncate` (line ~122), so it remains used.

- [ ] **Step 4: Manual smoke check of formatting (no network)**

Run: `go vet ./cmd/`
Expected: no diagnostics. (A live run requires Telegram auth; the logic is covered by the formatter unit tests and the build.)

- [ ] **Step 5: Commit**

```bash
git add cmd/clean.go
git commit -m "Stream one styled log line per action in clean CLI"
```

---

## Task 5: TUI scrolling log pane

**Files:**
- Modify: `internal/ui/confirm.go` (`progressMsg`, `runLine`, `startAction`, `runningView`)
- Modify: `internal/ui/model.go` (`runLog` field, `progressMsg` handling)
- Modify: `internal/ui/model_test.go` (append test)

- [ ] **Step 1: Write the failing test**

Add to `internal/ui/model_test.go`:

```go
func TestProgressMsgAppendsRunLog(t *testing.T) {
	m := &Model{progCh: make(chan progressMsg, 1)}
	o := actions.Outcome{Dialog: tgc.Dialog{Name: "Foo", Type: tgc.Group}, Status: "ok"}

	m.Update(progressMsg{done: 1, total: 3, outcome: o})

	if len(m.runLog) != 1 {
		t.Fatalf("runLog len = %d, want 1", len(m.runLog))
	}
	if m.runLog[0].done != 1 || m.runLog[0].total != 3 {
		t.Fatalf("runLine done/total = %d/%d, want 1/3", m.runLog[0].done, m.runLog[0].total)
	}
	if m.progDone != 1 || m.progTotal != 3 {
		t.Fatalf("progDone/progTotal = %d/%d, want 1/3", m.progDone, m.progTotal)
	}
}
```

Ensure `model_test.go`'s imports include `"tg-cleaner/internal/actions"` and `tgc "tg-cleaner/internal/tg"` (add any that are missing).

- [ ] **Step 2: Run the test to verify it fails**

Run: `go test ./internal/ui/ -run TestProgressMsgAppendsRunLog`
Expected: build failure — `progressMsg` has no `outcome` field and `Model` has no `runLog`.

- [ ] **Step 3: Update `progressMsg` and add the `runLine` type**

In `internal/ui/confirm.go`, replace the `progressMsg` struct:

```go
// progressMsg streams a bulk run's progress into the Bubble Tea loop. A message
// with finished=true carries the final Result; otherwise it carries one
// completed Outcome plus the running counter.
type progressMsg struct {
	done, total int
	outcome     actions.Outcome
	finished    bool
	result      actions.Result
}

// runLine is one rendered entry in the running log pane.
type runLine struct {
	o           actions.Outcome
	done, total int
}
```

- [ ] **Step 4: Replace `progName` with `runLog` in the model**

In `internal/ui/model.go`, in the `Model` struct, replace these fields:

```go
	progDone, progTotal int
	progName            string
	progCh              chan progressMsg
```

with:

```go
	progDone, progTotal int
	runLog              []runLine
	progCh              chan progressMsg
```

- [ ] **Step 5: Update the `progressMsg` handler in `model.go`**

In `internal/ui/model.go`, replace the `case progressMsg:` block:

```go
	case progressMsg:
		if msg.finished {
			m.result = &msg.result
			m.applyResult(msg.result)
			m.mode = modeSummary
			return m, nil
		}
		m.progDone, m.progTotal, m.progName = msg.done, msg.total, msg.name
		return m, waitForProgress(m.progCh)
```

with:

```go
	case progressMsg:
		if msg.finished {
			m.result = &msg.result
			m.applyResult(msg.result)
			m.mode = modeSummary
			return m, nil
		}
		m.progDone, m.progTotal = msg.done, msg.total
		m.runLog = append(m.runLog, runLine{o: msg.outcome, done: msg.done, total: msg.total})
		return m, waitForProgress(m.progCh)
```

- [ ] **Step 6: Reset the log and send outcomes in `startAction`**

In `internal/ui/confirm.go`, update `startAction`. Replace:

```go
	m.mode = modeRunning
	m.progDone, m.progTotal, m.progName = 0, len(targets), ""

	go func() {
		res := actions.RunBulk(m.ctx, m.api, act, targets, opts, func(done, total int, o actions.Outcome) {
			ch <- progressMsg{done: done, total: total, name: o.Dialog.Name}
		})
		ch <- progressMsg{finished: true, result: res}
		close(ch)
	}()
```

with:

```go
	m.mode = modeRunning
	m.progDone, m.progTotal = 0, len(targets)
	m.runLog = nil

	go func() {
		res := actions.RunBulk(m.ctx, m.api, act, targets, opts, func(done, total int, o actions.Outcome) {
			ch <- progressMsg{done: done, total: total, outcome: o}
		})
		ch <- progressMsg{finished: true, result: res}
		close(ch)
	}()
```

- [ ] **Step 7: Render the scrolling log in `runningView`**

In `internal/ui/confirm.go`, replace `runningView`:

```go
func (m *Model) runningView() string {
	bar := progressBar(m.progDone, m.progTotal, 30)
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n\n%s %d / %d\n",
		theme.Highlight.Render(m.pending.Name+"…"), bar, m.progDone, m.progTotal)

	// Scrolling tail: show the most recent log lines that fit the window.
	maxLines := m.height - 8
	if maxLines < 1 {
		maxLines = 1
	}
	start := 0
	if len(m.runLog) > maxLines {
		start = len(m.runLog) - maxLines
	}
	for _, e := range m.runLog[start:] {
		line := actions.FormatOutcome(m.pending, e.o, e.done, e.total)
		fmt.Fprintf(&b, "\n%s", actions.StyleOutcome(e.o, line))
	}

	return theme.Border.Width(min(m.width-4, 70)).Render(b.String())
}
```

- [ ] **Step 8: Run the test to verify it passes**

Run: `go test ./internal/ui/ -run TestProgressMsgAppendsRunLog -v`
Expected: PASS.

- [ ] **Step 9: Run the full UI suite and the whole build/test**

Run: `go build ./... && go test ./...`
Expected: build succeeds; all tests PASS. Note: do **not** remove `oneLine` — although this view no longer calls it, `oneLine` is still used by `internal/ui/detail.go` and `internal/ui/list.go`. Leave it in place.

- [ ] **Step 10: Commit**

```bash
git add internal/ui/
git commit -m "Show scrolling per-action log in TUI running view"
```

---

## Task 6: Final verification

- [ ] **Step 1: Full build and test sweep**

Run: `go build ./... && go test ./... && go vet ./...`
Expected: all green, no vet diagnostics.

- [ ] **Step 2: Confirm no stale references remain**

Run: `grep -rn "progName\|\.name\b" internal/ui/confirm.go internal/ui/model.go`
Expected: no `progName` references; any `.name` hits are unrelated (e.g. none from `progressMsg`).

- [ ] **Step 3: Commit any cleanup**

```bash
git add -A
git commit -m "Clean up after live action logging" || echo "nothing to commit"
```

---

## Self-Review notes (addressed)

- **Spec coverage:** outcome callback (Task 2) ✓; `Past` labels (Task 1) ✓; shared formatter (Task 3) ✓; CLI stderr streaming (Task 4) ✓; TUI scrolling pane (Task 5) ✓; dry-run preview lines — handled by the `"would-<verb>"` branch in `FormatOutcome` and the unchanged dry-run path in `RunBulk` ✓.
- **Deviation from spec (intentional, DRY):** the spec said each surface styles its own line; the plan centralizes styling in `actions.StyleOutcome` so the two surfaces cannot drift. Plain text stays in `FormatOutcome` for testability. `actions` importing `theme` introduces no cycle (`theme` only depends on lipgloss).
- **Type consistency:** `FormatOutcome(act Action, o Outcome, done, total int)` and `StyleOutcome(o Outcome, line string)` are used with these exact signatures in Tasks 4 and 5; `progressMsg{done,total,outcome}` and `runLine{o,done,total}` match between `confirm.go` and `model.go`.
- **Known limitation (out of scope):** FLOOD_WAIT's stderr notice vs. TUI alt-screen — documented in the spec, not addressed here.
