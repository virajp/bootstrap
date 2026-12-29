package tui

import (
	"slices"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/core"
	"github.com/virajp/bootstrap/cli/internal/projects"
	"github.com/virajp/bootstrap/cli/internal/selection"
)

// The members that a pack leaves out (D25) and the records of a pack on the
// projects (D26).

// allPack is the pack all, the seventh pack of the list: glim and quill are new,
// hobb is in the files, and it is also a member of the nested pack loft. fenn of
// the nested pack base is required.
const allPack = `[pack.all]
description = "Each lamp and each stair."
glim = {}
"pack:loft" = {}
quill = {}
hobb = {}
"pack:base" = {}
`

// twoProjects gives the text of repo.toml with the projects api and web. Web
// records the packs <packs>.
func twoProjects(packs string) map[string]string {
	return packsProjects("[projects.api]\nfolder = \"apps/api\"\n[projects.web]\nfolder = \"apps/web\"\n" + packs)
}

// openPack opens the Packs tab with the cursor on the pack <name>. <repo> has the
// text of repo.toml, or is nil.
func openPack(t *testing.T, name string, repo map[string]string) *screen {
	t.Helper()
	files := packsWith(repo)
	files["clone/repo/packs.toml"] += allPack
	s := openScreen(t, repoSide, files)
	s.press("tab")
	s.toPack(name)
	return s
}

// toPack puts the cursor of the left pane on the pack <name>.
func (s *screen) toPack(name string) {
	s.t.Helper()
	s.press("left")
	for range 10 {
		s.press("up")
	}
	for range 10 {
		if p, _ := s.m.curPack(); p.name == name {
			return
		}
		s.press("down")
	}
	s.t.Fatalf("no pack %s", name)
}

// toMember puts the cursor of the right pane on the member <key>.
func (s *screen) toMember(key string) {
	s.t.Helper()
	s.press("right")
	for range 10 {
		s.press("up")
	}
	for range 10 {
		if r, _ := s.m.curMember(); r.key == key {
			return
		}
		s.press("down")
	}
	s.t.Fatalf("no member %s", key)
}

// members gives the key and the status of each row of the right pane.
func (s *screen) members() string {
	var out []string
	for _, r := range s.m.tabs[packsTab].right.rows {
		m := r.(memberRow)
		out = append(out, strings.Repeat(">", m.depth)+m.key+" "+m.status)
	}
	return strings.Join(out, "|")
}

// bottom gives the text of the bottom pane of the Packs tab.
func (s *screen) bottom() string { return plainLines(s.m.tabs[packsTab].bottom) }

// saysAt fails when the bottom pane does not start with the message <want>, or,
// with an empty <want>, when it has a message.
func (s *screen) saysAt(where, want string) {
	s.t.Helper()
	if s.m.said != want || !strings.HasPrefix(s.bottom(), want) || s.m.modal != nil {
		s.t.Errorf("%s: the message %q in %q, want %q", where, s.m.said, s.bottom(), want)
	}
}

// sameAsLine fails when the bottom pane of the pack does not have the exact
// commands <want>, in their order.
func (s *screen) sameAsLine(where string, want ...string) {
	s.t.Helper()
	var got []string
	for _, l := range strings.Split(s.bottom(), "|") {
		if cmd, ok := strings.CutPrefix(l, "Same as: "); ok {
			got = append(got, cmd)
		} else if len(got) > 0 && strings.HasPrefix(l, "bootstrap ") {
			got = append(got, l)
		} else if len(got) > 0 {
			got[len(got)-1] += l
		}
	}
	if !slices.Equal(got, want) {
		s.t.Errorf("%s: the commands %q, want %q", where, got, want)
	}
}

// packLines gives the lines of the section Packs of the review.
func (s *screen) packLines() string { return plainLines(s.m.changeLines()[inPacks]) }

func TestPacksLeaveOut(t *testing.T) {
	s := openPack(t, "all", nil)
	if got, want := s.members(), "glim not added|pack:loft 1/2|>wend not added|quill not added|hobb installed|pack:base 1/1|>fenn required"; got != want {
		t.Errorf("the tree %s, want %s", got, want)
	}
	s.toMember("glim")
	s.press("space")
	s.saysAt("no item", "Select the pack first")
	s.press("down")
	s.saysAt("the next key", "")

	s.press("left", "space")
	s.sameAsLine("the pack", "bootstrap add pack all --project web")
	s.toMember("glim")
	s.press("space")
	s.golden("packs-left-out")
	s.press("left")
	if _, st := packMarkOf(t, s.m); st != "will add 2 tools" {
		t.Errorf("the status %q", st)
	}
	s.sameAsLine("without glim", "bootstrap add pack all --exclude glim --project web")
	if got, want := s.packLines(), "+ all adds quill, wend|└─ record the pack all on the project web|└─ leaves out glim"; got != want {
		t.Errorf("the review %s, want %s", got, want)
	}
	s.counted("without glim", 1)

	// A nested pack leaves with all its tools, also the direct member hobb.
	s.toMember("pack:loft")
	s.press("space")
	s.golden("packs-left-out-nested")
	if got, want := s.members(), "glim left out|pack:loft left out|>wend left out|quill will add|hobb left out|pack:base 1/1|>fenn required"; got != want {
		t.Errorf("without loft %s, want %s", got, want)
	}
	for _, key := range []string{"wend", "hobb"} {
		s.toMember(key)
		s.press("space")
		s.saysAt(key, "Take back pack:loft first")
	}
	// A second space takes the members back.
	for _, key := range []string{"pack:loft", "glim"} {
		s.toMember(key)
		s.press("space")
		s.saysAt(key+" again", "")
	}
	s.press("left")
	s.sameAsLine("all back", "bootstrap add pack all --project web")

	// Installed: space does nothing.
	for _, key := range []string{"hobb", "pack:base"} {
		s.toMember(key)
		s.press("space")
		s.saysAt(key, "")
	}
	if x := s.m.list.Items[0].Exclude; len(x) != 0 {
		t.Errorf("installed: exclude %v", x)
	}
}

// TestPacksRefusedMember: a required member stays, and so does a member that
// another new member needs. The bottom pane shows the message of core.
func TestPacksRefusedMember(t *testing.T) {
	s := openPack(t, "all", nil)
	s.press("space")
	s.toMember("fenn")
	s.press("space")
	s.golden("packs-refused-member")
	s.saysAt("fenn", "fenn is required in the pack "+selection.BasePack+", so add pack cannot exclude it")

	files := packsWith(map[string]string{"clone/repo/tools/wend/tools.toml": repoTool("build", "The stairs", "depends = [ \"quill\" ]\n")})
	files["clone/repo/packs.toml"] += "[pack.stairs]\nwend = {}\nquill = {}\n"
	s = openScreen(t, repoSide, files)
	s.press("tab")
	s.toPack("stairs")
	s.press("space")
	s.toMember("quill")
	s.press("space")
	s.saysAt("needed", "quill is needed by wend - exclude wend too, or keep quill")
	// wend can leave, then quill too: the record of the pack stays.
	s.toMember("wend")
	s.press("space")
	s.toMember("quill")
	s.press("space")
	s.saysAt("both", "")
	s.press("left")
	s.sameAsLine("both", "bootstrap add pack stairs --exclude wend --exclude quill --project web")
	if _, st := packMarkOf(t, s.m); st != "will add 1 record" {
		t.Errorf("only the record: %q", st)
	}
}

// TestPacksOtherItemAdds: a member that another change adds keeps its status,
// but the pack leaves it out.
func TestPacksOtherItemAdds(t *testing.T) {
	s := openPack(t, "all", nil)
	s.m.push(core.Item{Kind: core.AddTool, Names: []string{"glim"}})
	s.press("space")
	s.toMember("glim")
	s.press("space")
	if r, _ := s.m.curMember(); r.status != "will add" || !r.out || !slices.Equal(s.m.list.Items[1].Exclude, []string{"glim"}) {
		t.Errorf("glim: %q, out %v, %+v", r.status, r.out, s.m.list.Items)
	}
	s.press("space")
	if x := s.m.list.Items[1].Exclude; len(x) != 0 {
		t.Errorf("space again: %v", x)
	}
}

// TestPacksLastMember: a pack that has nothing left to add stays as it was. On the
// repo side, a new record is something.
func TestPacksLastMember(t *testing.T) {
	s := openPack(t, "loft", packsProjects("[projects.web]\nfolder = \"apps/web\"\npacks = [ \"loft\" ]\n"))
	s.press("space")
	s.toMember("wend")
	s.press("space")
	s.saysAt("recorded", "loft is already selected")
	if x := s.m.list.Items[0].Exclude; len(x) != 0 {
		t.Errorf("recorded: %v", x)
	}

	files := map[string]string{"clone/macos/packs.toml": macFiles["clone/macos/packs.toml"] + "[pack.duo]\nlomp = {}\nwisp = {}\n"}
	s = openScreen(t, macSide, files)
	s.press("tab")
	s.toPack("duo")
	s.press("p")
	if s.m.modal != nil || s.m.keysNow().Projects.Enabled() || len(s.m.list.Items) != 0 {
		t.Error("the Mac has p")
	}
	s.press("space")
	s.toMember("lomp")
	s.press("space")
	s.toMember("wisp")
	s.press("space")
	s.saysAt("the Mac", "duo is already selected")
	s.press("left")
	s.sameAsLine("the Mac", "bootstrap mac add pack duo --exclude lomp")
}

// TestPacksOnlyTable: a pack that gives a table to a tool that another change adds
// as a dependency still writes something, so its other member can leave.
func TestPacksOnlyTable(t *testing.T) {
	s := openScreen(t, macSide, map[string]string{
		"clone/macos/packs.toml":            macFiles["clone/macos/packs.toml"] + "[pack.duo]\nlomp = {}\nzeph = {}\n",
		"clone/macos/tools/wisp/tools.toml": "category = \"shell\"\nsummary = \"The aliases\"\ndepends = [ \"zeph\" ]\n",
		"clone/macos/tools/zeph/tools.toml": "category = \"shell\"\nsummary = \"The wind\"\ndepends = []\n",
	})
	s.press("tab")
	s.toPack("duo")
	s.m.push(core.Item{Kind: core.AddTool, Names: []string{"wisp"}})
	s.press("space")
	s.toMember("lomp")
	s.press("space")
	s.saysAt("lomp", "")
	if x := s.m.list.Items[1].Exclude; !slices.Equal(x, []string{"lomp"}) {
		t.Errorf("exclude %v", x)
	}
	if got, want := s.packLines(), "+ duo adds zeph|└─ leaves out lomp"; got != want {
		t.Errorf("the review %q, want %q", got, want)
	}
	s.counted("wisp and duo", 2)
	// Without zeph too, nothing is left.
	s.toMember("zeph")
	s.press("space")
	s.saysAt("zeph", "duo is already selected")
}

// TestPacksExcludeSelects: a pack that leaves out a dependency does not select it.
func TestPacksExcludeSelects(t *testing.T) {
	s := openScreen(t, repoSide, packsWith(map[string]string{
		reviewTools:             noTableOfDapple,
		"clone/repo/packs.toml": "[pack.one]\ndapple = {}\nglim = {}\n",
	}))
	s.press("tab", "space")
	if got := s.m.packSelects("dapple"); got != "one" {
		t.Errorf("the pack: %q", got)
	}
	s.toMember("dapple")
	s.press("space")
	if got := s.m.packSelects("dapple"); got != "" || s.m.said != "" {
		t.Errorf("without dapple: %q, %q", got, s.m.said)
	}
}

func TestPacksRecords(t *testing.T) {
	s := openPack(t, "loft", twoProjects("packs = [ \"loft\", \"trim\" ]\n"))
	s.press("p")
	s.golden("packs-records")
	// Accept with no change does nothing.
	s.press("enter")
	if s.m.modal == nil || s.m.changes() != 0 {
		t.Errorf("no change: a window %v, %d changes", s.m.modal != nil, s.m.changes())
	}

	// web loses its record.
	s.press("down", "space", "enter")
	s.sameAsLine("web", `bootstrap config set repo.projects.web.packs '["trim"]'`)
	if _, st := packMarkOf(t, s.m); st != "will remove 1 record" {
		t.Errorf("the status %q", st)
	}
	s.counted("web", 1)
	s.press("space")
	s.saysAt("space with a removed record", "Change the records with p first")
	s.toPack("trim")
	s.press("p", "down", "space", "enter")
	s.sameAsLine("the last record", "bootstrap config unset repo.projects.web.packs")
	s.counted("two packs", 2)
	reviewPlan(s, []string{"repo/.config/bootstrap/repo.toml"}, nil)
	s.press("r")
	s.run()
	s.golden("review-unrecord")
	s.press("esc")

	// The mark comes back: no change is left.
	s.press("p", "down", "space", "enter")
	s.counted("trim again", 1)

	// api gets the record, and p adds the missing member. The two changes of the
	// records are one change with the pack.
	s.toPack("loft")
	s.press("p", "space", "enter")
	s.counted("both", 1)
	s.sameAsLine("both", `bootstrap config set repo.projects.web.packs '["trim"]'`, "bootstrap add pack loft --project api")
	if b := s.bottom(); !strings.Contains(b, "|Adds wend|") {
		t.Errorf("the bottom %s", b)
	}
	if got, want := s.packLines(), "+ loft adds wend|└─ record the pack loft on the project api|- record of loft on web"; got != want {
		t.Errorf("the review %s, want %s", got, want)
	}
	// space takes the pack back, and the removed record stays.
	s.press("space")
	if len(s.m.list.Items) != 0 || len(s.m.list.Unrecord) != 1 {
		t.Errorf("space: %+v", s.m.list)
	}
	// The last project of the pack goes, and the pack with it.
	s.press("p", "space", "enter")
	s.press("p", "space", "enter")
	if len(s.m.list.Items) != 0 || len(s.m.list.Unrecord) != 1 {
		t.Errorf("the last project: %+v", s.m.list)
	}
}

// TestPacksRecordComplete: p records a pack whose tools are all selected, and the
// pack base.
func TestPacksRecordComplete(t *testing.T) {
	s := openPack(t, "trim", twoProjects(""))
	s.press("p", "space", "enter")
	s.golden("packs-record-complete")
	s.counted("trim", 1)
	s.sameAsLine("trim", "bootstrap add pack trim --project api")

	s.toPack(selection.BasePack)
	s.press("p", "down", "space", "enter")
	if mk, st := packMarkOf(t, s.m); mk != packLocked || st != "will add 1 record" {
		t.Errorf("base: %s %q", mk, st)
	}
	s.sameAsLine("base", "bootstrap add pack "+selection.BasePack+" --project web")
	s.counted("base", 2)
	s.press("p", "down", "space", "enter")
	s.counted("base again", 1)

	// The deselect of trim refuses p.
	s.toPack("trim")
	s.press("space", "space", "y", "p")
	s.saysAt("the deselect", "Take the deselect back with space first")
}

// TestPacksRecordsAsk: p that adds a tool with a question asks it, and a Cancel
// changes nothing.
func TestPacksRecordsAsk(t *testing.T) {
	repo := twoProjects("packs = [ \"loft\" ]\n")
	repo["clone/repo/tools/wend/tools.toml"] = repoTool("build", "The stairs", "depends = []\n[questions.hue]\nquestion = \"Which hue?\"\n")
	s := openPack(t, "loft", repo)
	both := []string{"p", "space", "down", "space", "enter"}
	s.press(both...)
	if s.m.form == nil {
		t.Fatal("no form")
	}
	s.press("esc")
	if s.m.changes() != 0 || len(s.m.list.Unrecord) != 0 {
		t.Errorf("a cancel: %+v", s.m.list)
	}
	s.press(both...)
	s.answer("teal")
	if len(s.m.list.Items) != 1 || len(s.m.list.Unrecord) != 1 || len(s.m.list.Answers) != 1 {
		t.Errorf("an answer: %+v", s.m.list)
	}

	// repo.toml breaks while the form is open: the window opens again with its
	// marks and the problem in red, and the list has no change.
	s = openPack(t, "loft", repo)
	s.press(both...)
	s.write("repo/.config/bootstrap/repo.toml", "not toml [")
	s.answer("teal")
	if s.m.form != nil || s.m.modal == nil || s.m.modal.title != "The projects of loft" {
		t.Fatalf("a refusal: a form %v, the dialog %q", s.m.form != nil, s.title())
	}
	first := s.m.modal.body[0]
	if len(first) != 1 || first[0].style.Render("x") != stRemove.Render("x") || !strings.Contains(first.plain(), "repo.toml") {
		t.Errorf("the red line: %q", first.plain())
	}
	if b := plainLines(s.m.modal.body); !strings.HasSuffix(b, "|[x] api apps/api|▸ [ ] web apps/web") {
		t.Errorf("the marks: %s", b)
	}
	if s.m.changes() != 0 || len(s.m.list.Answers) != 0 {
		t.Errorf("a refusal: %+v", s.m.list)
	}
}

// TestPacksAcceptedProject: p and space see an accepted project, and it leaves the
// packs of the list with its proposal or with a new detection.
func TestPacksAcceptedProject(t *testing.T) {
	files := packsWith(nil)
	files["clone/repo/packs.toml"] += allPack
	s := openScreen(t, repoSide, files)
	accept := func() {
		s.detect(nil)
		s.m.setAccepted([]projects.Project{{Name: "api", Folder: "apps/api"}})
		s.press("tab", "tab")
	}
	s.press("tab")
	accept()
	s.toPack("trim")
	s.press("p")
	if got := plainLines(s.m.modal.body); got != "▸ [ ] api apps/api|[ ] web apps/web" {
		t.Errorf("the window: %s", got)
	}
	s.press("space", "enter")
	s.toPack("loft")
	s.press("space", "space", "down", "space", "enter")
	s.counted("two packs and api", 3)
	s.m.setAccepted(nil)
	if len(s.m.list.Items) != 1 || !slices.Equal(s.m.list.Items[0].Projects, []string{"web"}) || s.m.modal != nil {
		t.Errorf("api leaves: %+v", s.m.list.Items)
	}

	accept()
	s.toPack("trim")
	s.press("p", "space", "enter")
	s.detect(func(d *core.Detection) { d.Projects = nil })
	if len(s.m.list.Items) != 1 || len(s.m.list.Projects) != 0 || s.m.modal != nil {
		t.Errorf("a new detection: %+v", s.m.list)
	}
}

// TestPacksWithEdits: with an edit of the values on the list, core examines the
// whole list at each change. A change that makes an edit wrong is refused in the
// bottom pane, or in the window of p. A new detection keeps the edit (D21, D26).
func TestPacksWithEdits(t *testing.T) {
	const own = "[pack.mine]\nglim = {}\n"
	repo := twoProjects("packs = [ \"loft\" ]\n")
	repo["repo/.config/bootstrap/packs.toml"] = own
	s := openPack(t, "mine", repo)
	s.m.list.Config = []core.ConfigEdit{{File: core.OwnPacks, Path: []string{"pack", "mine"}, Unset: true}}
	s.press("p", "space", "enter")
	if s.m.modal == nil || len(s.m.list.Items) != 0 {
		t.Fatalf("the window %v, %+v", s.m.modal != nil, s.m.list.Items)
	}
	first := s.m.modal.body[0]
	if len(first) != 1 || first[0].style.Render("x") != stRemove.Render("x") || !strings.Contains(first.plain(), "mine") {
		t.Errorf("the red line: %q", first.plain())
	}
	s.press("esc", "space", "space", "enter")
	if s.m.said == "" || s.m.modal != nil || len(s.m.list.Items) != 0 {
		t.Errorf("space: %q, %+v", s.m.said, s.m.list.Items)
	}

	// An edit of a tool names the accepted project api.
	s = openScreen(t, repoSide, nil)
	s.press("tab")
	s.detect(nil)
	api := []projects.Project{{Name: "api", Folder: "apps/api"}}
	s.m.setAccepted(api)
	s.m.list.Config = []core.ConfigEdit{{File: core.ToolValues, Path: []string{"tools", "hobb", "projects"}, Value: []any{"api"}}}
	s.m.setAccepted(nil)
	if !slices.Equal(s.m.accepted, api) || s.m.said == "" || s.m.modal != nil {
		t.Errorf("the key: %v, %q", s.m.accepted, s.m.said)
	}
	s.press("tab")
	s.detect(func(d *core.Detection) { d.Projects, d.Links = nil, nil })
	if len(s.m.accepted) != 0 || len(s.m.list.Projects) != 0 || len(s.m.list.Config) != 1 || s.m.said == "" {
		t.Errorf("the detection: %+v, %q", s.m.list, s.m.said)
	}
	if b := plainLines(s.m.tabs[detectedTab].bottom); !strings.Contains(b, "api") {
		t.Errorf("the bottom %s", b)
	}
}

// TestDetectedAcceptAllEdits: with an edit of the values on the list, a problem in
// a part of a puts back the whole list. A Cancel in a form still accepts the
// projects (D21).
func TestDetectedAcceptAllEdits(t *testing.T) {
	folder := func(name, path string) []core.ConfigEdit {
		return []core.ConfigEdit{{File: core.RepoValues, Path: []string{"projects", name, "folder"}, Value: path}}
	}
	refused := func(where string, s *screen, want string) {
		t.Helper()
		if l := s.m.list; len(l.Items)+len(l.Projects)+len(l.Links)+len(l.Answers)+len(s.m.accepted) != 0 || len(l.Config) != 1 {
			t.Errorf("%s: %+v, accepted %v", where, l, s.m.accepted)
		}
		if b := plainLines(s.m.tabs[detectedTab].bottom); s.m.said == "" || s.m.modal != nil || !strings.Contains(b, want) {
			t.Errorf("%s: a dialog %q, the bottom %s, want %q", where, s.title(), b, want)
		}
	}
	// The detection gives two projects with one folder.
	two := func(d *core.Detection) {
		d.Projects = append(d.Projects, projects.Project{Name: "pages", Folder: "docs"})
	}
	s := detectedProjects(t, nil, two)
	s.m.list.Config = folder("other", "other")
	s.press("a")
	refused("a project", s, "have the same folder docs")

	// core refuses pell, so the projects do not come.
	s = detectedProjects(t, nil, func(d *core.Detection) {
		d.Tools, d.Offers = append(d.Tools, "pell"), []string{"pell"}
		d.Found["pell"] = core.Detected{Result: "match"}
	})
	s.m.list.Config = folder("other", "other")
	s.press("a")
	refused("a tool", s, "pell")

	asks := map[string]string{"clone/repo/tools/glim/tools.toml": repoTool("core", "A lamp for the logs", "depends = []\n[questions.hue]\nquestion = \"Which hue?\"\n")}
	s = detectedProjects(t, asks, two)
	s.m.list.Config = folder("other", "other")
	s.press("a")
	s.answer("teal")
	refused("an answer", s, "have the same folder docs")

	s = detectedProjects(t, asks, nil)
	s.m.list.Config = folder("other", "other")
	s.press("a", "esc")
	if got, want := s.linksNow(), "api=apps/api docs=docs hobb:api"; got != want || s.m.modal != nil || s.m.said != "" {
		t.Errorf("a cancel: %q, want %q, %q", got, want, s.m.said)
	}
}

// TestHelpProjects: the help of the Packs tab has p, and read-only mode has not.
func TestHelpProjects(t *testing.T) {
	s := openPack(t, "loft", nil)
	s.press("?")
	if b := stripStyle(s.m.View().Content); !strings.Contains(b, "p        projects") {
		t.Errorf("the help: %s", b)
	}
	s.press("esc")
	s.m.readOnly = true
	s.press("p")
	if s.m.modal != nil || s.m.keysNow().Projects.Enabled() {
		t.Error("read-only mode has p")
	}
}
