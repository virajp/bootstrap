package values

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/source"
)

// installClone writes the tools.toml files <tools> (by name) into a new
// clone of <side> and opens it.
func installClone(t *testing.T, side source.Side, tools map[string]string) *source.Index {
	t.Helper()
	clone := t.TempDir()
	write := func(p, body string) {
		full := filepath.Join(clone, string(side), p)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("categories.toml", "[category.core]\ntitle = \"Core\"\n")
	head := "summary = \"T\"\ncategory = \"core\"\n"
	if side == source.Repo {
		head += "default_envs = [ \"dev\" ]\ndepends = []\nroot_only = false\n"
	}
	for name, body := range tools {
		write("tools/"+name+"/tools.toml", head+body)
	}
	idx, err := source.Source{Root: clone, Side: side}.Open()
	if err != nil {
		t.Fatalf("open: %v", source.Messages(err))
	}
	return idx
}

func installMsgs(err error) []string {
	var out []string
	for _, e := range source.Messages(err) {
		out = append(out, fmt.Sprintf("%d %s", e.Code, e.Msg))
	}
	return out
}

// TestInstallMacOwnWins: on the Mac side an own entry with the key and the
// via of an entry of a selected tool replaces it (D4, D47).
func TestInstallMacOwnWins(t *testing.T) {
	idx := installClone(t, source.Macos, map[string]string{
		"c": "[installers.cask]\nkind = \"app\"\nrank = 1\n[install.x]\nvia = \"cask\"\nappdir = \"~/Apps\"\n",
	})
	vals := obj(map[string]any{"install": map[string]any{"x": map[string]any{"via": "cask", "appdir": "/Applications"}}})
	got, err := Install(InstallInput{Index: idx, Tools: []string{"c"}, Values: vals, ShownValues: "macos.toml"})
	if err != nil {
		t.Fatal(installMsgs(err))
	}
	if s := fmt.Sprint(got); s != "map[cask:map[x:map[appdir:/Applications]]]" {
		t.Errorf("install %s", s)
	}
}

// TestInstallRepoOwnShipped: on the repo side an own entry with the key and
// the via of an entry of a selected tool stops with code 2 and names the
// override (D45).
func TestInstallRepoOwnShipped(t *testing.T) {
	idx := installClone(t, source.Repo, map[string]string{"a": "[install.fd]\nvia = \"mise\"\nversion = \"1\"\n"})
	vals := obj(map[string]any{"install": map[string]any{"fd": map[string]any{"via": "mise", "version": "2"}}})
	_, err := Install(InstallInput{Index: idx, Tools: []string{"a"}, Values: vals, ShownValues: "tools.toml"})
	want := `2 tools.toml: [install."fd"]: the selected tool repo/tools/a ships it - use [overrides.install."fd"]`
	if got := installMsgs(err); len(got) != 1 || got[0] != want {
		t.Errorf("messages %q, want %q", got, want)
	}
}

// TestInstallRepoOwnAcrossScopes: key and via identify an entry across
// [install] and [install_env.<env>] (D67): an own entry in one scope with the
// key and the via of a tool entry in the other scope stops with code 2 and
// names the override of the tool entry, when the environments of the two
// entries overlap (D68); a disjoint own entry and another key do not stop.
func TestInstallRepoOwnAcrossScopes(t *testing.T) {
	idx := installClone(t, source.Repo, map[string]string{
		"a": "[install.fd]\nvia = \"mise\"\nversion = \"1\"\n",
		"b": "[install_env.dev.rg]\nvia = \"mise\"\nversion = \"1\"\n",
	})
	cases := []struct {
		name string
		vals map[string]any
		want string
	}{
		{
			"own env vs tool install",
			map[string]any{"install_env": map[string]any{"dev": map[string]any{"fd": map[string]any{"via": "mise", "version": "2"}}}},
			`2 tools.toml: [install_env.dev."fd"]: the selected tool repo/tools/a ships it in [install."fd"] - use [overrides.install."fd"]`,
		},
		{
			"own install vs tool env",
			map[string]any{"install": map[string]any{"rg": map[string]any{"via": "mise", "version": "2"}}},
			`2 tools.toml: [install."rg"]: the selected tool repo/tools/b ships it in [install_env.dev."rg"] - use [overrides.install_env.dev."rg"]`,
		},
		{
			"own install of every env vs tool env",
			map[string]any{"install": map[string]any{"rg": map[string]any{"via": "mise", "envs": []any{"dev", "ci"}}}},
			`2 tools.toml: [install."rg"]: the selected tool repo/tools/b ships it in [install_env.dev."rg"] - use [overrides.install_env.dev."rg"]`,
		},
	}
	for _, c := range cases {
		_, err := Install(InstallInput{Index: idx, Tools: []string{"a", "b"}, Values: obj(c.vals), ShownValues: "tools.toml"})
		if got := installMsgs(err); len(got) != 1 || got[0] != c.want {
			t.Errorf("%s: messages %q, want %q", c.name, got, c.want)
		}
	}
	// D68: an own entry whose environments do not overlap the environments
	// of the tool entry does not stop, and it stays.
	disjoint := []struct {
		name string
		vals map[string]any
		in   bool // the own entry is in .install
	}{
		{"own env of another env", map[string]any{"install_env": map[string]any{"ci": map[string]any{"rg": map[string]any{"via": "mise"}}}}, false},
		{"own install with envs of another env", map[string]any{"install": map[string]any{"rg": map[string]any{"via": "mise", "envs": []any{"ci"}}}}, true},
		{"own install with no env", map[string]any{"install": map[string]any{"rg": map[string]any{"via": "mise", "envs": []any{}}}}, true},
	}
	for _, c := range disjoint {
		got, err := Install(InstallInput{Index: idx, Tools: []string{"a", "b"}, Values: obj(c.vals), ShownValues: "tools.toml"})
		if err != nil {
			t.Errorf("%s: %q", c.name, installMsgs(err))
			continue
		}
		if s := fmt.Sprint(got); strings.Contains(s, "rg:") != c.in {
			t.Errorf("%s: install %s, rg in it: %v", c.name, s, c.in)
		}
	}
	// A tool [install] entry with envs: an own entry of another env stays,
	// and .install keeps the entry of the tool; an own entry of one of its
	// envs stops.
	narrow := installClone(t, source.Repo, map[string]string{
		"c": "[install.jq]\nvia = \"mise\"\nversion = \"1\"\nenvs = [\"dev\"]\n",
	})
	vals := obj(map[string]any{"install": map[string]any{"jq": map[string]any{"via": "mise", "version": "2", "envs": []any{"ci"}}}})
	if got, err := Install(InstallInput{Index: narrow, Tools: []string{"c"}, Values: vals, ShownValues: "tools.toml"}); err != nil {
		t.Errorf("tool envs, own of another env: %q", installMsgs(err))
	} else if s := fmt.Sprint(got); !strings.Contains(s, "version:1") {
		t.Errorf("tool envs, own of another env: install %s", s)
	}
	vals = obj(map[string]any{"install_env": map[string]any{"dev": map[string]any{"jq": map[string]any{"via": "mise"}}}})
	_, err := Install(InstallInput{Index: narrow, Tools: []string{"c"}, Values: vals, ShownValues: "tools.toml"})
	want := `2 tools.toml: [install_env.dev."jq"]: the selected tool repo/tools/c ships it in [install."jq"] - use [overrides.install."jq"]`
	if got := installMsgs(err); len(got) != 1 || got[0] != want {
		t.Errorf("tool envs, own of its env: messages %q, want %q", got, want)
	}
	// Another key does not stop. On the repo side each via is "mise" (a repo
	// tool and an own entry install only through it), so the same key with
	// another via cannot occur here.
	vals = obj(map[string]any{"install_env": map[string]any{"dev": map[string]any{"bat": map[string]any{"via": "mise", "version": "2"}}}})
	got, err := Install(InstallInput{Index: idx, Tools: []string{"a", "b"}, Values: vals, ShownValues: "tools.toml"})
	if err != nil {
		t.Errorf("another key: %q", installMsgs(err))
	} else if s := fmt.Sprint(got); !strings.Contains(s, "fd:") {
		t.Errorf("another key: install %s", s)
	}
}

// TestInstallVias: an entry with a via that no selected tool declares, and an
// own Mac entry of such a via, stop with code 2.
func TestInstallVias(t *testing.T) {
	idx := installClone(t, source.Macos, map[string]string{
		"c": "[installers.cask]\nkind = \"app\"\nrank = 1\n",
		"u": "depends = [ \"c\" ]\n[install.x]\nvia = \"cask\"\n",
	})
	_, err := Install(InstallInput{Index: idx, Tools: []string{"u"}, ShownValues: "macos.toml"})
	want := `2 macos/tools/u/tools.toml: [install."x"] has via = "cask", but no selected tool declares [installers.cask] - select the tool that declares it`
	if got := installMsgs(err); len(got) != 1 || got[0] != want {
		t.Errorf("tool entry: %q, want %q", got, want)
	}
	vals := obj(map[string]any{"install": map[string]any{"y": map[string]any{"via": "cask"}}})
	_, err = Install(InstallInput{Index: idx, Tools: []string{}, Values: vals, ShownValues: "macos.toml"})
	if got := installMsgs(err); len(got) != 1 || !strings.Contains(got[0], `macos.toml: [install."y"] has via = "cask", but no selected tool declares [installers.cask]`) {
		t.Errorf("own entry: %q", got)
	}
	if got, err := Install(InstallInput{Index: idx, Tools: []string{"u", "c"}, ShownValues: "macos.toml"}); err != nil || fmt.Sprint(got) != "map[cask:map[x:map[]]]" {
		t.Errorf("selected: %v %v", got, installMsgs(err))
	}
}

// TestInstallSubsetOwn: with a subset of the selection in Tools (the init
// stage), an own entry is checked against each selected tool (D6, D25).
func TestInstallSubsetOwn(t *testing.T) {
	idx := installClone(t, source.Macos, map[string]string{
		"c": "[installers.cask]\nkind = \"app\"\nrank = 1\n",
		"m": "[installers.store]\nkind = \"app\"\nrank = 2\n",
	})
	vals := obj(map[string]any{"install": map[string]any{"1": map[string]any{"via": "store"}}})
	got, err := Install(InstallInput{Index: idx, Tools: []string{"c"}, Selected: []string{"c", "m"}, Values: vals, ShownValues: "macos.toml"})
	if err != nil || fmt.Sprint(got) != "map[store:map[1:map[]]]" {
		t.Errorf("subset: %v %v", got, installMsgs(err))
	}
}

// TestInstallOverrideVia: an override never changes the via of an entry.
func TestInstallOverrideVia(t *testing.T) {
	props := obj(map[string]any{"version": "1"})
	got := OverrideEntry(props, obj(map[string]any{"via": "x", "os": "macos"}))
	if s := fmt.Sprint(source.JSON(got)); s != `{"version":"1","os":"macos"}` {
		t.Errorf("override %s", s)
	}
	if s := source.JSON(OverrideEntry(props, "2")); s != `{"version":"2"}` {
		t.Errorf("string override %s", s)
	}
}

// TestReadMacosInstall: macos.toml has an own [install], [overrides.install]
// and [migrations] keep; the old tables and install_env stop the read with
// code 2.
func TestReadMacosInstall(t *testing.T) {
	read := func(text string) []string {
		p := filepath.Join(t.TempDir(), "macos.toml")
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		_, err := ReadMacos(p, "macos.toml")
		return installMsgs(err)
	}
	if got := read("format = 4\n[install.fd]\nvia = \"mise\"\n[overrides.install]\nx = \"1\"\n[migrations]\nkeep = [ \"a:2\" ]\n"); got != nil {
		t.Errorf("valid: %q", got)
	}
	for text, want := range map[string]string{
		"[mise.tools]\nfd = \"1\"\n":                      `2 [mise.tools] in macos.toml is the old table - write each mise tool as [install."<key>"] with via = "mise"`,
		"[mise.bootstrap.packages]\n\"brew:a\" = \"1\"\n": `2 [mise.bootstrap.packages] in macos.toml is the old table - write each package as [install."<key>"] with its via`,
		"[install_env.dev.fd]\nvia = \"mise\"\n":          `2 [install_env] in macos.toml: the Mac side has no environments - write [install."<key>"]`,
		"[overrides.install_env.dev]\nfd = \"1\"\n":       `2 [overrides.install_env] in macos.toml: the Mac side has no environments - use [overrides.install."<key>"]`,
		"[install.fd]\nversion = \"1\"\n":                 `2 [install."fd"] in macos.toml needs via, a string`,
		"[migrations]\nkeep = \"a\"\n":                    `2 [migrations] keep in macos.toml must be a list of strings`,
	} {
		if got := read("format = 4\n" + text); len(got) != 1 || got[0] != want {
			t.Errorf("%q: %q, want %q", text, got, want)
		}
	}
}

// TestReadMacosConfigRepo: macos.toml has the key config_repo, a string that is
// not empty. Its old name backup stops the read with the new name, but the
// reader of an old file takes it.
func TestReadMacosConfigRepo(t *testing.T) {
	for _, c := range []struct{ text, want, msg, old string }{
		{"config_repo = \"~/m\"\n", "~/m", "", "~/m"},
		{"", "", "", ""},
		{"config_repo = \"\"\n", "", "2 config_repo in macos.toml must be a string", ""},
		{"config_repo = 1\n", "", "2 config_repo in macos.toml must be a string", ""},
		{"backup = \"~/m\"\n", "", "2 backup in macos.toml has the new name config_repo - rename the key", "~/m"},
		{"config_repo = \"~/n\"\nbackup = \"~/m\"\n", "~/n", "2 backup in macos.toml has the new name config_repo - rename the key", "~/n"},
	} {
		p := filepath.Join(t.TempDir(), "macos.toml")
		if err := os.WriteFile(p, []byte("format = 4\n"+c.text), 0o644); err != nil {
			t.Fatal(err)
		}
		v, err := ReadMacos(p, "macos.toml")
		if got := strings.Join(installMsgs(err), "\n"); got != c.msg || v.ConfigRepo != c.want {
			t.Errorf("%q: %q, %q, want %q, %q", c.text, v.ConfigRepo, got, c.want, c.msg)
		}
		if v, err := ReadMacosSelection(p, "macos.toml"); err != nil || v.ConfigRepo != c.old {
			t.Errorf("%q: the selection has %q (%v), want %q", c.text, v.ConfigRepo, err, c.old)
		}
	}
}
