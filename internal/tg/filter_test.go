package tg

import "testing"

func TestParseFilterTokens(t *testing.T) {
	f := ParseFilter("--type=group --muted --unread --service --empty joined telegram")
	if f.Type == nil || *f.Type != Group {
		t.Fatalf("type: got %v", f.Type)
	}
	if !f.Muted || !f.Unread || !f.Service || !f.Empty {
		t.Fatalf("flags not all set: %+v", f)
	}
	if f.Name != "joined telegram" {
		t.Fatalf("name: got %q", f.Name)
	}
}

func TestParseFilterTypeAliases(t *testing.T) {
	for in, want := range map[string]DialogType{
		"--type=dm":      DM,
		"--type=channel": Channel,
		"--type=bot":     Bot,
	} {
		f := ParseFilter(in)
		if f.Type == nil || *f.Type != want {
			t.Errorf("%s: got %v want %v", in, f.Type, want)
		}
	}
}

func TestParseFilterDeleted(t *testing.T) {
	f := ParseFilter("--deleted")
	if !f.Deleted {
		t.Fatalf("ParseFilter(--deleted).Deleted = false, want true")
	}
}

func TestMatchesDeleted(t *testing.T) {
	f := Filter{Deleted: true}
	if !f.Matches(Dialog{Deleted: true}) {
		t.Errorf("deleted filter should match a deleted dialog")
	}
	if f.Matches(Dialog{Deleted: false}) {
		t.Errorf("deleted filter should not match a live dialog")
	}
}

func TestMatchesPredicates(t *testing.T) {
	base := Dialog{Type: Group, Name: "Dev Team", LastMessage: "Alice joined Telegram", Unread: 3, Muted: true, IsService: true, Empty: false}

	cases := []struct {
		name   string
		filter string
		dialog Dialog
		want   bool
	}{
		{"type match", "--type=group", base, true},
		{"type mismatch", "--type=dm", base, false},
		{"muted match", "--muted", base, true},
		{"muted mismatch", "--muted", Dialog{Type: DM}, false},
		{"unread match", "--unread", base, true},
		{"unread mismatch", "--unread", Dialog{Type: DM, Unread: 0}, false},
		{"service match", "--service", base, true},
		{"name substring", "dev", base, true},
		{"name case-insensitive", "TEAM", base, true},
		{"keyword in last message", "joined telegram", base, true},
		{"name fuzzy subsequence", "dvtm", base, true},
		{"no match", "zzz", base, false},
		{"empty filter matches all", "", base, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := ParseFilter(c.filter).Matches(c.dialog); got != c.want {
				t.Errorf("Matches(%q) = %v, want %v", c.filter, got, c.want)
			}
		})
	}
}
