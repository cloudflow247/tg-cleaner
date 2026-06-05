package ui

import "testing"

func TestPresetExpressions(t *testing.T) {
	cases := map[string]string{
		"unread":   "--unread",
		"muted":    "--muted",
		"groups":   "--type=group",
		"channels": "--type=channel",
		"deleted":  "--deleted",
	}
	for key, want := range cases {
		if got := presetExpr(key); got != want {
			t.Errorf("presetExpr(%q) = %q, want %q", key, got, want)
		}
	}
	if presetExpr("nope") != "" {
		t.Error("unknown preset should return empty string")
	}
}
