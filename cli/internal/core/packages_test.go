package core

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/source"
	"github.com/virajp/bootstrap/cli/internal/yqedit"
)

func TestParseMiseTools(t *testing.T) {
	got, err := parseMiseTools([]byte(`{"uv": [{"version": "0.9"}], "1password": [], "github:virajp/bootstrap": []}`))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"1password", "github:virajp/bootstrap", "uv"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("parseMiseTools = %v, want %v", got, want)
	}
	if _, err := parseMiseTools([]byte("not json")); err == nil {
		t.Error("parseMiseTools accepts text that is not JSON")
	}
}

func TestPackageKeys(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tools.toml")
	text := `description = "x"
summary = "x"
category = "core"

[install.bat]
via = "formula"

[install.vlc]
via = "cask"

[install.uv]
via = "mise"
version = "latest"
`
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	raw, err := source.ReadTOML(path)
	if err != nil {
		t.Fatal(err)
	}
	got := packageKeys(raw)
	want := []Package{{"formula", "bat"}, {"mise", "uv"}, {"cask", "vlc"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("packageKeys = %v, want %v", got, want)
	}
	if got := packageKeys(source.NewObj()); got != nil {
		t.Errorf("packageKeys of a file without [install] = %v, want nil", got)
	}
}

func TestPkgEdits(t *testing.T) {
	cases := []struct {
		p           Package
		text, table string
	}{
		{Package{"cask", "htop"}, "[install.htop]\nvia = \"cask\"\n", `[install."htop"]`},
		{Package{"mise", "npm:codeburn"}, "[install.\"npm:codeburn\"]\nversion = \"latest\"\nvia = \"mise\"\n", `[install."npm:codeburn"]`},
	}
	for _, c := range cases {
		if got, err := yqedit.Apply(nil, c.p.edits()); err != nil || string(got) != c.text {
			t.Errorf("%v.edits() = %q %v, want %q", c.p, got, err, c.text)
		}
		if got := c.p.Table(); got != c.table {
			t.Errorf("%v.table() = %s, want %s", c.p, got, c.table)
		}
	}
}

// pkgFixture is a Mac side with two backend tools, fb (the vias p and c)
// and ab (a), each with an inventory script that prints <fbOut> and
// <abOut>, a tool of each kind, and a fake mise whose ls prints <ls>.
func pkgFixture(t *testing.T, values, fbOut, abOut, ls string) *State {
	t.Helper()
	sd := fixture(t, source.Macos, map[string]string{
		"fb": "[installers.p]\nkind = \"terminal app\"\nrank = 1\nnote = \"leaves later.\"\n" +
			"[installers.c]\nkind = \"desktop app\"\nrank = 2\nnote = \"stays.\"\n[install.fb]\nvia = \"p\"\n",
		"ab":   "[installers.a]\nkind = \"desktop app\"\nrank = 2\nnote = \"stays.\"\n",
		"mt":   "[install.mtool]\nvia = \"mise\"\nversion = \"latest\"\n",
		"both": "depends = [ \"fb\" ]\n[install.x]\nvia = \"p\"\n[install.y]\nvia = \"c\"\n",
		"chan": "depends = [ \"fb\" ]\n[defaults]\nchannel = \"\"\n[choices]\nchannel = [ \"\", \"beta\" ]\n[install.\"app<% with .config.channel %>@<% . %><% end %>\"]\nvia = \"c\"\n",
		"cfg":  "",
	}, "[pack.base]\n", values)
	for tool, out := range map[string]string{"fb": fbOut, "ab": abOut} {
		p := filepath.Join(sd.Clone, "macos", "tools", tool, "scripts", "inventory")
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("#!/bin/bash\ncat > \"$0.in\"\n"+out+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "mise"), []byte("#!/bin/sh\necho '"+ls+"'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	st, err := Open(sd)
	if err != nil {
		t.Fatal(problems(err))
	}
	return st
}

// The kind of a tool: the installer of the via of its entries, the higher
// rank wins, a tool with no entry is config only, and a mise entry has the
// frame kind.
func TestKindOf(t *testing.T) {
	st := pkgFixture(t, "format = 3\n", "", "", "{}")
	for tool, want := range map[string]AppKind{
		"fb":   {Label: "terminal app", Note: "leaves later.", Rank: 1, Order: 1},
		"both": {Label: "desktop app", Note: "stays.", Rank: 2, Order: 2},
		"chan": {Label: "desktop app", Note: "stays.", Rank: 2, Order: 2},
		"mt":   {Label: "mise tool", Rank: 1, Order: 3},
		"ab":   {ConfigOnly: true},
		"cfg":  {ConfigOnly: true},
	} {
		if got := KindOf(st, tool); got != want {
			t.Errorf("KindOf(%s) = %+v, want %+v", tool, got, want)
		}
	}
}

// The scan runs the inventory script of each tool with the entries of the
// side; installed wins over present, a present entry is never an offer, and
// an entry matches by key and via (D47).
func TestInstalledPackages(t *testing.T) {
	st := pkgFixture(t, "format = 3\n[tools.cfg]\n",
		`echo '{"installed": [{"key": "fb", "via": "p"}, {"key": "loose", "via": "p"}, {"key": "app@beta", "via": "c"}, {"key": "x", "via": "c"}], "present": [{"key": "x", "via": "p"}, {"key": "dep", "via": "p"}, {"key": "9", "via": "a"}], "notes": ["fb note"]}'`,
		`echo '{"installed": [{"key": "9", "via": "a"}, {"key": "loose", "via": "p"}], "notes": ["ab note"]}'`,
		`{"mtool": [], "loosetool": []}`)
	inv, err := installedPackages(st)
	if err != nil {
		t.Fatal(problems(err))
	}
	in, _ := os.ReadFile(filepath.Join(st.Clone, "macos", "tools", "fb", "scripts", "inventory.in"))
	if !strings.Contains(string(in), `"install":[{"key":"x","via":"p"},{"key":"y","via":"c"},{"key":"app","via":"c"},{"key":"app@beta","via":"c"},{"key":"fb","via":"p"},{"key":"mtool","via":"mise"}]`) {
		t.Errorf("input of the script: %s", in)
	}
	if !reflect.DeepEqual(inv.notes, []string{"ab note", "fb note"}) {
		t.Errorf("notes = %v", inv.notes)
	}
	want := map[Package]string{{"a", "9"}: "ab", {"p", "loose"}: "ab", {"p", "fb"}: "fb", {"c", "app@beta"}: "fb", {"c", "x"}: "fb"}
	if !reflect.DeepEqual(inv.reporter, want) {
		t.Errorf("reporter = %v", inv.reporter)
	}
	if !reflect.DeepEqual(inv.present, []Package{{"p", "x"}, {"p", "dep"}}) {
		t.Errorf("present = %v", inv.present)
	}
	scan := scanMac(st, inv)
	if f := scan.found["both"]; f.Result != "match" || !reflect.DeepEqual(f.Evidence, []string{"x"}) {
		t.Errorf("both: %+v", f)
	}
	if c := scan.choice["chan"]; c != (Choice{"channel", "beta"}) {
		t.Errorf("chan choice = %v", c)
	}
	// x with via c is not the entry x with via p of both (D47).
	wantUnknown := []Package{{"a", "9"}, {"p", "loose"}, {"mise", "loosetool"}, {"c", "x"}}
	if !reflect.DeepEqual(scan.unknown, wantUnknown) {
		t.Errorf("unknown = %v", scan.unknown)
	}
	d := &Detection{State: st, reporter: inv.reporter}
	items := d.Items(nil, scan.unknown)
	if items[0].Kind != AddTool || !reflect.DeepEqual(items[0].Names, []string{"ab", "fb"}) {
		t.Errorf("items = %+v", items)
	}
}

// A script that fails or prints no valid result stops the scan with code 2.
func TestInstalledPackagesBad(t *testing.T) {
	for name, c := range map[string]struct{ out, want string }{
		"exit 1":   {"echo broke >&2; exit 1", "macos/tools/fb/scripts/inventory failed with exit code 1"},
		"bad JSON": {"echo nope", "macos/tools/fb/scripts/inventory did not print a JSON object"},
	} {
		st := pkgFixture(t, "format = 3\n", c.out, `echo '{}'`, "{}")
		_, err := installedPackages(st)
		if err == nil || fail.CodeOf(err) != fail.Usage || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err %v", name, err)
		}
	}
}
