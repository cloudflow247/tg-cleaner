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

// runeIndex returns the rune offset of sub in s (-1 if absent), so display-column
// comparisons aren't thrown off by multibyte glyphs.
func runeIndex(s, sub string) int {
	b := strings.Index(s, sub)
	if b < 0 {
		return -1
	}
	return len([]rune(s[:b]))
}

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

// TestColumnHeaderAlignsWithRows guards against the header and data rows being
// solved at different widths (the header must reserve the same scrollbar gutter
// the rows do, or the UNRD/SEL columns drift one cell out of line).
func TestColumnHeaderAlignsWithRows(t *testing.T) {
	m := &Model{
		width:    80, // single-pane (< paneThreshold)
		height:   24,
		dialogs:  []tgc.Dialog{{ID: 1, Name: "Alice", Type: tgc.DM, Unread: 7}},
		selected: map[int64]bool{},
		mode:     modeList,
	}
	m.recomputeView()
	lines := strings.Split(stripANSI(m.leftPane(m.width, m.contentHeight())), "\n")

	var header, row string
	for _, ln := range lines {
		if strings.Contains(ln, "UNRD") {
			header = ln
		}
		if strings.Contains(ln, "Alice") {
			row = ln
		}
	}
	if header == "" || row == "" {
		t.Fatalf("could not find header/row lines in pane:\n%s", strings.Join(lines, "\n"))
	}

	// Compare rune offsets, not byte offsets: the ▌ cursor glyph is multibyte, so
	// strings.Index would misreport the row's column position.
	idxUNRD := runeIndex(header, "UNRD") // left edge of the UNRD column
	idx7 := runeIndex(row, "7")          // unread value, right-aligned in its column
	// UNRD is left-aligned at the column start; the digit sits at the column end,
	// so the gap between them is exactly (column width - 1) when aligned.
	want := solveColumns(m.width-3).unread - 1 // inner(width-2) minus scrollbar gutter
	if got := idx7 - idxUNRD; got != want {
		t.Errorf("UNRD column misaligned: header→value gap = %d, want %d\nheader: %q\nrow:    %q", got, want, header, row)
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
