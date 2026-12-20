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
	if got := read("format = 3\n[install.fd]\nvia = \"mise\"\n[overrides.install]\nx = \"1\"\n[migrations]\nkeep = [ \"a:2\" ]\n"); got != nil {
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
		if got := read("format = 3\n" + text); len(got) != 1 || got[0] != want {
			t.Errorf("%q: %q, want %q", text, got, want)
		}
	}
}
