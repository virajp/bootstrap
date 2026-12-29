package tui

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/core"
	"github.com/virajp/bootstrap/cli/internal/projects"
	"github.com/virajp/bootstrap/cli/internal/schema"
)

// The cases of the tab Config: its golden screens, and the edits that its keys make.

const (
	repoValues  = "repo/.config/bootstrap/repo.toml"
	levelValues = "repo/.config/bootstrap/releases.toml"
	ownValues   = "repo/.config/bootstrap/packs.toml"
)

// configFiles gives a repository with a row in each group.
func configFiles() map[string]string {
	files := packsWith(packsProjects(`product_name = "Sample"
[branches.main]
landing = "pr"
[members.tools]
folder = "tools"
type = "folder"
[projects.web]
folder = "apps/web"
packs = [ "trim" ]
[projects.site]
folder = "site"
[release.web.app]
type = "tag"
tag = "web@{version}"
branch = "main"
`))
	files[levelValues] = "format = 4\nweb = \"MINOR\"\n"
	files[ownValues] = `[pack.mine]
description = "The pack of the house."
quill = { color = "blue" }
hobb = {}
"pack:trim" = {}
[pack.outer]
"pack:mine" = {}
`
	return files
}

// openConfig opens the tab Config of configFiles with <more>.
func openConfig(t *testing.T, more map[string]string) *screen {
	t.Helper()
	files := configFiles()
	for path, text := range more {
		files[path] = text
	}
	s := openScreen(t, repoSide, files)
	s.press("tab", "tab")
	if s.m.cur != configTab {
		t.Fatalf("the tab %d", s.m.cur)
	}
	return s
}

// toConfig goes to the tab Config from the tab Detected, Tools or Packs.
func (s *screen) toConfig() {
	s.t.Helper()
	for range 3 {
		if s.m.cur != configTab {
			s.press("tab")
		}
	}
	if s.m.cur != configTab {
		s.t.Fatalf("no tab Config: the dialog %q", s.title())
	}
}

// toRow puts the cursor on the row <name> of the group <title>. A name of the form
// <pack>/<member> is a member. With an empty name, the cursor is on the group.
func (s *screen) toRow(title, name string) {
	s.t.Helper()
	t := s.m.tabs[configTab]
	s.press("left")
	i := slices.IndexFunc(configGroups, func(g configGroup) bool { return g.title == title })
	if s.m.modal != nil {
		s.t.Fatalf("a dialog is open: %s", s.title())
	}
	for range configGroups {
		if t.left.cursor > i {
			s.press("up")
		} else if t.left.cursor < i {
			s.press("down")
		}
	}
	if name == "" {
		return
	}
	s.press("right")
	for range t.right.rows {
		s.press("up")
	}
	for range t.right.rows {
		if r, ok := s.m.curConfig(); ok && rowName(r) == name {
			return
		}
		s.press("down")
	}
	s.t.Fatalf("no row %s in %s: %s", name, title, s.rows())
}

func rowName(r configRow) string {
	if r.member != "" {
		return r.name + "/" + r.member
	}
	return r.name
}

// problem gives the problem that the form shows, or "" with no form.
func (s *screen) problem() string {
	if s.m.form == nil {
		return ""
	}
	for _, fd := range s.m.form.fields {
		if fd.refused != "" {
			return fd.refused
		}
	}
	return s.m.form.bad
}

// rows gives the marks and the names of the rows of the right pane.
func (s *screen) rows() string {
	var out []string
	for _, r := range s.m.tabs[configTab].right.rows {
		if c, ok := r.(configRow); ok {
			out = append(out, strings.TrimSpace(c.mark+" "+rowName(c)))
		}
	}
	return strings.Join(out, "|")
}

// below gives the text of the bottom pane of the tab Config.
func (s *screen) below() string { return plainLines(s.m.tabs[configTab].bottom) }

// refuses fails when the key <key> changes the list or opens a window, or when the
// bottom pane does not start with <want>.
func (s *screen) refuses(what, key, want string) {
	s.t.Helper()
	before := s.configNow()
	s.press(key)
	if s.m.modal != nil || s.configNow() != before || !strings.HasPrefix(s.below(), want) {
		s.t.Errorf("%s: a dialog %v, the edits %s, the bottom %s, want %q", what, s.m.modal != nil, s.configNow(), s.below(), want)
	}
	s.press("up", "down")
}

// commands gives the commands of the row under the cursor.
func (s *screen) commands() string {
	r, _ := s.m.curConfig()
	return strings.Join(s.m.rowCommands(r), "|")
}

// review gives the lines of the section Config of the review.
func (s *screen) review() string { return plainLines(s.m.changeLines()[inConfig]) }

// mark puts a mark on the row <name> of the open window of the members, or clears it.
func (s *screen) mark(names ...string) {
	s.t.Helper()
	for _, n := range names {
		for range s.m.modal.body {
			s.press("up")
		}
		found := false
		for range s.m.modal.body {
			if i := slices.IndexFunc(s.m.modal.body, func(l line) bool { return strings.HasPrefix(l.plain(), "▸") }); i >= 0 {
				if f := strings.Fields(strings.NewReplacer("[ ]", "", "[+]", "", "[x]", "", "▸", "").Replace(s.m.modal.body[i].plain())); f[0] == n {
					found = true
					break
				}
			}
			s.press("down")
		}
		if !found {
			s.t.Fatalf("no row %s in the window: %s", n, plainLines(s.m.modal.body))
		}
		s.press("space")
	}
}

// TestConfigGroups: each group with its rows, and the bottom pane of a row.
func TestConfigGroups(t *testing.T) {
	s := openConfig(t, nil)
	s.golden("config-repository")
	s.toRow("Branches", "main")
	s.golden("config-branches")
	s.toRow("Members", "tools")
	s.golden("config-members")
	s.toRow("Projects", "web")
	s.golden("config-projects")
	s.toRow("Release tasks", "web.app")
	s.golden("config-release-tasks")
	s.toRow("Release levels", "web")
	s.golden("config-release-levels")
	s.toRow("Own packs", "mine")
	s.golden("config-own-packs")
	s.toRow("Own packs", "mine/quill")
	s.golden("config-own-member")
	if l := s.m.tabs[configTab].left; l.top != 0 || len(l.rows) != len(configGroups) || s.m.lay.paneH < len(l.rows)+1 {
		t.Errorf("the left pane scrolls: %d rows in %d", len(l.rows), s.m.lay.paneH)
	}
}

// TestConfigSchema: the rows and their fields are the keys of the schema: each key that
// the tab does not hide has one field, and no field is a key that the schema does not
// have (D28).
func TestConfigSchema(t *testing.T) {
	var got, want []string
	pattern := func(g configGroup, fd configField) string {
		path := slices.Clone(fd.path)
		for i := range g.names {
			path[i+1] = "*"
		}
		return strings.Join(path, ".")
	}
	var all []string
	for _, r := range repositoryRows() {
		all = append(all, r.name)
		for _, fd := range r.fields {
			got = append(got, strings.Join(fd.path, "."))
		}
	}
	if s := strings.Join(all, " "); s != "repo_name product_name repo_url core_branches default_branch commits.style commits.scopes environments worktree.files topology topology_reason home" {
		t.Errorf("the rows of Repository: %s", s)
	}
	for _, g := range configGroups[inBranches : inReleaseTasks+1] {
		path := []string{g.base}
		for range g.names {
			path = append(path, "x")
		}
		for _, fd := range groupFields(g, path) {
			got = append(got, pattern(g, fd))
			if schema.Find(schema.Repo, fd.path) != fd.key {
				t.Errorf("%v has another key", fd.path)
			}
		}
	}
	for _, k := range schema.Repo {
		if k.Type != schema.Table && !slices.Contains(hiddenKeys[core.RepoValues], strings.Split(k.Path, ".")[0]) {
			want = append(want, k.Path)
		}
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("the fields\n%v\nthe schema\n%v", got, want)
	}
	for _, k := range schema.Releases {
		if k.Path != "*" && !slices.Contains(hiddenKeys[core.ReleaseLevels], k.Path) {
			t.Errorf("releases.toml has the key %s, which has no row", k.Path)
		}
	}
	if schema.Find(schema.Repo, []string{coreBranches}) == nil {
		t.Errorf("repo.toml has no key %s", coreBranches)
	}
	if levelField("web").key != &schema.Releases[slices.IndexFunc(schema.Releases, func(k schema.Key) bool { return k.Path == "*" })] {
		t.Error("the key of a level")
	}
}

// TestConfigTabs: the Mac has three tabs and never the tab Config.
func TestConfigTabs(t *testing.T) {
	s := openScreen(t, macSide, nil)
	if !slices.Equal(s.m.order, []int{toolsTab, packsTab, detectedTab}) || strings.Contains(stripStyle(s.m.View().Content), "Config") {
		t.Errorf("the tabs of the Mac: %v", s.m.order)
	}
	s.press("tab", "tab")
	s.gave(true) // The detection starts.
	s = openScreen(t, repoSide, nil)
	if !slices.Equal(s.m.order, []int{toolsTab, packsTab, configTab, detectedTab}) {
		t.Errorf("the tabs of a repository: %v", s.m.order)
	}
}

// TestConfigEdit: e edits a key, and the value of the file is no edit.
func TestConfigEdit(t *testing.T) {
	s := openConfig(t, nil)
	s.toRow("Repository", "product_name")
	s.set("product_name", "Other")
	s.edited("a text", `repo.product_name "Other"`, 1)
	if got := s.commands(); got != "bootstrap config set repo.product_name Other" {
		t.Errorf("the command %q", got)
	}
	s.set("product_name", "Sample")
	s.edited("the value of the file", "", 0)
	s.set("product_name", "")
	s.edited("an empty field", "repo.product_name unset", 1)
	if got, want := s.review(), "- product_name Repository|product_name: Sample → not set"; got != want {
		t.Errorf("the review %q, want %q", got, want)
	}
	s.press("d")
	s.edited("d again", "", 0)

	// The key goes, and e with no change takes the removal back.
	s.press("d", "e")
	if v := s.m.form.value(0); v != "Sample" {
		t.Errorf("the form of a removed row starts with %q", v)
	}
	s.press("esc")
	s.edited("a cancel", "repo.product_name unset", 1)
	s.press("e", "enter")
	s.edited("an accept with no change", "", 0)

	s.toRow("Repository", "repo_url")
	s.refuses("a key with no value", "d", "repo.repo_url is not set")
	s.refuses("n", "n", "Edit a row with e")
	s.press("space")
	s.edited("space", "", 0)

	// The table home is one row and one edit, and no key left is no edit.
	s.toRow("Repository", "home")
	s.press("e")
	s.put("folder", "..")
	s.put("type", "sibling")
	s.press("enter")
	s.edited("home", `repo.home {"folder": "..", "type": "sibling"}`, 1)
	if got := s.commands(); got != `bootstrap config set repo.home '{"folder":"..","type":"sibling"}'` {
		t.Errorf("the command of home %q", got)
	}
	s.press("e")
	s.put("folder", "")
	s.put("type", "")
	s.press("enter")
	s.edited("an empty home", "", 0)
}

// TestConfigRefused: core refuses what config set and config unset refuse: the form
// stays open, and d shows a dialog.
func TestConfigRefused(t *testing.T) {
	s := openConfig(t, nil)
	s.toRow("Repository", "repo_name")
	s.set("repo_name", "")
	if !strings.Contains(s.problem(), "repo_name") {
		t.Fatal("a required key with no value")
	}
	s.press("esc", "d")
	if s.m.modal == nil || s.configNow() != "" {
		t.Fatalf("d on a required key: %s", s.configNow())
	}
	s.golden("config-refused")
	s.press("enter")
	s.toRow("Repository", "topology")
	s.set("topology", "round")
	if s.problem() == "" {
		t.Error("a text that is no choice")
	}
}

// TestConfigBranches: a branch has its table only, and core_branches has its row.
func TestConfigBranches(t *testing.T) {
	s := openConfig(t, map[string]string{repoValues: strings.Replace(configFiles()[repoValues], `[ "main" ]`, `[ "main", "next" ]`, 1)})
	s.toRow("Branches", "next")
	s.refuses("d with no table", "d", "Remove the branch from core_branches of Repository")
	s.refuses("n", "n", "Add the branch to core_branches of Repository")
	s.set("landing", "pr")
	s.edited("a new table", `repo.branches.next {"landing": "pr"}`, 1)
	if got := s.rows(); got != "main|[~] next" {
		t.Errorf("the rows %s", got)
	}
	s.press("d")
	s.edited("d on a new table", "", 0)
	s.toRow("Branches", "main")
	s.press("d")
	s.edited("d", "repo.branches.main unset", 1)
	if got := s.rows(); got != "[-] main|next" {
		t.Errorf("the rows %s", got)
	}
}

// TestConfigTables: a new row is one edit with the whole table, and a row of the file
// has one edit for each field.
func TestConfigTables(t *testing.T) {
	s := openConfig(t, nil)
	s.toRow("Members", "")
	s.press("n")
	s.golden("config-new-member")
	s.press("enter")
	if s.problem() != needText {
		t.Fatal("n with no name")
	}
	s.put("name", "tools")
	s.put("type", "folder")
	s.press("enter")
	if !strings.Contains(s.problem(), "tools is used") {
		t.Fatal("n with a used name")
	}
	s.put("name", "docs")
	s.put("folder", "docs")
	s.press("enter")
	s.edited("a new member", `repo.members.docs {"folder": "docs", "type": "folder"}`, 1)
	if got, want := s.commands(), `bootstrap config set repo.members.docs '{"folder":"docs","type":"folder"}'`; got != want {
		t.Errorf("the command %q, want %q", got, want)
	}
	s.set("label", "The docs")
	s.edited("an edit of a new row", `repo.members.docs {"folder": "docs", "label": "The docs", "type": "folder"}`, 1)
	s.press("d")
	s.edited("d on a new row", "", 0)

	s.toRow("Members", "tools")
	s.press("e")
	s.put("label", "Tools")
	s.put("folder", "utils")
	s.press("enter")
	s.edited("two fields", `repo.members.tools.folder "utils"|repo.members.tools.label "Tools"`, 1)
	if got, want := s.commands(), `bootstrap config set repo.members.tools '{"folder":"utils","label":"Tools","type":"folder"}'`; got != want {
		t.Errorf("the command %q, want %q", got, want)
	}
	if got, want := s.review(), "~ tools Members|folder: tools → utils|label: not set → Tools"; got != want {
		t.Errorf("the review %q, want %q", got, want)
	}
	s.press("d")
	s.edited("d", "repo.members.tools unset", 1)

	// The name of a removed row is used also.
	s.press("n")
	s.put("name", "tools")
	s.put("type", "folder")
	s.press("enter")
	if !strings.Contains(s.problem(), "tools is used") {
		t.Error("the name of a removed row")
	}
	s.press("esc")

	s.toRow("Release tasks", "")
	s.press("n")
	if got := s.names(); got != "project kind type tag version branch from preflight workflow task args" {
		t.Errorf("the fields of a release task: %s", got)
	}
}

// TestConfigLevels: a level only goes up, except after d (D14).
func TestConfigLevels(t *testing.T) {
	s := openConfig(t, nil)
	s.toRow("Release levels", "web")
	s.press("e")
	if got := strings.Join(s.m.form.fields[0].key.typ.choices, " "); got != "MINOR MAJOR" {
		t.Errorf("the levels %s", got)
	}
	s.golden("config-level")
	s.put("web", "PATCH")
	s.press("enter")
	if !strings.HasPrefix(s.problem(), "Give one of: ") {
		t.Fatal("a lower level")
	}
	s.press("esc")
	s.set("web", "MAJOR")
	s.edited("a higher level", `releases.web "MAJOR"`, 1)
	s.press("d", "e")
	if got := strings.Join(s.m.form.fields[0].key.typ.choices, " "); got != "NONE PATCH MINOR MAJOR" {
		t.Errorf("the levels after d %s", got)
	}
	s.put("web", "PATCH")
	s.press("enter")
	s.edited("a lower level after d", `releases.web unset|releases.web "PATCH"`, 1)
	if got, want := s.review(), "~ web Release levels|web: MINOR → PATCH"; got != want {
		t.Errorf("the review %q, want %q", got, want)
	}
	if got := s.commands(); got != "bootstrap config unset releases.web|bootstrap config set releases.web PATCH" {
		t.Errorf("the commands %q", got)
	}
	s.press("d")
	s.press("d")
	s.edited("back to the file", "", 0)

	s.press("n")
	if got := strings.Join(s.m.form.fields[0].key.typ.choices, " "); got != "site" {
		t.Errorf("the candidates %s", got)
	}
	s.put("name", "other")
	s.press("enter")
	if s.m.form == nil {
		t.Fatal("a level with no text")
	}
	s.put("level", "NONE")
	s.press("enter")
	s.edited("another name", `releases.other "NONE"`, 1)
}

// TestConfigProjects: a new project takes part in the packs of the same list, and the
// packs of a project leave with it.
func TestConfigProjects(t *testing.T) {
	s := openConfig(t, map[string]string{repoValues: strings.Replace(configFiles()[repoValues], "folder = \"site\"\n", "folder = \"site\"\npacks = [ \"trim\" ]\n", 1)})
	s.toRow("Projects", "")
	s.press("n")
	s.put("name", "api")
	s.put("folder", "apps/api")
	s.press("enter")
	s.edited("a new project", `repo.projects.api {"folder": "apps/api"}`, 1)
	s.m.cur = packsTab
	s.toPack("loft")
	s.press("space")
	s.mark("api")
	s.press("enter")
	if len(s.m.list.Items) != 1 || !slices.Equal(s.m.list.Items[0].Projects, []string{"api"}) {
		t.Fatalf("the pack of a new project: %+v, %q", s.m.list.Items, s.m.said)
	}
	res, err := core.Plan(s.m.opt.Side, s.m.list, core.Options{DryRun: true, PicksOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	record := false
	for _, c := range res.Changes {
		record = record || strings.Contains(string(c.Content), "[projects.api]") && strings.Contains(string(c.Content), "loft")
	}
	if !record {
		t.Error("the plan has no record of the pack on api")
	}
	s.press("tab")
	s.toRow("Projects", "api")
	s.press("d")
	s.edited("the project goes", "", 0)

	// d on a project of the file takes its records off the list.
	s.toRow("Projects", "site")
	s.m.list.Unrecord = []core.Record{{Project: "site", Pack: "trim"}}
	s.press("d")
	s.edited("a project of the file", "repo.projects.site unset", 1)
	s.press("d")
	s.edited("d again", "", 0)
	if len(s.m.list.Unrecord) != 0 {
		t.Errorf("the records: %+v", s.m.list.Unrecord)
	}

	// A release names web, so core refuses its removal.
	s.toRow("Projects", "web")
	s.press("d")
	if s.m.modal == nil || s.configNow() != "" {
		t.Errorf("a project that a release names: %s", s.configNow())
	}
}

// TestConfigDetected: the tab Config and the tab Detected never have a project two
// times.
func TestConfigDetected(t *testing.T) {
	s := openConfig(t, nil)
	s.toRow("Projects", "")
	add := func(name, folder string) {
		t.Helper()
		s.toRow("Projects", "")
		s.press("n")
		s.put("name", name)
		s.put("folder", folder)
		s.press("enter")
	}
	add("mine", "docs")
	s.edited("a new project", `repo.projects.mine {"folder": "docs"}`, 1)
	s.detect(nil)
	s.press("down", "right")
	for range 5 {
		r := s.m.tabs[detectedTab].right
		if d, ok := r.rows[r.cursor].(detRow); ok && d.prop.proj != nil && d.prop.proj.Name == "docs" {
			break
		}
		s.press("down")
	}
	s.press("space")
	if s.m.said != "docs is on the tab Config already" || len(s.m.accepted) != 0 {
		t.Errorf("the accept: %q, %v", s.m.said, s.m.accepted)
	}
	s.press("a")
	if got := s.linksNow(); !strings.HasPrefix(got, "api=apps/api glim:") {
		t.Errorf("a skips docs: %q", got)
	}
	s.toConfig()
	s.toRow("Projects", "api")
	if got := s.rows(); got != "site|web|[+] mine|[+] api" {
		t.Errorf("the rows %s", got)
	}
	s.golden("config-detected")
	s.refuses("e", "e", "Change it on the tab Detected")
	s.refuses("d", "d", "Change it on the tab Detected")
	add("api", "other")
	if !strings.Contains(s.problem(), "api is used") {
		t.Error("n with the name of an accepted project")
	}
	s.press("esc")
	s.toRow("Projects", "web")
	s.refuses("d with new links", "d", "Take the links back on the tab Detected first")
	s.press("e")
	if s.m.form == nil {
		t.Error("e with new links")
	}
}

// TestConfigReleasesBroken: a releases.toml that is not valid has one row with the
// error, and an edit of it can leave.
func TestConfigReleasesBroken(t *testing.T) {
	s := openConfig(t, map[string]string{levelValues: "format = 4\nweb = \"HUGE\"\n"})
	s.toRow("Release levels", "releases.toml")
	if s.rows() != "[!] releases.toml" {
		t.Errorf("the rows %s", s.rows())
	}
	for _, k := range []string{"n", "e", "d"} {
		before := s.below()
		s.press(k)
		if s.m.modal != nil || s.configNow() != "" || !strings.Contains(s.m.said, "HUGE") {
			t.Errorf("%s: %q, %s", k, s.m.said, before)
		}
	}
}

// TestConfigBadEdit: the user can take each bad edit off, also when core refuses the
// rest of the list.
func TestConfigBadEdit(t *testing.T) {
	s := openConfig(t, nil)
	s.m.list.Config = []core.ConfigEdit{
		{File: core.RepoValues, Path: []string{"projects", "one", "folder"}, Value: "apps/web"},
		{File: core.RepoValues, Path: []string{"projects", "two", "folder"}, Value: "site"},
	}
	s.m.refreshAll()
	s.toRow("Projects", "one")
	s.press("d")
	if got := s.configNow(); got != `repo.projects.two.folder "site"` || s.m.said == "" || s.m.modal != nil {
		t.Fatalf("the first edit: %s, %q", got, s.m.said)
	}
	s.toRow("Projects", "two")
	s.press("d")
	s.edited("the second edit", "", 0)
	if s.m.said != "" {
		t.Errorf("a message %q", s.m.said)
	}
}

// TestConfigReview: the section Config of the review.
func TestConfigReview(t *testing.T) {
	s := openConfig(t, nil)
	s.toRow("Repository", "product_name")
	s.set("product_name", "Other")
	s.toRow("Members", "tools")
	s.press("d")
	s.toRow("Projects", "")
	s.press("n")
	s.put("name", "api")
	s.put("folder", "apps/api")
	s.press("enter")
	s.toRow("Own packs", "mine/quill")
	s.press("d")
	s.counted("four rows", 4)
	reviewPlan(s, []string{repoValues, ownValues}, nil)
	s.press("r")
	s.run()
	s.golden("config-review")
}

// TestConfigReadOnly: read-only mode shows the tab and changes nothing.
func TestConfigReadOnly(t *testing.T) {
	s := openConfig(t, nil)
	s.m.readOnly = true
	s.m.refreshAll()
	s.golden("config-read-only")
	s.toRow("Own packs", "mine")
	for _, k := range []string{"n", "e", "d", "m"} {
		s.press(k)
		s.press("esc")
		if s.configNow() != "" || s.m.form != nil {
			t.Errorf("%s changes the list", k)
		}
	}
}

// TestOwnPackNew: n asks the name, then opens the window of the members. The new pack
// is on the tab Packs at once, and an item of the same list selects it.
func TestOwnPackNew(t *testing.T) {
	s := openConfig(t, nil)
	s.toRow("Own packs", "")
	s.press("n")
	s.put("name", "mine")
	s.press("enter")
	if !strings.Contains(s.problem(), "mine is used") {
		t.Fatal("a used name")
	}
	// core has the rule: the name of a catalog pack.
	s.put("name", "trim")
	s.press("enter")
	if !strings.Contains(s.problem(), "trim") || s.configNow() != "" {
		t.Fatal("the name of a catalog pack")
	}
	s.put("name", "acme")
	s.press("enter")
	if s.m.form != nil || s.m.modal == nil || s.configNow() != "" {
		t.Fatalf("no window of the members: %s", s.configNow())
	}
	s.mark("glim", "pack:mine")
	s.golden("config-pack-members")
	s.press("enter")
	s.edited("a new pack", `packs.acme {"glim": {}, "pack:mine": {}}`, 1)
	if got, want := s.commands(), `bootstrap config set packs.acme '{"glim":{},"pack:mine":{}}'`; got != want {
		t.Errorf("the command %q, want %q", got, want)
	}
	if got := s.rows(); !strings.Contains(got, "[+] acme|[+] acme/glim|[+] acme/pack:mine") {
		t.Errorf("the rows %s", got)
	}
	s.m.cur = packsTab
	s.toPack("acme")
	s.press("space")
	if s.m.modal != nil {
		s.mark("web")
		s.press("enter")
	}
	if len(s.m.list.Items) != 1 || s.m.list.Items[0].Names[0] != "acme" {
		t.Fatalf("the item: %+v, %q", s.m.list.Items, s.m.said)
	}
	if _, err := core.Plan(s.m.opt.Side, s.m.list, core.Options{DryRun: true, PicksOnly: true}); err != nil {
		t.Errorf("the plan: %v", err)
	}

	// The list selects the pack, so d is refused.
	s.m.cur = configTab
	s.toRow("Own packs", "acme")
	s.press("d")
	if s.m.modal == nil || !strings.Contains(plainLines(s.m.modal.body), "acme") || s.configNow() == "" {
		t.Errorf("d on a pack that the list selects: %s", s.configNow())
	}
}

// TestOwnPackMembers: the keys on a pack and on its members.
func TestOwnPackMembers(t *testing.T) {
	s := openConfig(t, nil)
	s.toRow("Own packs", "mine")
	s.press("m")
	s.golden("config-pack-window")
	s.mark("quill", "glim")
	s.press("enter")
	const next = `packs.mine {"description": "The pack of the house.", "glim": {}, "hobb": {}, "pack:trim": {}}`
	s.edited("m", next, 1)
	if got := s.rows(); got != "[~] mine|[+] mine/glim|mine/hobb|mine/pack:trim|[-] mine/quill|outer|outer/pack:mine" {
		t.Errorf("the rows %s", got)
	}
	s.toRow("Own packs", "mine/quill")
	s.golden("config-pack-changed")
	s.press("d") // The member comes back with its values.
	s.toRow("Own packs", "mine/glim")
	s.press("d")
	s.edited("back to the file", "", 0)

	s.toRow("Own packs", "mine/quill")
	s.press("e")
	if got := s.names(); got != "color nibs" && !strings.Contains(got, "color") {
		t.Errorf("the fields %s", got)
	}
	s.golden("config-member-form")
	s.press("esc")
	s.press("e")
	color := s.m.form.fields[0].q.Text
	s.press("esc")
	s.set(color, "")
	s.edited("a member with no value", `packs.mine {"description": "The pack of the house.", "hobb": {}, "pack:trim": {}, "quill": {}}`, 1)
	s.set(color, "blue")
	s.edited("the value of the file", "", 0)

	s.toRow("Own packs", "mine/pack:trim")
	s.refuses("e on a nested pack", "e", "A nested pack has no values")
	s.toRow("Own packs", "mine")
	s.press("d")
	if s.m.modal == nil || s.configNow() != "" || !strings.Contains(plainLines(s.m.modal.body), "outer") {
		t.Fatalf("d on a pack that another pack names: %s", s.configNow())
	}
	s.golden("config-pack-refused")
	s.press("enter")

	// The other pack goes first, then this one.
	s.toRow("Own packs", "outer/pack:mine")
	s.press("d")
	s.edited("the last member", `packs.outer {}`, 1)
	s.toRow("Own packs", "mine")
	s.press("d")
	s.edited("both", `packs.outer {}|packs.mine unset`, 2)
	if got := s.rows(); got != "[-] mine|[~] outer|[-] outer/pack:mine" {
		t.Errorf("the rows %s", got)
	}
	s.press("d")
	s.press("e")
	s.put("description", "A pack.")
	s.put("labels", `{"area": "docs"}`)
	s.press("enter")
	if got := s.configNow(); !strings.Contains(got, `"description": "A pack."`) || !strings.Contains(got, `"labels": {"area": "docs"}`) {
		t.Errorf("the description and the labels: %s", got)
	}
}

// TestOwnPackBad: a pack that is not valid has only d, and a packs.toml that does not
// parse has one row.
func TestOwnPackBad(t *testing.T) {
	s := openConfig(t, map[string]string{ownValues: "[pack.mine]\nnothing = {}\n[pack.good]\nhobb = {}\n"})
	s.toRow("Own packs", "mine")
	if got := s.rows(); got != "good|good/hobb|[!] mine" {
		t.Errorf("the rows %s", got)
	}
	s.golden("config-pack-bad")
	for _, k := range []string{"e", "m"} {
		s.press(k)
		if s.m.modal != nil || s.m.said == "" {
			t.Errorf("%s on a bad pack", k)
		}
	}
	s.press("d")
	s.edited("d", "packs.mine unset", 1)

	s = openConfig(t, map[string]string{ownValues: "[pack.mine\n"})
	s.toRow("Own packs", "packs.toml")
	for _, k := range []string{"n", "e", "m", "d"} {
		s.press(k)
		if s.m.modal != nil || s.configNow() != "" || s.m.said == "" {
			t.Errorf("%s with a packs.toml that does not parse: %q", k, s.m.said)
		}
	}
	if got := s.rows(); got != "[!] packs.toml" {
		t.Errorf("the rows %s", got)
	}
}

// TestConfigAcceptedProject: an accepted project of a detection is on the list with the
// edits: core refuses an edit that gives a project of the file its folder.
func TestConfigAcceptedProject(t *testing.T) {
	s := openConfig(t, nil)
	s.detect(nil)
	s.m.setAccepted([]projects.Project{{Name: "docs", Folder: "docs"}})
	s.toConfig()
	s.toRow("Projects", "site")
	s.set("folder", "docs")
	if !strings.Contains(s.problem(), "same folder") {
		t.Errorf("the folder of an accepted project: %s", s.configNow())
	}
}

// TestConfigLevelNames: only the format of releases.toml has no row. A project can have
// the name of a key that repo.toml hides (D15).
func TestConfigLevelNames(t *testing.T) {
	s := openConfig(t, map[string]string{levelValues: "format = 4\nmigrations = \"PATCH\"\n"})
	s.toRow("Release levels", "migrations")
	if got := s.rows(); got != "migrations" {
		t.Errorf("the rows %s", got)
	}
	s.press("n")
	s.put("name", "bootstrap_commit")
	s.put("level", "MAJOR")
	s.press("enter")
	s.edited("a new level", `releases.bootstrap_commit "MAJOR"`, 1)
	if got, want := s.review(), "+ bootstrap_commit Release levels|bootstrap_commit: not set → MAJOR"; got != want {
		t.Errorf("the review %q, want %q", got, want)
	}
	s.press("n")
	s.put("name", "format")
	s.put("level", "MAJOR")
	s.press("enter")
	if s.problem() == "" || strings.Contains(s.configNow(), "format") {
		t.Errorf("a level with the name format: %s", s.configNow())
	}
}

// TestOwnPackChoices: a question of a member offers its choices, as in the form of a
// tool (D13, D30).
func TestOwnPackChoices(t *testing.T) {
	s := openConfig(t, map[string]string{
		"clone/repo/tools/quill/tools.toml": repoTool("build", "The writer of the pages", "depends = []\n[defaults]\nnibs = []\n[questions.color]\nquestion = \"Which color?\"\n[choices]\ncolor = [ \"blue\", \"red\" ]\n"),
	})
	s.toRow("Own packs", "mine/quill")
	s.press("e")
	s.field("quill.color")
	if b := stripStyle(s.m.View().Content); !strings.Contains(b, "one of: blue, red") || !strings.Contains(b, "Which color?") {
		t.Errorf("the lines of the field: %s", b)
	}
	s.press("ctrl+n")
	if v := s.m.form.value(s.m.form.focus); v != "red" {
		t.Errorf("ctrl+n gives %q", v)
	}
	s.press("enter")
	if got := s.configNow(); !strings.Contains(got, `"quill": {"color": "red"}`) {
		t.Errorf("the edit %s", got)
	}
}

// TestOwnPackStale: the clone loses a tool that an edit of an own pack names, and another
// own pack names this pack. d takes the edit off, and then core has its rule again (D29).
func TestOwnPackStale(t *testing.T) {
	const lone = "clone/repo/tools/lone/tools.toml"
	s := openConfig(t, map[string]string{lone: repoTool("build", "A tool that goes", "depends = []\n")})
	s.toRow("Own packs", "mine")
	s.press("m")
	s.mark("lone")
	s.press("enter")
	s.counted("the edit", 1)
	if err := os.RemoveAll(filepath.Dir(filepath.Join(s.home, lone))); err != nil {
		t.Fatal(err)
	}
	s.press("r")
	s.run()
	s.press("esc")
	s.toRow("Own packs", "mine")
	for _, k := range []string{"m", "e"} {
		s.press(k)
		if s.m.modal != nil {
			s.press("esc")
		}
	}
	s.press("d")
	s.edited("d on a bad edit", "", 0)
	if s.m.modal != nil {
		t.Errorf("a dialog %q", s.title())
	}
	s.toRow("Own packs", "mine")
	s.press("d")
	if s.m.modal == nil || s.configNow() != "" {
		t.Errorf("d on the pack of the file: %s", s.configNow())
	}
}
