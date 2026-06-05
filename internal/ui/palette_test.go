package ui

import "testing"

func TestFuzzyMatchSubsequence(t *testing.T) {
	if !fuzzyMatch("dl", "delete") {
		t.Error("dl should match delete")
	}
	if !fuzzyMatch("", "anything") {
		t.Error("empty query matches everything")
	}
	if fuzzyMatch("xz", "delete") {
		t.Error("xz should not match delete")
	}
	if !fuzzyMatch("MUTE", "mute chat") {
		t.Error("match should be case-insensitive")
	}
}

func TestCommandRegistryHasCoreActions(t *testing.T) {
	cmds := paletteCommands()
	want := map[string]bool{"delete": false, "leave": false, "mute": false, "sort: name": false, "filter: unread": false}
	for _, c := range cmds {
		if _, ok := want[c.title]; ok {
			want[c.title] = true
		}
	}
	for title, found := range want {
		if !found {
			t.Errorf("registry missing command %q", title)
		}
	}
}

func TestFilterCommandsNarrows(t *testing.T) {
	all := paletteCommands()
	got := filterCommands(all, "mute")
	if len(got) == 0 || len(got) >= len(all) {
		t.Errorf("filterCommands(mute) returned %d of %d", len(got), len(all))
	}
}
