package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"tg-cleaner/internal/actions"
	"tg-cleaner/internal/theme"
)

// progressMsg streams a bulk run's progress into the Bubble Tea loop. A message
// with finished=true carries the final Result; otherwise it carries one
// completed Outcome plus the running counter.
type progressMsg struct {
	done, total int
	outcome     actions.Outcome
	finished    bool
	result      actions.Result
}

// runLine is one rendered entry in the running log pane. done/total are frozen
// at the moment the outcome arrived, so each line shows the counter as it was
// when that action completed.
type runLine struct {
	o           actions.Outcome
	done, total int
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
		m.mode = m.returnMode
		m.status = "cancelled"
		return m, nil
	}
	return m, nil
}

// startAction launches the bulk run in a goroutine, streaming progress back.
func (m *Model) startAction() (tea.Model, tea.Cmd) {
	targets := m.pendingTargets
	if len(targets) == 0 {
		m.mode = modeList
		return m, nil
	}
	act := m.pending
	opts := actions.Options{DryRun: m.dryRun, Revoke: m.revoke}
	ch := make(chan progressMsg, 32)
	m.progCh = ch
	m.mode = modeRunning
	m.progDone, m.progTotal = 0, len(targets)
	m.runLog = nil

	go func() {
		res := actions.RunBulk(m.ctx, m.api, act, targets, opts, func(done, total int, o actions.Outcome) {
			ch <- progressMsg{done: done, total: total, outcome: o}
		})
		ch <- progressMsg{finished: true, result: res}
		close(ch)
	}()

	return m, waitForProgress(ch)
}

func (m *Model) confirmView() string {
	targets := m.pendingTargets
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
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n\n%s %d / %d\n",
		theme.Highlight.Render(m.pending.Name+"…"), bar, m.progDone, m.progTotal)

	// Scrolling tail: show the most recent log lines that fit the window.
	// 8 reserved rows: title(1) + blank(1) + bar(1) + newline(1) + border(2) + slack(2).
	maxLines := m.height - 8
	if maxLines < 1 {
		maxLines = 1
	}
	start := 0
	if len(m.runLog) > maxLines {
		start = len(m.runLog) - maxLines
	}
	for _, e := range m.runLog[start:] {
		line := actions.FormatOutcome(m.pending, e.o, e.done, e.total)
		fmt.Fprintf(&b, "\n%s", actions.StyleOutcome(e.o, line))
	}

	return theme.Border.Width(min(m.width-4, 70)).Render(b.String())
}

func (m *Model) summaryView() string {
	r := m.result
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n\n", theme.Highlight.Render("Summary"))
	if m.dryRun {
		fmt.Fprintf(&b, "  ~ would %-5s : %d  (DRY-RUN — nothing was changed)\n", m.pending.Verb, r.OK)
	} else {
		fmt.Fprintf(&b, "  ✓ succeeded : %d\n", r.OK)
	}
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
