package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/core"
	"github.com/virajp/bootstrap/cli/internal/fail"
)

// The cases of the tab Config of the Mac: its golden screens, the edits that its keys
// make, and the packages that the user accepts on the tab Detected.

const macValues = "mac/macos.toml"

// openMacConfig opens the tab Config of the Mac with a config repo and four own
// packages, and <more> at the end of macos.toml.
func openMacConfig(t *testing.T, more string) *screen {
	t.Helper()
	s := openScreen(t, macSide, map[string]string{
		macValues: `format = 4
config_repo = "~/mac"
[install.frond]
via = "keg"
[install.moss]
via = "mise"
version = "1.2"
os = [ "macos" ]
depth = 3
[install.reed]
via = '<% "keg" %>'
[install.silt]
via = "mise"
version = "latest"
[tools.kegger]
[tools.pondview]
` + more,
		// No tool of the values selects gale, which declares the via gust.
		"clone/macos/tools/gale/tools.toml": "category = \"shell\"\nsummary = \"The wind\"\ndescription = \"The wind.\"\n[installers.gust]\nkind = \"gust\"\nrank = 3\n",
	})
	s.toConfig()
	return s
}

// detects opens the tab Detected with the unknown packages <pkgs>.
func (s *screen) detects(pkgs ...core.Package) {
	s.t.Helper()
	s.m.det, s.m.modal, s.m.detecting = nil, nil, false
	s.press("tab")
	s.gave(true)
	s.send(detectMsg{seq: s.m.detSeq, d: &core.Detection{State: s.m.state, Unknown: pkgs}})
	if s.m.cur != detectedTab || s.m.modal != nil {
		s.t.Fatalf("no tab Detected: the dialog %q", s.title())
	}
}

// TestMacConfigGroups: the two groups with their rows, and the bottom pane of a row.
func TestMacConfigGroups(t *testing.T) {
	s := openMacConfig(t, "")
	s.golden("mac-config")
	s.toRow("Config repo", "config_repo")
	s.golden("mac-config-repo")
	s.toRow("Own packages", "moss")
	s.golden("mac-config-packages")
	if got := s.rows(); got != "frond|moss|reed|silt" {
		t.Errorf("the rows %s", got)
	}
	// m is no key of the Mac.
	s.press("m")
	if s.m.modal != nil || s.m.said != "" || s.m.keysNow().Members.Enabled() {
		t.Errorf("m: the dialog %q, the message %q", s.title(), s.m.said)
	}
	s.edited("m", "", 0)
}

// TestMacConfigRepo: the keys on the row config_repo.
func TestMacConfigRepo(t *testing.T) {
	s := openMacConfig(t, "")
	s.toRow("Config repo", "config_repo")
	s.refuses("n", "n", "Edit the row with e")
	s.set("config_repo", "~/next")
	s.edited("e", `config_repo "~/next"`, 1)
	if got, want := s.commands(), "bootstrap mac config set config_repo '~/next'"; got != want {
		t.Errorf("the command %q, want %q", got, want)
	}
	if got, want := s.review(), "~ config_repo Config repo|config_repo: ~/mac → ~/next"; got != want {
		t.Errorf("the review %q, want %q", got, want)
	}
	s.press("d") // d replaces the edit with the removal.
	s.edited("d", "config_repo unset", 1)
	if got, want := s.commands(), "bootstrap mac config unset config_repo"; got != want {
		t.Errorf("the command %q, want %q", got, want)
	}
	s.press("d")
	s.edited("d again", "", 0)
}

// TestMacConfigPackage: e and d on an own package: each property of the entry has a
// field with the type of its value.
func TestMacConfigPackage(t *testing.T) {
	s := openMacConfig(t, "")
	s.toRow("Own packages", "moss")
	s.press("e")
	if got := s.names(); got != "via version depth os" {
		t.Errorf("the fields %s", got)
	}
	s.golden("mac-config-form")
	s.put("depth", "many")
	s.press("enter")
	if s.problem() != "Give a number" {
		t.Errorf("a number: %q", s.problem())
	}
	s.put("depth", "4")
	s.put("version", "")
	s.press("enter")
	// core adds the version, so the tab shows it.
	s.edited("two fields", "install.moss.version unset|install.moss.depth 4", 1)
	if got, want := s.review(), "~ moss Own packages|version: 1.2 → latest|depth: 3 → 4"; got != want {
		t.Errorf("the review %q, want %q", got, want)
	}
	if got, want := s.commands(), "bootstrap mac config unset install.moss.version|bootstrap mac config set install.moss.depth 4"; got != want {
		t.Errorf("the command %q, want %q", got, want)
	}
	s.press("d")
	s.edited("d", "install.moss unset", 1)
	if got, want := s.commands(), "bootstrap mac config unset install.moss"; got != want {
		t.Errorf("the command %q, want %q", got, want)
	}
	if got, want := s.review(), "- moss Own packages"; got != want {
		t.Errorf("the review %q, want %q", got, want)
	}
	s.press("d")
	s.edited("d again", "", 0)

	s.press("e")
	s.put("via", "")
	s.press("enter")
	if s.problem() != needText {
		t.Errorf("no via: %q", s.problem())
	}
	s.press("esc")

	// The version that core adds is the one of the file: no edit.
	s.toRow("Own packages", "silt")
	s.set("version", "")
	s.edited("latest again", "", 0)
}

// TestMacConfigCommands: the commands of two edits or more of one package give the entry
// of Apply, one after the other, or there is no command.
func TestMacConfigCommands(t *testing.T) {
	const set, unset = "bootstrap mac config set install.", "bootstrap mac config unset install."
	s := openMacConfig(t, `[install.date]
via = "mise"
version = "1"
n = 1
when = 2026-01-02
ratio = 1.0
[install.lark]
via = "mise"
path = "~/lark"
[install.kelp]
via = "keg"
path = "~/kelp"
[install.note]
via = "mise" # The one that works.
version = "1"
`)
	check := func(name, want string, edits ...core.ConfigEdit) {
		t.Helper()
		for i := range edits {
			edits[i].File = core.MacValues
			edits[i].Path = append([]string{"install", name}, edits[i].Path...)
		}
		s.m.list.Config = edits
		if err := s.m.settleAnyway(s.m.list); err != nil {
			t.Fatal(err)
		}
		s.m.refreshConfig()
		s.toRow("Own packages", name)
		if got := s.commands(); got != want {
			t.Errorf("%s: the commands\n%s\nwant\n%s", name, got, want)
		}
	}
	at := func(k string, v any) core.ConfigEdit { return core.ConfigEdit{Path: []string{k}, Value: v} }
	gone := func(k string) core.ConfigEdit { return core.ConfigEdit{Path: []string{k}, Unset: true} }

	// The date and the decimal are not in a command.
	check("date", set+"date.version 2|"+set+"date.n 5", at("version", "2"), at("n", int64(5)))
	// mise takes one of version and path, so only the whole table does it.
	check("moss", set+`moss '{"depth":3,"os":["macos"],"path":"~/moss","via":"mise"}'`, gone("version"), at("path", "~/moss"))
	// With no path, core adds a version, and the next command sets it.
	check("lark", unset+"lark.path|"+set+"lark.version 2", gone("path"), at("version", "2"))
	// A whole table changes the date and the decimal, or loses the comment: no line.
	check("date", "", gone("version"), at("path", "~/date"))
	check("note", "", gone("version"), at("path", "~/note"))
	// The other order: with via first, the entry has version and path.
	check("kelp", unset+"kelp.path|"+set+"kelp.version 3|"+set+"kelp.via mise", at("via", "mise"), at("version", "3"), gone("path"))
	// The via needs the tool of the change list.
	check("frond", "", at("via", "gust"), at("version", "2"))
	s.m.list.Items = []core.Item{{Kind: core.AddTool, Names: []string{"gale"}}}
	check("frond", set+"frond.via gust|"+set+"frond.version 2", at("via", "gust"), at("version", "2"))
}

// TestMacConfigValueTypes: a command with the whole table does not change the type of a
// value that the command line cannot give. With one, there is no command. An edit of
// another property keeps the value, so its command stays.
func TestMacConfigValueTypes(t *testing.T) {
	const set = "bootstrap mac config set install.fern"
	whole := func(rest string) string { return set + ` '{"path":"/x","via":"mise",` + rest + `}'` }
	for _, c := range []struct{ name, line, whole string }{
		{"date", "when = 2026-01-02", ""},
		{"offset date-time", "when = 2026-01-02T03:04:05+05:30", ""},
		{"UTC date-time", "when = 2026-01-02T03:04:05Z", ""},
		{"local date-time", "when = 2026-01-02T03:04:05", ""},
		{"local time", "when = 03:04:05", ""},
		{"infinity", "when = -inf", ""},
		{"not a number", "when = nan", ""},
		{"decimal", "when = 1.0", ""},
		{"large decimal", "when = 1e20", ""},
		{"date in a table", "when = { at = 2026-01-02 }", ""},
		{"date in a list", "when = [ 2026-01-02 ]", ""},
		{"date in a list of tables", "when = [ { at = 2026-01-02 } ]", ""},
		{"not a number in a list", "when = [ nan ]", ""},
		{"date as a text", `when = "2026-01-02"`, whole(`"when":"2026-01-02"`)},
		{"large integer", "when = 9007199254740993", whole(`"when":9007199254740993`)},
		{"list of tables", "[[install.fern.when]]\nat = 1", whole(`"when":[{"at":1}]`)},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := openMacConfig(t, "[install.fern]\nvia = \"mise\"\nversion = \"1\"\nn = 1\n"+c.line+"\n")
			check := func(want string, edits ...core.ConfigEdit) {
				t.Helper()
				s.m.list.Config = edits
				if err := s.m.settleAnyway(s.m.list); err != nil {
					t.Fatal(err)
				}
				s.m.refreshConfig()
				s.toRow("Own packages", "fern")
				if got := s.commands(); got != want {
					t.Errorf("the commands\n%s\nwant\n%s", got, want)
				}
			}
			at := func(k string, v any) core.ConfigEdit {
				return core.ConfigEdit{File: core.MacValues, Path: []string{"install", "fern", k}, Value: v}
			}
			version := at("version", nil)
			version.Unset = true
			n := at("n", nil)
			n.Unset = true
			// mise takes one of version and path, so only the whole table does it.
			check(c.whole, version, at("path", "/x"), n)
			check(set+".version 2|"+set+".n 5", at("version", "2"), at("n", int64(5)))
		})
	}
}

// TestMacConfigVia: the choices of via follow the tools after the change list, and a via
// that is no choice stays.
func TestMacConfigVia(t *testing.T) {
	s := openMacConfig(t, "")
	vias := func(name string) string {
		s.t.Helper()
		s.toRow("Own packages", name)
		s.press("e")
		defer s.press("esc")
		return strings.Join(s.m.form.fields[0].key.typ.choices, " ")
	}
	if got := vias("frond"); got != "mise keg crate" {
		t.Errorf("the choices %q", got)
	}
	if got := vias("reed"); got != `mise keg crate <% "keg" %>` {
		t.Errorf("the choices of a template %q", got)
	}
	s.press("e", "enter")
	s.edited("an accept that keeps the template", "", 0)
	s.set("version", "3")
	s.edited("a version next to the template", `install.reed.version "3"`, 1)
	s.press("d")
	s.press("d")

	s.toRow("Own packages", "frond")
	s.set("via", "gust")
	if !strings.Contains(s.problem(), `no selected tool declares [installers.gust]`) {
		t.Fatalf("the via of a tool that is not selected: %q", s.problem())
	}
	s.press("esc")
	s.m.push(core.Item{Kind: core.AddTool, Names: []string{"gale"}})
	if got := vias("frond"); got != "mise gust keg crate" {
		t.Errorf("the choices with gale %q", got)
	}
	s.set("via", "gust")
	s.edited("the via of a tool of the list", `install.frond.via "gust"`, 2)

	// The edit needs the tool, so the tool stays on the list.
	s.m.setItems(nil)
	if len(s.m.list.Items) != 1 || !strings.Contains(s.m.said, "gust") {
		t.Errorf("the tool leaves: %+v, %q", s.m.list.Items, s.m.said)
	}
}

// TestMacConfigNew: a new row asks the key, the via and the version.
func TestMacConfigNew(t *testing.T) {
	s := openMacConfig(t, "")
	s.toRow("Own packages", "")
	s.press("n")
	s.golden("mac-config-new")
	if got := s.names(); got != "key via version" {
		t.Errorf("the fields %s", got)
	}
	s.press("enter")
	if s.problem() != needText {
		t.Errorf("no key: %q", s.problem())
	}
	s.put("key", "frond")
	s.press("enter")
	if s.problem() != needText {
		t.Errorf("no via: %q", s.problem())
	}
	s.put("via", "keg")
	s.press("enter")
	if s.problem() != "The name frond is used already" {
		t.Errorf("a key in use: %q", s.problem())
	}
	s.put("key", "a/fern.x")
	s.put("via", "mise")
	s.press("enter")
	s.edited("a new row", `install."a/fern.x" {"via": "mise"}`, 1)
	if got := s.rows(); got != "frond|moss|reed|silt|[+] a/fern.x" {
		t.Errorf("the rows %s", got)
	}
	if got, want := s.commands(), `bootstrap mac config set 'install."a/fern.x"' '{"via":"mise"}'`; got != want {
		t.Errorf("the command %q, want %q", got, want)
	}
	if got, want := s.review(), "+ a/fern.x Own packages|via: not set → mise|version: not set → latest"; got != want {
		t.Errorf("the review %q, want %q", got, want)
	}
	s.set("version", "2")
	s.edited("an edit of a new row", `install."a/fern.x" {"version": "2", "via": "mise"}`, 1)
	s.press("d")
	s.edited("d on a new row", "", 0)
}

// TestMacConfigDetected: a package that the user accepts on the tab Detected is a row of
// the tab Config, and a package with an edit on the tab Config stays a proposal.
func TestMacConfigDetected(t *testing.T) {
	s := openMacConfig(t, "")
	s.toRow("Own packages", "")
	s.press("n")
	s.put("key", "fern")
	s.put("via", "keg")
	s.press("enter")
	s.detects(core.Package{Via: "crate", Key: "bark"}, core.Package{Via: "keg", Key: "fern"}, core.Package{Via: "crate", Key: "frond"})

	s.press("right", "down", "space")
	if !strings.HasPrefix(plainLines(s.m.tabs[detectedTab].bottom), "fern is on the tab Config already") || len(s.m.list.Items) != 0 {
		t.Errorf("fern: %+v, %q", s.m.list.Items, s.m.said)
	}
	s.press("a")
	if len(s.m.list.Items) != 2 || s.m.pkgItem(core.Package{Via: "keg", Key: "fern"}) >= 0 {
		t.Errorf("a: %+v", s.m.list.Items)
	}
	s.counted("a", 3)

	s.m.cur = configTab
	s.toRow("Own packages", "bark")
	// The detection found frond with another via, so its row changes.
	if got := s.rows(); got != "[~] frond|moss|reed|silt|[+] fern|[+] bark" {
		t.Errorf("the rows %s", got)
	}
	s.golden("mac-config-accepted")
	for _, name := range []string{"bark", "frond"} {
		for _, k := range []string{"e", "d"} {
			s.toRow("Own packages", name)
			s.refuses(name+" "+k, k, "Change it on the tab Detected")
		}
	}
	s.press("n")
	s.put("key", "bark")
	s.put("via", "keg")
	s.press("enter")
	if s.problem() != "The name bark is used already" {
		t.Errorf("the key of an accepted package: %q", s.problem())
	}
}

// TestMacConfigReview: the section Config of the review, with the count of the changes.
func TestMacConfigReview(t *testing.T) {
	s := openMacConfig(t, "")
	s.toRow("Config repo", "config_repo")
	s.set("config_repo", "~/next")
	s.toRow("Own packages", "moss")
	s.set("version", "2")
	s.toRow("Own packages", "frond")
	s.press("d")
	s.counted("three rows", 3)
	reviewPlan(s, []string{macValues}, nil)
	s.press("r")
	s.run()
	s.golden("mac-config-review")
}

// TestMacConfigLinks: the plan of a new config repo finds the links of $HOME into the old
// one, so nothing is written and the change stays (D9).
func TestMacConfigLinks(t *testing.T) {
	s := openMacConfig(t, "[tools.lomp]\n")
	s.write("clone/macos/tools/lomp/tools.toml", macFiles["clone/macos/tools/lomp/tools.toml"]+"[files.\".lomprc\"]\nsource = \"lomprc\"\n")
	s.write("clone/macos/tools/lomp/files/lomprc", "clock\n")
	s.write("clone/cli/VERSION", "")
	t.Setenv("BOOTSTRAP_CLONE", filepath.Join(s.home, "clone"))
	s.write("mac/dotfiles/.lomprc", "clock\n")
	s.write("next/dotfiles/.lomprc", "clock\n")
	if err := os.Symlink(filepath.Join(s.home, "mac/dotfiles/.lomprc"), filepath.Join(s.home, ".lomprc")); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(filepath.Join(s.home, macValues))
	if err != nil {
		t.Fatal(err)
	}
	s.toRow("Config repo", "config_repo")
	s.set("config_repo", "~/next")
	s.edited("e", `config_repo "~/next"`, 1)
	s.m.plan = func(sd core.Side, l core.List, nb bool) (*core.PlanResult, error) {
		p, err := planOf(sd, l, nb)
		if fail.CodeOf(err) != fail.Usage {
			t.Errorf("the plan: code %d, %v", fail.CodeOf(err), err)
		}
		return p, err
	}
	s.press("r")
	s.run()
	if s.m.review != nil || s.m.modal == nil || !strings.Contains(plainLines(s.m.modal.body), ".lomprc is a link to") {
		t.Fatalf("the plan: a review %v, the dialog %q, %s", s.m.review != nil, s.title(), plainLines(s.m.modal.body))
	}
	s.press("enter")
	s.edited("after the plan", `config_repo "~/next"`, 1)
	after, err := os.ReadFile(filepath.Join(s.home, macValues))
	if err != nil || string(after) != string(before) {
		t.Errorf("macos.toml changed: %v\n%s", err, after)
	}
}
