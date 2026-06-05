package ui

import (
	"testing"
)

func TestSettingsToggles(t *testing.T) {
	m := &Model{mode: modeSettings}
	m.updateSettings(key("d"))
	if !m.dryRun {
		t.Fatal("d should toggle dry-run on")
	}
	m.updateSettings(key("r"))
	if !m.revoke {
		t.Fatal("r should toggle revoke on")
	}
	m.updateSettings(key("d"))
	if m.dryRun {
		t.Fatal("d should toggle dry-run back off")
	}
}

func TestSettingsEscReturnsToMenu(t *testing.T) {
	m := &Model{mode: modeSettings}
	m.updateSettings(keyType())
	if m.mode != modeMenu {
		t.Fatalf("mode = %v, want modeMenu", m.mode)
	}
}
