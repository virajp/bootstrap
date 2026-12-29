package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/virajp/bootstrap/cli/internal/core"
	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/repo"
)

// The check (c): a full screen with the result of core.Check, which examines
// the files on disk and not the change list (D24).

// checked is the state of the screen of the check.
type checked struct {
	res core.CheckResult
	top int // The first body line that shows.
}

// checkMsg is the end of core.Check.
type checkMsg struct{ res core.CheckResult }

// startCheck runs the check in the background, and shows the dialog
// "Checking ..." with a spinner. The dialog takes no key but ctrl+c, which
// quits: a plan and a check change the environment of the process, so they never
// run at the same time.
func (m *Model) startCheck() tea.Cmd {
	m.checking = true
	m.modal = m.waitModal("Checking ...", m.checkingBody())
	check, sd, nb := m.check, m.opt.Side, m.opt.NoBootstrap
	return func() tea.Msg { return checkMsg{res: check(sd, nb)} }
}

// waitModal gives a dialog of a step that no key but ctrl+c stops.
func (m *Model) waitModal(title string, body []line) *modal {
	return &modal{
		title: title,
		width: 56,
		body:  body,
		keys:  "ctrl+c quit",
		onKey: func(_ *Model, k tea.KeyPressMsg) tea.Cmd {
			if k.String() == "ctrl+c" {
				return tea.Quit
			}
			return nil
		},
	}
}

// checkingBody gives the body of the dialog "Checking ...", with the frame of
// the spinner of the tick.
func (m *Model) checkingBody() []line {
	f := []rune(spinFrames)
	return []line{{styled(string(f[m.tick%len(f)])+" Examining the files on disk", stPlain)}}
}

// checkEnded takes the end of core.Check, and shows its screen.
func (m *Model) checkEnded(msg checkMsg) {
	m.checking, m.modal = false, nil
	m.checked = &checked{res: msg.res}
}

// checkKey handles a key of the screen of the check.
func (m *Model) checkKey(k tea.KeyPressMsg) tea.Cmd {
	switch k.String() {
	case "esc", "q":
		m.checked = nil
	case "ctrl+c":
		return m.quit()
	case "c":
		return m.startCheck()
	case "up":
		m.checked.top = max(m.checked.top-1, 0)
	case "down":
		m.checked.top = min(m.checked.top+1, max(len(m.checkBody())-m.reviewH(), 0))
	}
	return nil
}

// checkScreen gives the lines of the screen of the check.
func (m *Model) checkScreen() []line {
	return m.fullScreen(m.checkBody(), &m.checked.top, line{styled("c check again  ↑↓ scroll  esc back", stDim)})
}

// checkTitle gives the title: passed, the count of the errors, or the exit code
// of the dry run of the Mac, then the count of the warnings.
func (m *Model) checkTitle() string {
	res := m.checked.res
	errs, warns := 0, len(res.Warnings)
	count := func(l []repo.Finding) {
		for _, f := range l {
			if f.Severity == repo.SevWarning {
				warns++
			} else {
				errs++
			}
		}
	}
	count(res.Loose)
	for _, s := range res.Stages {
		count(s.Findings)
	}
	t := " Check · "
	switch {
	case errs > 0:
		t += plural(errs, "error")
	case res.Code != fail.OK:
		t += "exit code " + itoa(int(res.Code))
	default:
		t += "passed"
	}
	if warns > 0 {
		t += " · " + plural(warns, "warning")
	}
	return t
}

// checkBody gives the lines of the body of the check: the warnings, the stages
// with their findings, the findings outside a stage, and on the Mac the lines of
// the dry run.
func (m *Model) checkBody() []line {
	res := m.checked.res
	out := []line{{styled(m.checkTitle(), stHead)}, {}}
	if n := m.changes(); n > 0 {
		out = append(out, line{styled(" The check examines the files on disk, not the "+plural(n, "change")+" of the list.", stDim)}, line{})
	}
	part := func(l []line) {
		if len(l) > 0 {
			out = append(append(out, l...), line{})
		}
	}
	var warnings, stages, loose, lines []line
	for _, w := range res.Warnings {
		warnings = append(warnings, m.markLines(w)...)
	}
	for _, s := range res.Stages {
		switch s.Status {
		case repo.StageSkipped:
			stages = append(stages, line{styled("   – ", stDim), text(s.Name), styled(" skipped", stDim)})
		case repo.StageFail:
			stages = append(stages, line{styled("   ✗ ", stRemove), text(s.Name)})
		default:
			stages = append(stages, line{styled("   ✓ ", stSel), text(s.Name)})
		}
		for _, f := range s.Findings {
			stages = append(stages, m.findingLines(f, "     ")...)
		}
	}
	for _, f := range res.Loose {
		loose = append(loose, m.findingLines(f, "   ")...)
	}
	for _, l := range res.Lines {
		l = strings.TrimRight(stripStyle(l), " ")
		if len([]rune(l)) <= m.lay.w-5 {
			lines = append(lines, line{text("   " + l)})
			continue
		}
		for _, p := range wrap(l, m.lay.w-5) {
			lines = append(lines, line{text("   " + p)})
		}
	}
	part(warnings)
	part(stages)
	part(loose)
	part(lines)
	return out[:len(out)-1]
}

// findingLines gives the finding <f> after <indent>: its mark, then
// `<path>: <message>`, or the message alone with no path.
func (m *Model) findingLines(f repo.Finding, indent string) []line {
	mark, st := "✗ ", stRemove
	if f.Severity == repo.SevWarning {
		mark, st = "! ", stLock
	}
	msg := f.Message
	if f.Path != "" {
		msg = f.Path + ": " + msg
	}
	return m.wrapped(indent+mark, st, msg)
}

// wrapped gives the text <s> after the mark <mark>, wrapped to the screen.
func (m *Model) wrapped(mark string, st lipgloss.Style, s string) []line {
	var out []line
	n := len([]rune(mark))
	for i, l := range wrap(s, m.lay.w-n-2) {
		if i > 0 {
			mark = strings.Repeat(" ", n)
		}
		out = append(out, line{styled(mark, st), text(l)})
	}
	return out
}
