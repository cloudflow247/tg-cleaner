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
// Gaps are only inserted between consecutive non-zero columns.
func (l colLayout) total() int {
	cols := []int{l.cursor, l.typ, l.name}
	if l.showUnread {
		cols = append(cols, l.unread)
	}
	if l.showSel {
		cols = append(cols, l.sel)
	}
	sum := 0
	prev := false
	for _, c := range cols {
		if c > 0 {
			if prev {
				sum += colGapW
			}
			sum += c
			prev = true
		}
	}
	return sum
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

	// overhead returns the width consumed by all columns except name, plus the
	// gap that will precede name if any preceding column is non-zero.
	overhead := func(ll colLayout) int {
		saved := ll.name
		ll.name = 0
		base := ll.total()
		ll.name = 0
		// If there will be a preceding column, count the gap before name.
		if ll.cursor > 0 || ll.typ > 0 {
			base += colGapW
		}
		_ = saved
		return base
	}

	l.name = w - overhead(l)
	if l.name < nameMin {
		l.showSel = false
		l.sel = 0
		l.name = w - overhead(l)
	}
	if l.name <= nameMin {
		l.showUnread = false
		l.unread = 0
		l.name = w - overhead(l)
	}
	if l.name < 1 {
		l.name = 1
	}
	// Final backstop: never report a layout wider than w. At pathologically
	// small widths the fixed columns alone may not fit, so shed columns (then
	// the TYPE tag, then the cursor gutter) until total() fits.
	for l.total() > w {
		switch {
		case l.showSel:
			l.showSel, l.sel = false, 0
		case l.showUnread:
			l.showUnread, l.unread = false, 0
		case l.name > 1:
			l.name--
		case l.name > 0:
			l.name = 0
		case l.typ > 0:
			l.typ = 0
		case l.cursor > 0:
			l.cursor--
		default:
			return l
		}
	}
	return l
}
