# Menu Redesign + Deleted-Account Cleanup Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add a top-level menu hub, persistent ASCII branding, and a one-shot "clean all deleted accounts" flow (plus a reusable `--deleted` filter) to tg-cleaner.

**Architecture:** Extend the `tgc.Dialog` model with a `Deleted` flag and a `--deleted` filter token (works in TUI/`list`/`clean` for free). Add new Bubble Tea modes (`modeMenu`, `modeLoadingAll`, `modeStats`, `modeSettings`) so the TUI opens on a menu hub; menu actions reuse the already-loaded dialog slice, draining remaining pages with a progress view only when a full set is required. A static `theme.BannerArt` renders inside the alt-screen and a `theme.CompactBar` one-liner is pinned on every non-hub screen.

**Tech Stack:** Go 1.25, gotd/td (MTProto), charmbracelet/bubbletea + lipgloss, pterm, spf13/cobra.

**Branch:** `feature/menu-redesign-deleted-accounts` (already checked out; spec committed there).

---

## File Structure

**Modify:**
- `internal/tg/dialogs.go` — add `Deleted` field + map it from `tg.User.Deleted`.
- `internal/tg/dialogs_test.go` — test deleted mapping.
- `internal/tg/filter.go` — `Deleted` predicate + `--deleted` token.
- `internal/tg/filter_test.go` — parse/match tests.
- `cmd/root.go` — `buildFilterString` accepts extra tokens.
- `cmd/clean.go` — `--deleted` flag.
- `cmd/list.go` — `--deleted` flag.
- `cmd/clean_test.go` — `buildFilterString` test.
- `internal/ui/model.go` — new modes/fields, View routing, brand bar, rows().
- `internal/ui/confirm.go` — cancel returns to `returnMode`; pass `Revoke`.
- `README.md` — document the menu, `--deleted`, settings.

**Create:**
- `internal/theme/header.go` — `BannerArt` + `CompactBar`.
- `internal/theme/header_test.go` — `CompactBar` test.
- `internal/ui/menu.go` — menu state, intents, dispatch.
- `internal/ui/menu_test.go` — navigation + intent tests.
- `internal/ui/stats.go` — in-TUI stats screen.
- `internal/ui/settings.go` — in-TUI settings screen.

---

## Task 1: Surface the deleted-account flag on Dialog

**Files:**
- Modify: `internal/tg/dialogs.go` (struct + `buildDialog`)
- Test: `internal/tg/dialogs_test.go`

- [ ] **Step 1: Write the failing test**

Add to `internal/tg/dialogs_test.go`:

```go
func TestBuildDialogFlagsDeletedAccount(t *testing.T) {
	users := map[int64]*tg.User{7: {ID: 7, Deleted: true}}
	d := &tg.Dialog{Peer: &tg.PeerUser{UserID: 7}}

	got := buildDialog(d, users, nil, nil, 1, 0)

	if !got.Deleted {
		t.Fatalf("Deleted = false, want true for a deleted account")
	}
	if got.Name != "Deleted Account" {
		t.Errorf("Name = %q, want %q", got.Name, "Deleted Account")
	}
	if got.Type != DM {
		t.Errorf("Type = %v, want DM", got.Type)
	}
}

func TestBuildDialogLiveUserNotDeleted(t *testing.T) {
	users := map[int64]*tg.User{8: {ID: 8, FirstName: "Ada"}}
	d := &tg.Dialog{Peer: &tg.PeerUser{UserID: 8}}

	got := buildDialog(d, users, nil, nil, 1, 0)

	if got.Deleted {
		t.Fatalf("Deleted = true, want false for a live user")
	}
	if got.Name != "Ada" {
		t.Errorf("Name = %q, want %q", got.Name, "Ada")
	}
}
```

- [ ] **Step 2: Run the test to verify it fails**

Run: `go test ./internal/tg/ -run TestBuildDialog -v`
Expected: FAIL — `got.Deleted` undefined (the `Deleted` field does not exist yet).

- [ ] **Step 3: Add the `Deleted` field to the struct**

In `internal/tg/dialogs.go`, in the `Dialog` struct, add the field after `Muted`:

```go
	Muted       bool
	Deleted     bool // user account has been deleted ("Deleted Account")
	IsService   bool // last message is a service/system message
```

- [ ] **Step 4: Map it in `buildDialog`**

In `internal/tg/dialogs.go`, inside `buildDialog`, the `*tg.PeerUser` case has an `if u := users[p.UserID]; u != nil {` block ending with a `switch`. Immediately after that inner `switch` closes (still inside the `if u != nil` block), add:

```go
			res.Deleted = u.Deleted
			if u.Deleted {
				res.Name = "Deleted Account"
			}
```

For reference, the block becomes:

```go
		if u := users[p.UserID]; u != nil {
			res.Name = userName(u)
			res.Username, _ = u.GetUsername()
			switch {
			case u.ID == selfID || u.Self:
				res.Type = Saved
				res.Name = "Saved Messages"
			case u.Bot:
				res.Type = Bot
			default:
				res.Type = DM
			}
			res.Deleted = u.Deleted
			if u.Deleted {
				res.Name = "Deleted Account"
			}
		} else {
```

- [ ] **Step 5: Run the test to verify it passes**

Run: `go test ./internal/tg/ -run TestBuildDialog -v`
Expected: PASS (both new tests).

- [ ] **Step 6: Commit**

```bash
git add internal/tg/dialogs.go internal/tg/dialogs_test.go
git commit -m "Surface deleted-account flag on Dialog"
```

---

## Task 2: Add the `--deleted` filter token and predicate

**Files:**
- Modify: `internal/tg/filter.go`
- Test: `internal/tg/filter_test.go`

- [ ] **Step 1: Write the failing test**

Add to `internal/tg/filter_test.go`:

```go
func TestParseFilterDeleted(t *testing.T) {
	f := ParseFilter("--deleted")
	if !f.Deleted {
		t.Fatalf("ParseFilter(--deleted).Deleted = false, want true")
	}
}

func TestMatchesDeleted(t *testing.T) {
	f := Filter{Deleted: true}
	if !f.Matches(Dialog{Deleted: true}) {
		t.Errorf("deleted filter should match a deleted dialog")
	}
	if f.Matches(Dialog{Deleted: false}) {
		t.Errorf("deleted filter should not match a live dialog")
	}
}
```

- [ ] **Step 2: Run the test to verify it fails**

Run: `go test ./internal/tg/ -run "Deleted$" -v`
Expected: FAIL — `f.Deleted` undefined.

- [ ] **Step 3: Add the field, token, and predicate**

In `internal/tg/filter.go`:

Add the field to the `Filter` struct (after `Empty`):

```go
	Empty   bool        // only chats with no messages exchanged
	Deleted bool        // only deleted-account DMs
```

Add the token case in `ParseFilter`'s `switch` (after the `--empty` case):

```go
		case tok == "--empty":
			f.Empty = true
		case tok == "--deleted":
			f.Deleted = true
```

Add the predicate in `Matches` (after the `Empty` check, before the `Name` check):

```go
	if f.Empty && !d.Empty {
		return false
	}
	if f.Deleted && !d.Deleted {
		return false
	}
```

- [ ] **Step 4: Run the test to verify it passes**

Run: `go test ./internal/tg/ -run "Deleted$" -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/tg/filter.go internal/tg/filter_test.go
git commit -m "Add --deleted filter token and predicate"
```

---

## Task 3: Add `--deleted` convenience flag to clean and list

**Files:**
- Modify: `cmd/root.go` (`buildFilterString` signature)
- Modify: `cmd/clean.go`, `cmd/list.go`
- Test: `cmd/clean_test.go`

- [ ] **Step 1: Write the failing test**

Add to `cmd/clean_test.go`:

```go
func TestBuildFilterStringAppendsExtras(t *testing.T) {
	got := buildFilterString("dm", "name", "--deleted")
	want := "--type=dm name --deleted"
	if got != want {
		t.Fatalf("buildFilterString = %q, want %q", got, want)
	}
}

func TestBuildFilterStringSkipsEmptyExtras(t *testing.T) {
	got := buildFilterString("", "", "")
	if got != "" {
		t.Fatalf("buildFilterString = %q, want empty", got)
	}
}
```

- [ ] **Step 2: Run the test to verify it fails**

Run: `go test ./cmd/ -run TestBuildFilterString -v`
Expected: FAIL — too many arguments to `buildFilterString`.

- [ ] **Step 3: Make `buildFilterString` variadic**

In `cmd/root.go`, replace the `buildFilterString` function with:

```go
// buildFilterString combines the --type and --filter flags (plus any extra
// tokens such as --deleted) into a single filter expression understood by
// tgc.ParseFilter. Empty parts are skipped.
func buildFilterString(typeFlag, filterFlag string, extra ...string) string {
	var parts []string
	if typeFlag != "" {
		parts = append(parts, "--type="+typeFlag)
	}
	if filterFlag != "" {
		parts = append(parts, filterFlag)
	}
	for _, e := range extra {
		if e != "" {
			parts = append(parts, e)
		}
	}
	return strings.Join(parts, " ")
}
```

- [ ] **Step 4: Run the test to verify it passes**

Run: `go test ./cmd/ -run TestBuildFilterString -v`
Expected: PASS.

- [ ] **Step 5: Wire the `--deleted` flag into clean**

In `cmd/clean.go`:

Add to the `var (...)` block:

```go
var (
	cleanType    string
	cleanFilter  string
	cleanAction  string
	cleanDeleted bool
)
```

In `RunE`, replace the `filter :=` line:

```go
		deleted := ""
		if cleanDeleted {
			deleted = "--deleted"
		}
		filter := tgc.ParseFilter(buildFilterString(cleanType, cleanFilter, deleted))
```

In `init()`, register the flag (before `rootCmd.AddCommand(cleanCmd)`):

```go
	cleanCmd.Flags().BoolVar(&cleanDeleted, "deleted", false, "only deleted-account DMs (shortcut for --filter=\"--deleted\")")
```

- [ ] **Step 6: Wire the `--deleted` flag into list**

In `cmd/list.go`:

Add to the `var (...)` block:

```go
var (
	listType    string
	listFilter  string
	listDeleted bool
)
```

In `RunE`, replace the `loadDialogs` call:

```go
		deleted := ""
		if listDeleted {
			deleted = "--deleted"
		}
		dialogs, err := loadDialogs(ctx, buildFilterString(listType, listFilter, deleted))
```

In `init()`, before `rootCmd.AddCommand(listCmd)`:

```go
	listCmd.Flags().BoolVar(&listDeleted, "deleted", false, "only deleted-account DMs")
```

- [ ] **Step 7: Verify the package builds and tests pass**

Run: `go build ./... && go test ./cmd/ -v`
Expected: build succeeds; all `cmd` tests PASS.

- [ ] **Step 8: Commit**

```bash
git add cmd/root.go cmd/clean.go cmd/list.go cmd/clean_test.go
git commit -m "Add --deleted convenience flag to clean and list"
```

---

## Task 4: Theme — static banner art + compact header bar

**Files:**
- Create: `internal/theme/header.go`
- Test: `internal/theme/header_test.go`

- [ ] **Step 1: Write the failing test**

Create `internal/theme/header_test.go`:

```go
package theme

import (
	"strings"
	"testing"
)

func TestCompactBarContainsBrandAndStats(t *testing.T) {
	out := CompactBar("loaded: 312")
	if !strings.Contains(out, "XLAB CLEANER") {
		t.Errorf("CompactBar missing brand: %q", out)
	}
	if !strings.Contains(out, "loaded: 312") {
		t.Errorf("CompactBar missing stats: %q", out)
	}
}

func TestCompactBarEmptyStats(t *testing.T) {
	out := CompactBar("")
	if !strings.Contains(out, "XLAB CLEANER") {
		t.Errorf("CompactBar missing brand: %q", out)
	}
}

func TestBannerArtNotEmpty(t *testing.T) {
	if strings.TrimSpace(BannerArt) == "" {
		t.Fatal("BannerArt must not be empty")
	}
}
```

- [ ] **Step 2: Run the test to verify it fails**

Run: `go test ./internal/theme/ -v`
Expected: FAIL — `CompactBar` / `BannerArt` undefined.

- [ ] **Step 3: Create the header file**

Create `internal/theme/header.go`:

```go
package theme

// BannerArt is the static XLAB CLEANER wordmark rendered inside the TUI's
// alt-screen (the pterm BigText banner cannot be used there, as the alt-screen
// clears it). Style it with the Banner style at render time.
const BannerArt = "" +
	"██╗  ██╗██╗      █████╗ ██████╗\n" +
	"╚██╗██╔╝██║     ██╔══██╗██╔══██╗\n" +
	" ╚███╔╝ ██║     ███████║██████╔╝\n" +
	" ██╔██╗ ██║     ██╔══██║██╔══██╗\n" +
	"██╔╝ ██╗███████╗██║  ██║██████╔╝\n" +
	"╚═╝  ╚═╝╚══════╝╚═╝  ╚═╝╚═════╝\n" +
	"        C  L  E  A  N  E  R"

// CompactBar renders the slim one-line branded header pinned to the top of
// every non-hub TUI screen. stats is an optional right-hand status fragment
// (e.g. "loaded: 312  ·  DRY-RUN").
func CompactBar(stats string) string {
	brand := Highlight.Render("▒▓█ XLAB CLEANER █▓▒")
	if stats == "" {
		return brand
	}
	return brand + Dim.Render("  ·  "+stats)
}
```

- [ ] **Step 4: Run the test to verify it passes**

Run: `go test ./internal/theme/ -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/theme/header.go internal/theme/header_test.go
git commit -m "Add static banner art and compact header bar to theme"
```

---

## Task 5: Model — new modes, fields, brand bar, and View routing

**Files:**
- Modify: `internal/ui/model.go`

This task adds the new modes/fields and wiring but not yet the menu/stats/settings views (those are stubbed via files in later tasks). To keep the build green, Task 5 and Task 6 are committed together — do Task 6 immediately after, then build and commit once at the end of Task 6.

- [ ] **Step 1: Replace the mode constants**

In `internal/ui/model.go`, replace the `const (...)` mode block with:

```go
const (
	modeMenu mode = iota
	modeList
	modeFilter
	modeDetail
	modeConfirm
	modeRunning
	modeSummary
	modeLoadingAll
	modeStats
	modeSettings
)
```

- [ ] **Step 2: Add fields to the Model struct**

In the `Model` struct, after the `dryRun bool` line, add:

```go
	dryRun   bool
	revoke   bool // delete-for-everyone, toggled in Settings

	menuCursor    int
	pendingIntent intent // set while modeLoadingAll drains pages
	returnMode    mode   // where summary/confirm-cancel returns to
```

- [ ] **Step 3: Start the TUI on the menu**

In `Run`, change the `Model` literal's `mode` field:

```go
		mode:        modeMenu,
```

- [ ] **Step 4: Add the brand-bar helper and update rows()**

In `internal/ui/model.go`, replace `rows()` with (accounts for the extra brand-bar line):

```go
func (m *Model) rows() int {
	r := m.height - 5 // brand bar (1) + header (2) + status (1) + margin (1)
	if r < 1 {
		return 1
	}
	return r
}
```

Add a new helper (place it right after `rows()`):

```go
// brandBar renders the slim branded header shown on every non-hub screen.
func (m *Model) brandBar() string {
	loaded := fmt.Sprintf("%d", len(m.dialogs))
	if m.loading {
		loaded += "+…"
	} else if m.allLoaded {
		loaded += " (all)"
	}
	stats := "loaded: " + loaded
	if m.dryRun {
		stats += "  ·  DRY-RUN"
	}
	return theme.CompactBar(stats)
}
```

Add the theme import at the top of `model.go` (in the import block):

```go
	"tg-cleaner/internal/theme"
```

- [ ] **Step 5: Route new modes in Update's KeyMsg switch**

In `Update`, replace the `case tea.KeyMsg:` mode switch with:

```go
	case tea.KeyMsg:
		switch m.mode {
		case modeMenu:
			return m.updateMenu(msg)
		case modeFilter:
			return m.updateFilter(msg)
		case modeConfirm:
			return m.updateConfirm(msg)
		case modeDetail:
			return m.updateDetail(msg)
		case modeRunning:
			return m, nil // ignore input during a run
		case modeLoadingAll:
			return m, nil // ignore input while draining pages
		case modeStats:
			return m.updateStats(msg)
		case modeSettings:
			return m.updateSettings(msg)
		case modeSummary:
			m.mode = m.returnMode
			m.result = nil
			return m, m.maybeLoadMore()
		default:
			return m.updateList(msg)
		}
	}
```

- [ ] **Step 6: Drain pages in the pageMsg handler**

In `Update`, replace the `case pageMsg:` block with:

```go
	case pageMsg:
		m.loading = false
		if msg.err != nil {
			m.err = msg.err
			m.status = "load error: " + msg.err.Error()
			return m, nil
		}
		if len(msg.dialogs) > 0 {
			m.dialogs = append(m.dialogs, msg.dialogs...)
			m.recomputeView()
		}
		m.allLoaded = msg.done
		if m.mode == modeLoadingAll {
			if m.allLoaded {
				return m.runIntent(m.pendingIntent)
			}
			m.loading = true
			return m, m.loadNextCmd()
		}
		return m, m.maybeLoadMore()
```

- [ ] **Step 7: Route new modes in View**

Replace `View()` with:

```go
func (m *Model) View() string {
	if m.width == 0 {
		return "loading…"
	}
	if m.mode == modeMenu {
		return m.menuView()
	}
	var body string
	switch m.mode {
	case modeFilter:
		body = m.listView()
	case modeDetail:
		body = m.detailView()
	case modeConfirm:
		body = m.confirmView()
	case modeRunning:
		body = m.runningView()
	case modeSummary:
		body = m.summaryView()
	case modeLoadingAll:
		body = m.loadingAllView()
	case modeStats:
		body = m.statsView()
	case modeSettings:
		body = m.settingsView()
	default:
		body = m.listView()
	}
	return m.brandBar() + "\n" + body
}
```

- [ ] **Step 8: Set returnMode on list-originated actions and make Esc go back to the menu**

In `confirmAction`, set the return target. Replace the body of `confirmAction` with:

```go
func (m *Model) confirmAction(a actions.Action) (tea.Model, tea.Cmd) {
	targets := m.actionTargets()
	if len(targets) == 0 {
		m.status = "nothing to act on"
		return m, nil
	}
	m.pending = a
	m.pendingTargets = targets
	m.returnMode = modeList
	m.mode = modeConfirm
	return m, nil
}
```

In `updateList`, replace the `case "esc":` line with:

```go
	case "esc":
		if len(m.selected) > 0 {
			m.selected = make(map[int64]bool)
			m.status = "selection cleared"
		} else {
			m.mode = modeMenu
			m.status = ""
		}
```

> Note: `menuView`, `loadingAllView`, `updateMenu`, `runIntent`, `statsView`, `updateStats`, `settingsView`, `updateSettings`, and the `intent` type are added in Tasks 6–7. Do not build until Task 6 Step 4.

---

## Task 6: Menu screen — state, intents, dispatch

**Files:**
- Create: `internal/ui/menu.go`
- Test: `internal/ui/menu_test.go`

- [ ] **Step 1: Create the menu file**

Create `internal/ui/menu.go`:

```go
package ui

import (
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"tg-cleaner/internal/actions"
	tgc "tg-cleaner/internal/tg"
	"tg-cleaner/internal/theme"
)

// intent is a deferred menu action that needs the full dialog set loaded first.
type intent int

const (
	intentNone intent = iota
	intentCleanDeleted
	intentStats
	intentExport
)

type menuItem struct {
	label string
	run   func(m *Model) (tea.Model, tea.Cmd)
}

// menuEntries is the hub's ordered list. Defined as a function so each call
// gets fresh closures bound to the live Model passed in by run.
func menuEntries() []menuItem {
	return []menuItem{
		{"Clean Deleted Accounts", func(m *Model) (tea.Model, tea.Cmd) { return m.ensureLoadedThen(intentCleanDeleted) }},
		{"Browse / Filter Chats", func(m *Model) (tea.Model, tea.Cmd) { m.mode = modeList; return m, m.maybeLoadMore() }},
		{"Stats", func(m *Model) (tea.Model, tea.Cmd) { return m.ensureLoadedThen(intentStats) }},
		{"Export all", func(m *Model) (tea.Model, tea.Cmd) { return m.ensureLoadedThen(intentExport) }},
		{"Settings", func(m *Model) (tea.Model, tea.Cmd) { m.mode = modeSettings; return m, nil }},
		{"Quit", func(m *Model) (tea.Model, tea.Cmd) { return m, tea.Quit }},
	}
}

func (m *Model) updateMenu(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	items := menuEntries()
	switch msg.String() {
	case "q", "ctrl+c", "esc":
		return m, tea.Quit
	case "up", "k":
		if m.menuCursor > 0 {
			m.menuCursor--
		}
	case "down", "j":
		if m.menuCursor < len(items)-1 {
			m.menuCursor++
		}
	case "home", "g":
		m.menuCursor = 0
	case "end", "G":
		m.menuCursor = len(items) - 1
	case "enter", " ":
		m.status = ""
		return items[m.menuCursor].run(m)
	}
	return m, nil
}

// ensureLoadedThen runs intent i now if every page is loaded, otherwise switches
// to modeLoadingAll and drains the remaining pages first (handled in pageMsg).
func (m *Model) ensureLoadedThen(i intent) (tea.Model, tea.Cmd) {
	if m.allLoaded {
		return m.runIntent(i)
	}
	m.pendingIntent = i
	m.mode = modeLoadingAll
	if !m.loading {
		m.loading = true
		return m, m.loadNextCmd()
	}
	return m, nil
}

// runIntent executes a menu intent against the fully-loaded dialog set.
func (m *Model) runIntent(i intent) (tea.Model, tea.Cmd) {
	m.pendingIntent = intentNone
	switch i {
	case intentCleanDeleted:
		var targets []tgc.Dialog
		for _, d := range m.dialogs {
			if d.Deleted {
				targets = append(targets, d)
			}
		}
		if len(targets) == 0 {
			m.mode = modeMenu
			m.status = "no deleted accounts found"
			return m, nil
		}
		m.pending = actions.Delete()
		m.pendingTargets = targets
		m.returnMode = modeMenu
		m.mode = modeConfirm
		return m, nil
	case intentStats:
		m.mode = modeStats
		return m, nil
	case intentExport:
		m.exportAll()
		m.mode = modeMenu
		return m, nil
	}
	m.mode = modeMenu
	return m, nil
}

// exportAll writes every loaded dialog to the export file.
func (m *Model) exportAll() {
	out, err := actions.ExportDialogs(m.dialogs, "json")
	if err != nil {
		m.status = "export failed: " + err.Error()
		return
	}
	path := "tg-cleaner-export.json"
	if err := os.WriteFile(path, []byte(out), 0o644); err != nil {
		m.status = "export failed: " + err.Error()
		return
	}
	m.status = fmt.Sprintf("exported %d dialogs → %s", len(m.dialogs), path)
}

func (m *Model) menuView() string {
	var b strings.Builder
	b.WriteString(theme.Banner.Render(theme.BannerArt))
	b.WriteString("\n\n")
	for i, it := range menuEntries() {
		if i == m.menuCursor {
			fmt.Fprintf(&b, "%s%s\n", theme.Highlight.Render(" ▸ "), theme.Highlight.Render(it.label))
		} else {
			fmt.Fprintf(&b, "   %s\n", theme.Dim.Render(it.label))
		}
	}
	b.WriteString("\n")
	hint := "↑↓ move · enter select · q quit"
	if m.status != "" {
		hint = m.status + "  ·  " + hint
	}
	b.WriteString(theme.StatusBar.Render(hint))
	return b.String()
}

func (m *Model) loadingAllView() string {
	return theme.Dim.Render(fmt.Sprintf("\n  loading all dialogs… (%d so far)", len(m.dialogs)))
}
```

- [ ] **Step 2: Write the menu tests**

Create `internal/ui/menu_test.go`:

```go
package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func key(s string) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
}

func TestMenuNavigationClamps(t *testing.T) {
	m := &Model{mode: modeMenu}
	// Up at the top stays at 0.
	m.updateMenu(key("k"))
	if m.menuCursor != 0 {
		t.Fatalf("cursor = %d, want 0", m.menuCursor)
	}
	// Down advances.
	m.updateMenu(key("j"))
	if m.menuCursor != 1 {
		t.Fatalf("cursor = %d, want 1", m.menuCursor)
	}
	// End jumps to the last item; further down stays clamped.
	last := len(menuEntries()) - 1
	m.updateMenu(tea.KeyMsg{Type: tea.KeyEnd})
	m.updateMenu(key("j"))
	if m.menuCursor != last {
		t.Fatalf("cursor = %d, want %d", m.menuCursor, last)
	}
}

func TestCleanDeletedNoneFound(t *testing.T) {
	m := &Model{
		mode:      modeMenu,
		allLoaded: true,
		dialogs:   []tgc.Dialog{{ID: 1}, {ID: 2}},
	}
	m.ensureLoadedThen(intentCleanDeleted)
	if m.mode != modeMenu {
		t.Fatalf("mode = %v, want modeMenu", m.mode)
	}
	if !strings.Contains(m.status, "no deleted") {
		t.Fatalf("status = %q, want a 'no deleted' message", m.status)
	}
}

func TestCleanDeletedFoundEntersConfirm(t *testing.T) {
	m := &Model{
		mode:      modeMenu,
		allLoaded: true,
		dialogs:   []tgc.Dialog{{ID: 1}, {ID: 2, Deleted: true}, {ID: 3, Deleted: true}},
	}
	m.ensureLoadedThen(intentCleanDeleted)
	if m.mode != modeConfirm {
		t.Fatalf("mode = %v, want modeConfirm", m.mode)
	}
	if len(m.pendingTargets) != 2 {
		t.Fatalf("targets = %d, want 2 deleted accounts", len(m.pendingTargets))
	}
	if m.pending.Verb != "delete" {
		t.Fatalf("pending verb = %q, want delete", m.pending.Verb)
	}
	if m.returnMode != modeMenu {
		t.Fatalf("returnMode = %v, want modeMenu", m.returnMode)
	}
}
```

Add the `tgc` import to `menu_test.go` (the literal uses `tgc.Dialog`):

```go
import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	tgc "tg-cleaner/internal/tg"
)
```

- [ ] **Step 3: (Stub note)** Do not run yet — `statsView`/`updateStats`/`settingsView`/`updateSettings` referenced by Task 5 routing are added in Task 7. Proceed to Task 7, then build.

- [ ] **Step 4: After Task 7 is in place, build and test**

Run: `go build ./... && go test ./internal/ui/ -v`
Expected: build succeeds; menu tests PASS.

- [ ] **Step 5: Commit (Tasks 5–7 together)**

```bash
git add internal/ui/model.go internal/ui/menu.go internal/ui/menu_test.go \
        internal/ui/stats.go internal/ui/settings.go \
        internal/ui/stats_test.go internal/ui/settings_test.go \
        internal/ui/confirm.go internal/ui/detail.go
git commit -m "Add menu hub, stats and settings screens to the TUI"
```

---

## Task 7: Stats and Settings screens

**Files:**
- Create: `internal/ui/stats.go`, `internal/ui/settings.go`
- Test: `internal/ui/stats_test.go`, `internal/ui/settings_test.go`
- Modify: `internal/ui/confirm.go` (cancel → returnMode; pass Revoke)

- [ ] **Step 1: Create the stats screen**

Create `internal/ui/stats.go`:

```go
package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	tgc "tg-cleaner/internal/tg"
	"tg-cleaner/internal/theme"
)

func (m *Model) updateStats(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "esc", "enter":
		m.mode = modeMenu
	}
	return m, nil
}

func (m *Model) statsView() string {
	var dms, groups, channels, bots, saved, muted, unread, deleted int
	for _, d := range m.dialogs {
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
		if d.Deleted {
			deleted++
		}
	}

	var b strings.Builder
	fmt.Fprintf(&b, "%s\n\n", theme.Highlight.Render("Stats"))
	fmt.Fprintf(&b, "  Total            : %d\n", len(m.dialogs))
	fmt.Fprintf(&b, "  DMs              : %d\n", dms)
	fmt.Fprintf(&b, "  Groups           : %d\n", groups)
	fmt.Fprintf(&b, "  Channels         : %d\n", channels)
	fmt.Fprintf(&b, "  Bots             : %d\n", bots)
	fmt.Fprintf(&b, "  Saved            : %d\n", saved)
	fmt.Fprintf(&b, "  Muted            : %d\n", muted)
	fmt.Fprintf(&b, "  Unread           : %d\n", unread)
	fmt.Fprintf(&b, "  Deleted accounts : %d\n", deleted)
	fmt.Fprintf(&b, "\nPress esc to return.")
	return theme.Border.Width(min(m.width-4, 50)).Render(b.String())
}
```

- [ ] **Step 2: Create the settings screen**

Create `internal/ui/settings.go`:

```go
package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"tg-cleaner/internal/theme"
)

func (m *Model) updateSettings(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "esc", "enter":
		m.mode = modeMenu
	case "d":
		m.dryRun = !m.dryRun
	case "r":
		m.revoke = !m.revoke
	}
	return m, nil
}

func (m *Model) settingsView() string {
	onoff := func(b bool) string {
		if b {
			return "ON"
		}
		return "OFF"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n\n", theme.Highlight.Render("Settings"))
	fmt.Fprintf(&b, "  [d] Dry-run (preview only)       : %s\n", onoff(m.dryRun))
	fmt.Fprintf(&b, "  [r] Delete for everyone (revoke) : %s\n", onoff(m.revoke))
	fmt.Fprintf(&b, "\nToggle with d / r · esc to return.")
	return theme.Border.Width(min(m.width-4, 50)).Render(b.String())
}
```

- [ ] **Step 3: Make confirm-cancel return to returnMode and pass Revoke**

In `internal/ui/confirm.go`:

In `updateConfirm`, replace the cancel case:

```go
	case "n", "N", "esc":
		m.mode = m.returnMode
		m.status = "cancelled"
		return m, nil
```

In `startAction`, replace the `opts :=` line:

```go
	opts := actions.Options{DryRun: m.dryRun, Revoke: m.revoke}
```

In `internal/ui/detail.go`, set the return target in `confirmFromDetail` so a
detail-originated action returns to the list (not the menu). Replace its body:

```go
func (m *Model) confirmFromDetail(a actions.Action) (tea.Model, tea.Cmd) {
	d, ok := m.currentDialog()
	if !ok {
		return m, nil
	}
	m.pending = a
	m.pendingTargets = []tgc.Dialog{d}
	m.returnMode = modeList
	m.mode = modeConfirm
	return m, nil
}
```

- [ ] **Step 4: Write the stats and settings tests**

Create `internal/ui/stats_test.go`:

```go
package ui

import (
	"strings"
	"testing"

	tgc "tg-cleaner/internal/tg"
)

func TestStatsViewCountsDeleted(t *testing.T) {
	m := &Model{
		width: 80, height: 24,
		dialogs: []tgc.Dialog{
			{Type: tgc.DM},
			{Type: tgc.DM, Deleted: true},
			{Type: tgc.Group, Muted: true},
		},
	}
	out := m.statsView()
	if !strings.Contains(out, "Deleted accounts : 1") {
		t.Fatalf("stats view missing deleted count: %q", out)
	}
	if !strings.Contains(out, "Total            : 3") {
		t.Fatalf("stats view wrong total: %q", out)
	}
}
```

Create `internal/ui/settings_test.go`:

```go
package ui

import (
	"testing"
)

func TestSettingsToggles(t *testing.T) {
	m := &Model{mode: modeSettings}
	m.updateSettings(key("d"))
	if !m.dryRun {
		t.Fatal("d should toggle dry-run on")
	}
	m.updateSettings(key("r"))
	if !m.revoke {
		t.Fatal("r should toggle revoke on")
	}
	m.updateSettings(key("d"))
	if m.dryRun {
		t.Fatal("d should toggle dry-run back off")
	}
}

func TestSettingsEscReturnsToMenu(t *testing.T) {
	m := &Model{mode: modeSettings}
	m.updateSettings(keyType())
	if m.mode != modeMenu {
		t.Fatalf("mode = %v, want modeMenu", m.mode)
	}
}
```

Add the `keyType` helper to `internal/ui/menu_test.go` (esc is a special key, not runes):

```go
func keyType() tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyEsc}
}
```

- [ ] **Step 5: Build and run the full UI test suite**

Run: `go build ./... && go test ./internal/ui/ -v`
Expected: build succeeds; all UI tests PASS (menu, stats, settings, plus pre-existing model tests).

- [ ] **Step 6: Run the whole suite**

Run: `go test ./...`
Expected: all packages PASS.

- [ ] **Step 7: Commit (Tasks 5–7)**

Use the commit command from Task 6 Step 5.

---

## Task 8: Manual smoke test of the binary

**Files:** none (verification only)

- [ ] **Step 1: Build the binary**

Run: `go build -o tg-cleaner .`
Expected: builds with no errors.

- [ ] **Step 2: Verify the deleted flag is wired into help**

Run: `./tg-cleaner clean --help` and `./tg-cleaner list --help`
Expected: both show a `--deleted` flag in their flag lists.

- [ ] **Step 3: Launch the TUI (requires a logged-in session)**

Run: `./tg-cleaner`
Expected: the menu hub appears with the full ASCII banner and six items; `↑/↓` moves the cursor; selecting **Stats** shows a "Deleted accounts" line; **Settings** toggles dry-run with `d`; `Esc` returns to the menu from sub-screens and quits from the hub. If not logged in, instead expect the auth-required error — note that and skip the interactive checks.

> If there is no session, this is expected; record it and rely on the automated tests plus the help-flag check for verification.

---

## Task 9: Documentation

**Files:**
- Modify: `README.md`

- [ ] **Step 1: Document the menu, the deleted-account flow, and settings**

In `README.md`:

Add a `--deleted` row to the **Filtering** token table (after the `--empty` row):

```markdown
| `--deleted` | DMs whose user deleted their account ("Deleted Account") |
```

Add a `--deleted` row to the `clean` flag table (after the `--filter` row):

```markdown
| `--deleted` | Shortcut for `--filter="--deleted"` (deleted-account DMs only) |
```

Add a workflow example under **Typical workflows**:

```markdown
# Delete every "Deleted Account" DM (preview, then commit):
./tg-cleaner clean --deleted --action=delete --dry-run
./tg-cleaner clean --deleted --action=delete -y
```

Replace the TUI launch description (step 7 of "Instructions") to mention the menu:

```markdown
7. **Or use the interactive TUI** for hands-on cleanup:

   ```bash
   ./tg-cleaner            # opens the menu hub; add --dry-run to preview every action
   ```

   The hub lists: **Clean Deleted Accounts**, **Browse / Filter Chats**,
   **Stats**, **Export all**, **Settings**, **Quit**. Move with `↑/↓`, `Enter`
   to select, `Esc` to go back. In **Browse**, select chats with `Space` and act
   with `D / L / M / B / C / R`. The XLAB banner stays pinned on every screen.
```

- [ ] **Step 2: Commit**

```bash
git add README.md
git commit -m "Document menu hub, --deleted flag, and settings"
```

---

## Final Verification

- [ ] **Run the full suite and build once more**

Run: `go test ./... && go build -o tg-cleaner .`
Expected: all tests PASS; binary builds.

- [ ] **Confirm nothing unrelated was swept in**

Run: `git status`
Expected: only the files listed in this plan were changed/added. (The pre-existing working-tree changes in `cmd/clean.go`, `internal/ui/confirm.go`, `internal/ui/model_test.go`, `cmd/clean_test.go` from before this work are expected to be part of these commits where they overlap, or remain as intended.)
