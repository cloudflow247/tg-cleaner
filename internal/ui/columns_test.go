package ui

import "testing"

func TestColumnLayoutWideKeepsAllColumns(t *testing.T) {
	lay := solveColumns(80)
	if !lay.showUnread || !lay.showSel {
		t.Fatalf("at width 80 unread+sel columns should show: %+v", lay)
	}
	if lay.name < 10 {
		t.Errorf("name column too narrow: %d", lay.name)
	}
}

func TestColumnLayoutNarrowDropsColumns(t *testing.T) {
	lay := solveColumns(24)
	if lay.showUnread {
		t.Errorf("at width 24 the unread column should be dropped: %+v", lay)
	}
	if lay.name < 1 {
		t.Errorf("name column must stay >= 1: %d", lay.name)
	}
}

func TestColumnLayoutTotalFits(t *testing.T) {
	for _, w := range []int{12, 24, 40, 60, 100, 200} {
		lay := solveColumns(w)
		if lay.total() > w {
			t.Errorf("width %d: columns total %d exceeds width", w, lay.total())
		}
	}
}

func TestColumnLayoutFitsAllWidths(t *testing.T) {
	for w := 1; w <= 300; w++ {
		if lay := solveColumns(w); lay.total() > w {
			t.Fatalf("width %d: total %d exceeds width (%+v)", w, lay.total(), lay)
		}
	}
}
