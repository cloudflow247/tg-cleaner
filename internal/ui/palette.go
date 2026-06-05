package ui

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"tg-cleaner/internal/actions"
	"tg-cleaner/internal/theme"
)

// paletteCmd is one entry in the command palette. run mutates the model and may
// return a tea.Cmd (e.g. to start a confirm flow).
type paletteCmd struct {
	title string
	run   func(m *Model) (tea.Model, tea.Cmd)
}

// paletteCommands is the single registry of everything the palette can do:
// bulk actions, sorts, and filter presets. The help overlay reads from it too.
func paletteCommands() []paletteCmd {
	actionCmds := []struct {
		title string
		act   actions.Action
	}{
		{"delete", actions.Delete()},
		{"leave", actions.Leave()},
		{"mute", actions.Mute()},
		{"block", actions.Block()},
		{"clear", actions.Clear()},
		{"report", actions.Report()},
	}
	var out []paletteCmd
	for _, a := range actionCmds {
		act := a.act
		out = append(out, paletteCmd{title: a.title, run: func(m *Model) (tea.Model, tea.Cmd) {
			return m.confirmAction(act)
		}})
	}
	sorts := []struct {
		title string
		mode  sortMode
	}{
		{"sort: default", sortDefault},
		{"sort: name", sortName},
		{"sort: unread", sortUnread},
		{"sort: type", sortType},
		{"sort: muted", sortMuted},
	}
	for _, s := range sorts {
		mode := s.mode
		out = append(out, paletteCmd{title: s.title, run: func(m *Model) (tea.Model, tea.Cmd) {
			m.commitRange()
			m.sort = mode
			m.sortDesc = false
			m.recomputeView()
			m.status = "sort: " + m.sort.String()
			return m, nil
		}})
	}
	for _, p := range []string{"unread", "muted", "groups", "channels", "deleted"} {
		name := p
		out = append(out, paletteCmd{title: "filter: " + name, run: func(m *Model) (tea.Model, tea.Cmd) {
			m.applyPreset(name)
			return m, nil
		}})
	}
	out = append(out,
		paletteCmd{title: "export selection", run: func(m *Model) (tea.Model, tea.Cmd) {
			m.exportSelected()
			return m, nil
		}},
		paletteCmd{title: "clear filter", run: func(m *Model) (tea.Model, tea.Cmd) {
			m.filterStr = ""
			m.filter = tgcParse("")
			m.recomputeView()
			m.status = "filter cleared"
			return m, nil
		}},
	)
	return out
}

// fuzzyMatch reports whether query is a (case-insensitive) subsequence of s.
func fuzzyMatch(query, s string) bool {
	query = strings.ToLower(query)
	s = strings.ToLower(s)
	qi := 0
	for i := 0; i < len(s) && qi < len(query); i++ {
		if s[i] == query[qi] {
			qi++
		}
	}
	return qi == len(query)
}

// filterCommands keeps only commands whose title fuzzy-matches query.
func filterCommands(cmds []paletteCmd, query string) []paletteCmd {
	if query == "" {
		return cmds
	}
	var out []paletteCmd
	for _, c := range cmds {
		if fuzzyMatch(query, c.title) {
			out = append(out, c)
		}
	}
	return out
}

// openPalette enters palette mode with a focused, empty input.
func (m *Model) openPalette() tea.Cmd {
	ti := textinput.New()
	ti.Prompt = ": "
	ti.Placeholder = "type a command… (delete, sort, filter: unread)"
	ti.Focus()
	m.paletteInput = ti
	m.paletteCursor = 0
	m.mode = modePalette
	return textinput.Blink
}

// updatePalette handles keys while the palette is open.
func (m *Model) updatePalette(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "ctrl+c":
		m.mode = modeList
		return m, nil
	case "up", "ctrl+k":
		if m.paletteCursor > 0 {
			m.paletteCursor--
		}
		return m, nil
	case "down", "ctrl+j":
		matches := filterCommands(paletteCommands(), m.paletteInput.Value())
		if m.paletteCursor < len(matches)-1 {
			m.paletteCursor++
		}
		return m, nil
	case "enter":
		matches := filterCommands(paletteCommands(), m.paletteInput.Value())
		if len(matches) == 0 {
			m.mode = modeList
			return m, nil
		}
		if m.paletteCursor >= len(matches) {
			m.paletteCursor = len(matches) - 1
		}
		m.mode = modeList
		return matches[m.paletteCursor].run(m)
	}
	var cmd tea.Cmd
	m.paletteInput, cmd = m.paletteInput.Update(msg)
	m.paletteCursor = 0
	return m, cmd
}

// paletteContent renders the palette overlay: input + filtered command list.
func (m *Model) paletteContent() string {
	matches := filterCommands(paletteCommands(), m.paletteInput.Value())
	if m.paletteCursor >= len(matches) && len(matches) > 0 {
		m.paletteCursor = len(matches) - 1
	}
	var b strings.Builder
	b.WriteString(theme.Highlight.Render("Command Palette"))
	b.WriteString("\n")
	b.WriteString(m.paletteInput.View())
	b.WriteString("\n\n")
	shown := matches
	const maxShown = 12
	if len(shown) > maxShown {
		shown = shown[:maxShown]
	}
	for i, c := range shown {
		if i == m.paletteCursor {
			b.WriteString(theme.Highlight.Render(" ▸ " + c.title))
		} else {
			b.WriteString(theme.Dim.Render("   " + c.title))
		}
		b.WriteString("\n")
	}
	if len(matches) == 0 {
		b.WriteString(theme.Dim.Render("   no matching command"))
	}
	return theme.Border.Width(min(m.width-4, 60)).Render(b.String())
}
