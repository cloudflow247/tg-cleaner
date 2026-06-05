# TUI Overhaul Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace the flat single-column list with a two-pane layout and a sticky, always-visible two-line footer, and add help-overlay / sort / selected-only / range+invert selection / scroll-indicator functions.

**Architecture:** A single `frame(top, content, footer, height)` helper renders every screen as `brand bar (1 line) + content (padded to height-3) + footer (2 lines)`, which pins the footer to the bottom and stops it wrapping/clipping. The list screen splits into a bordered left pane (rows + scrollbar gutter) and a bordered right pane (live detail of the highlighted chat), collapsing to a single pane below a width threshold. Selection/sort state lives on the `Model`; sorting reorders the `view` index slice only.

**Tech Stack:** Go, Bubble Tea, Lipgloss. Hacker-green-on-black theme tokens in `internal/theme`.

**Spec:** `docs/superpowers/specs/2026-06-05-tui-overhaul-design.md`

---

## File Structure

- New `internal/ui/layout.go` — `frame`, `clampHeight`, `scrollbarMask`, `scrollbar`, pane width constant.
- New `internal/ui/footer.go` — `footerLines`, `footerView`, `listFooterA`, `simpleFooter`, `menuFooter`.
- New `internal/ui/help.go` — `modeHelp` handling: `updateHelp`, `helpContent`, `helpFooter`.
- New `internal/ui/sort.go` — `sortMode`, `sortView`, `invertSelection`, `applyRange`, range helpers, `cloneSel`.
- Modify `internal/ui/model.go` — new state fields, `modeHelp` const, `recomputeView`, `rows`/`contentHeight`, key handling, `View`.
- Modify `internal/ui/list.go` — `rowLine` width param, two-pane renderers (`listContent`, `leftPane`, `rightPane`, `rowsBlock`, `listTitle`); old `listView`/`rowsView`/`headerView`/`statusView` deleted at the wiring task.
- Modify `internal/ui/detail.go` — factor `dialogDetailBody`, add `detailContent`, `max`.
- Modify `internal/ui/menu.go` — add `menuContent` (banner + items, no footer); `menuView` deleted at the wiring task.
- Modify `internal/theme/theme.go` — `Pane`, `PaneTitle`, `ScrollThumb`, `ScrollTrack`, `Footer`, `HelpKey`, `HelpDesc`.

All `go test`/`go build` commands run from the repo root `/home/rotense/Documents/code/tg-cleaner`.

---

## Task 1: Theme styles

**Files:**
- Modify: `internal/theme/theme.go`
- Test: `internal/theme/theme_test.go` (create)

- [ ] **Step 1: Write the failing test**

Create `internal/theme/theme_test.go`:

```go
package theme

import (
	"strings"
	"testing"
)

func TestNewStylesRenderText(t *testing.T) {
	cases := map[string]string{
		"PaneTitle":   PaneTitle.Render("Dialogs"),
		"Footer":      Footer.Render("hint"),
		"HelpKey":     HelpKey.Render("q"),
		"HelpDesc":    HelpDesc.Render("quit"),
		"ScrollThumb": ScrollThumb.Render("█"),
		"ScrollTrack": ScrollTrack.Render("│"),
	}
	for name, out := range cases {
		if strings.TrimSpace(out) == "" {
			t.Errorf("%s rendered empty", name)
		}
	}
	if Pane.GetBorderStyle().Top == "" {
		t.Error("Pane must have a border")
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/theme/ -run TestNewStylesRenderText -v`
Expected: FAIL — `undefined: PaneTitle` (and the other new styles).

- [ ] **Step 3: Add the styles**

In `internal/theme/theme.go`, inside the `var ( ... )` block (after `Mute`), add:

```go
	// Pane is the rounded border around the list / detail panes.
	Pane = lipgloss.NewStyle().
		Foreground(Secondary).
		Background(Background).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(Primary)

	// PaneTitle is the inverted title row at the top of a pane.
	PaneTitle = lipgloss.NewStyle().
			Foreground(SelectedFG).
			Background(Primary).
			Bold(true)

	// ScrollThumb / ScrollTrack draw the 1-column scrollbar gutter.
	ScrollThumb = lipgloss.NewStyle().
			Foreground(Primary).
			Background(Background)

	ScrollTrack = lipgloss.NewStyle().
			Foreground(Secondary).
			Background(Background)

	// Footer is the sticky two-line status/help bar at the bottom of every screen.
	Footer = lipgloss.NewStyle().
		Foreground(Secondary).
		Background(Background)

	// HelpKey / HelpDesc are the two columns of the key-help overlay.
	HelpKey = lipgloss.NewStyle().
		Foreground(Primary).
		Background(Background).
		Bold(true)

	HelpDesc = lipgloss.NewStyle().
			Foreground(Secondary).
			Background(Background)
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/theme/ -run TestNewStylesRenderText -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/theme/theme.go internal/theme/theme_test.go
git commit -m "theme: add pane, footer, scrollbar, and help-overlay styles"
```

---

## Task 2: Layout frame

**Files:**
- Create: `internal/ui/layout.go`
- Test: `internal/ui/layout_test.go` (create)

- [ ] **Step 1: Write the failing test**

Create `internal/ui/layout_test.go`:

```go
package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestFrameIsExactlyHeightAndPinsFooter(t *testing.T) {
	out := frame("BRAND", "a\nb\nc", "f1\nf2", 10)
	if got := lipgloss.Height(out); got != 10 {
		t.Fatalf("frame height = %d, want 10", got)
	}
	lines := strings.Split(out, "\n")
	if lines[0] != "BRAND" {
		t.Errorf("first line = %q, want BRAND", lines[0])
	}
	if lines[len(lines)-2] != "f1" || lines[len(lines)-1] != "f2" {
		t.Errorf("footer not pinned: last two = %q, %q", lines[len(lines)-2], lines[len(lines)-1])
	}
}

func TestFrameTruncatesTallContent(t *testing.T) {
	tall := strings.Repeat("x\n", 50)
	out := frame("B", tall, "f1\nf2", 8)
	if got := lipgloss.Height(out); got != 8 {
		t.Fatalf("frame height = %d, want 8", got)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/ui/ -run TestFrame -v`
Expected: FAIL — `undefined: frame`.

- [ ] **Step 3: Implement layout.go**

Create `internal/ui/layout.go`:

```go
package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// paneThreshold is the minimum terminal width (columns) for the two-pane list
// layout. Below it, the list collapses to a single pane.
const paneThreshold = 90

// frame composes a full screen: a top bar, a content area padded or truncated to
// exactly (height - top - footer) lines, and a footer pinned to the bottom. The
// result is always exactly `height` lines tall (for height >= top+footer+1).
func frame(top, content, footer string, height int) string {
	contentH := height - lipgloss.Height(top) - lipgloss.Height(footer)
	if contentH < 1 {
		contentH = 1
	}
	return strings.Join([]string{top, clampHeight(content, contentH), footer}, "\n")
}

// clampHeight pads short content with blank lines and truncates tall content so
// the result is exactly n lines.
func clampHeight(s string, n int) string {
	if n < 1 {
		n = 1
	}
	lines := strings.Split(s, "\n")
	if len(lines) > n {
		lines = lines[:n]
	}
	for len(lines) < n {
		lines = append(lines, "")
	}
	return strings.Join(lines, "\n")
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/ui/ -run TestFrame -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/ui/layout.go internal/ui/layout_test.go
git commit -m "ui: add frame() layout helper that pins the footer to the bottom"
```

---

## Task 3: Two-line footer renderer

**Files:**
- Create: `internal/ui/footer.go`
- Test: `internal/ui/footer_test.go` (create)

- [ ] **Step 1: Write the failing test**

Create `internal/ui/footer_test.go`:

```go
package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestFooterLinesAlwaysTwoLinesWithinWidth(t *testing.T) {
	longA := "↑↓ move · space sel · v range · / filter · sel 1234567890"
	longB := "D L M B C R act · E export · s sort · o sel-only · i invert · ? keys · q"
	for _, w := range []int{10, 24, 40, 80, 200} {
		out := footerLines(longA, longB, w)
		lines := strings.Split(out, "\n")
		if len(lines) != 2 {
			t.Fatalf("width %d: got %d lines, want 2", w, len(lines))
		}
		for i, ln := range lines {
			if lipgloss.Width(ln) > w {
				t.Errorf("width %d: line %d width %d exceeds %d", w, i, lipgloss.Width(ln), w)
			}
		}
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/ui/ -run TestFooterLines -v`
Expected: FAIL — `undefined: footerLines`.

- [ ] **Step 3: Implement footer.go (footerLines only)**

Create `internal/ui/footer.go`:

```go
package ui

import (
	"tg-cleaner/internal/theme"
)

// footerLines renders exactly two footer lines, each truncated to and padded to
// `width` columns so the block is always 2 lines and never wraps.
func footerLines(a, b string, width int) string {
	if width < 1 {
		width = 1
	}
	la := theme.Footer.Width(width).Render(truncate(a, width))
	lb := theme.Footer.Width(width).Render(truncate(b, width))
	return la + "\n" + lb
}
```

(`truncate` already exists in `list.go`.)

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/ui/ -run TestFooterLines -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/ui/footer.go internal/ui/footer_test.go
git commit -m "ui: add footerLines — a deterministic two-line, width-bounded footer"
```

---

## Task 4: Scrollbar gutter

**Files:**
- Modify: `internal/ui/layout.go`
- Test: `internal/ui/layout_test.go`

- [ ] **Step 1: Write the failing test**

Append to `internal/ui/layout_test.go`:

```go
func TestScrollbarMask(t *testing.T) {
	// 100 items, window of 10, 10-row gutter.
	top0 := scrollbarMask(100, 10, 0, 10)
	if !top0[0] || top0[1] {
		t.Errorf("at top, thumb should start at row 0: %v", top0)
	}
	bottom := scrollbarMask(100, 10, 90, 10)
	if !bottom[9] || bottom[8] {
		t.Errorf("at bottom, thumb should end at last row: %v", bottom)
	}
	// Everything visible -> no thumb (all track/false).
	none := scrollbarMask(5, 10, 0, 10)
	for i, v := range none {
		if v {
			t.Errorf("no scroll needed but thumb at %d: %v", i, none)
		}
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/ui/ -run TestScrollbarMask -v`
Expected: FAIL — `undefined: scrollbarMask`.

- [ ] **Step 3: Implement scrollbar in layout.go**

Append to `internal/ui/layout.go`:

```go
// scrollbarMask returns an n-element slice marking which gutter rows are the
// thumb (true) versus track (false), for a list of `total` items showing a
// window of `visible` rows starting at index `top`.
func scrollbarMask(total, visible, top, n int) []bool {
	mask := make([]bool, n)
	if n <= 0 || total <= visible || total <= 0 {
		return mask
	}
	thumb := visible * n / total
	if thumb < 1 {
		thumb = 1
	}
	if thumb > n {
		thumb = n
	}
	pos := 0
	if maxTop := total - visible; maxTop > 0 {
		pos = top * (n - thumb) / maxTop
	}
	if pos < 0 {
		pos = 0
	}
	if pos > n-thumb {
		pos = n - thumb
	}
	for i := pos; i < pos+thumb; i++ {
		mask[i] = true
	}
	return mask
}

// scrollbar renders the styled gutter glyphs for each of n rows.
func scrollbar(total, visible, top, n int) []string {
	mask := scrollbarMask(total, visible, top, n)
	out := make([]string, n)
	for i, thumb := range mask {
		if thumb {
			out[i] = theme.ScrollThumb.Render("█")
		} else {
			out[i] = theme.ScrollTrack.Render("│")
		}
	}
	return out
}
```

Add the theme import to `layout.go`'s import block:

```go
import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"tg-cleaner/internal/theme"
)
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/ui/ -run TestScrollbarMask -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/ui/layout.go internal/ui/layout_test.go
git commit -m "ui: add scrollbar gutter mask + renderer"
```

---

## Task 5: Selection & sort state + logic

**Files:**
- Modify: `internal/ui/model.go` (state fields, `modeHelp`, `recomputeView`, `rows`/`contentHeight`)
- Create: `internal/ui/sort.go`
- Test: `internal/ui/sort_test.go` (create)

- [ ] **Step 1: Write the failing test**

Create `internal/ui/sort_test.go`:

```go
package ui

import (
	"testing"

	tgc "tg-cleaner/internal/tg"
)

func sortModel() *Model {
	m := &Model{
		dialogs: []tgc.Dialog{
			{ID: 1, Name: "Charlie", Type: tgc.Group, Unread: 0, Muted: false},
			{ID: 2, Name: "alice", Type: tgc.DM, Unread: 5, Muted: true},
			{ID: 3, Name: "Bob", Type: tgc.Channel, Unread: 2, Muted: false},
		},
		selected: map[int64]bool{},
	}
	m.recomputeView()
	return m
}

func viewIDs(m *Model) []int64 {
	out := make([]int64, len(m.view))
	for i, vi := range m.view {
		out[i] = m.dialogs[vi].ID
	}
	return out
}

func TestSortByNameCaseInsensitive(t *testing.T) {
	m := sortModel()
	m.sort = sortName
	m.recomputeView()
	if got := viewIDs(m); !(got[0] == 2 && got[1] == 3 && got[2] == 1) {
		t.Fatalf("name sort = %v, want [2 3 1] (alice, Bob, Charlie)", got)
	}
}

func TestSortByUnreadDescending(t *testing.T) {
	m := sortModel()
	m.sort = sortUnread
	m.recomputeView()
	if got := viewIDs(m); got[0] != 2 || got[1] != 3 || got[2] != 1 {
		t.Fatalf("unread sort = %v, want [2 3 1]", got)
	}
}

func TestSelectedOnlyRestrictsView(t *testing.T) {
	m := sortModel()
	m.selected[3] = true
	m.showSelectedOnly = true
	m.recomputeView()
	if got := viewIDs(m); len(got) != 1 || got[0] != 3 {
		t.Fatalf("selected-only view = %v, want [3]", got)
	}
}

func TestInvertSelection(t *testing.T) {
	m := sortModel()
	m.selected[1] = true
	m.invertSelection()
	if m.selected[1] {
		t.Error("id 1 should be deselected after invert")
	}
	if !m.selected[2] || !m.selected[3] {
		t.Error("ids 2 and 3 should be selected after invert")
	}
}

func TestApplyRangeSelectsSpan(t *testing.T) {
	m := sortModel()
	m.applyRange(0, 2)
	if !m.selected[1] || !m.selected[2] || !m.selected[3] {
		t.Fatalf("range 0..2 should select all three: %v", m.selected)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/ui/ -run 'TestSort|TestSelectedOnly|TestInvert|TestApplyRange' -v`
Expected: FAIL — `undefined: sortName` / `m.sort` / `invertSelection`.

- [ ] **Step 3a: Add state fields and modeHelp to model.go**

In `internal/ui/model.go`, add `modeHelp` to the mode const block (after `modeSettings`):

```go
	modeStats
	modeSettings
	modeHelp
)
```

In the `Model` struct, after the `filter*` fields block, add:

```go
	sort             sortMode
	showSelectedOnly bool
	rangeActive      bool
	rangeAnchor      int
	rangeSnapshot    map[int64]bool
	helpReturn       mode
```

- [ ] **Step 3b: Replace recomputeView and rows in model.go**

Replace the existing `recomputeView` (lines ~104-118) with:

```go
// recomputeView rebuilds the filtered, optionally selected-only, sorted index
// list and clamps the cursor.
func (m *Model) recomputeView() {
	m.view = m.view[:0]
	for i, d := range m.dialogs {
		if !m.filter.Matches(d) {
			continue
		}
		if m.showSelectedOnly && !m.selected[d.ID] {
			continue
		}
		m.view = append(m.view, i)
	}
	m.sortView()
	if m.cursor >= len(m.view) {
		m.cursor = len(m.view) - 1
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
	m.clampScroll()
}
```

Replace the existing `rows` (lines ~151-157) with:

```go
// contentHeight is the rows available between the 1-line brand bar and the
// 2-line footer.
func (m *Model) contentHeight() int {
	h := m.height - 1 - 2
	if h < 1 {
		h = 1
	}
	return h
}

// rows is the number of dialog rows visible inside the list pane (content area
// minus the pane border (2) and title (1)).
func (m *Model) rows() int {
	r := m.contentHeight() - 3
	if r < 1 {
		r = 1
	}
	return r
}
```

- [ ] **Step 3c: Create sort.go**

Create `internal/ui/sort.go`:

```go
package ui

import (
	"sort"
	"strings"
)

// sortMode controls the order of the visible dialog list.
type sortMode int

const (
	sortDefault sortMode = iota // pager order (no reordering)
	sortName
	sortUnread
	sortType
	sortMuted
)

func (s sortMode) String() string {
	switch s {
	case sortName:
		return "name"
	case sortUnread:
		return "unread"
	case sortType:
		return "type"
	case sortMuted:
		return "muted"
	default:
		return "default"
	}
}

// next cycles to the following sort mode.
func (s sortMode) next() sortMode { return (s + 1) % 5 }

// sortView stably reorders m.view (indices into m.dialogs) by the active mode.
func (m *Model) sortView() {
	d := m.dialogs
	switch m.sort {
	case sortName:
		sort.SliceStable(m.view, func(a, b int) bool {
			return strings.ToLower(d[m.view[a]].Name) < strings.ToLower(d[m.view[b]].Name)
		})
	case sortUnread:
		sort.SliceStable(m.view, func(a, b int) bool {
			return d[m.view[a]].Unread > d[m.view[b]].Unread
		})
	case sortType:
		sort.SliceStable(m.view, func(a, b int) bool {
			return d[m.view[a]].Type < d[m.view[b]].Type
		})
	case sortMuted:
		sort.SliceStable(m.view, func(a, b int) bool {
			return d[m.view[a]].Muted && !d[m.view[b]].Muted
		})
	}
}

// invertSelection toggles the selected state of every dialog in the current view.
func (m *Model) invertSelection() {
	for _, i := range m.view {
		id := m.dialogs[i].ID
		if m.selected[id] {
			delete(m.selected, id)
		} else {
			m.selected[id] = true
		}
	}
}

// applyRange selects every dialog in the inclusive view span [a, b].
func (m *Model) applyRange(a, b int) {
	if a > b {
		a, b = b, a
	}
	for vi := a; vi <= b && vi < len(m.view); vi++ {
		if vi < 0 {
			continue
		}
		m.selected[m.dialogs[m.view[vi]].ID] = true
	}
}

// cloneSel returns a copy holding only the true entries of s.
func cloneSel(s map[int64]bool) map[int64]bool {
	c := make(map[int64]bool, len(s))
	for k, v := range s {
		if v {
			c[k] = true
		}
	}
	return c
}

// startRange begins a visual-range selection anchored at the cursor.
func (m *Model) startRange() {
	m.rangeActive = true
	m.rangeAnchor = m.cursor
	m.rangeSnapshot = cloneSel(m.selected)
	m.reapplyRange()
}

// reapplyRange recomputes the range selection from the snapshot for the current
// cursor, so moving back and forth never leaves stragglers selected.
func (m *Model) reapplyRange() {
	if !m.rangeActive {
		return
	}
	m.selected = cloneSel(m.rangeSnapshot)
	m.applyRange(m.rangeAnchor, m.cursor)
}

// commitRange keeps the current range selection and exits visual mode.
func (m *Model) commitRange() {
	m.rangeActive = false
	m.rangeSnapshot = nil
}

// cancelRange reverts to the pre-range selection and exits visual mode.
func (m *Model) cancelRange() {
	if m.rangeActive {
		m.selected = cloneSel(m.rangeSnapshot)
	}
	m.rangeActive = false
	m.rangeSnapshot = nil
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/ui/ -run 'TestSort|TestSelectedOnly|TestInvert|TestApplyRange' -v`
Expected: PASS

Also confirm nothing else broke yet:
Run: `go build ./...`
Expected: builds clean.

- [ ] **Step 5: Commit**

```bash
git add internal/ui/model.go internal/ui/sort.go internal/ui/sort_test.go
git commit -m "ui: add sort, selected-only, invert, and visual-range selection state"
```

---

## Task 6: List & detail key handling

**Files:**
- Modify: `internal/ui/model.go` (`updateList`, `Update` switch)
- Modify: `internal/ui/detail.go` (`updateDetail` adds `?`)
- Test: `internal/ui/keys_test.go` (create)

- [ ] **Step 1: Write the failing test**

Create `internal/ui/keys_test.go`:

```go
package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	tgc "tg-cleaner/internal/tg"
)

func keyModel() *Model {
	m := &Model{
		width: 100, height: 24,
		dialogs:  []tgc.Dialog{{ID: 1, Name: "A"}, {ID: 2, Name: "B"}, {ID: 3, Name: "C"}},
		selected: map[int64]bool{},
		mode:     modeList,
	}
	m.recomputeView()
	return m
}

func press(m *Model, s string) {
	m.updateList(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)})
}

func TestSortKeyCycles(t *testing.T) {
	m := keyModel()
	press(m, "s")
	if m.sort != sortName {
		t.Fatalf("after one 's' sort = %v, want sortName", m.sort)
	}
}

func TestSelectedOnlyKeyToggles(t *testing.T) {
	m := keyModel()
	press(m, "o")
	if !m.showSelectedOnly {
		t.Fatal("'o' should enable selected-only")
	}
}

func TestHelpKeyOpensOverlay(t *testing.T) {
	m := keyModel()
	press(m, "?")
	if m.mode != modeHelp || m.helpReturn != modeList {
		t.Fatalf("'?' should open help returning to list, got mode=%v return=%v", m.mode, m.helpReturn)
	}
}

func TestVisualRangeSelectsWhileMoving(t *testing.T) {
	m := keyModel()
	press(m, "v") // anchor at row 0, selects id 1
	m.updateList(tea.KeyMsg{Type: tea.KeyDown})
	m.updateList(tea.KeyMsg{Type: tea.KeyDown})
	if !m.selected[1] || !m.selected[2] || !m.selected[3] {
		t.Fatalf("visual range should select rows 0..2: %v", m.selected)
	}
	press(m, "v") // commit
	if m.rangeActive {
		t.Fatal("second 'v' should commit and exit visual mode")
	}
}

func TestInvertKey(t *testing.T) {
	m := keyModel()
	m.selected[1] = true
	press(m, "i")
	if m.selected[1] || !m.selected[2] || !m.selected[3] {
		t.Fatalf("'i' should invert selection: %v", m.selected)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/ui/ -run 'TestSortKey|TestSelectedOnlyKey|TestHelpKey|TestVisualRange|TestInvertKey' -v`
Expected: FAIL — `'s'`/`'o'`/`'?'`/`'v'`/`'i'` are not yet handled (assertions fail).

- [ ] **Step 3a: Replace updateList in model.go**

Replace the whole `updateList` function (lines ~319-388) with:

```go
func (m *Model) updateList(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "up", "k":
		m.move(-1)
		m.reapplyRange()
	case "down", "j":
		m.move(1)
		m.reapplyRange()
	case "pgup":
		m.move(-m.rows())
		m.reapplyRange()
	case "pgdown":
		m.move(m.rows())
		m.reapplyRange()
	case "home", "g":
		m.cursor = 0
		m.clampScroll()
		m.reapplyRange()
	case "end", "G":
		m.cursor = len(m.view) - 1
		m.clampScroll()
		m.reapplyRange()
	case "shift+up":
		if !m.rangeActive {
			m.startRange()
		}
		m.move(-1)
		m.reapplyRange()
	case "shift+down":
		if !m.rangeActive {
			m.startRange()
		}
		m.move(1)
		m.reapplyRange()
	case "v":
		if m.rangeActive {
			m.commitRange()
		} else {
			m.startRange()
		}
	case "i":
		m.invertSelection()
		m.status = "selection inverted"
	case " ":
		if m.rangeActive {
			m.commitRange()
		} else if d, ok := m.currentDialog(); ok {
			if m.selected[d.ID] {
				delete(m.selected, d.ID)
			} else {
				m.selected[d.ID] = true
			}
		}
	case "a":
		for _, i := range m.view {
			m.selected[m.dialogs[i].ID] = true
		}
		m.status = fmt.Sprintf("selected %d filtered", len(m.view))
	case "A", "ctrl+a":
		for _, d := range m.dialogs {
			m.selected[d.ID] = true
		}
		m.status = fmt.Sprintf("selected all %d loaded", len(m.dialogs))
	case "s":
		m.sort = m.sort.next()
		m.recomputeView()
		m.status = "sort: " + m.sort.String()
	case "o":
		m.showSelectedOnly = !m.showSelectedOnly
		m.cursor, m.top = 0, 0
		m.recomputeView()
	case "esc":
		if m.rangeActive {
			m.cancelRange()
		} else if len(m.selected) > 0 {
			m.selected = make(map[int64]bool)
			m.status = "selection cleared"
		} else if m.showSelectedOnly {
			m.showSelectedOnly = false
			m.recomputeView()
		} else {
			m.mode = modeMenu
			m.status = ""
		}
	case "?":
		m.helpReturn = modeList
		m.mode = modeHelp
	case "/":
		m.mode = modeFilter
		m.filterInput.SetValue(m.filterRaw())
		m.filterInput.Focus()
		return m, textinput.Blink
	case "enter":
		if _, ok := m.currentDialog(); ok {
			m.mode = modeDetail
		}
	case "D":
		return m.confirmAction(actions.Delete())
	case "L":
		return m.confirmAction(actions.Leave())
	case "M":
		return m.confirmAction(actions.Mute())
	case "B":
		return m.confirmAction(actions.Block())
	case "C":
		return m.confirmAction(actions.Clear())
	case "R":
		return m.confirmAction(actions.Report())
	case "E":
		m.exportSelected()
	}
	return m, m.maybeLoadMore()
}
```

- [ ] **Step 3b: Route modeHelp in Update()**

In `model.go`'s `Update` `tea.KeyMsg` mode switch (the `switch m.mode { ... }` around lines 258-281), add a case before `default`:

```go
		case modeHelp:
			return m.updateHelp(msg)
```

- [ ] **Step 3c: Add `?` to updateDetail in detail.go**

In `internal/ui/detail.go`, in `updateDetail`'s switch, add a case (after the `"esc", "q", "enter"` case):

```go
	case "?":
		m.helpReturn = modeDetail
		m.mode = modeHelp
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/ui/ -run 'TestSortKey|TestSelectedOnlyKey|TestHelpKey|TestVisualRange|TestInvertKey' -v`
Expected: FAIL — `undefined: m.updateHelp` (help.go not written yet). To unblock compilation now, add a temporary stub at the end of `detail.go`:

Actually, do NOT stub. `updateHelp` is created in Task 9. Reorder is not desired, so instead add the real `updateHelp`+`help.go` content here is premature. Resolve by adding a minimal `updateHelp` now in `model.go` (it is small and self-contained) and let Task 9 add the help *views*:

Add to `model.go` (e.g. just below `Update`):

```go
// updateHelp handles the key-help overlay. ?, esc, q, or enter dismiss it.
func (m *Model) updateHelp(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "?", "esc", "q", "enter":
		m.mode = m.helpReturn
	}
	return m, nil
}
```

Re-run: `go test ./internal/ui/ -run 'TestSortKey|TestSelectedOnlyKey|TestHelpKey|TestVisualRange|TestInvertKey' -v`
Expected: PASS

- [ ] **Step 5: Run the full existing suite to catch regressions**

Run: `go test ./internal/ui/...`
Expected: PASS (existing model/menu/detail/settings/stats tests still green).

- [ ] **Step 6: Commit**

```bash
git add internal/ui/model.go internal/ui/detail.go internal/ui/keys_test.go
git commit -m "ui: wire sort/selected-only/invert/visual-range/help keybindings"
```

---

## Task 7: Factor the detail body

**Files:**
- Modify: `internal/ui/detail.go`
- Test: `internal/ui/detail_test.go` (unchanged — must still pass)

- [ ] **Step 1: Write the failing test**

Append to `internal/ui/detail_test.go`:

```go
func TestDialogDetailBodyShowsFields(t *testing.T) {
	d := tgc.Dialog{ID: 7, Name: "Ada", Type: tgc.DM, Username: "ada", Unread: 3}
	out := dialogDetailBody(d, 60)
	if !strings.Contains(out, "@ada") || !strings.Contains(out, "Telegram ID: 7") {
		t.Fatalf("detail body missing fields: %q", out)
	}
}

func TestDetailContentRendersCurrent(t *testing.T) {
	m := &Model{
		width: 100, height: 24,
		dialogs: []tgc.Dialog{{ID: 1, Name: "Zed", Type: tgc.DM}},
		mode:    modeDetail,
	}
	m.recomputeView()
	if !strings.Contains(m.detailContent(), "Zed") {
		t.Fatal("detailContent should render the current dialog")
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/ui/ -run 'TestDialogDetailBody|TestDetailContent' -v`
Expected: FAIL — `undefined: dialogDetailBody` / `detailContent`.

- [ ] **Step 3: Refactor detail.go**

In `internal/ui/detail.go`, replace `detailView` (lines ~59-93) and the trailing `min` helper with:

```go
// dialogDetailBody renders the field list for a single dialog, wrapped to width.
// Shared by the full-screen detail view and the two-pane right preview.
func dialogDetailBody(d tgc.Dialog, width int) string {
	user := d.Username
	if user == "" {
		user = "—"
	} else {
		user = "@" + user
	}
	last := oneLine(d.LastMessage)
	if last == "" {
		last = "—"
	}

	var b strings.Builder
	fmt.Fprintf(&b, "%s  %s\n\n", d.Type.Icon(), theme.Highlight.Render(truncate(d.Name, max(width-4, 8))))
	fmt.Fprintf(&b, "Username   : %s\n", user)
	fmt.Fprintf(&b, "Telegram ID: %d\n", d.ID)
	fmt.Fprintf(&b, "Type       : %s\n", d.Type)
	fmt.Fprintf(&b, "Members    : %s\n", dashIfZero(d.Members))
	fmt.Fprintf(&b, "Unread     : %d\n", d.Unread)
	fmt.Fprintf(&b, "Muted      : %t\n", d.Muted)
	if d.Deleted {
		fmt.Fprintf(&b, "Deleted    : true (account no longer exists)\n")
	}
	fmt.Fprintf(&b, "Last msg   : %s", truncate(last, max(width-13, 10)))
	return b.String()
}

// detailContent renders the full-screen detail panel body (no footer).
func (m *Model) detailContent() string {
	d, ok := m.currentDialog()
	if !ok {
		m.mode = modeList
		return m.listContent()
	}
	w := min(m.width-4, 70)
	return theme.Border.Width(w).Render(dialogDetailBody(d, w))
}

func dashIfZero(n int) string {
	if n == 0 {
		return "—"
	}
	return fmt.Sprintf("%d", n)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
```

Note: `detailView` is removed. `detail_test.go`'s existing two tests call `m.detailView()`. Update those two calls to `m.detailContent()`:

In `internal/ui/detail_test.go`, change both occurrences of:

```go
	out := m.detailView()
```

to:

```go
	out := m.detailContent()
```

`detailContent` references `m.listContent` (created in Task 8). To keep this task compiling, temporarily have the unreachable branch return a string without `listContent`:

Replace the `if !ok { ... }` branch in `detailContent` with:

```go
	if !ok {
		m.mode = modeList
		return ""
	}
```

(Task 8 restores the `listContent()` fallback.)

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/ui/ -run 'TestDialogDetailBody|TestDetailContent|TestDetailView' -v`
Expected: PASS (including the two renamed deleted-flag tests).

Run: `go build ./...`
Expected: builds — but note `detailContent` is not yet referenced by `View` (still uses old `detailView`)... `detailView` was removed, so `View`'s `case modeDetail: body = m.detailView()` now fails to compile.

To keep compiling, update that one line in `model.go`'s `View`:

```go
	case modeDetail:
		body = m.detailContent()
```

Re-run: `go build ./...`
Expected: builds clean.

- [ ] **Step 5: Commit**

```bash
git add internal/ui/detail.go internal/ui/detail_test.go internal/ui/model.go
git commit -m "ui: factor dialogDetailBody; add detailContent for the framed layout"
```

---

## Task 8: Two-pane list rendering

**Files:**
- Modify: `internal/ui/list.go`
- Modify: `internal/ui/detail.go` (restore `listContent` fallback)
- Test: `internal/ui/list_test.go` (create)

- [ ] **Step 1: Write the failing test**

Create `internal/ui/list_test.go`:

```go
package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	tgc "tg-cleaner/internal/tg"
)

func listModel(width int) *Model {
	m := &Model{
		width: width, height: 24,
		dialogs: []tgc.Dialog{
			{ID: 1, Name: "Alice", Type: tgc.DM, LastMessage: "hi"},
			{ID: 2, Name: "Devs", Type: tgc.Group, LastMessage: "meeting"},
		},
		selected: map[int64]bool{},
		mode:     modeList,
	}
	m.recomputeView()
	return m
}

func TestListContentWidePaneShowsDetail(t *testing.T) {
	m := listModel(120) // >= paneThreshold
	out := m.listContent()
	// Right pane shows the highlighted chat's id.
	if !strings.Contains(out, "Telegram ID: 1") {
		t.Fatalf("wide layout should show right-pane detail: %q", out)
	}
}

func TestListContentNarrowCollapsesToSinglePane(t *testing.T) {
	m := listModel(60) // < paneThreshold
	out := m.listContent()
	if strings.Contains(out, "Telegram ID:") {
		t.Fatalf("narrow layout must not render the detail pane: %q", out)
	}
	if !strings.Contains(out, "Alice") {
		t.Fatalf("narrow layout should still show rows: %q", out)
	}
}

func TestListContentFitsContentHeight(t *testing.T) {
	m := listModel(120)
	if got := lipgloss.Height(m.listContent()); got != m.contentHeight() {
		t.Fatalf("listContent height = %d, want contentHeight %d", got, m.contentHeight())
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/ui/ -run TestListContent -v`
Expected: FAIL — `undefined: m.listContent`.

- [ ] **Step 3a: Rewrite list.go renderers**

Replace the contents of `internal/ui/list.go` (the functions `listView`, `headerView`, `rowsView`, `rowLine`, `statusView`) with the following, keeping the text helpers (`truncate`, `oneLine`) at the bottom. The file's imports stay (`fmt`, `strings`, `lipgloss`, `theme`).

```go
// listContent renders the two-pane list (or a single pane when narrow), sized to
// exactly contentHeight lines. A footer is added by frame() in View().
func (m *Model) listContent() string {
	ch := m.contentHeight()
	var head string
	if m.mode == modeFilter {
		head = theme.FilterBar.Width(m.width).Render(m.filterInput.View())
		ch -= lipgloss.Height(head)
		if ch < 1 {
			ch = 1
		}
	}

	var panes string
	if m.width < paneThreshold {
		panes = m.leftPane(m.width, ch)
	} else {
		leftW := m.width * 55 / 100
		panes = lipgloss.JoinHorizontal(lipgloss.Top,
			m.leftPane(leftW, ch), m.rightPane(m.width-leftW, ch))
	}
	if head != "" {
		return head + "\n" + panes
	}
	return panes
}

// leftPane renders the bordered dialog list: a title row plus the visible rows
// with a scrollbar gutter, sized to the given total width and height.
func (m *Model) leftPane(width, height int) string {
	inner := width - 2
	if inner < 1 {
		inner = 1
	}
	title := m.listTitle(inner)
	body := m.rowsBlock(inner, height-3) // border(2) + title(1)
	return theme.Pane.Width(inner).Height(height - 2).Render(title + "\n" + body)
}

// rightPane renders the bordered live detail of the highlighted chat.
func (m *Model) rightPane(width, height int) string {
	inner := width - 2
	if inner < 1 {
		inner = 1
	}
	title := theme.PaneTitle.Width(inner).Render(" Detail")
	var body string
	if d, ok := m.currentDialog(); ok {
		body = dialogDetailBody(d, inner)
	} else {
		body = theme.Dim.Render("  no chat selected")
	}
	return theme.Pane.Width(inner).Height(height - 2).Render(title + "\n" + body)
}

// listTitle renders the left pane's title row: sort + selected-only + position.
func (m *Model) listTitle(width int) string {
	left := " Dialogs · sort:" + m.sort.String()
	if m.showSelectedOnly {
		left += " · [selected]"
	}
	right := ""
	if len(m.view) > 0 {
		right = fmt.Sprintf("%d/%d ", m.cursor+1, len(m.view))
	}
	gap := width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		gap = 1
	}
	return theme.PaneTitle.Width(width).Render(
		truncate(left+strings.Repeat(" ", gap)+right, width))
}

// rowsBlock renders exactly n row lines (padded if fewer) with a scrollbar gutter.
func (m *Model) rowsBlock(width, n int) string {
	if n < 1 {
		n = 1
	}
	rowW := width - 1 // reserve the last column for the scrollbar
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
			lines = append(lines, m.rowLine(vi, rowW))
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

func (m *Model) rowLine(vi, width int) string {
	d := m.dialogs[m.view[vi]]

	cursor := "  "
	if vi == m.cursor {
		cursor = "▌ "
	}
	check := "[ ]"
	if m.selected[d.ID] {
		check = "[x]"
	}

	badges := ""
	if d.Unread > 0 {
		badges += fmt.Sprintf(" (%d)", d.Unread)
	}
	if d.Muted {
		badges += " 🔇"
	}

	fixed := lipgloss.Width(cursor + check + " " + d.Type.Icon() + "  " + badges)
	avail := width - fixed - 2
	if avail < 10 {
		avail = 10
	}
	name := truncate(d.Name, avail/2)
	preview := truncate(oneLine(d.LastMessage), avail-lipgloss.Width(name)-3)

	text := fmt.Sprintf("%s %s  %s %s — %s%s",
		cursor, check, d.Type.Icon(), name, preview, badges)

	switch {
	case m.selected[d.ID]:
		return theme.RowSelected.Width(width).Render(text)
	case vi == m.cursor:
		return theme.RowCursor.Width(width).Render(text)
	default:
		return theme.Row.Width(width).Render(text)
	}
}
```

Then keep the existing `truncate` and `oneLine` helpers at the bottom of the file (do not delete them).

- [ ] **Step 3b: Restore the listContent fallback in detail.go**

In `internal/ui/detail.go`, in `detailContent`, change the not-ok branch back to:

```go
	if !ok {
		m.mode = modeList
		return m.listContent()
	}
```

- [ ] **Step 3c: Fix View() references to deleted list funcs**

`model.go`'s `View` still calls `m.listView()` for `modeFilter` and `default`. Update both to `m.listContent()`:

```go
	case modeFilter:
		body = m.listContent()
	...
	default:
		body = m.listContent()
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/ui/ -run TestListContent -v`
Expected: PASS

Run: `go build ./...`
Expected: builds clean.

- [ ] **Step 5: Commit**

```bash
git add internal/ui/list.go internal/ui/detail.go internal/ui/model.go internal/ui/list_test.go
git commit -m "ui: two-pane list with scrollbar gutter and responsive single-pane collapse"
```

---

## Task 9: Context footers, help overlay, menu content

**Files:**
- Modify: `internal/ui/footer.go` (add `footerView`, `listFooterA`, `simpleFooter`, `menuFooter`)
- Create: `internal/ui/help.go`
- Modify: `internal/ui/menu.go` (add `menuContent`)
- Test: `internal/ui/footer_test.go`

- [ ] **Step 1: Write the failing test**

Append to `internal/ui/footer_test.go`:

```go
func TestFooterViewShowsSelectionCount(t *testing.T) {
	m := &Model{width: 100, mode: modeList, selected: map[int64]bool{1: true, 2: true}}
	out := m.footerView()
	if !strings.Contains(out, "sel 2") {
		t.Fatalf("list footer should show selection count: %q", out)
	}
}

func TestFooterViewVisualMode(t *testing.T) {
	m := &Model{width: 100, mode: modeList, selected: map[int64]bool{}, rangeActive: true}
	if !strings.Contains(m.footerView(), "VISUAL") {
		t.Fatal("visual-range footer should say VISUAL")
	}
}

func TestHelpContentListsKeys(t *testing.T) {
	m := &Model{width: 100, height: 24}
	out := m.helpContent()
	if !strings.Contains(out, "invert") || !strings.Contains(out, "sort") {
		t.Fatalf("help overlay should list new keys: %q", out)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/ui/ -run 'TestFooterView|TestHelpContent' -v`
Expected: FAIL — `undefined: m.footerView` / `m.helpContent`.

- [ ] **Step 3a: Add footer dispatchers to footer.go**

Append to `internal/ui/footer.go` (add `"fmt"` to its imports):

```go
import (
	"fmt"

	"tg-cleaner/internal/theme"
)
```

(Replace the existing single-import block with the grouped one above, then append:)

```go
// footerView renders the context-sensitive two-line footer for the active mode.
func (m *Model) footerView() string {
	switch m.mode {
	case modeDetail:
		a := "D delete · L leave · M mute · B block · C clear · R report"
		if m.status != "" {
			a = m.status
		}
		return footerLines(a, "y copy-id · ? keys · esc back · q quit", m.width)
	case modeFilter:
		a := "type to filter · enter apply · esc keep"
		if m.status != "" {
			a = m.status
		}
		return footerLines(a, "ex: --type=group --muted --unread --service --empty", m.width)
	default:
		b := "D L M B C R act · E export · s sort · o sel-only · i invert · ? keys · q"
		return footerLines(m.listFooterA(), b, m.width)
	}
}

// listFooterA is the dynamic first footer line for the list: status message,
// visual-range hint, or navigation hints plus the live selection count.
func (m *Model) listFooterA() string {
	if m.status != "" {
		return m.status
	}
	if m.rangeActive {
		return "VISUAL · move to extend · space/v commit · esc cancel"
	}
	return fmt.Sprintf("↑↓ move · space sel · v range · / filter · sel %d", len(m.selected))
}

// simpleFooter is a generic two-line footer for transient screens.
func (m *Model) simpleFooter(b string) string {
	a := ""
	if m.status != "" {
		a = m.status
	}
	return footerLines(a, b, m.width)
}

// menuFooter is the hub's footer; the status line surfaces menu messages.
func (m *Model) menuFooter() string {
	a := "↑↓ move · enter select"
	if m.status != "" {
		a = m.status
	}
	return footerLines(a, "esc/q quit", m.width)
}
```

- [ ] **Step 3b: Create help.go**

Create `internal/ui/help.go`:

```go
package ui

import (
	"fmt"
	"strings"

	"tg-cleaner/internal/theme"
)

// helpRows is the key-help overlay's content, grouped roughly by purpose.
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
	{"s", "cycle sort (name/unread/type/muted)"},
	{"/", "filter"},
	{"enter", "open chat detail"},
	{"D L M B C R", "delete leave mute block clear report"},
	{"E", "export selection"},
	{"esc", "clear selection / back"},
	{"?", "toggle this help"},
	{"q", "quit"},
}

// helpContent renders the bordered key-help overlay body (no footer).
func (m *Model) helpContent() string {
	var b strings.Builder
	b.WriteString(theme.Highlight.Render("Keybindings"))
	b.WriteString("\n\n")
	for _, r := range helpRows {
		fmt.Fprintf(&b, "  %s  %s\n",
			theme.HelpKey.Render(fmt.Sprintf("%-14s", r[0])),
			theme.HelpDesc.Render(r[1]))
	}
	return theme.Border.Width(min(m.width-4, 60)).Render(b.String())
}

// helpFooter is the overlay's two-line footer.
func (m *Model) helpFooter() string {
	return footerLines("", "? / esc close · q quit", m.width)
}
```

(`updateHelp` already lives in `model.go` from Task 6.)

- [ ] **Step 3c: Add menuContent to menu.go**

In `internal/ui/menu.go`, add (leave `menuView` in place for now; it is removed in Task 10):

```go
// menuContent renders the hub banner and menu items (no footer). The footer is
// added by frame() in View().
func (m *Model) menuContent() string {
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
	return b.String()
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/ui/ -run 'TestFooterView|TestHelpContent' -v`
Expected: PASS

Run: `go build ./...`
Expected: builds clean.

- [ ] **Step 5: Commit**

```bash
git add internal/ui/footer.go internal/ui/help.go internal/ui/menu.go internal/ui/footer_test.go
git commit -m "ui: context footers, key-help overlay content, framed menu content"
```

---

## Task 10: Wire View() to frame everything

**Files:**
- Modify: `internal/ui/model.go` (`View`)
- Modify: `internal/ui/menu.go` (delete `menuView`)
- Test: `internal/ui/view_test.go` (create)

- [ ] **Step 1: Write the failing test**

Create `internal/ui/view_test.go`:

```go
package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	tgc "tg-cleaner/internal/tg"
)

func viewModel(mode mode) *Model {
	m := &Model{
		width: 100, height: 24,
		dialogs:  []tgc.Dialog{{ID: 1, Name: "Alice", Type: tgc.DM}},
		selected: map[int64]bool{},
		mode:     mode,
	}
	m.recomputeView()
	return m
}

func TestViewAlwaysFillsHeightWithFooterPinned(t *testing.T) {
	for _, md := range []mode{modeMenu, modeList, modeDetail, modeStats, modeSettings, modeHelp} {
		m := viewModel(md)
		out := m.View()
		if got := lipgloss.Height(out); got != m.height {
			t.Errorf("mode %v: View height = %d, want %d", md, got, m.height)
		}
	}
}

func TestViewListFooterPinnedToBottom(t *testing.T) {
	m := viewModel(modeList)
	lines := strings.Split(m.View(), "\n")
	last := lines[len(lines)-1]
	if !strings.Contains(last, "quit") {
		t.Fatalf("bottom line should be the footer: %q", last)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/ui/ -run TestView -v`
Expected: FAIL — current `View` does not guarantee height (no frame wrapping for most modes).

- [ ] **Step 3a: Replace View() in model.go**

Replace the entire `View` function (lines ~286-315) with:

```go
func (m *Model) View() string {
	if m.width == 0 {
		return "loading…"
	}
	var content, footer string
	switch m.mode {
	case modeMenu:
		content, footer = m.menuContent(), m.menuFooter()
	case modeHelp:
		content, footer = m.helpContent(), m.helpFooter()
	case modeFilter, modeList:
		content, footer = m.listContent(), m.footerView()
	case modeDetail:
		content, footer = m.detailContent(), m.footerView()
	case modeConfirm:
		content, footer = m.confirmView(), m.simpleFooter("y confirm · n cancel")
	case modeRunning:
		content, footer = m.runningView(), m.simpleFooter("running… please wait")
	case modeSummary:
		content, footer = m.summaryView(), m.simpleFooter("press any key to return")
	case modeLoadingAll:
		content, footer = m.loadingAllView(), m.simpleFooter("esc cancel · q quit")
	case modeStats:
		content, footer = m.statsView(), m.simpleFooter("esc back · q quit")
	case modeSettings:
		content, footer = m.settingsView(), m.simpleFooter("d dry-run · r revoke · esc back")
	default:
		content, footer = m.listContent(), m.footerView()
	}
	return frame(m.brandBar(), content, footer, m.height)
}
```

- [ ] **Step 3b: Delete the now-dead menuView**

In `internal/ui/menu.go`, delete the entire `menuView` function (the old one that returned banner + items + its own status bar). `menuContent` replaces it.

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/ui/ -run TestView -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/ui/model.go internal/ui/menu.go internal/ui/view_test.go
git commit -m "ui: frame every screen so the footer is always pinned and visible"
```

---

## Task 11: Full verification & manual smoke

**Files:** none (verification only)

- [ ] **Step 1: Run the entire test suite**

Run: `go test ./...`
Expected: PASS across all packages. If the Go module proxy is flaky in this sandbox, fetch deps sequentially with retries first (see memory note `go-proxy-flaky`), then re-run.

- [ ] **Step 2: Vet and build the binary**

Run: `go vet ./internal/ui/... && go build -o tg-cleaner .`
Expected: no vet errors; binary builds.

- [ ] **Step 3: Manual smoke (offline, no Telegram login required)**

Confirm the binary starts and renders. Run with a short timeout so it self-exits:

Run: `timeout 3 ./tg-cleaner --help`
Expected: help text prints (CLI path). For the TUI itself, note that it requires `TG_API_ID`/`TG_API_HASH` and a login, so a full interactive run is the user's manual step. Confirm the build is current.

- [ ] **Step 4: Confirm the footer behavior against the original bug**

Re-read `internal/ui/footer.go` and `internal/ui/layout.go` and verify by inspection:
- `footerLines` always returns exactly 2 lines, each truncated to `width`.
- `frame` renders content to exactly `height-3` lines and appends the footer last.

These are covered by `TestFooterLinesAlwaysTwoLinesWithinWidth`, `TestFrameIsExactlyHeightAndPinsFooter`, and `TestViewAlwaysFillsHeightWithFooterPinned`.

- [ ] **Step 5: Final commit (if any stray changes)**

```bash
git add -A
git commit -m "ui: TUI overhaul — sticky footer, two-pane layout, sort/select functions" || echo "nothing to commit"
```

---

## Self-Review Notes

- **Spec coverage:** sticky 2-line footer (Tasks 2,3,10), two-pane + responsive collapse (Task 8), scrollbar + counts (Tasks 4,8,9), help overlay (Tasks 6,9,10), sort + selected-only (Tasks 5,6), range + invert (Tasks 5,6), theme additions (Task 1), framed other screens (Task 10), shared `dialogDetailBody` (Task 7). All covered.
- **Type consistency:** `sortMode`/`sort` field, `rangeActive`/`rangeAnchor`/`rangeSnapshot`, `helpReturn`, `modeHelp`, `rowLine(vi, width int)`, `dialogDetailBody(d, width)`, `listContent`/`leftPane`/`rightPane`/`rowsBlock`/`listTitle`, `footerLines`/`footerView`/`simpleFooter`/`menuFooter`/`menuContent`/`helpContent`/`helpFooter`/`updateHelp` — names are used identically across tasks.
- **Compile continuity:** signature changes (`rowLine`, removal of `detailView`/`menuView`/old list funcs) are paired with their caller updates in the same task; `updateHelp` is added in Task 6 to avoid a forward reference; `detailContent`'s `listContent` fallback is stubbed in Task 7 and restored in Task 8.
