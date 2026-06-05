package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"tg-cleaner/internal/theme"
)

// paneThreshold is the minimum terminal width (columns) for the two-pane list
// layout. Below it, the list collapses to a single pane.
const paneThreshold = 90

// frame composes a full screen: a top bar, a content area padded or truncated to
// fill, and a footer pinned to the bottom. The result is never taller than
// `height`; when there is room for content it is exactly `height` lines. On a
// terminal too short to hold the top bar, content, and footer, the footer wins:
// the bottom `height` lines are returned so the footer is never pushed off.
func frame(top, content, footer string, height int) string {
	topH := lipgloss.Height(top)
	footH := lipgloss.Height(footer)
	if height <= topH+footH {
		return lastLines(top+"\n"+footer, height)
	}
	contentH := height - topH - footH
	return strings.Join([]string{top, clampHeight(content, contentH), footer}, "\n")
}

// lastLines returns the final n lines of s (all of s if it has fewer).
func lastLines(s string, n int) string {
	if n < 1 {
		n = 1
	}
	lines := strings.Split(s, "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}

// scrollbarMask returns an n-element slice marking which gutter rows are the
// thumb (true) versus track (false), for a list of `total` items showing a
// window of `visible` rows starting at index `top`.
func scrollbarMask(total, visible, top, n int) []bool {
	mask := make([]bool, n)
	if n <= 0 || total <= visible || total <= 0 {
		return mask
	}
	thumb := visible * n / total
	if thumb < 1 {
		thumb = 1
	}
	if thumb > n {
		thumb = n
	}
	pos := 0
	if maxTop := total - visible; maxTop > 0 {
		pos = top * (n - thumb) / maxTop
	}
	if pos < 0 {
		pos = 0
	}
	if pos > n-thumb {
		pos = n - thumb
	}
	for i := pos; i < pos+thumb; i++ {
		mask[i] = true
	}
	return mask
}

// scrollbar renders the styled gutter glyphs for each of n rows.
func scrollbar(total, visible, top, n int) []string {
	mask := scrollbarMask(total, visible, top, n)
	out := make([]string, n)
	for i, thumb := range mask {
		if thumb {
			out[i] = theme.ScrollThumb.Render("█")
		} else {
			out[i] = theme.ScrollTrack.Render("│")
		}
	}
	return out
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
