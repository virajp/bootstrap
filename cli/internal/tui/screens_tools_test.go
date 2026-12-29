package tui

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/core"
	"github.com/virajp/bootstrap/cli/internal/values"
)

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
	// Each other tool that leaves has a line, also a dependency of a dependency.
	body := plainLines(s.m.modal.body)
	eff, err := s.m.state.Effect([]core.Item{{Kind: core.RemoveTool, Names: []string{"brill", "sorrel"}}})
	if err != nil || len(eff.Removed) != 5 || eff.Removed["pell"] {
		t.Fatalf("the removal: %+v, %v", eff, err)
	}
	for d := range eff.Removed {
		if d != "brill" && !strings.Contains(body, "|- "+d+" ") {
			t.Errorf("no line of %s: %s", d, body)
		}
	}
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

// TestToolsUnneeded: dapple has a table, so it stays when brill leaves, and the
// dialog tells how to remove it. A removal with no other tool opens no dialog,
// and the review has the line.
func TestToolsUnneeded(t *testing.T) {
	s := openScreen(t, repoSide, nil)
	s.press("down", "down", "right", "space")
	s.golden("tools-cascade-unneeded")
	s.press("y")
	if !s.m.selected("dapple") || s.m.selected("brill") {
		t.Errorf("after y: dapple %v, brill %v", s.m.selected("dapple"), s.m.selected("brill"))
	}

	s = openScreen(t, repoSide, nil)
	s.cursorTo("mott-east")
	s.press("space")
	if s.m.modal != nil || !slices.Equal(s.m.effect().Unneeded, []string{"vask"}) {
		t.Fatalf("mott-east: the dialog %q, unneeded %v", s.title(), s.m.effect().Unneeded)
	}
	s.m.plan = func(sd core.Side, _ core.List, _ bool) (*core.PlanResult, error) {
		return &core.PlanResult{Side: sd, Existed: true, Unneeded: []string{"vask"}}, nil
	}
	s.press("r")
	s.run()
	if body := plainLines(s.m.reviewBody()); !strings.Contains(body, "|Warnings|! vask stays: no other tool needs it - run bootstrap remove tool vask to remove it|") {
		t.Errorf("the review: %s", body)
	}
}

// status fails when the tool under the cursor of the Tools tab does not have
// the status <want>.
func (s *screen) status(what, want string) {
	s.t.Helper()
	r, _ := s.m.curTool()
	if _, got := s.m.markOf(r.tool); got != want {
		s.t.Errorf("%s: %s is %q, want %q", what, r.tool, got, want)
	}
}

// TestToolsDependency: space on a tool that is selected only as a dependency
// selects it, and a second space takes the select back. When only a pack of the
// list selects it, space does nothing.
func TestToolsDependency(t *testing.T) {
	files := map[string]string{
		reviewTools:             noTableOfDapple,
		"clone/repo/packs.toml": repoFiles["clone/repo/packs.toml"] + "[pack.hues]\ndescription = \"The hues.\"\ndapple = {}\n",
	}
	s := openScreen(t, repoSide, files)
	s.cursorTo("dapple")
	s.status("the start", "selected as a dependency")
	s.press("space")
	s.status("space", "will add")
	if it := s.m.list.Items; len(it) != 1 || it[0].Kind != core.AddTool || !slices.Equal(it[0].Names, []string{"dapple"}) {
		t.Errorf("space: the items %+v", it)
	}
	s.counted("space", 1)
	s.press("space")
	s.status("space again", "selected as a dependency")
	s.counted("space again", 0)

	s.m.push(core.Item{Kind: core.AddPack, Names: []string{"hues"}, Projects: []string{"web"}})
	s.status("the pack", "will add")
	const why = "hues on the change list selects it."
	if b := plainLines(s.m.toolsBottom()); !strings.HasSuffix(b, "|"+why) {
		t.Errorf("the pack: the bottom pane %s", b)
	}
	s.press("space")
	if s.m.modal != nil || len(s.m.list.Items) != 1 {
		t.Errorf("space with the pack: the dialog %q, the items %+v", s.title(), s.m.list.Items)
	}
	if h := s.m.memberHint("dapple"); h != " "+why {
		t.Errorf("the hint of the member: %q", h)
	}

	// The list removes the table of dapple, and brill needs it again.
	s = openScreen(t, repoSide, nil)
	s.cursorTo("dapple")
	s.m.push(core.Item{Kind: core.RemoveTool, Names: []string{"brill", "dapple", "sorrel"}}, core.Item{Kind: core.AddTool, Names: []string{"brill"}})
	s.status("no table", "will add as a dependency")
	s.press("space")
	s.status("no table, space", "will add")
	s.press("space")
	s.status("no table, space again", "will add as a dependency")
}

// TestPacksDependency: a pack with a member that is selected only as a
// dependency is not complete, and space adds it.
func TestPacksDependency(t *testing.T) {
	s := openScreen(t, repoSide, packsWith(map[string]string{reviewTools: noTableOfDapple}))
	s.press("tab", "down", "down")
	s.golden("packs-dependency")
	s.press("space")
	if mk, st := packMarkOf(t, s.m); mk != packAdd || st != "will add 1 tool" {
		t.Errorf("space: %s %q", mk, st)
	}
	s.press("space")
	if mk, st := packMarkOf(t, s.m); mk != packSome || st != "1 tool is only a dependency" {
		t.Errorf("space again: %s %q", mk, st)
	}

	// A missing member comes first, and a required member is no dependency.
	s = openScreen(t, repoSide, map[string]string{
		reviewTools: strings.Replace(noTableOfDapple, "[tools.orrin]\n", "", 1),
		"clone/repo/packs.toml": `[pack.base]
fenn = { required = true }
orrin = { required = true }
[pack.two]
dapple = {}
orrin = {}
[pack.three]
dapple = {}
glim = {}
`,
	})
	s.press("tab", "down")
	for _, want := range []string{"1/2 1 tool is only a dependency", "0/2 some members are selected"} {
		p, _ := s.m.curPack()
		if got := p.count + " " + s.m.packStatus(p.name, p.mark); got != want || p.mark != packSome {
			t.Errorf("%s: %s %q, want %q", p.name, p.mark, got, want)
		}
		s.press("down")
	}
	if got := s.m.memberStatus("orrin"); got != packLockedS {
		t.Errorf("a required member: %q", got)
	}
}

// editPicks opens the Mac side with the cursor on kegger, which owns two
// { from } choices, and gives its picks <picks>.
func editPicks(t *testing.T, question string, picks ...core.PickState) *screen {
	t.Helper()
	s := openScreen(t, macSide, map[string]string{
		"clone/macos/tools/kegger/tools.toml": macFiles["clone/macos/tools/kegger/tools.toml"] +
			"[choices]\n\"defaults.prompt\" = { from = \"features.prompt\" }\n\"defaults.viewer\" = { from = \"features.viewer\" }\n" + question,
		"mac/macos.toml": macFiles["mac/macos.toml"] + "[tools.lomp]\n[tools.wisp]\n",
	})
	s.m.picksOf = func(_ core.Side, l core.List, _ core.Options) ([]core.PickState, error) {
		if len(l.Picks) != 0 {
			t.Errorf("the picks of the list go to PicksOf: %+v", l.Picks)
		}
		return picks, nil
	}
	s.cursorTo("kegger")
	return s
}

// TestEditPicks: e on the owner of { from } choices reads its picks, and its form
// has the questions, then the picks.
func TestEditPicks(t *testing.T) {
	const cask = "[questions.folder]\nquestion = \"Which folder has the kegs?\"\noptional = true\n"
	prompt := core.PickState{Pick: values.Pick{Owner: "kegger", Key: "defaults.prompt", From: "features.prompt", Tool: "lomp", Candidates: []string{"lomp", "wisp"}}, Set: true}
	viewer := core.PickState{Pick: viewerPick, Set: true}
	viewer.Candidates = []string{"lomp"}

	s := editPicks(t, cask, prompt, viewer)
	s.press("e")
	s.golden("form-picks-reading")
	late := s.cmd
	s.press("esc")
	if s.m.modal != nil {
		t.Fatal("esc keeps the dialog")
	}
	s.send(late())
	if s.m.form != nil {
		t.Fatal("a result after esc opens the form")
	}
	edit := func() {
		t.Helper()
		s.press("e")
		s.run()
		if s.m.form == nil {
			t.Fatalf("e: the dialog %q", s.title())
		}
	}
	edit()
	s.golden("form-picks")
	a := func(key, v string) core.PickAnswer {
		return core.PickAnswer{Tool: "kegger", Key: "defaults." + key, Value: v}
	}
	check := func(what string, n int, want ...core.PickAnswer) {
		t.Helper()
		if s.m.form != nil || !slices.Equal(s.m.list.Picks, want) {
			t.Errorf("%s: the picks %+v, want %+v", what, s.m.list.Picks, want)
		}
		s.counted(what, n)
	}
	// The wrong pick must change. The empty text clears it. The question had no
	// answer, so its empty text is an answer too, as in a form with no pick.
	s.press("enter")
	if s.m.form == nil || s.m.form.focus != 2 || s.m.form.fields[2].refused != "Give one of: lomp" {
		t.Fatal("a wrong pick is accepted")
	}
	s.answer("")
	check("a cleared pick", 1, a("viewer", ""))
	if l, _ := s.m.answerLines(s.m.itemLines(), s.m.list.Picks); plainLines(l) != "~ kegger answers: folder|~ kegger defaults.viewer has no pick" {
		t.Errorf("the review: %s", plainLines(l))
	}
	// The pick of the file must not go away.
	edit()
	s.press("tab")
	s.answer("")
	if s.m.form == nil || s.m.form.fields[1].refused != "Give one of: lomp, wisp" {
		t.Fatal("the pick of the file goes away")
	}
	s.answer("wisp")
	check("another pick", 1, a("viewer", ""), a("prompt", "wisp"))
	// The form starts with the picks of the list, and an unchanged form changes
	// nothing.
	edit()
	if got := s.m.form.picks(); !slices.Equal(got, []core.PickAnswer{a("prompt", "wisp"), a("viewer", "")}) {
		t.Errorf("the start: %+v", got)
	}
	s.press("enter")
	check("no change", 1, a("viewer", ""), a("prompt", "wisp"))
	edit()
	s.typeText("~/kegs")
	s.press("tab", "ctrl+p", "enter")
	check("the pick of the file, and an answer", 1, a("viewer", ""))
	if s.m.given()["kegger.folder"] != "~/kegs" {
		t.Errorf("the answers %+v", s.m.list.Answers)
	}
}

// TestEditPicksNone: with no pick to change, also for a pick of the overrides
// file, and after an error of the merge, the form has the other fields.
func TestEditPicksNone(t *testing.T) {
	const cask = "[questions.folder]\nquestion = \"Which folder has the kegs?\"\noptional = true\n"
	one := core.PickState{Pick: values.Pick{Owner: "kegger", Key: "defaults.prompt", Tool: "lomp", Candidates: []string{"lomp"}}}
	over := core.PickState{Pick: viewerPick, Set: true, Overridden: true}
	other := core.PickState{Pick: values.Pick{Owner: "wisp", Key: "defaults.clock", Candidates: []string{"kegger", "lomp"}}}
	s := editPicks(t, "", one, over, other)
	s.press("e")
	s.run()
	s.golden("form-picks-none")
	s.press("enter")
	s.gave(false)
	if s.m.modal != nil {
		t.Error("a key keeps the dialog")
	}
	s.counted("no change", 0)
	// With a question, the form opens with the question and the key files.
	s = editPicks(t, cask, one, over, other)
	s.press("e")
	s.run()
	if s.m.form == nil || len(s.m.form.fields) != 2 {
		t.Errorf("a question: the dialog %q", s.title())
	}

	for question, fields := range map[string]int{"": 1, cask: 2} {
		s = editPicks(t, question)
		s.m.picksOf = func(core.Side, core.List, core.Options) ([]core.PickState, error) { return nil, errors.New("no merge") }
		s.press("e")
		s.run()
		if s.title() != "Not possible" || !strings.Contains(plainLines(s.m.modal.body), "no merge") {
			t.Fatalf("an error: the dialog %q", s.title())
		}
		s.press("esc")
		n := 0
		if s.m.form != nil {
			n = len(s.m.form.fields)
		}
		if n != fields {
			t.Errorf("after the error: %d fields, want %d, the dialog %q", n, fields, s.title())
		}
	}
}

// TestEditPicksOf: e with the picks of core.PicksOf.
func TestEditPicksOf(t *testing.T) {
	t.Setenv("BOOTSTRAP_CACHE", t.TempDir())
	gives := func(n string) string {
		return macFiles["clone/macos/tools/"+n+"/tools.toml"] + "[contributes.kegger.features.prompt." + n + "]\nx = \"1\"\n"
	}
	s := openScreen(t, macSide, map[string]string{
		"clone/macos/tools/kegger/tools.toml": macFiles["clone/macos/tools/kegger/tools.toml"] + "[choices]\n\"defaults.prompt\" = { from = \"features.prompt\" }\n",
		"clone/macos/tools/lomp/tools.toml":   gives("lomp"),
		"clone/macos/tools/wisp/tools.toml":   gives("wisp"),
		"mac/macos.toml":                      "format = 3\n[tools.kegger.defaults]\nprompt = \"lomp\"\n[tools.lomp]\n",
	})
	s.m.push(core.Item{Kind: core.AddTool, Names: []string{"wisp"}})
	s.cursorTo("kegger")
	s.press("e")
	s.run()
	if s.m.form == nil {
		t.Fatalf("e: the dialog %q: %s", s.title(), plainLines(s.m.modal.body))
	}
	s.press("ctrl+n", "enter")
	if want := []core.PickAnswer{{Tool: "kegger", Key: "defaults.prompt", Value: "wisp"}}; !slices.Equal(s.m.list.Picks, want) {
		t.Errorf("the picks %+v, want %+v", s.m.list.Picks, want)
	}
	s.counted("the pick", 2)
	s.cursorTo("wisp")
	s.press("space")
	s.counted("its tool leaves", 0)
}
