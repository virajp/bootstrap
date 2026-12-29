package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/core"
)

// packsModel gives the Packs tab of a repository with the tools.toml lines
// <tools> and the project web, with the cursor on the pack p, which gives
// values to the tool n.
func packsModel(t *testing.T, tools string) *Model {
	t.Helper()
	ownHome(t, t.TempDir())
	root := dirtyRepo(t)
	clone := t.TempDir()
	keys := "summary = \"A tool\"\ncategory = \"core\"\ndefault_envs = []\ndepends = []\nroot_only = false\n"
	for path, text := range map[string]string{
		filepath.Join(clone, "repo/categories.toml"):        "[category.core]\ntitle = \"Core\"\n",
		filepath.Join(clone, "repo/packs.toml"):             "[pack.p]\nn = { kind = \"web\", skills = [ \"x\" ], who = \"pack\" }\no = {}\n",
		filepath.Join(clone, "repo/tools/n/tools.toml"):     keys + "[defaults]\nkind = \"\"\nskills = []\n[questions.who]\nquestion = \"Who?\"\n",
		filepath.Join(clone, "repo/tools/o/tools.toml"):     keys,
		filepath.Join(root, ".config/bootstrap/repo.toml"):  "format = 4\nrepo_name = \"x\"\ncore_branches = [ \"main\" ]\n[projects.web]\nfolder = \"apps/web\"\n",
		filepath.Join(root, ".config/bootstrap/tools.toml"): "format = 4\n" + tools,
	} {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	sd := core.Side{Root: root, Values: filepath.Join(root, ".config/bootstrap"), Clone: clone, Pwd: root}
	st, err := core.Open(sd)
	if err != nil {
		t.Fatal(err)
	}
	m := newModel(Options{Side: sd})
	m.lay = layoutFor(screenW, screenH)
	m.state, m.phase, m.cur = st, ready, packsTab
	m.refreshAll()
	return m
}

// projectsModel gives packsModel(t, "") with the lines <projects> in place of
// the project web.
func projectsModel(t *testing.T, projects string) *Model {
	t.Helper()
	m := packsModel(t, "")
	text := "format = 4\nrepo_name = \"x\"\ncore_branches = [ \"main\" ]\n" + projects
	if err := os.WriteFile(filepath.Join(m.opt.Side.Values, "repo.toml"), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	st, err := core.Open(m.opt.Side)
	if err != nil {
		t.Fatal(err)
	}
	m.state, m.eff = st, nil
	m.refreshAll()
	return m
}

// pressAll gives each key of <ks> to the dialog, else to the Packs tab.
func pressAll(m *Model, ks ...string) {
	for _, k := range ks {
		if m.modal != nil {
			m.modal.key(m, press(k))
			continue
		}
		m.packsKey(press(k))
	}
}

// plainLines gives the text of <lines>, with one space between the words.
func plainLines(lines []line) string {
	var out []string
	for _, l := range lines {
		out = append(out, strings.Join(strings.Fields(l.plain()), " "))
	}
	return strings.Join(out, "|")
}

func packMarkOf(t *testing.T, m *Model) (string, string) {
	t.Helper()
	p, ok := m.curPack()
	if !ok {
		t.Fatal("no pack")
	}
	return p.mark, m.packStatus(p.name, p.mark)
}

// TestPackValues: a pack is selected when add pack changes nothing for it,
// and a second space takes back only its own change.
func TestPackValues(t *testing.T) {
	expect := func(m *Model, where, mark, status string) {
		t.Helper()
		if mk, st := packMarkOf(t, m); mk != mark || st != status {
			t.Errorf("%s: %s %q, want %s %q", where, mk, st, mark, status)
		}
	}

	// No member is selected. The value of the pack answers the question.
	m := packsModel(t, "")
	expect(m, "new", packOff, "not selected")
	m.packSpace()
	if m.modal != nil {
		t.Fatalf("a dialog: %s", m.modal.title)
	}
	expect(m, "new, space", packAdd, "will add 2 tools, 3 values")
	m.packSpace()
	expect(m, "new, space again", packOff, "not selected")

	// Each tool is selected, with a part of the values: a different value of
	// the file stays.
	m = packsModel(t, "[tools.n]\nkind = \"own\"\nwho = \"me\"\n[tools.o]\n")
	expect(m, "a part", packSome, "some values are not set")
	m.packSpace()
	expect(m, "a part, space", packAdd, "will add 0 tools, 1 value")
	packs := m.changeLines()[inPacks]
	var lines []string
	for _, l := range packs {
		lines = append(lines, strings.Join(strings.Fields(l.plain()), " "))
	}
	if got := strings.Join(lines, "|"); got != `+ p gives values|└─ add "x" to n.skills|└─ record the pack p on the project web` {
		t.Errorf("review: %s", got)
	}
	m.packSpace()
	expect(m, "a part, space again", packSome, "some values are not set")
	if len(m.list.Items) != 0 {
		t.Errorf("items %v", m.list.Items)
	}

	// The file has each value: space removes nothing.
	m = packsModel(t, "[tools.n]\nkind = \"own\"\nskills = [ \"y\", \"x\" ]\nwho = \"me\"\n[tools.o]\n")
	expect(m, "full", packOn, "installed")
	m.packSpace()
	if len(m.list.Items) != 0 || m.modal != nil {
		t.Errorf("full, space: items %v, modal %v", m.list.Items, m.modal != nil)
	}
}

// TestOwnPacks: the own packs show after the catalog packs, an own pack hides
// the catalog pack of its name, and a problem of the file is a warning.
func TestOwnPacks(t *testing.T) {
	own := func(m *Model, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(m.opt.Side.Values, "packs.toml"), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		st, err := core.Open(m.opt.Side)
		if err != nil {
			t.Fatal(err)
		}
		m.state, m.eff = st, nil
		m.refreshAll()
	}
	bottom := func(m *Model) string {
		var out []string
		for _, l := range m.packsBottom() {
			out = append(out, strings.TrimSpace(l.plain()))
		}
		return strings.Join(out, " ")
	}

	m := packsModel(t, "")
	own(m, "[pack.a]\ndescription = \"Mine.\"\n\"pack:p\" = {}\n[pack.bad]\nnope = {}\n")
	if got := strings.Join(m.packNames(), " "); got != "p a" {
		t.Errorf("packs %s", got)
	}
	if got := strings.Join(m.packMembers("a"), " "); got != "n o" {
		t.Errorf("members %s", got)
	}
	if got := m.packsOf("n"); got != "p" {
		t.Errorf("packs of n: %s", got)
	}
	m.tabs[packsTab].left.move(1)
	m.refreshPacks()
	if b := bottom(m); !strings.Contains(b, "Mine.") || !strings.Contains(b, "nope is not a bootstrap tool (named in pack bad)") {
		t.Errorf("bottom: %s", b)
	}
	m.packSpace()
	if mk, st := packMarkOf(t, m); mk != packAdd || st != "will add 2 tools, 3 values" {
		t.Errorf("space: %s %s", mk, st)
	}

	m = packsModel(t, "")
	own(m, "[pack.p]\no = {}\n")
	if names, members := m.packNames(), m.packMembers("p"); strings.Join(names, " ") != "p" || strings.Join(members, " ") != "o" {
		t.Errorf("the same name: %v %v", names, members)
	}
	if got := m.packsOf("n"); got != "none" {
		t.Errorf("packs of n: %s", got)
	}

	m = packsModel(t, "")
	own(m, "[pack.p\n")
	if got := strings.Join(m.packNames(), " "); got != "p" || !strings.Contains(bottom(m), "the own packs are left out") {
		t.Errorf("broken: %s: %s", got, bottom(m))
	}
}

// TestPackProjects: the select of a pack asks for its projects, which go on
// the change of the pack (D10).
func TestPackProjects(t *testing.T) {
	const two = "[projects.web]\nfolder = \"apps/web\"\n[projects.api]\nfolder = \"apps/api\"\n"
	added := func(m *Model, where, same string, want ...string) {
		t.Helper()
		if m.modal != nil {
			t.Fatalf("%s: the dialog %s", where, m.modal.title)
		}
		if n := len(m.list.Items); n != 1 || !slices.Equal(m.list.Items[0].Projects, want) {
			t.Fatalf("%s: items %+v, want the projects %v", where, m.list.Items, want)
		}
		if b := plainLines(m.packsBottom()); !strings.Contains(b, "|Same as: "+same) {
			t.Errorf("%s: bottom %s", where, b)
		}
		if got := m.cliOf(m.list.Items[0]); got != same {
			t.Errorf("%s: command %q, want %q", where, got, same)
		}
	}
	none := func(m *Model, where string) {
		t.Helper()
		if len(m.list.Items) != 0 {
			t.Errorf("%s: items %+v", where, m.list.Items)
		}
		if b := plainLines(m.packsBottom()); strings.Contains(b, "Same as:") {
			t.Errorf("%s: bottom %s", where, b)
		}
	}

	// Two projects: the window lists them by name, with the folder.
	m := projectsModel(t, two)
	pressAll(m, "space")
	if m.modal == nil {
		t.Fatal("two projects: no window")
	}
	if got := plainLines(m.modal.body); got != "▸ [ ] api apps/api|[ ] web apps/web" {
		t.Errorf("window: %s", got)
	}
	none(m, "the window")
	// Enter with no mark does nothing.
	pressAll(m, "enter")
	if m.modal == nil {
		t.Fatal("enter with no mark closes the window")
	}
	none(m, "enter with no mark")
	pressAll(m, "down", "space")
	if got := plainLines(m.modal.body); got != "[ ] api apps/api|▸ [x] web apps/web" {
		t.Errorf("one mark: %s", got)
	}
	pressAll(m, "enter")
	added(m, "one mark", "bootstrap add pack p --project web", "web")
	// The undo takes the record off with the pack.
	pressAll(m, "space")
	none(m, "undo")

	// Two marks go on in the order of the window; the review names each.
	pressAll(m, "space", "down", "space", "up", "space", "enter")
	added(m, "two marks", "bootstrap add pack p --project api --project web", "api", "web")
	packs := m.changeLines()[inPacks]
	if got := plainLines(packs); !strings.HasSuffix(got, "|└─ record the pack p on the project api|└─ record the pack p on the project web") {
		t.Errorf("review: %s", got)
	}

	// A second space takes a mark off. Esc closes the window with no change.
	m = projectsModel(t, two)
	pressAll(m, "space", "space", "space", "enter")
	if m.modal == nil {
		t.Fatal("a mark taken off: enter closes the window")
	}
	pressAll(m, "space", "esc")
	if m.modal != nil {
		t.Error("esc keeps the window")
	}
	none(m, "esc")

	// One project: no window.
	m = projectsModel(t, "[projects.root]\nfolder = \".\"\n")
	pressAll(m, "space")
	added(m, "one project", "bootstrap add pack p --project root", "root")

	// A project that has the record already gets no new one.
	m = projectsModel(t, "[projects.web]\nfolder = \"apps/web\"\npacks = [ \"p\" ]\n")
	pressAll(m, "space")
	if packs := m.changeLines()[inPacks]; strings.Contains(plainLines(packs), "record the pack") {
		t.Errorf("recorded: %s", plainLines(packs))
	}

	// No project: a dialog says how to add one, and any key closes it.
	m = projectsModel(t, "")
	pressAll(m, "space")
	if m.modal == nil || !strings.Contains(plainLines(m.modal.body), "|Add a project on the tab Config|") {
		t.Fatalf("no project: %+v", m.modal)
	}
	pressAll(m, "enter")
	if m.modal != nil {
		t.Error("no project: the window stays")
	}
	none(m, "no project")
}

// TestPackDeselectText: a pack that the change list removes keeps its text, with
// no --project (D24).
func TestPackDeselectText(t *testing.T) {
	m := packsModel(t, "[tools.o]\n")
	if err := os.WriteFile(filepath.Join(m.opt.Side.Values, "packs.toml"), []byte("[pack.a]\no = {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	st, err := core.Open(m.opt.Side)
	if err != nil {
		t.Fatal(err)
	}
	m.state, m.eff = st, nil
	m.refreshAll()
	m.tabs[packsTab].left.move(1)
	m.refreshPacks()
	pressAll(m, "space")
	if mk, _ := packMarkOf(t, m); mk != packRemove || m.modal != nil {
		t.Fatalf("mark %s, a dialog %v", mk, m.modal != nil)
	}
	if b := plainLines(m.packsBottom()); !strings.HasSuffix(b, "|Same as: one bootstrap remove tool for each member (no remove pack).") {
		t.Errorf("bottom %s", b)
	}
}

// TestPackProjectsScroll: the window scrolls with its cursor when it has more
// projects than lines, and fits in the smallest terminal.
func TestPackProjectsScroll(t *testing.T) {
	var b strings.Builder
	for i := range 30 {
		fmt.Fprintf(&b, "[projects.p%02d]\nfolder = \"apps/p%02d\"\n", i, i)
	}
	m := projectsModel(t, b.String())
	pressAll(m, "space")
	if n := len(m.modal.box()); n > modalMax {
		t.Errorf("the window has %d lines", n)
	}
	shows := func(name string) {
		t.Helper()
		if !strings.Contains(plainLines(m.modal.box()), "▸ [ ] "+name) {
			t.Errorf("the cursor row %s does not show: %s", name, plainLines(m.modal.box()))
		}
	}
	shows("p00")
	for range 40 {
		pressAll(m, "down")
	}
	shows("p29")
	for range 5 {
		pressAll(m, "up")
	}
	shows("p24")
	for range 40 {
		pressAll(m, "up")
	}
	shows("p00")
}

// TestMacPackProjects: the Mac side has no projects, so the select of a pack
// opens no window and its command has no --project.
func TestMacPackProjects(t *testing.T) {
	ownHome(t, t.TempDir())
	root, clone := t.TempDir(), t.TempDir()
	vals := filepath.Join(root, "macos.toml")
	for path, text := range map[string]string{
		filepath.Join(clone, "macos/categories.toml"):    "[category.core]\ntitle = \"Core\"\n",
		filepath.Join(clone, "macos/packs.toml"):         "[pack.p]\no = {}\n",
		filepath.Join(clone, "macos/tools/o/tools.toml"): "summary = \"A tool\"\ncategory = \"core\"\ndepends = []\n",
		vals: "format = 3\n",
	} {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	sd := core.Side{Mac: true, Root: root, Values: vals, Clone: clone, Pwd: root}
	st, err := core.Open(sd)
	if err != nil {
		t.Fatal(err)
	}
	m := newModel(Options{Side: sd})
	m.lay = layoutFor(screenW, screenH)
	m.state, m.phase, m.cur = st, ready, packsTab
	m.refreshAll()
	pressAll(m, "space")
	if m.modal != nil {
		t.Fatalf("a window: %s", m.modal.title)
	}
	if len(m.list.Items) != 1 || m.list.Items[0].Projects != nil {
		t.Fatalf("items %+v", m.list.Items)
	}
	if b := plainLines(m.packsBottom()); !strings.HasSuffix(b, "|Same as: bootstrap mac add pack p") {
		t.Errorf("bottom %s", b)
	}
}

// TestHostileNames: a name of the repository is one word of each command that the
// panes show.
func TestHostileNames(t *testing.T) {
	const bad, inner, proj = `x\';id;$HOME#`, "y;id", "w';id;'"
	m := packsModel(t, "")
	path := filepath.Join(m.opt.Side.Values, "packs.toml")
	text := `[pack."x\\';id;$HOME#"]` + "\n\"pack:y;id\" = {}\n[pack.\"y;id\"]\no = {}\n"
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	st, err := core.Open(m.opt.Side)
	if err != nil {
		t.Fatal(err)
	}
	m.state, m.eff = st, nil
	m.refreshAll()
	if names := m.packNames(); !slices.Contains(names, bad) || !slices.Contains(names, inner) {
		t.Fatalf("the packs %q", names)
	}
	for _, c := range []struct {
		it    core.Item
		start string
		want  []string
	}{
		{
			core.Item{Kind: core.AddPack, Names: []string{bad}, Exclude: []string{"pack:" + inner, "pack:" + bad}, Projects: []string{proj}},
			"bootstrap add pack ",
			[]string{bad, "--exclude", "pack:" + inner, "--exclude", "pack:" + bad, "--project", proj},
		},
		{core.Item{Kind: core.AddTool, Names: []string{bad, "n"}}, "bootstrap add tool ", []string{bad, "n"}},
		{core.Item{Kind: core.RemoveTool, Names: []string{bad, "n"}}, "bootstrap remove tool ", []string{bad, "n"}},
		{core.Item{Kind: core.Replace, Old: bad, New: inner}, "bootstrap replace tool ", []string{bad, inner}},
	} {
		words, ok := strings.CutPrefix(m.cliOf(c.it), c.start)
		if !ok {
			t.Errorf("the command %s, want %s", m.cliOf(c.it), c.start)
			continue
		}
		sameInShells(t, words, c.want...)
	}

	// The tab Packs shows the command of a selected own pack in quotes.
	for i := range m.packNames() {
		m.tabs[packsTab].left.cursor = i
		if p, _ := m.curPack(); p.name == inner {
			break
		}
	}
	pressAll(m, "space")
	if b := plainLines(m.packsBottom()); !strings.Contains(b, "|Same as: bootstrap add pack 'y;id' --project web") {
		t.Errorf("the bottom %s", b)
	}
}

// TestHostileRecords: the list of the packs that stay is one word of the command of a
// removed record. Core refuses a project name that is not lower case with hyphens.
func TestHostileRecords(t *testing.T) {
	const bad, key = `x\';id;$HOME#`, "repo.projects.web.packs"
	m := projectsModel(t, "[projects.web]\nfolder = \"apps/web\"\npacks = [ \"p\", \"x\\\\';id;$HOME#\" ]\n")
	for _, c := range []struct {
		pack, start string
		want        []string
	}{
		{"p", "bootstrap config set ", []string{key, `["x\\';id;$HOME#"]`}},
		{bad, "bootstrap config unset ", []string{key}},
	} {
		m.list.Unrecord = append(m.list.Unrecord, core.Record{Pack: c.pack, Project: "web"})
		m.readAfter()
		cmds := m.recordCommands(c.pack)
		if len(cmds) != 1 || !strings.HasPrefix(cmds[0], c.start) {
			t.Fatalf("the commands %q, want %s", cmds, c.start)
		}
		sameInShells(t, strings.TrimPrefix(cmds[0], c.start), c.want...)
	}
}
