package ui

import (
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
