package ui

import (
	"regexp"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	tgc "tg-cleaner/internal/tg"
)

var ansiRe = regexp.MustCompile("\x1b\\[[0-9;]*m")

func stripANSI(s string) string { return ansiRe.ReplaceAllString(s, "") }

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

func TestColumnHeaderShowsActiveSortArrow(t *testing.T) {
	m := &Model{sort: sortUnread, sortDesc: true}
	h := m.columnHeader(solveColumns(80))
	if !strings.Contains(stripANSI(h), "UNRD") {
		t.Errorf("header missing UNRD column: %q", stripANSI(h))
	}
	if !strings.Contains(h, "▼") {
		t.Errorf("header missing descending arrow: %q", h)
	}
}
