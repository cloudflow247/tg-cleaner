package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"tg-cleaner/internal/actions"
	tgc "tg-cleaner/internal/tg"
	"tg-cleaner/internal/theme"
)

// progressMsg streams a bulk run's progress into the Bubble Tea loop. A message
// with finished=true carries the final Result.
type progressMsg struct {
	done, total int
	name        string
	finished    bool
	result      actions.Result
}

// waitForProgress reads the next streamed message from the runner channel.
func waitForProgress(ch chan progressMsg) tea.Cmd {
	return func() tea.Msg {
		msg, ok := <-ch
		if !ok {
			return progressMsg{finished: true}
		}
		return msg
	}
}

// updateConfirm handles the y/N confirmation prompt.
func (m *Model) updateConfirm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "y", "Y":
		return m.startAction()
	case "n", "N", "esc":
		m.mode = modeList
		m.status = "cancelled"
		return m, nil
	}
	return m, nil
}

// startAction launches the bulk run in a goroutine, streaming progress back.
func (m *Model) startAction() (tea.Model, tea.Cmd) {
	targets := m.actionTargets()
	if len(targets) == 0 {
		m.mode = modeList
		return m, nil
	}
	act := m.pending
	opts := actions.Options{DryRun: m.dryRun}
	ch := make(chan progressMsg, 32)
	m.progCh = ch
	m.mode = modeRunning
	m.progDone, m.progTotal, m.progName = 0, len(targets), ""

	go func() {
		res := actions.RunBulk(m.ctx, m.api, act, targets, opts, func(done, total int, d tgc.Dialog) {
			ch <- progressMsg{done: done, total: total, name: d.Name}
		})
		ch <- progressMsg{finished: true, result: res}
		close(ch)
	}()

	return m, waitForProgress(ch)
}

func (m *Model) confirmView() string {
	targets := m.actionTargets()
	verb := strings.ToUpper(m.pending.Name)

	var b strings.Builder
	if m.dryRun {
		fmt.Fprintf(&b, "%s  (DRY-RUN — no changes will be made)\n\n", theme.Highlight.Render(verb))
	} else {
		fmt.Fprintf(&b, "%s\n\n", theme.Error.Render(verb+" — this cannot be undone"))
	}
	fmt.Fprintf(&b, "About to %s %d chat(s):\n\n", m.pending.Verb, len(targets))

	show := targets
	if len(show) > 8 {
		show = show[:8]
	}
	for _, d := range show {
		fmt.Fprintf(&b, "  %s %s\n", d.Type.Icon(), truncate(d.Name, 50))
	}
	if len(targets) > len(show) {
		fmt.Fprintf(&b, "  … and %d more\n", len(targets)-len(show))
	}
	fmt.Fprintf(&b, "\nProceed? %s", theme.Highlight.Render("[y/N]"))

	return theme.Border.Width(min(m.width-4, 70)).Render(b.String())
}

func (m *Model) runningView() string {
	bar := progressBar(m.progDone, m.progTotal, 30)
	body := fmt.Sprintf("%s %s\n\n%s %d / %d\n%s",
		theme.Highlight.Render(strings.Title(m.pending.Verb)+"ing…"),
		theme.Dim.Render(m.progName),
		bar, m.progDone, m.progTotal,
		theme.Dim.Render(oneLine(m.progName)))
	return theme.Border.Width(min(m.width-4, 60)).Render(body)
}

func (m *Model) summaryView() string {
	r := m.result
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n\n", theme.Highlight.Render("Summary"))
	fmt.Fprintf(&b, "  ✓ succeeded : %d\n", r.OK)
	fmt.Fprintf(&b, "  ✗ failed    : %d\n", r.Failed)
	fmt.Fprintf(&b, "  – skipped   : %d\n\n", r.Skipped)

	shown := 0
	for _, o := range r.Outcomes {
		if o.Status == "failed" || o.Status == "skipped" {
			fmt.Fprintf(&b, "  %-8s %s — %v\n", o.Status, truncate(o.Dialog.Name, 30), o.Err)
			shown++
			if shown >= 10 {
				break
			}
		}
	}
	fmt.Fprintf(&b, "\nPress any key to return.")
	return theme.Border.Width(min(m.width-4, 70)).Render(b.String())
}

func progressBar(done, total, width int) string {
	if total <= 0 {
		total = 1
	}
	filled := done * width / total
	if filled > width {
		filled = width
	}
	return theme.Highlight.Render(strings.Repeat("█", filled)) +
		theme.Dim.Render(strings.Repeat("░", width-filled))
}
