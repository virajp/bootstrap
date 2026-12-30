package tui

// The start check and read-only mode: at the start, the TUI examines the
// work tree of the repository, without its submodules and the values files.
// On the Mac, the repository is the config repo. A change that is not
// committed opens a dialog: y continues in read-only mode, and each other
// key quits.

import (
	"slices"

	tea "charm.land/bubbletea/v2"

	"github.com/virajp/bootstrap/cli/internal/core"
)

// checkStart examines the repository of the side <sd>, and opens the dialog
// of read-only mode when it has a change that is not committed.
func (m *Model) checkStart(sd core.Side) {
	root := sd.Root
	if sd.Mac {
		root = sd.ConfigRepo()
	}
	if root == "" {
		return
	}
	m.startDirty = core.DirtyRepo(root, core.ValuesSkip(sd.Values))
	if len(m.startDirty) == 0 {
		return
	}
	body := []line{{text("These files have changes that are not committed:")}}
	for _, d := range m.startDirty {
		body = append(body, line{styled("! ", stLock), text(m.home(d))})
	}
	body = append(body, line{},
		line{styled("Commit or discard them to apply a change.", stDim)},
		line{text("Continue in read-only mode? [y/N]")})
	m.modal = &modal{
		title: "Not committed",
		warn:  true,
		width: 72,
		body:  body,
		keys:  "y read-only  ↑↓ scroll  any other key quits",
		onKey: func(m *Model, k tea.KeyPressMsg) tea.Cmd {
			switch k.String() {
			case "up":
				m.modal.scroll(-1)
				return nil
			case "down":
				m.modal.scroll(1)
				return nil
			case "y":
				m.modal, m.readOnly = nil, true
				m.resize()
				return nil
			}
			return tea.Quit
		},
	}
}

// refused tells if read-only mode refuses the key <k>: each key that
// changes the change list (space, e, a, n, d, m, p), the review (r) and its key k. The
// check (c) works. In a search, a letter is text.
func (m *Model) refused(k tea.KeyPressMsg) bool {
	if !m.readOnly {
		return false
	}
	s := k.String()
	if m.cur == toolsTab && m.search {
		return s == "space"
	}
	return slices.Contains([]string{"space", "e", "a", "n", "d", "m", "p", "k", "r"}, s)
}
