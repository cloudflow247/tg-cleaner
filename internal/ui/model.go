// Package ui implements the full-screen Bubble Tea TUI for browsing, filtering,
// selecting, and bulk-managing Telegram dialogs.
package ui

import (
	"context"
	"fmt"
	"os"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/gotd/td/tg"

	"tg-cleaner/internal/actions"
	tgc "tg-cleaner/internal/tg"
	"tg-cleaner/internal/theme"
)

type mode int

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
	modeHelp
	modePalette
)

// Model is the root Bubble Tea model.
type Model struct {
	ctx    context.Context
	api    *tg.Client
	selfID int64

	dialogs  []tgc.Dialog
	view     []int          // indices into dialogs matching the active filter
	selected map[int64]bool // dialog ID -> selected
	cursor   int            // index into view
	top      int            // first visible row (index into view)
	mode     mode
	dryRun   bool
	revoke   bool // delete-for-everyone, toggled in Settings

	menuCursor    int
	pendingIntent intent // set while modeLoadingAll drains pages
	returnMode    mode   // where summary/confirm-cancel returns to

	pager     *tgc.Pager // lazy dialog loader
	loading   bool       // a page fetch is in flight
	allLoaded bool       // pager exhausted

	filter      tgc.Filter
	filterStr   string
	filterInput textinput.Model

	sort             sortMode
	sortDesc         bool
	showSelectedOnly bool
	rangeActive      bool
	rangeAnchor      int
	rangeSnapshot    map[int64]bool
	helpReturn       mode

	paletteInput  textinput.Model
	paletteCursor int

	pending        actions.Action // action awaiting confirmation
	pendingTargets []tgc.Dialog   // snapshot of dialogs the pending action will hit
	result         *actions.Result

	progDone, progTotal int
	runLog              []runLine
	progCh              chan progressMsg

	width, height int
	status        string
	err           error
}

// Run starts the TUI program and blocks until the user quits. Dialogs are loaded
// lazily from the pager once the program is running, so the UI appears
// immediately rather than after every page is fetched.
func Run(ctx context.Context, api *tg.Client, selfID int64, dryRun bool) error {
	ti := textinput.New()
	ti.Placeholder = "name… or --type=group --muted --unread --service --empty"
	ti.Prompt = "/ "

	m := &Model{
		ctx:         ctx,
		api:         api,
		selfID:      selfID,
		selected:    make(map[int64]bool),
		mode:        modeMenu,
		dryRun:      dryRun,
		filterInput: ti,
		pager:       tgc.NewPager(selfID),
	}

	_, err := tea.NewProgram(m, tea.WithAltScreen(), tea.WithContext(ctx)).Run()
	return err
}

// Init kicks off the first page load.
func (m *Model) Init() tea.Cmd {
	m.loading = true
	return m.loadNextCmd()
}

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

// pageMsg delivers a lazily-fetched batch of dialogs into the event loop.
type pageMsg struct {
	dialogs []tgc.Dialog
	done    bool
	err     error
}

// loadNextCmd fetches the next page from the pager off the UI goroutine.
func (m *Model) loadNextCmd() tea.Cmd {
	pager, ctx, api := m.pager, m.ctx, m.api
	return func() tea.Msg {
		page, err := pager.Next(ctx, api)
		return pageMsg{dialogs: page, done: pager.Done(), err: err}
	}
}

// maybeLoadMore requests another page when the bottom of the loaded data is
// visible (or reachable) and more remains. Returns nil when no load is needed.
func (m *Model) maybeLoadMore() tea.Cmd {
	if m.loading || m.allLoaded {
		return nil
	}
	if len(m.view) == 0 || m.cursor+m.rows() >= len(m.view) {
		m.loading = true
		return m.loadNextCmd()
	}
	return nil
}

func (m *Model) filterRaw() string { return m.filterStr }

// contentHeight is the rows available between the 1-line brand bar and the
// 2-line footer.
func (m *Model) contentHeight() int {
	h := m.height - 1 - 2
	if h < 1 {
		h = 1
	}
	return h
}

// filterBarHeight is the height of the live filter bar shown above the panes in
// filter mode: one input line plus FilterBar's bottom border. It is subtracted
// from the visible-row budget so scrolling and rendering agree (see rows).
const filterBarHeight = 2

// rows is the number of dialog rows visible inside the list pane (content area
// minus the pane border (2) and title (1), and the filter bar when in filter
// mode). clampScroll, maybeLoadMore, paging and rowsBlock all derive from this
// single value so the cursor can never scroll outside the rendered window.
func (m *Model) rows() int {
	r := m.contentHeight() - 4
	if m.mode == modeFilter {
		r -= filterBarHeight
	}
	if r < 1 {
		r = 1
	}
	return r
}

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

func (m *Model) clampScroll() {
	if m.cursor < m.top {
		m.top = m.cursor
	}
	if m.cursor >= m.top+m.rows() {
		m.top = m.cursor - m.rows() + 1
	}
	if m.top < 0 {
		m.top = 0
	}
}

// currentDialog returns the dialog under the cursor, or false if the view is empty.
func (m *Model) currentDialog() (tgc.Dialog, bool) {
	if m.cursor < 0 || m.cursor >= len(m.view) {
		return tgc.Dialog{}, false
	}
	return m.dialogs[m.view[m.cursor]], true
}

// actionTargets returns the dialogs a bulk action applies to: every selected
// dialog, or the dialog under the cursor when nothing is selected.
func (m *Model) actionTargets() []tgc.Dialog {
	if len(m.selected) > 0 {
		var ts []tgc.Dialog
		for _, d := range m.dialogs {
			if m.selected[d.ID] {
				ts = append(ts, d)
			}
		}
		return ts
	}
	if d, ok := m.currentDialog(); ok {
		return []tgc.Dialog{d}
	}
	return nil
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.clampScroll()
		return m, m.maybeLoadMore()

	case pageMsg:
		m.loading = false
		if msg.err != nil {
			m.err = msg.err
			m.status = "load error: " + msg.err.Error()
			// Don't strand the user on the drain screen — surface the error on
			// the menu, where the status line is visible and input works again.
			if m.mode == modeLoadingAll {
				m.pendingIntent = intentNone
				m.mode = modeMenu
			}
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
			return m.updateLoadingAll(msg)
		case modeStats:
			return m.updateStats(msg)
		case modeSettings:
			return m.updateSettings(msg)
		case modeHelp:
			return m.updateHelp(msg)
		case modePalette:
			return m.updatePalette(msg)
		case modeSummary:
			m.mode = m.returnMode
			m.result = nil
			return m, m.maybeLoadMore()
		default:
			return m.updateList(msg)
		}
	}
	return m, nil
}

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
	case modePalette:
		content, footer = m.paletteContent(), m.simpleFooter("↑↓ move · enter run · esc cancel")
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

// --- list-mode key handling --------------------------------------------------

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
		m.commitRange() // anchor is a view index; reordering would dangle it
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
	case "o":
		m.commitRange() // anchor is a view index; refiltering would dangle it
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
	case ":", "ctrl+k":
		return m, m.openPalette()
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
	}
	return m, m.maybeLoadMore()
}

func (m *Model) move(delta int) {
	m.cursor += delta
	if m.cursor < 0 {
		m.cursor = 0
	}
	if m.cursor >= len(m.view) {
		m.cursor = len(m.view) - 1
	}
	m.clampScroll()
}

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

// applyResult prunes the dialog list and selection after a (non-dry) run so the
// UI never shows ghosts of chats that were deleted or left.
func (m *Model) applyResult(r actions.Result) {
	if m.dryRun {
		return
	}
	removesDialog := m.pending.Verb == "delete" || m.pending.Verb == "leave"
	removed := make(map[int64]bool)
	if removesDialog {
		for _, o := range r.Outcomes {
			if o.Status == "ok" {
				removed[o.Dialog.ID] = true
			}
		}
	}

	// Clear the whole selection after every run.
	m.selected = make(map[int64]bool)

	if len(removed) == 0 {
		return
	}
	kept := m.dialogs[:0]
	for _, d := range m.dialogs {
		if !removed[d.ID] {
			kept = append(kept, d)
		}
	}
	m.dialogs = kept
	m.recomputeView()
}

func (m *Model) exportSelected() {
	targets := m.actionTargets()
	out, err := actions.ExportDialogs(targets, "json")
	if err != nil {
		m.status = "export failed: " + err.Error()
		return
	}
	path := "tg-cleaner-export.json"
	if err := os.WriteFile(path, []byte(out), 0o644); err != nil {
		m.status = "export failed: " + err.Error()
		return
	}
	m.status = fmt.Sprintf("exported %d dialogs → %s", len(targets), path)
}
