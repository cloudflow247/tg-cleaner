package ui

import (
	"fmt"

	"tg-cleaner/internal/theme"
)

// footerLines renders exactly two footer lines, each truncated to and padded to
// `width` columns so the block is always 2 lines and never wraps.
func footerLines(a, b string, width int) string {
	if width < 1 {
		width = 1
	}
	la := theme.Footer.Width(width).Render(truncate(a, width))
	lb := theme.Footer.Width(width).Render(truncate(b, width))
	return la + "\n" + lb
}

// footerView renders the context-sensitive two-line footer for the active mode.
func (m *Model) footerView() string {
	switch m.mode {
	case modeDetail:
		a := "D delete · L leave · M mute · B block · C clear · R report"
		if m.status != "" {
			a = m.status
		}
		return footerLines(a, "y copy-id · ? keys · esc back · q quit", m.width)
	case modeFilter:
		a := "type to filter · enter apply · esc keep"
		if m.status != "" {
			a = m.status
		}
		return footerLines(a, "ex: --type=group --muted --unread --service --empty", m.width)
	default:
		b := "D L M B C R act · : palette · / filter · s/S sort · F1-5 presets · ? keys · q quit"
		return footerLines(m.listFooterA(), b, m.width)
	}
}

// listFooterA is the dynamic first footer line for the list: status message,
// visual-range hint, or navigation hints plus the live selection count.
func (m *Model) listFooterA() string {
	if m.status != "" {
		return m.status
	}
	if m.rangeActive {
		return "VISUAL · move to extend · space/v commit · esc cancel"
	}
	return fmt.Sprintf("↑↓ move · space sel · v range · / filter · sel %d", len(m.selected))
}

// simpleFooter is a generic two-line footer for transient screens.
func (m *Model) simpleFooter(b string) string {
	a := ""
	if m.status != "" {
		a = m.status
	}
	return footerLines(a, b, m.width)
}

// menuFooter is the hub's footer; the status line surfaces menu messages.
func (m *Model) menuFooter() string {
	a := "↑↓ move · enter select"
	if m.status != "" {
		a = m.status
	}
	return footerLines(a, "esc/q quit", m.width)
}
