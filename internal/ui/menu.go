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

// updateLoadingAll keeps the drain screen interruptible: pages keep arriving via
// pageMsg, but the user can still abort instead of being stranded.
func (m *Model) updateLoadingAll(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.pendingIntent = intentNone
		m.mode = modeMenu
		m.status = "cancelled"
	}
	return m, nil
}

func (m *Model) loadingAllView() string {
	return theme.Dim.Render(fmt.Sprintf("\n  loading all dialogs… (%d so far) · esc cancel · q quit", len(m.dialogs)))
}
