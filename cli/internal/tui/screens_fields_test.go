package tui

import (
	"slices"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/core"
	"github.com/virajp/bootstrap/cli/internal/values"
)

// The other keys of the form of e (D13, D16, D21, D27, D29).

// fieldTool is the tail of the catalog entry of a tool with a key of each type.
const fieldTool = `[questions.hue]
question = "Which hue?"
optional = true
[defaults]
label = "plain"
strict = true
limit = 3
shades = [ "red" ]
extra = {}
[defaults.lamp]
size = "small"
[choices]
"lamp.size" = [ "small", "large" ]
shades = [ "red", "green", "blue" ]
`

// fields opens the repo side with the cursor on hobb, which has a key of each
// type, and the table <table> with an answer in tools.toml.
func fields(t *testing.T, table string, more ...string) *screen {
	t.Helper()
	s := openScreen(t, repoSide, map[string]string{
		reviewTools:                        strings.Replace(repoFiles[reviewTools], "[tools.hobb]\n", "[tools.hobb]\nhue = \"red\"\n"+table, 1) + strings.Join(more, ""),
		"clone/repo/tools/hobb/tools.toml": repoTool("checks", "The check of the file names", "depends = []\n"+fieldTool),
	})
	s.cursorTo("hobb")
	return s
}

// field moves the focus of the form to the field <name>.
func (s *screen) field(name string) {
	s.t.Helper()
	if s.m.form == nil {
		s.t.Fatalf("no form: the dialog %q", s.title())
	}
	f := s.m.form
	for range len(f.fields) + 2 {
		if f.focus < len(f.fields) && f.fields[f.focus].q.Text == name {
			return
		}
		s.press("tab")
	}
	s.t.Fatalf("no field %s in %s", name, s.names())
}

// names gives the labels of the fields of the form.
func (s *screen) names() string {
	var out []string
	for _, fd := range s.m.form.fields {
		out = append(out, fd.q.Text)
	}
	return strings.Join(out, " ")
}

// put replaces the text of the field <name> with <text>.
func (s *screen) put(name, text string) {
	s.t.Helper()
	s.field(name)
	for range s.m.form.fields[s.m.form.focus].in.Value() {
		s.press("backspace")
	}
	s.typeText(text)
}

// set opens the form of e, gives the field <name> the text <text> and accepts.
func (s *screen) set(name, text string) {
	s.t.Helper()
	s.press("e")
	s.put(name, text)
	s.press("enter")
}

// configNow gives the edits of the change list, one text for each.
func (s *screen) configNow() string {
	var out []string
	for _, e := range s.m.list.Config {
		v := "unset"
		if !e.Unset {
			v = jsonText(e.Value)
		}
		out = append(out, e.Key()+" "+v)
	}
	return strings.Join(out, "|")
}

// edited fails when the edits are not <want>, or the changes are not <n>.
func (s *screen) edited(what, want string, n int) {
	s.t.Helper()
	if s.m.form != nil {
		s.t.Fatalf("%s: the form stays open: %q", what, s.m.form.bad)
	}
	if got := s.configNow(); got != want {
		s.t.Errorf("%s: the edits %q, want %q", what, got, want)
	}
	s.counted(what, n)
}

// TestFieldsForm: the form on the repo side, its second screen after a scroll, and
// an unchanged form, which writes nothing.
func TestFieldsForm(t *testing.T) {
	s := fields(t, "label = \"mine\"\nshades = []\n")
	s.press("e")
	s.golden("fields-repo")
	if got := s.names(); got != "Which hue? env files projects extra label lamp.size limit shades strict" {
		t.Errorf("the fields: %s", got)
	}
	s.field("shades")
	s.golden("fields-scroll")
	s.press("enter")
	s.edited("an unchanged form", "", 0)
}

// TestFieldsMac: the form on the Mac has no env and no projects, and its edits have
// the commands of the Mac.
func TestFieldsMac(t *testing.T) {
	s := openScreen(t, macSide, map[string]string{
		"clone/macos/tools/lomp/tools.toml": macFiles["clone/macos/tools/lomp/tools.toml"] + "[defaults]\nclock = true\n",
		"mac/macos.toml":                    macFiles["mac/macos.toml"] + "[tools.lomp]\n",
		"mac/macos.overrides.toml":          "[tools.lomp]\nclock = false\n",
	})
	s.cursorTo("lomp")
	s.press("e")
	s.golden("fields-mac")
	s.put("clock", "")
	s.press("ctrl+p", "enter")
	s.edited("an edit", "tools.lomp.clock false", 1)
	if got := plainLines(s.m.tabs[toolsTab].bottom); !strings.HasSuffix(got, "Same as: bootstrap mac config set tools.lomp.clock false") {
		t.Errorf("the bottom pane: %s", got)
	}
}

// TestFieldsTypes: a value of each type goes on the list, and the value of the file
// takes it off again.
func TestFieldsTypes(t *testing.T) {
	s := fields(t, "label = \"mine\"\n")
	s.press("e")
	s.put("env", "dev, ci")
	s.put("label", `""`)
	s.put("strict", "false")
	s.put("limit", "4")
	// red is a choice, so ctrl+n gives green, then the first one that is not there.
	s.put("shades", "red")
	s.press("ctrl+n")
	s.typeText(", ")
	s.press("ctrl+n")
	s.put("extra", `{"a": 1}`)
	s.put("lamp.size", "large")
	s.press("enter")
	s.edited("each type", `tools.hobb.env ["dev", "ci"]|tools.hobb.extra {"a": 1}|tools.hobb.label ""|tools.hobb.lamp.size "large"|tools.hobb.limit 4|tools.hobb.shades ["green", "red"]|tools.hobb.strict false`, 1)
	want := "Same as: bootstrap config set tools.hobb.env '[\"dev\",\"ci\"]'|bootstrap config set tools.hobb.extra '{\"a\":1}'|bootstrap config set tools.hobb.label ''|bootstrap config set tools.hobb.lamp.size large|"
	if got := plainLines(s.m.tabs[toolsTab].bottom); !strings.Contains(got, want) {
		t.Errorf("the bottom pane: %s", got)
	}

	// The form starts with the edits.
	s.press("e")
	for name, want := range map[string]string{"env": "dev, ci", "label": `""`, "shades": "green, red", "lamp.size": "large"} {
		s.field(name)
		if got := s.m.form.value(s.m.form.focus); got != want {
			t.Errorf("%s starts with %q, want %q", name, got, want)
		}
	}
	for _, name := range []string{"env", "strict", "limit", "shades", "extra", "lamp.size"} {
		s.put(name, "")
	}
	s.put("label", "mine")
	s.press("enter")
	s.edited("the values of the file", "", 0)
}

// TestFieldsEmpty: an empty field removes a key of the file, and does nothing for a
// key that the file does not have.
func TestFieldsEmpty(t *testing.T) {
	s := fields(t, "label = \"mine\"\n")
	s.set("label", "")
	s.edited("a key of the file", "tools.hobb.label unset", 1)
	if got := plainLines(s.m.tabs[toolsTab].bottom); !strings.Contains(got, "Same as: bootstrap config unset tools.hobb.label") {
		t.Errorf("the bottom pane: %s", got)
	}
	s.set("limit", "")
	s.edited("a key that is not there", "tools.hobb.label unset", 1)
	s.set("label", "mine")
	s.edited("the value again", "", 0)
}

// TestFieldsRefused: Accept shows the problem of a text at its field, and the
// problem of core above the buttons. The form stays open and the list stays.
func TestFieldsRefused(t *testing.T) {
	s := fields(t, "")
	s.press("e")
	s.put("limit", "many")
	s.press("enter")
	if s.m.form == nil || s.m.form.fields[s.m.form.focus].refused != "Give a number" {
		t.Fatal("a text that is no number is accepted")
	}
	s.put("limit", "4")
	s.put("lamp.size", "huge")
	s.press("enter")
	if s.m.form == nil {
		t.Fatal("a value that is no choice is accepted")
	}
	s.golden("fields-error")
	if got := s.configNow(); got != "" {
		t.Errorf("the edits after an error: %s", got)
	}
	err := core.CheckList(s.m.opt.Side, core.List{Config: []core.ConfigEdit{{File: core.ToolValues, Path: []string{"tools", "hobb", "lamp", "size"}, Value: "huge"}}})
	if err == nil || s.m.form.bad != err.Error() {
		t.Errorf("the problem %q, want the one of core: %v", s.m.form.bad, err)
	}
	s.put("lamp.size", "large")
	if s.m.form.bad != "" {
		t.Error("the problem stays after a change of the text")
	}
	s.put("shades", "red, pink")
	s.press("enter")
	if s.m.form == nil || !strings.Contains(s.m.form.bad, "pink") {
		t.Fatal("an item that is no choice is accepted")
	}
	s.put("shades", "red, blue")
	s.put("projects", "nope")
	s.press("enter")
	if s.m.form == nil || !strings.Contains(s.m.form.bad, "nope") {
		t.Fatal("an unknown project is accepted")
	}
	s.press("esc")
	s.edited("esc", "", 0)
}

// TestFieldsOverridden: the overrides set a key. The form says so, and the edit is
// still possible (D16).
func TestFieldsOverridden(t *testing.T) {
	s := fields(t, "", "[overrides.tools.hobb]\nlabel = \"over\"\n[overrides.tools.hobb.lamp]\nsize = \"large\"\n")
	s.press("e")
	s.field("label")
	s.golden("fields-overridden")
	for name, want := range map[string]int{"env": 1, "label": 2, "limit": 1, "lamp.size": 2} {
		s.field(name)
		if got := len(s.m.form.fields[s.m.form.focus].key.notes); got != want {
			t.Errorf("%s: %d notes, want %d", name, got, want)
		}
	}
	s.put("label", "mine")
	s.press("enter")
	s.edited("an overridden key", `tools.hobb.label "mine"`, 1)
}

// TestFieldsOwnKeys: a key of the file that no default has is a field when the
// schema permits it, and a value that is not of the type of its key is JSON.
func TestFieldsOwnKeys(t *testing.T) {
	s := fields(t, "limit = \"many\"\nextra = { a = [ 1, 2 ] }\n[tools.hobb.lamp]\nwatt = 5\n")
	s.press("e")
	if got := s.names(); got != "Which hue? env files projects extra label lamp.size lamp.watt limit shades strict" {
		t.Errorf("the fields: %s", got)
	}
	for name, want := range map[string]string{"limit": `"many"`, "extra": `{"a": [1, 2]}`, "lamp.watt": "5"} {
		s.field(name)
		if got := s.m.form.value(s.m.form.focus); got != want {
			t.Errorf("%s starts with %q, want %q", name, got, want)
		}
	}
	s.press("enter")
	s.edited("no change", "", 0)
}

// TestFieldsPicks: a { from } choice shows only as a pick, and a question shows one
// time.
func TestFieldsPicks(t *testing.T) {
	viewer := core.PickState{Pick: values.Pick{Owner: "kegger", Key: "defaults.viewer", From: "features.viewer", Candidates: []string{"lomp", "wisp"}}, Set: true}
	s := editPicks(t, "[questions.folder]\nquestion = \"Which folder?\"\noptional = true\n[defaults]\nfolder = \"kegs\"\nplain = \"x\"\n", viewer)
	s.press("e")
	s.run()
	if got := s.names(); strings.Count(got, "defaults") != 1 || !strings.HasSuffix(got, " files plain") || strings.Contains(got, "folder ") {
		t.Errorf("the fields: %s", got)
	}
}

// TestFieldsTool: the edits, the answers and the picks of a tool are one change, and
// they leave with the tool.
func TestFieldsTool(t *testing.T) {
	s := fields(t, "")
	s.press("e")
	s.put("Which hue?", "teal")
	s.put("limit", "4")
	s.press("enter")
	s.edited("an answer and an edit", "tools.hobb.limit 4", 1)
	s.press("space")
	s.edited("the tool leaves", "", 1)
	s.press("space")
	s.edited("the tool comes back", "", 0)

	// The edits of a tool that an item adds are a part of that item.
	s = fields(t, "")
	s.cursorTo("glim")
	s.press("space")
	s.set("env", "ci")
	s.edited("a new tool", `tools.glim.env ["ci"]`, 1)
	if got := plainLines(s.m.changeLines()[inTools]); !strings.Contains(got, "env: not set → ci") || strings.Contains(got, "~ glim") {
		t.Errorf("the review: %s", got)
	}
	s.press("space")
	s.edited("the new tool leaves", "", 0)
}

// TestFieldsDependency: e on a tool that is selected only as a dependency gives it a
// table, and e on a tool that is not selected opens no form.
func TestFieldsDependency(t *testing.T) {
	s := openScreen(t, repoSide, map[string]string{reviewTools: noTableOfDapple})
	s.cursorTo("dapple")
	s.set("env", "dev, ci")
	s.edited("a dependency", `tools.dapple.env ["dev", "ci"]`, 1)
	if out := planned(t, s); !strings.Contains(out, "[tools.dapple]\nenv = ") {
		t.Errorf("the planned file:\n%s", out)
	}
	s.cursorTo("glim")
	s.press("e")
	if s.m.form != nil {
		t.Error("e opens the form of a tool that is not selected")
	}
}

// planned gives tools.toml after core.Plan of the change list.
func planned(t *testing.T, s *screen) string {
	t.Helper()
	// A plan of the picks ends before the dry run of the sync.
	res, err := core.Plan(s.m.opt.Side, s.m.list, core.Options{DryRun: true, PicksOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	return string(res.Next)
}

// TestFieldsReview: the review shows the edits of a tool under Tools with their old
// and new values.
func TestFieldsReview(t *testing.T) {
	s := fields(t, "label = \"mine\"\n")
	reviewPlan(s, []string{reviewTools}, nil)
	s.press("e")
	s.put("Which hue?", "teal")
	s.put("label", "")
	s.put("limit", "4")
	s.put("shades", "red, blue")
	s.press("enter", "r")
	s.run()
	s.golden("fields-review")
}

// TestFieldsPackValue: the old value of an edit is the value after the items of the
// list. An edit wins over a pack of the list, and the value of the pack takes it off
// the list again (D29).
func TestFieldsPackValue(t *testing.T) {
	s := openScreen(t, repoSide, map[string]string{
		reviewTools:                        strings.Replace(repoFiles[reviewTools], "[tools.hobb]\n", "[tools.hobb]\nhue = \"red\"\n", 1),
		"clone/repo/tools/hobb/tools.toml": repoTool("checks", "The check of the file names", "depends = []\n"+fieldTool),
		"clone/repo/packs.toml":            repoFiles["clone/repo/packs.toml"] + "[pack.hues]\nhobb = { label = \"pack\", shades = [ \"blue\" ] }\n",
	})
	s.m.push(core.Item{Kind: core.AddPack, Names: []string{"hues"}, Projects: []string{"web"}})
	s.cursorTo("hobb")
	tab := s.m.fileTable("hobb")
	if l, _ := valueAt(tab, []string{"label"}); l != "pack" {
		t.Fatalf("the label after the pack: %v", l)
	}
	s.set("label", "mine")
	s.edited("another value", `tools.hobb.label "mine"`, 2)
	if out := planned(t, s); !strings.Contains(out, "label = \"mine\"") {
		t.Errorf("the planned file:\n%s", out)
	}
	s.set("label", "pack")
	s.edited("the value of the pack", "", 1)
}

// TestFieldsProjects: the field projects starts with the accepted links. A link that
// the form removes leaves the list, and the other links stay (D27).
func TestFieldsProjects(t *testing.T) {
	s := openScreen(t, repoSide, nil)
	s.detect(func(d *core.Detection) { d.Links[1].Projects = []string{"api", "web"} })
	s.press("a")
	if got := s.linksNow(); !strings.Contains(got, "hobb") {
		t.Fatalf("the links %s", got)
	}
	names := func() []string {
		l := slices.Clone(s.m.linksOf("hobb"))
		slices.Sort(l)
		return l
	}
	before := names()
	for s.m.cur != toolsTab {
		s.press("tab")
	}
	s.cursorTo("hobb")
	s.press("e")
	s.field("projects")
	if got := s.m.form.value(s.m.form.focus); got != strings.Join(s.m.linksOf("hobb"), ", ") {
		t.Fatalf("projects starts with %q, the links %v", got, before)
	}
	drop := s.m.linksOf("hobb")[0]
	s.put("projects", strings.Join(before[1:], ", "))
	s.press("enter")
	if s.m.form != nil {
		t.Fatalf("the form stays open: %s", s.m.form.bad)
	}
	if got := names(); !slices.Equal(got, before[1:]) {
		t.Errorf("the links after the removal of %s: %v, want %v", drop, got, before[1:])
	}
	if out := planned(t, s); !strings.Contains(out, "[tools.hobb]\nprojects = [\""+before[1]+"\"]") && !strings.Contains(out, "projects = [ \""+before[1]+"\" ]") {
		t.Errorf("the planned file:\n%s", out)
	}
	s.press("e")
	s.field("projects")
	if got := s.m.form.value(s.m.form.focus); got != before[1] {
		t.Errorf("projects starts again with %q, want %s", got, before[1])
	}
	s.press("esc")
	// Another change does not bring the link back.
	s.set("env", "ci")
	if got := names(); !slices.Equal(got, before[1:]) {
		t.Errorf("the links after another edit: %v", got)
	}
}

// TestFieldsEmptyChoice: the choice "" goes into the field as "", so Accept sets it
// and does not remove the key.
func TestFieldsEmptyChoice(t *testing.T) {
	s := openScreen(t, repoSide, map[string]string{
		reviewTools:                        strings.Replace(repoFiles[reviewTools], "[tools.hobb]\n", "[tools.hobb]\nchannel = \"beta\"\n", 1),
		"clone/repo/tools/hobb/tools.toml": repoTool("checks", "The check of the file names", "depends = []\n[defaults]\nchannel = \"\"\n[choices]\nchannel = [ \"\", \"beta\" ]\n"),
	})
	s.cursorTo("hobb")
	s.press("e")
	s.field("channel")
	fd := &s.m.form.fields[s.m.form.focus]
	if got := fd.key.notes[0]; got != `one of: "", beta · default ""` {
		t.Errorf("the dim line: %s", got)
	}
	s.press("ctrl+p")
	if got := fd.in.Value(); got != `""` || fd.tag != "" {
		t.Errorf("ctrl+p gives %q, the tag %q", got, fd.tag)
	}
	s.press("enter")
	s.edited("the empty choice", `tools.hobb.channel ""`, 1)
}

// TestFieldsRefusedList: a new detection can leave an edit that core refuses. The
// form shows each edit, and the user can take the bad ones off, one tool after the
// other.
func TestFieldsRefusedList(t *testing.T) {
	s := openScreen(t, repoSide, nil)
	s.detect(func(d *core.Detection) {
		d.Offers, d.Links = nil, []core.Link{{Tool: "brill", Projects: []string{"api"}}}
	})
	s.press("a")
	tools := func() {
		for s.m.cur != toolsTab {
			s.press("tab")
		}
	}
	tools()
	for _, tool := range []string{"hobb", "dapple"} {
		s.cursorTo(tool)
		s.press("e")
		s.put("env", "ci")
		s.put("projects", "api")
		s.press("enter")
		if s.m.form != nil {
			t.Fatalf("%s: %s", tool, s.m.form.bad)
		}
	}
	s.detect(func(d *core.Detection) { d.Offers, d.Projects, d.Links = nil, nil, nil })
	if core.CheckList(s.m.opt.Side, s.m.list) == nil || s.m.said == "" {
		t.Fatalf("core accepts the edits %s", s.configNow())
	}
	tools()

	s.cursorTo("hobb")
	s.press("e")
	for name, want := range map[string]string{"env": "ci", "projects": "api"} {
		s.field(name)
		if got := s.m.form.value(s.m.form.focus); got != want {
			t.Errorf("%s starts with %q, want %q", name, got, want)
		}
	}
	// Another edit does not make the bad one good.
	s.put("env", "dev, ci")
	s.press("enter")
	if s.m.form == nil || !strings.Contains(s.m.form.bad, "api") {
		t.Fatal("a refused list takes another edit")
	}
	s.put("env", "ci")
	s.put("projects", "")
	s.press("enter")
	s.edited("the first bad edit", `tools.hobb.env ["ci"]|tools.dapple.env ["ci"]|tools.dapple.projects ["api"]`, 2)
	s.cursorTo("dapple")
	s.set("projects", "")
	s.edited("the second bad edit", `tools.hobb.env ["ci"]|tools.dapple.env ["ci"]`, 2)
	if err := core.CheckList(s.m.opt.Side, s.m.list); err != nil {
		t.Errorf("the list: %v", err)
	}
}

// TestFieldsDash: the command of a value that starts with - has the word -- before
// the value.
func TestFieldsDash(t *testing.T) {
	s := fields(t, "")
	s.set("limit", "-3")
	s.edited("a negative number", "tools.hobb.limit -3", 1)
	if got, want := plainLines(s.m.tabs[toolsTab].bottom), "Same as: bootstrap config set tools.hobb.limit -- -3"; !strings.Contains(got, want) {
		t.Errorf("the bottom pane: %s, want %s", got, want)
	}
}
