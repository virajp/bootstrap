package tui

import (
	"strings"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/core"
	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/projects"
)

// The golden screens of the Packs tab, the Detected tab, the form of the
// questions and the dialogs of the main screen, on the catalog of
// screens_test.go.

// packsWith gives the files of the helper with four more packs and two more
// tools: trim is selected, loft is not, ink gives values to quill, and seal
// gives a value to orrin, which is selected without it. <more> adds files.
func packsWith(more map[string]string) map[string]string {
	files := map[string]string{
		"clone/repo/packs.toml": repoFiles["clone/repo/packs.toml"] + `[pack.trim]
description = "The checks of the names and the colors."
hobb = {}
dapple = {}
[pack.loft]
description = "The tools of a tall repository."
wend = {}
hobb = {}
[pack.ink]
description = "A quill with blue ink."
quill = { color = "blue", nibs = [ "fine" ] }
[pack.seal]
description = "The reader with a red seal."
orrin = { seal = "red" }
`,
		"clone/repo/tools/orrin/tools.toml": repoTool("core", "The config reader of fenn", "depends = []\n[defaults]\nseal = \"\"\n"),
		"clone/repo/tools/wend/tools.toml":  repoTool("build", "The stairs of the build", "depends = []\n"),
		"clone/repo/tools/quill/tools.toml": repoTool("build", "The writer of the pages", "depends = []\n[defaults]\ncolor = \"\"\nnibs = []\n"),
	}
	for path, text := range more {
		files[path] = text
	}
	return files
}

// packsProjects gives the text of repo.toml with the lines <projects>.
func packsProjects(projects string) map[string]string {
	return map[string]string{
		"repo/.config/bootstrap/repo.toml": "format = 4\nrepo_name = \"sample\"\ncore_branches = [ \"main\" ]\n" + projects,
	}
}

// TestPacksMarks: a pack with one project goes on the change list with no
// window. Then the list has a pack for each mark.
func TestPacksMarks(t *testing.T) {
	s := openScreen(t, repoSide, packsWith(nil))
	s.press("tab", "down", "down", "down", "space")
	s.golden("packs-one-project")
	s.press("up", "up")
	s.golden("packs-marks")
	s.press("right")
	s.golden("packs-member")
}

// TestPacksMemberHint: the hint of a member on the Packs tab names what space
// does with the tool on the Tools tab.
func TestPacksMemberHint(t *testing.T) {
	files := packsWith(map[string]string{
		"clone/repo/packs.toml": `[pack.base]
fenn = { required = true }
[pack.all]
hobb = {}
glim = {}
pell = {}
tarn = {}
wend = {}
quill = {}
dapple = {}
orrin = {}
sorrel = {}
`,
		// fenn is required and needs orrin and sorrel. orrin has a table.
		"clone/repo/tools/fenn/tools.toml":   repoTool("core", "The frame of the repository", "depends = [ \"orrin\", \"sorrel\" ]\nenv_names = [ \"dev\" ]\nmain_env = \"dev\"\n"),
		"clone/repo/tools/sorrel/tools.toml": repoTool("checks", "The check of the red files", "depends = []\n"),
		"clone/repo/tools/wend/tools.toml":   repoTool("build", "The stairs of the build", "depends = [ \"quill\" ]\n"),
		// brill needs dapple, which has no table of its own.
		"repo/.config/bootstrap/tools.toml": "format = 4\n[tools.fenn]\n[tools.orrin]\n[tools.brill]\n[tools.hobb]\n",
	})
	// cursorOn puts the cursor of the right pane of the tab <tab> on <tool>, and
	// tells if the tool has a row with a selector there.
	cursorOn := func(m *Model, tab int, tool string) bool {
		m.cur = tab
		tb := m.tabs[tab]
		tb.onRight = true
		for l := range tb.left.rows {
			tb.left.cursor = l
			m.refreshAll()
			for i, r := range tb.right.rows {
				tr, isTool := r.(toolRow)
				mr, isMember := r.(memberRow)
				if (isTool && tr.tool == tool && tr.glyphs == "" && tr.group == "") || (isMember && mr.key == tool) {
					tb.right.cursor = i
					m.refreshAll()
					return true
				}
			}
		}
		return false
	}
	isOn := func(m *Model, tool string) bool {
		mk, _ := m.markOf(tool)
		return mk == markOn || mk == markAdd
	}
	for _, c := range []struct {
		change, tool, status, does string
		locked                     bool
	}{
		{"", "fenn", "required", "", false},
		{"", "pell", "not selected", "", false},
		{"", "tarn", "not available", "", false},
		{"", "hobb", "selected", "remove", false},
		{"hobb", "hobb", "will remove", "add", false},
		{"", "glim", "not selected", "add", false},
		{"glim", "glim", "will add", "remove", false},
		{"wend", "quill", "will add as a dependency", "add", false},
		{"", "dapple", "selected as a dependency", "add", false},
		{"", "orrin", "selected", "", true},
		{"sorrel", "sorrel", "will add", "remove", false},
	} {
		s := openScreen(t, repoSide, files)
		if c.change != "" {
			if !cursorOn(s.m, toolsTab, c.change) {
				t.Fatalf("no row of %s", c.change)
			}
			s.press("space")
		}
		where := c.tool + ", " + c.status
		if _, st := s.m.markOf(c.tool); st != c.status || s.m.modal != nil {
			t.Fatalf("%s: the status is %q, a dialog %v", where, st, s.m.modal != nil)
		}
		if !cursorOn(s.m, packsTab, c.tool) {
			t.Fatalf("%s: no member", where)
		}
		want := ""
		if c.does != "" {
			want = "|To " + c.does + " " + c.tool + ", use the Tools tab."
		}
		if b := plainLines(s.m.packsBottom()); !strings.HasSuffix(b, want) || c.does == "" && strings.Contains(b, "use the Tools tab") {
			t.Errorf("%s: %s, want %q", where, b, want)
		}

		before, does := isOn(s.m, c.tool), ""
		if cursorOn(s.m, toolsTab, c.tool) {
			s.press("space")
		}
		if after := isOn(s.m, c.tool); after && !before {
			does = "add"
		} else if before && !after {
			does = "remove"
		}
		// Space on a tool that a required tool needs opens "Cannot remove".
		if d := s.m.modal; does != c.does || (d != nil) != c.locked {
			t.Errorf("%s: space does %q, want %q, a dialog %v", where, does, c.does, d != nil)
		} else if d != nil && !strings.HasPrefix(d.title, "Cannot remove ") {
			t.Errorf("%s: the dialog %s", where, d.title)
		}
	}
}

// TestSearchKey: the key line and the help name the search on the Tools tab
// only, because / does nothing on the other tabs.
func TestSearchKey(t *testing.T) {
	for i, name := range tabNames {
		for _, ro := range []bool{false, true} {
			if got := newKeyMap().keysFor(i, ro, false).Search.Enabled(); got != (i == toolsTab) {
				t.Errorf("%s, read-only %v: search %v", name, ro, got)
			}
		}
	}
}

// TestPacksValues: a pack that gives values to a tool that it adds, and a
// pack whose member is selected without its value.
func TestPacksValues(t *testing.T) {
	s := openScreen(t, repoSide, packsWith(nil))
	s.press("tab", "down", "down", "down", "down", "space")
	s.golden("packs-values")
	s.press("down")
	s.golden("packs-values-not-set")
}

// TestPacksOwn: an own pack comes after the packs of the catalog, and a
// problem of an own pack is a warning.
func TestPacksOwn(t *testing.T) {
	s := openScreen(t, repoSide, packsWith(map[string]string{
		"repo/.config/bootstrap/packs.toml": `[pack.mine]
description = "The packs of this repository."
"pack:loft" = {}
glim = {}
[pack.odd]
nope = {}
`,
	}))
	s.press("tab", "down", "down", "down", "down", "down", "down")
	s.golden("packs-own")
}

// TestPacksProjects: the window of a pack with two projects, with one mark,
// and the window of a repository with no project.
func TestPacksProjects(t *testing.T) {
	s := openScreen(t, repoSide, packsWith(packsProjects("[projects.web]\nfolder = \"apps/web\"\n[projects.api]\nfolder = \"apps/api\"\n")))
	s.press("tab", "down", "down", "down", "space", "down", "space")
	s.golden("packs-projects")

	s = openScreen(t, repoSide, packsWith(packsProjects("")))
	s.press("tab", "down", "down", "down", "space")
	s.golden("packs-no-project")
}

// packsDetect opens the Detected tab of a new TUI, up to its dialog.
func packsDetect(t *testing.T) *screen {
	t.Helper()
	s := openScreen(t, repoSide, nil)
	s.press("tab", "tab", "tab")
	s.gave(true)
	return s
}

// TestDetected: the dialog of the detection, the proposals to add and to
// remove, and a proposal that is accepted.
func TestDetected(t *testing.T) {
	s := packsDetect(t)
	s.golden("detected-running")
	s.send(detectMsg{seq: s.m.detSeq, d: &core.Detection{
		State: s.m.state,
		Tools: []string{"glim", "hobb", "vask"},
		Found: map[string]core.Detected{
			"glim": {Result: "match", Evidence: []string{"logs/app.log", "logs/web.log"}, Message: "2 log files"},
			"hobb": {Result: "mismatch", Message: "no file name to examine"},
			"vask": {Result: "match", Evidence: []string{"vask.conf"}, Message: "vask.conf"},
		},
		Offers: []string{"glim"},
	}})
	s.golden("detected-proposals")
	s.press("right")
	s.golden("detected-proposal")
	s.press("space")
	s.golden("detected-accepted")
	s.press("left", "down", "right")
	s.golden("detected-remove")
}

// TestDetectedNone: a detection with no proposal.
func TestDetectedNone(t *testing.T) {
	s := packsDetect(t)
	s.send(detectMsg{seq: s.m.detSeq, d: &core.Detection{State: s.m.state}})
	s.golden("detected-none")
}

// TestDetectedError: a detection that fails shows its problem, over the tab
// of before.
func TestDetectedError(t *testing.T) {
	s := packsDetect(t)
	s.send(detectMsg{seq: s.m.detSeq, err: &core.Problem{Code: fail.Usage, Msg: "glim/scripts/detect failed with exit code 3"}})
	s.golden("detected-error")
}

// packsForm opens the form of the questions <qs> of glim, which space selects.
func packsForm(t *testing.T, qs string) *screen {
	t.Helper()
	s := openScreen(t, repoSide, map[string]string{
		"clone/repo/tools/glim/tools.toml": repoTool("core", "A lamp for the logs", "depends = []\n"+qs),
	})
	s.press("right", "down", "down", "space")
	if s.m.form == nil {
		t.Fatal("space opens no form")
	}
	return s
}

// TestForm: an empty field shows its example, and Enter names each field that
// needs an answer.
func TestForm(t *testing.T) {
	const qs = `[questions.level]
question = "Which level does the lamp show?"
example = "warn"
[questions.oil]
question = "Which oil does the lamp burn?"
example = "whale"
note = "The lamp keeps the oil for one year."
[questions.wick]
question = "How long is the wick?"
example = "12 mm"
optional = true
`
	s := packsForm(t, qs)
	s.golden("form-empty")
	s.press("enter")
	s.golden("form-missing")
	// Typed text replaces the example, and the example comes back without it.
	field := func(want string) {
		t.Helper()
		if got := strings.TrimSpace(s.m.form.fieldLine(0)[:len(s.m.form.fieldLine(0))-1].plain()); got != want {
			t.Errorf("the field: %q, want %q", got, want)
		}
	}
	s.typeText("x")
	field("x▏")
	s.press("backspace")
	field("▏example: warn")
}

// TestFormCandidatesScreen: a field with two candidates of its detect.
func TestFormCandidatesScreen(t *testing.T) {
	s := packsForm(t, `[questions.color]
question = "Which color has the lamp?"
detect = "printf 'amber\\tThe warm one\\nteal\\tThe cold one\\n'"
`)
	s.golden("form-candidates")
	s.press("ctrl+n")
	s.golden("form-candidates-next")
}

// TestFormTag: the tag of a field follows its text after each edit.
func TestFormTag(t *testing.T) {
	s := packsForm(t, `[questions.color]
question = "Which color has the lamp?"
detect = "echo amber"
[questions.level]
question = "Which level does the lamp show?"
example = "warn"
[questions.metal]
question = "Which metal has the lamp?"
detect = "printf 'tin\\nzinc\\n'"
[questions.wick]
question = "How long is the wick?"
optional = true
`)
	tag := func(where, text, want string) {
		t.Helper()
		f := s.m.form
		if got := f.fields[f.focus].tag; f.value(f.focus) != text || got != want {
			t.Errorf("%s: the text %q with the tag %q, want %q with %q", where, f.value(f.focus), got, text, want)
		}
	}
	tag("one candidate", "amber", "detected")
	s.press("left", "right")
	tag("a move of the caret", "amber", "detected")
	s.typeText("x")
	tag("an edit of a detected value", "amberx", "")
	s.press("backspace")
	tag("the detected value again", "amber", "detected")

	s.press("tab")
	tag("no text", "", "empty")
	s.typeText("w")
	tag("typed text", "w", "")
	s.press("backspace")
	tag("the text removed", "", "empty")

	s.press("tab", "backspace", "backspace", "backspace")
	tag("a detected value removed", "", "empty")
	s.typeText("zinc")
	tag("the other candidate typed", "zinc", "detected")

	s.press("tab")
	tag("an optional field", "", "optional")
	s.typeText("9")
	tag("text in an optional field", "9", "optional")

	// e opens the form with the current answer, the value of the second
	// candidate.
	s = openScreen(t, repoSide, map[string]string{
		"clone/repo/tools/glim/tools.toml":  repoTool("core", "A lamp for the logs", "depends = []\n[questions.metal]\nquestion = \"Which metal has the lamp?\"\ndetect = \"printf 'tin\\\\nzinc\\\\n'\"\n"),
		"repo/.config/bootstrap/tools.toml": "format = 4\n[tools.fenn]\n[tools.orrin]\n[tools.glim]\nmetal = \"zinc\"\n",
	})
	s.press("right", "down", "down", "e")
	if s.m.form == nil {
		t.Fatal("e opens no form")
	}
	tag("the second candidate at the start", "zinc", "detected")
}

// TestFormGroup: a group of two questions needs one answer.
func TestFormGroup(t *testing.T) {
	s := packsForm(t, `[questions.day]
question = "Which lamp burns in the day?"
example = "sun"
group = "lamps"
[questions.night]
question = "Which lamp burns in the night?"
example = "moon"
group = "lamps"
`)
	s.golden("form-group")
}

// TestMainDialogs: the help, and the question of a quit with a change.
func TestMainDialogs(t *testing.T) {
	s := openScreen(t, repoSide, nil)
	s.press("?")
	s.golden("main-help")
	s.press("esc", "right", "down", "down", "space", "q")
	s.gave(false)
	s.golden("main-quit")
}

// TestMainReadOnly: a file that changes after the commit opens the dialog
// "Not committed", and y continues in read-only mode.
func TestMainReadOnly(t *testing.T) {
	s := newScreen(t, repoSide, nil)
	s.write("repo/mott-east.conf", "# changed\n")
	s.open()
	s.golden("main-not-committed")
	s.press("y")
	s.gave(false)
	s.press("right", "down", "down", "space")
	if s.m.changes() != 0 {
		t.Errorf("space in read-only mode: %d changes", s.m.changes())
	}
	s.golden("main-read-only")
}

// detectedProjects opens the Detected tab with the proposal glim and the
// projects api, which glim and hobb serve, docs, which no tool serves, and web of
// repo.toml, which glim serves. <more> changes the detection.
func detectedProjects(t *testing.T, files map[string]string, more func(d *core.Detection)) *screen {
	t.Helper()
	s := openScreen(t, repoSide, files)
	s.detect(more)
	return s
}

// detect gives the detection of detectedProjects to the Detected tab, from
// another tab.
func (s *screen) detect(more func(d *core.Detection)) {
	s.t.Helper()
	for s.m.cur != configTab {
		s.press("tab")
	}
	s.press("tab")
	s.gave(true)
	d := &core.Detection{
		State:    s.m.state,
		Tools:    []string{"glim", "hobb"},
		Found:    map[string]core.Detected{"glim": {Result: "match", Evidence: []string{"logs/app.log"}, Message: "1 log file"}, "hobb": {Result: "match"}},
		Offers:   []string{"glim"},
		Projects: []projects.Project{{Name: "api", Folder: "apps/api"}, {Name: "docs", Folder: "docs"}},
		Links:    []core.Link{{Tool: "glim", Projects: []string{"api", "web"}}, {Tool: "hobb", Projects: []string{"api"}}},
		Warnings: []string{"the folder __ is not proposed as a project: it has no name of its own"},
	}
	if more != nil {
		more(d)
	}
	s.send(detectMsg{seq: s.m.detSeq, d: d})
}

// linksNow gives the projects and the links of the change list.
func (s *screen) linksNow() string {
	var out []string
	for _, p := range s.m.list.Projects {
		out = append(out, p.Name+"="+p.Folder)
	}
	for _, l := range s.m.list.Links {
		if !s.m.selected(l.Tool) {
			s.t.Errorf("a link of %s, which is not selected", l.Tool)
		}
		out = append(out, l.Tool+":"+strings.Join(l.Projects, ","))
	}
	return strings.Join(out, " ")
}

// TestDetectedProjects: the category Projects, a project that is accepted, one
// of repo.toml whose tool is not selected, and the review.
func TestDetectedProjects(t *testing.T) {
	s := detectedProjects(t, nil, nil)
	s.press("down")
	s.golden("detected-projects")
	s.press("right")
	s.golden("detected-project")
	s.press("space")
	s.golden("detected-project-accepted")
	if got, want := s.linksNow(), "api=apps/api hobb:api"; got != want {
		t.Errorf("api: %q, want %q", got, want)
	}
	s.counted("api", 1)
	s.press("down", "space", "down")
	s.golden("detected-project-blocked")
	s.press("space")
	s.counted("web with no selected tool", 2)

	// glim comes: its links come with it.
	s.press("left", "up", "right", "space", "left", "down", "right", "down", "down", "space")
	if got, want := s.linksNow(), "api=apps/api docs=docs glim:api,web hobb:api"; got != want {
		t.Errorf("glim: %q, want %q", got, want)
	}
	s.counted("glim and web", 4)
	reviewPlan(s, []string{reviewTools, "repo/.config/bootstrap/repo.toml"}, nil)
	plan := s.m.plan
	s.m.plan = func(sd core.Side, l core.List, nb bool) (*core.PlanResult, error) {
		if len(l.Projects) != 2 || len(l.Links) != 2 {
			t.Errorf("the plan gets the projects %+v and the links %+v", l.Projects, l.Links)
		}
		return plan(sd, l, nb)
	}
	s.press("r")
	s.run()
	s.golden("review-projects")
	s.press("esc")

	// glim leaves: web has no link left, api and docs stay.
	s.press("left", "up", "right", "space")
	if got, want := s.linksNow(), "api=apps/api docs=docs hobb:api"; got != want {
		t.Errorf("without glim: %q, want %q", got, want)
	}
	s.counted("without glim", 2)
	// hobb leaves too.
	s.m.push(core.Item{Kind: core.RemoveTool, Names: []string{"hobb"}})
	if got, want := s.linksNow(), "api=apps/api docs=docs"; got != want {
		t.Errorf("without hobb: %q, want %q", got, want)
	}
	if got := plainLines(s.m.projectLines()); got != "+ api apps/api · no link|+ docs docs · no link" {
		t.Errorf("the lines: %s", got)
	}
	s.m.setItems(nil)

	// A new detection: api has another folder, docs stays.
	s.press("tab")
	s.detect(func(d *core.Detection) { d.Projects[0].Folder = "api" })
	if got, want := s.linksNow(), "docs=docs"; got != want {
		t.Errorf("a new detection: %q, want %q", got, want)
	}
	// The same project with another link.
	s.press("tab")
	s.detect(func(d *core.Detection) { d.Links = []core.Link{{Tool: "hobb", Projects: []string{"docs"}}} })
	if got, want := s.linksNow(), "docs=docs hobb:docs"; got != want {
		t.Errorf("a new link: %q, want %q", got, want)
	}
	s.press("left", "down", "right", "down", "space")
	s.counted("space again", 0)
}

// TestDetectedOnlyProjects: a detection with projects and no tool.
func TestDetectedOnlyProjects(t *testing.T) {
	only := func(d *core.Detection) { d.Offers, d.Links = nil, d.Links[1:] }
	s := detectedProjects(t, nil, only)
	s.golden("detected-only-projects")
	s.press("a")
	if got, want := s.linksNow(), "api=apps/api docs=docs hobb:api"; got != want {
		t.Errorf("a: %q, want %q", got, want)
	}
	s.counted("a", 2)
}

// TestDetectedAcceptAll: a adds the tools, then the projects. After a Cancel in
// the form of a tool, only the projects with something to write come.
func TestDetectedAcceptAll(t *testing.T) {
	s := detectedProjects(t, nil, nil)
	s.press("a")
	const all = "api=apps/api docs=docs glim:api,web hobb:api"
	if got := s.linksNow(); got != all {
		t.Errorf("a: %q, want %q", got, all)
	}
	s.counted("a", 4)

	asks := map[string]string{"clone/repo/tools/glim/tools.toml": repoTool("core", "A lamp for the logs", "depends = []\n[questions.hue]\nquestion = \"Which hue?\"\n")}
	s = detectedProjects(t, asks, nil)
	s.press("a")
	s.answer("teal")
	if got := s.linksNow(); got != all {
		t.Errorf("a, an answer: %q, want %q", got, all)
	}
	s = detectedProjects(t, asks, nil)
	s.press("a", "esc")
	if got, want := s.linksNow(), "api=apps/api docs=docs hobb:api"; got != want || s.m.modal != nil {
		t.Errorf("a, a cancel: %q, want %q", got, want)
	}
	s.counted("a, a cancel", 2)
}
