package actions

import (
	"errors"
	"strings"
	"testing"

	tgc "tg-cleaner/internal/tg"
)

func TestFormatOutcome(t *testing.T) {
	act := Action{Name: "Delete", Verb: "delete", Past: "deleted"}
	d := tgc.Dialog{Name: "Foo Group", Type: tgc.Group}

	cases := []struct {
		name      string
		o         Outcome
		wantSym   string
		wantLabel string
		wantTail  string // substring that must appear (empty = none required)
	}{
		{"ok", Outcome{Dialog: d, Status: "ok"}, "✓", "deleted", ""},
		{"dry", Outcome{Dialog: d, Status: "would-delete"}, "~", "would delete", ""},
		{"failed", Outcome{Dialog: d, Status: "failed", Err: errors.New("PEER_FLOOD")}, "✗", "failed", "PEER_FLOOD"},
		{"skipped", Outcome{Dialog: d, Status: "skipped", Err: errors.New("not applicable")}, "–", "skipped", "not applicable"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			line := FormatOutcome(act, c.o, 2, 5)
			if !strings.HasPrefix(line, c.wantSym+" ") {
				t.Fatalf("line %q must start with symbol %q", line, c.wantSym)
			}
			if !strings.Contains(line, c.wantLabel) {
				t.Fatalf("line %q must contain label %q", line, c.wantLabel)
			}
			if !strings.Contains(line, "Foo Group") {
				t.Fatalf("line %q must contain the name", line)
			}
			if !strings.Contains(line, "(group)") {
				t.Fatalf("line %q must contain lowercased type", line)
			}
			if !strings.Contains(line, "[2/5]") {
				t.Fatalf("line %q must contain the counter", line)
			}
			if c.wantTail != "" && !strings.Contains(line, c.wantTail) {
				t.Fatalf("line %q must contain detail %q", line, c.wantTail)
			}
		})
	}
}
