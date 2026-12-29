package tui

import (
	tea "charm.land/bubbletea/v2"

	"github.com/virajp/bootstrap/cli/internal/core"
	"github.com/virajp/bootstrap/cli/internal/fail"
)

// The migration at the start (D18): with a step that did not run, the TUI cannot
// read the values. It asks "Show the migration?", shows `Review · migration`,
// and reads the values after its Apply. Until then, there is no state, and each
// function of the review and of its forms reads the plan (Model.sel).

// migrating tells if the migration is not done yet, so there is no state.
func (m *Model) migrating() bool { return m.opt.Migrate && m.state == nil }

// migrateModal asks if the TUI shows the migration. y plans it, and any other
// key quits.
func (m *Model) migrateModal() *modal {
	return &modal{
		title: "A migration waits",
		warn:  true,
		width: 76,
		body: []line{
			{text(core.CmdName(m.opt.Side.Mac, "migrate") + " has a change to make. The TUI needs it first.")},
			{},
			{text("Show the migration? [y/N]")},
		},
		keys: "y show the migration  any other key quits",
		onKey: func(m *Model, k tea.KeyPressMsg) tea.Cmd {
			if k.String() == "y" {
				return m.planAgain(&review{kind: ofMigration}, false)
			}
			return tea.Quit
		},
	}
}

// endModal shows the problem <err>, after which the TUI cannot go on: a key ends
// it with the code of the problem.
func (m *Model) endModal(err error) *modal {
	d := errModal(err)
	d.body[len(d.body)-1] = line{styled("Press any key to quit.", stDim)}
	d.keys = "any key quits"
	d.onKey = func(m *Model, _ tea.KeyPressMsg) tea.Cmd {
		m.code = failCode(fail.CodeOf(err))
		return tea.Quit
	}
	return d
}

// failCode gives the code <c> of a failure, which is never 0.
func failCode(c fail.Code) fail.Code {
	if c == fail.OK {
		return fail.Other
	}
	return c
}
