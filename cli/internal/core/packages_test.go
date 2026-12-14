package core

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/source"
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

[mise.bootstrap.packages]
"brew:bat" = "latest"
"brew-cask:vlc" = "latest"

[mise.tools.uv]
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
	want := []Package{{kindPackage, "brew-cask:vlc"}, {kindPackage, "brew:bat"}, {kindTool, "uv"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("packageKeys = %v, want %v", got, want)
	}
	if got := packageKeys(source.NewObj()); got != nil {
		t.Errorf("packageKeys of a file without [mise] = %v, want nil", got)
	}
}

func TestPkgExpr(t *testing.T) {
	cases := []struct {
		p           Package
		expr, table string
	}{
		{Package{kindPackage, "brew-cask:htop"}, `.mise.bootstrap.packages["brew-cask:htop"] = "latest"`, "[mise.bootstrap.packages]"},
		{Package{kindTool, "npm:codeburn"}, `.mise.tools["npm:codeburn"].version = "latest"`, "[mise.tools]"},
	}
	for _, c := range cases {
		if got := c.p.expr(); got != c.expr {
			t.Errorf("%v.expr() = %s, want %s", c.p, got, c.expr)
		}
		if got := c.p.Table(); got != c.table {
			t.Errorf("%v.table() = %s, want %s", c.p, got, c.table)
		}
	}
}

// pkgFixture is a Mac side with two backend tools, fb (the prefixes p:
// and c:) and ab (a:), each with an inventory script that prints <fbOut>
// and <abOut>, a tool of each kind, and a fake mise whose ls prints <ls>.
func pkgFixture(t *testing.T, values, fbOut, abOut, ls string) *State {
	t.Helper()
	sd := fixture(t, source.Macos, map[string]string{
		"fb": "[kinds.\"p:\"]\nkind = \"terminal app\"\nrank = 1\nnote = \"leaves later.\"\n" +
			"[kinds.\"c:\"]\nkind = \"desktop app\"\nrank = 2\nnote = \"stays.\"\n[mise.bootstrap.packages]\n\"p:fb\" = \"latest\"\n",
		"ab":   "[kinds.\"a:\"]\nkind = \"desktop app\"\nrank = 2\nnote = \"stays.\"\n",
		"mt":   "[kinds.\"[mise.tools]\"]\nkind = \"terminal app\"\nrank = 1\n[mise.tools.mtool]\nversion = \"latest\"\n",
		"both": "[mise.bootstrap.packages]\n\"p:x\" = \"latest\"\n\"c:y\" = \"latest\"\n",
		"chan": "[defaults]\nchannel = \"\"\n[choices]\nchannel = [ \"\", \"beta\" ]\n[mise.bootstrap.packages]\n\"c:app<% with .config.channel %>@<% . %><% end %>\" = \"latest\"\n",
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

// The kind of a tool: the higher rank wins, a tool with no key is config
// only, and a key of [mise.tools] matches the reserved name.
func TestKindOf(t *testing.T) {
	st := pkgFixture(t, "format = 2\n", "", "", "{}")
	for tool, want := range map[string]AppKind{
		"fb":   {Label: "terminal app", Note: "leaves later.", Rank: 1, Order: 1},
		"both": {Label: "desktop app", Note: "stays.", Rank: 2, Order: 2},
		"chan": {Label: "desktop app", Note: "stays.", Rank: 2, Order: 2},
		"mt":   {Label: "terminal app", Rank: 1, Order: 3},
		"ab":   {ConfigOnly: true},
		"cfg":  {ConfigOnly: true},
	} {
		if got := KindOf(st, tool); got != want {
			t.Errorf("KindOf(%s) = %+v, want %+v", tool, got, want)
		}
	}
}

// The scan runs the inventory script of each tool with the package keys of
// the side; installed wins over present, and a present key is never an
// offer.
func TestInstalledPackages(t *testing.T) {
	st := pkgFixture(t, "format = 2\n[tools.cfg]\n",
		`echo '{"installed": ["p:fb", "p:loose", "c:app@beta"], "present": ["p:x", "p:dep", "a:9"], "notes": ["fb note"]}'`,
		`echo '{"installed": ["a:9", "p:loose"], "notes": ["ab note"]}'`,
		`{"mtool": [], "loosetool": []}`)
	inv, err := installedPackages(st)
	if err != nil {
		t.Fatal(problems(err))
	}
	in, _ := os.ReadFile(filepath.Join(st.Clone, "macos", "tools", "fb", "scripts", "inventory.in"))
	if !strings.Contains(string(in), `"packages":["c:y","p:x","c:app","c:app@beta","p:fb"]`) {
		t.Errorf("input of the script: %s", in)
	}
	if !reflect.DeepEqual(inv.notes, []string{"ab note", "fb note"}) {
		t.Errorf("notes = %v", inv.notes)
	}
	want := map[Package]string{{kindPackage, "a:9"}: "ab", {kindPackage, "p:loose"}: "ab", {kindPackage, "p:fb"}: "fb", {kindPackage, "c:app@beta"}: "fb"}
	if !reflect.DeepEqual(inv.reporter, want) {
		t.Errorf("reporter = %v", inv.reporter)
	}
	if !reflect.DeepEqual(inv.present, []Package{{kindPackage, "p:x"}, {kindPackage, "p:dep"}}) {
		t.Errorf("present = %v", inv.present)
	}
	scan := scanMac(st, inv)
	if f := scan.found["both"]; f.Result != "match" || !reflect.DeepEqual(f.Evidence, []string{"p:x"}) {
		t.Errorf("both: %+v", f)
	}
	if c := scan.choice["chan"]; c != (Choice{"channel", "beta"}) {
		t.Errorf("chan choice = %v", c)
	}
	wantUnknown := []Package{{kindPackage, "a:9"}, {kindTool, "loosetool"}, {kindPackage, "p:loose"}}
	if !reflect.DeepEqual(scan.unknown, wantUnknown) {
		t.Errorf("unknown = %v", scan.unknown)
	}
	d := &Detection{State: st, reporter: inv.reporter}
	items := d.Items(nil, scan.unknown)
	if items[0].Kind != AddTool || !reflect.DeepEqual(items[0].Names, []string{"ab"}) {
		t.Errorf("items = %+v", items)
	}
}

// A script that fails or prints no valid result stops the scan with code 2.
func TestInstalledPackagesBad(t *testing.T) {
	for name, c := range map[string]struct{ out, want string }{
		"exit 1":   {"echo broke >&2; exit 1", "macos/tools/fb/scripts/inventory failed with exit code 1"},
		"bad JSON": {"echo nope", "macos/tools/fb/scripts/inventory did not print a JSON object"},
	} {
		st := pkgFixture(t, "format = 2\n", c.out, `echo '{}'`, "{}")
		_, err := installedPackages(st)
		if err == nil || fail.CodeOf(err) != fail.Usage || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err %v", name, err)
		}
	}
}
