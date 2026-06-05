package ui

import (
	"strings"
	"testing"
)

func TestFilterStatusShowsMatchCount(t *testing.T) {
	m := &Model{view: []int{0, 1, 2}} // 3 matches
	got := m.filterStatus(7)
	if !strings.Contains(got, "3/7") {
		t.Errorf("filterStatus = %q, want it to contain %q", got, "3/7")
	}
}
