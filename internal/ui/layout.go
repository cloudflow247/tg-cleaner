package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// paneThreshold is the minimum terminal width (columns) for the two-pane list
// layout. Below it, the list collapses to a single pane.
const paneThreshold = 90

// frame composes a full screen: a top bar, a content area padded or truncated to
// exactly (height - top - footer) lines, and a footer pinned to the bottom. The
// result is always exactly `height` lines tall (for height >= top+footer+1).
func frame(top, content, footer string, height int) string {
	contentH := height - lipgloss.Height(top) - lipgloss.Height(footer)
	if contentH < 1 {
		contentH = 1
	}
	return strings.Join([]string{top, clampHeight(content, contentH), footer}, "\n")
}

// clampHeight pads short content with blank lines and truncates tall content so
// the result is exactly n lines.
func clampHeight(s string, n int) string {
	if n < 1 {
		n = 1
	}
	lines := strings.Split(s, "\n")
	if len(lines) > n {
		lines = lines[:n]
	}
	for len(lines) < n {
		lines = append(lines, "")
	}
	return strings.Join(lines, "\n")
}
