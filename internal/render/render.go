// Package render gives the CLI subcommands TTY-aware output: rich, colored
// tables when attached to a terminal; clean, ANSI-free text when piped. The
// Renderer's TTY/NoColor fields are plain bools so tests can force either path.
package render

import (
	"encoding/json"
	"os"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
	"golang.org/x/term"

	"tg-cleaner/internal/theme"
)

// Renderer decides how command output is formatted.
type Renderer struct {
	TTY     bool // stdout is an interactive terminal
	NoColor bool // --no-color or NO_COLOR was set
}

// Detect builds a Renderer from the real stdout plus a forced-plain override
// (from a --plain flag). NO_COLOR (any value) disables color per the standard.
func Detect(forcePlain bool) Renderer {
	tty := term.IsTerminal(int(os.Stdout.Fd())) && !forcePlain
	_, noColor := os.LookupEnv("NO_COLOR")
	return Renderer{TTY: tty, NoColor: noColor || forcePlain}
}

// ColorEnabled reports whether ANSI styling should be emitted.
func (r Renderer) ColorEnabled() bool { return r.TTY && !r.NoColor }

// Table renders headers + rows. On a color terminal it draws a bordered,
// accent-styled table; otherwise it emits tab-separated rows with no ANSI so the
// output stays pipe- and grep-friendly. styleCell may be nil; when set it is
// called with (rowIndex, colIndex) and returns a style for that cell (rowIndex
// -1 is the header row).
func (r Renderer) Table(headers []string, rows [][]string, styleCell func(row, col int) lipgloss.Style) string {
	if !r.ColorEnabled() {
		var b []byte
		for _, row := range rows {
			for i, cell := range row {
				if i > 0 {
					b = append(b, '\t')
				}
				b = append(b, cell...)
			}
			b = append(b, '\n')
		}
		return string(b)
	}
	t := table.New().
		Border(lipgloss.RoundedBorder()).
		BorderStyle(theme.TableBorder).
		Headers(headers...).
		Rows(rows...).
		StyleFunc(func(row, col int) lipgloss.Style {
			if row == table.HeaderRow {
				return theme.ColHeader.Padding(0, 1)
			}
			if styleCell != nil {
				return styleCell(row, col).Padding(0, 1)
			}
			return lipgloss.NewStyle().Padding(0, 1)
		})
	return t.Render()
}

// KeyVals renders aligned "key : value" lines (used by stats in plain mode and
// as the body of a panel in rich mode).
func (r Renderer) KeyVals(pairs [][2]string) string {
	width := 0
	for _, p := range pairs {
		if len(p[0]) > width {
			width = len(p[0])
		}
	}
	var b []byte
	for _, p := range pairs {
		b = append(b, p[0]...)
		for i := len(p[0]); i < width; i++ {
			b = append(b, ' ')
		}
		b = append(b, " : "...)
		b = append(b, p[1]...)
		b = append(b, '\n')
	}
	return string(b)
}

// JSON marshals v as indented JSON with a trailing newline.
func (r Renderer) JSON(v any) (string, error) {
	out, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return "", err
	}
	return string(out) + "\n", nil
}
