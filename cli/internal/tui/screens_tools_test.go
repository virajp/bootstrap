package tui

import "testing"

// The golden screens of the Tools tab, on the catalog of screens_test.go.

// TestToolsStart: the start screen has a required tool, a dependency, a
// selected tool, a tool that is not selected and one that is not available.
// The right pane shows the details of the tool under its cursor.
func TestToolsStart(t *testing.T) {
	s := openScreen(t, repoSide, nil)
	s.golden("tools-start")
	s.press("right", "down", "down")
	s.golden("tools-details")
	s.press("up", "up")
	s.golden("tools-details-required")
	// Space does nothing on a required tool.
	s.press("space")
	if s.m.modal != nil || s.m.changes() != 0 {
		t.Errorf("space on a required tool: a dialog %v, %d changes", s.m.modal != nil, s.m.changes())
	}
	s.press("down", "down", "down", "down", "down")
	s.golden("tools-details-not-here")
}

// TestToolsChanges: a tool that the change list adds, and one that it removes.
func TestToolsChanges(t *testing.T) {
	s := openScreen(t, repoSide, nil)
	s.press("right", "down", "down", "space")
	s.golden("tools-add")

	s = openScreen(t, repoSide, nil)
	s.press("down", "down", "right", "down", "down", "down", "space")
	s.golden("tools-remove")
}

// TestToolsSearch: the search with results, and with no result.
func TestToolsSearch(t *testing.T) {
	s := openScreen(t, repoSide, nil)
	s.press("/")
	s.typeText("planner")
	s.golden("tools-search")
	s.typeText("x")
	s.golden("tools-search-none")
}

// noTableOfDapple selects dapple only as a dependency of brill.
const noTableOfDapple = "format = 4\n[tools.fenn]\n[tools.orrin]\n[tools.vask]\n[tools.mott-east]\n[tools.brill]\n[tools.hobb]\n[tools.sorrel]\n"

// TestToolsCascade: the removal of brill takes sorrel, which needs it, and
// dapple, which has no table and which no other tool needs. fenn is required and needs orrin, so orrin
// cannot leave.
func TestToolsCascade(t *testing.T) {
	s := openScreen(t, repoSide, map[string]string{"repo/.config/bootstrap/tools.toml": noTableOfDapple})
	s.press("down", "down", "right", "space")
	s.golden("tools-cascade")
	s.press("y")
	s.golden("tools-cascade-done")

	s = openScreen(t, repoSide, nil)
	s.press("right", "down", "down", "down", "down", "space")
	s.golden("tools-cascade-locked")
}

// TestToolsCascadeParent: the dialog names the parent of each dependency. With
// brill, sorrel leaves, then dapple, which sorrel needs, then umbel, which
// dapple needs, then flimmet, which pell needs. pell is not selectable, so it has
// no line. A pack is the parent of what its tools need directly.
func TestToolsCascadeParent(t *testing.T) {
	s := openScreen(t, repoSide, map[string]string{
		"clone/repo/tools/brill/tools.toml":   repoTool("checks", "The base of the checks", "depends = []\n"),
		"clone/repo/tools/sorrel/tools.toml":  repoTool("checks", "The check of the red files", "depends = [ \"brill\", \"dapple\" ]\n"),
		"clone/repo/tools/dapple/tools.toml":  repoTool("checks", "The color table of the checks", "depends = [ \"pell\", \"umbel\" ]\n"),
		"clone/repo/tools/pell/tools.toml":    repoTool("core", "The shared parser", "depends = [ \"flimmet\" ]\nselectable = false\n"),
		"clone/repo/tools/flimmet/tools.toml": repoTool("checks", "The reader of the marks", "depends = []\n"),
		"clone/repo/tools/umbel/tools.toml":   repoTool("checks", "The names of the colors", "depends = []\n"),
		"repo/.config/bootstrap/tools.toml":   "format = 4\n[tools.fenn]\n[tools.brill]\n[tools.sorrel]\n",
	})
	s.press("down", "down", "right", "space")
	s.golden("tools-cascade-parent")
	gone, others := []string{"sorrel"}, []string{"dapple", "umbel"}
	for d, want := range map[string]string{"dapple": "kit", "umbel": "dapple"} {
		if got := s.m.parentOf(d, "kit", gone, others); got != want {
			t.Errorf("the pack kit: the parent of %s is %s, want %s", d, got, want)
		}
	}
}

// TestToolsReplace: the alternatives of vask, and the dialog that replaces the
// selected one: with no migrate script, and with one.
func TestToolsReplace(t *testing.T) {
	s := openScreen(t, repoSide, nil)
	s.press("down", "right")
	s.golden("tools-alternatives")
	s.press("down", "down", "down", "space")
	s.golden("tools-replace")
	s.press("n", "down", "down", "space")
	s.golden("tools-replace-script")
}
