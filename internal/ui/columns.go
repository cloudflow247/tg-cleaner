package ui

// colLayout holds the resolved per-column widths for the cockpit list, derived
// from the available inner width. Columns drop out as the terminal narrows:
// SEL drops first, then UNREAD, leaving cursor+TYPE+NAME always present.
type colLayout struct {
	cursor     int // leading cursor/▌ gutter (always 2)
	typ        int // TYPE tag column
	name       int // flexible NAME column (gets the slack)
	unread     int // UNREAD column (0 when hidden)
	sel        int // SEL column (0 when hidden)
	showUnread bool
	showSel    bool
}

const (
	colCursorW = 2
	colTypeW   = 4 // "grp" + pad
	colUnreadW = 5 // up to 4 digits + pad
	colSelW    = 4 // " ✓ " + pad
	colGapW    = 1 // single space between columns
)

// total is the sum of all visible column widths plus inter-column gaps.
func (l colLayout) total() int {
	w := l.cursor + colGapW + l.typ + colGapW + l.name
	if l.showUnread {
		w += colGapW + l.unread
	}
	if l.showSel {
		w += colGapW + l.sel
	}
	return w
}

// solveColumns fits the columns into inner width w. NAME absorbs the remaining
// space; below thresholds the optional columns are dropped so NAME stays usable.
func solveColumns(w int) colLayout {
	if w < 1 {
		w = 1
	}
	l := colLayout{cursor: colCursorW, typ: colTypeW, showUnread: true, showSel: true, unread: colUnreadW, sel: colSelW}

	// Minimum NAME width we want before sacrificing optional columns.
	const nameMin = 10

	fixed := func(ll colLayout) int { return ll.total() - ll.name }

	l.name = w - fixed(l)
	if l.name < nameMin {
		l.showSel = false
		l.sel = 0
		l.name = w - fixed(l)
	}
	if l.name <= nameMin {
		l.showUnread = false
		l.unread = 0
		l.name = w - fixed(l)
	}
	if l.name < 1 {
		l.name = 1
	}
	return l
}
