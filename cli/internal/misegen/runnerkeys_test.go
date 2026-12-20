package misegen

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/selection"
	"github.com/virajp/bootstrap/cli/internal/source"
)

// openClone writes <files> below a new clone and opens its side <side>.
func openClone(t *testing.T, side source.Side, files map[string]string) *source.Index {
	t.Helper()
	clone := t.TempDir()
	writeFile(t, filepath.Join(clone, string(side), "categories.toml"), "[category.core]\ntitle = \"Core\"\n")
	for p, body := range files {
		writeFile(t, filepath.Join(clone, string(side), "tools", p), body)
	}
	idx, err := source.Source{Root: clone, Side: side}.Open()
	if err != nil {
		t.Fatalf("open: %v", source.Messages(err))
	}
	return idx
}

// declaredTool is a repo tool that declares the environments base and ship,
// with base as the main environment.
const declaredTool = `summary = "T"
category = "core"
default_envs = [ "base", "ship" ]
depends = []
root_only = false
env_names = [ "base", "ship" ]
main_env = "base"

[mise.settings]
k = 1

[mise.vars]
v = "1"
`

// TestNamesUndeclared: without an index, or with an index that declares no
// env_names and main_env, there is no env name and no main env (D7).
func TestNamesUndeclared(t *testing.T) {
	if Names(nil) != nil || Main(nil) != "" {
		t.Errorf("nil index: %v %q", Names(nil), Main(nil))
	}
	plain := strings.NewReplacer("env_names = [ \"base\", \"ship\" ]\nmain_env = \"base\"\n", "", "default_envs = [ \"base\", \"ship\" ]", "default_envs = []").Replace(declaredTool)
	idx := openClone(t, source.Repo, map[string]string{"a/tools.toml": plain})
	if Names(idx) != nil || Main(idx) != "" {
		t.Errorf("no keys: %v %q", Names(idx), Main(idx))
	}
}

// TestDeclaredEnvs: the environment names and the main environment of the
// index: a file for each selected environment, the $devonly sections in the
// main environment only, a mise tool with no envs in the main environment
// only, and the names in the messages.
func TestDeclaredEnvs(t *testing.T) {
	idx := openClone(t, source.Repo, map[string]string{"a/tools.toml": declaredTool})
	if !reflect.DeepEqual(Names(idx), []string{"base", "ship"}) || Main(idx) != "base" {
		t.Fatalf("names %v, main %q", Names(idx), Main(idx))
	}
	r := &selection.Resolved{Index: idx, Sel: []selection.Entry{{Tool: "a", Envs: "-", Src: "tools.a"}}, Tools: []string{"a"}}
	envs, err := NewEnvs(source.Repo, []string{"base", "ship"}, r, "repo/tools", func(string) bool { return false })
	if err != nil {
		t.Fatalf("envs: %v", source.Messages(err))
	}
	g := &Generator{Side: source.Repo, ToolsDir: idx.Source.ToolsDir(), Shown: "repo/tools", Envs: envs, Index: idx, Tools: r.Tools}
	defer func() { _ = g.Close() }()
	confd := t.TempDir()
	written, err := g.Render("a", confd)
	if err != nil || !reflect.DeepEqual(written, []string{"a/mise.base.toml", "a/mise.ship.toml"}) {
		t.Fatalf("render: %v %v", written, source.Messages(err))
	}
	body := func(name string) string {
		b, err := os.ReadFile(filepath.Join(confd, "a", name))
		if err != nil {
			t.Fatal(err)
		}
		s := string(b)
		if i := strings.Index(s, "\n\n"); i >= 0 {
			s = s[i+2:]
		}
		return s
	}
	if got, want := body("mise.base.toml"), "[settings]\nk = 1\n\n[vars]\nv = \"1\"\n"; got != want {
		t.Errorf("mise.base.toml:\n%s\nwant\n%s", got, want)
	}
	if got, want := body("mise.ship.toml"), "[settings]\nk = 1\n"; got != want {
		t.Errorf("mise.ship.toml:\n%s\nwant\n%s", got, want)
	}

	// A mise tool with no envs is in the main environment only.
	main := openClone(t, source.Repo, map[string]string{"a/tools.toml": declaredTool + "\n[install.tx]\nvia = \"mise\"\nversion = \"1\"\n"})
	r.Index = main
	if _, err := NewEnvs(source.Repo, []string{"base", "ship"}, r, "repo/tools", func(string) bool { return false }); err == nil ||
		source.Messages(err)[0].Msg != "repo/tools/a/tools.toml: default_envs has 'ship', but its mise tool 'tx' allows only base" {
		t.Errorf("envs of tx: %v", source.Messages(err))
	}

	// A mise tool that names an environment that is not declared.
	bad := openClone(t, source.Repo, map[string]string{"a/tools.toml": declaredTool + "\n[install.ty]\nvia = \"mise\"\nversion = \"1\"\nenvs = [ \"dev\" ]\n"})
	r.Index = bad
	if _, err := NewEnvs(source.Repo, []string{"base"}, r, "repo/tools", func(string) bool { return false }); err == nil ||
		source.Messages(err)[0].Msg != "envs of mise tool 'ty' in repo/tools/a/tools.toml: 'dev' is not one of base, ship" {
		t.Errorf("envs dev: %v", source.Messages(err))
	}

	// An override of an environment that is not declared.
	vals := filepath.Join(t.TempDir(), "tools.toml")
	writeFile(t, vals, "[overrides.mise_env.dev.settings]\nk = 2\n")
	g.Values, g.ValuesShown = vals, "tools.toml"
	err = g.Overrides([]string{"a"}, []string{"base", "ship"}, false)
	if m := source.Messages(err); len(m) != 1 || m[0].Msg != "overrides.mise_env.dev in tools.toml: 'dev' is not one of base, ship" {
		t.Errorf("overrides: %v", m)
	}
}

// TestDeclaredOwnFolder: the own config of macos.toml goes to the folder of
// own_folder of [runner].
func TestDeclaredOwnFolder(t *testing.T) {
	idx := openClone(t, source.Macos, map[string]string{"m/tools.toml": "summary = \"T\"\ncategory = \"core\"\n\n[runner]\nown_folder = \"yy-own\"\n"})
	vals := filepath.Join(t.TempDir(), "macos.toml")
	writeFile(t, vals, "[mise.settings]\nk = 1\n")
	g := &Generator{Side: source.Macos, ToolsDir: idx.Source.ToolsDir(), Shown: "macos/tools", Values: vals, ValuesShown: "macos.toml", Index: idx}
	defer func() { _ = g.Close() }()
	confd := t.TempDir()
	written, err := g.OwnConfig(confd, nil)
	if err != nil || !reflect.DeepEqual(written, []string{"yy-own/mise.toml"}) {
		t.Fatalf("own config: %v %v", written, source.Messages(err))
	}
	if _, err := os.Stat(filepath.Join(confd, "yy-own", "mise.toml")); err != nil {
		t.Error(err)
	}
}

// TestOwnConfigUndeclared: with no own_folder, [mise] tables in macos.toml
// stop the sync with an error that names [runner] own_folder, and a
// macos.toml without them gets no file (D7).
func TestOwnConfigUndeclared(t *testing.T) {
	idx := openClone(t, source.Macos, map[string]string{"m/tools.toml": "summary = \"T\"\ncategory = \"core\"\n"})
	vals := filepath.Join(t.TempDir(), "macos.toml")
	g := &Generator{Side: source.Macos, ToolsDir: idx.Source.ToolsDir(), Shown: "macos/tools", Values: vals, ValuesShown: "macos.toml", Index: idx}
	defer func() { _ = g.Close() }()
	writeFile(t, vals, "format = 3\n")
	if written, err := g.OwnConfig(t.TempDir(), nil); err != nil || written != nil {
		t.Errorf("no [mise]: %v %v", written, source.Messages(err))
	}
	writeFile(t, vals, "[mise.settings]\nk = 1\n")
	_, err := g.OwnConfig(t.TempDir(), nil)
	want := "macos.toml has [mise] tables or [install] entries with via = \"mise\", but no tool of macos/tools declares [runner] own_folder - declare it, or remove them"
	if m := source.Messages(err); len(m) != 1 || m[0].Error() != want {
		t.Errorf("own config: %v", m)
	}
}

// TestOwnInstall: the own [install] and [install_env] entries with via =
// "mise" of tools.toml go into the folder of own_install_folder (D3): an
// entry with no envs into mise.toml, an entry with envs into the file of
// each selected environment, and no entry of another via.
func TestOwnInstall(t *testing.T) {
	idx := openClone(t, source.Repo, map[string]string{"a/tools.toml": declaredTool + "\n[runner]\nown_install_folder = \"zz-install\"\n"})
	vals := filepath.Join(t.TempDir(), "tools.toml")
	writeFile(t, vals, "format = 4\n[install.fd]\nvia = \"mise\"\nversion = \"1\"\n[install.sh]\nvia = \"mise\"\nversion = \"2\"\nenvs = [ \"ship\" ]\n"+
		"[install.app]\nvia = \"p\"\n[install_env.base.\"npm:x\"]\nvia = \"mise\"\nversion = \"3\"\n")
	g := &Generator{Side: source.Repo, ToolsDir: idx.Source.ToolsDir(), Shown: "repo/tools", Values: vals, ValuesShown: "tools.toml", Index: idx,
		Envs: &Envs{Selected: []string{"base", "ship"}}}
	defer func() { _ = g.Close() }()
	confd := t.TempDir()
	written, err := g.OwnInstall(confd)
	want := []string{"zz-install/mise.base.toml", "zz-install/mise.ship.toml", "zz-install/mise.toml"}
	if err != nil || !reflect.DeepEqual(written, want) {
		t.Fatalf("own install: %v %v", written, source.Messages(err))
	}
	body := func(name string) string {
		b, err := os.ReadFile(filepath.Join(confd, "zz-install", name))
		if err != nil {
			t.Fatal(err)
		}
		s := string(b)
		if i := strings.Index(s, "\n\n"); i >= 0 {
			s = s[i+2:]
		}
		return s
	}
	for name, w := range map[string]string{
		"mise.toml":      "[tools]\n[tools.fd]\nversion = \"1\"\n",
		"mise.ship.toml": "[tools]\n[tools.sh]\nversion = \"2\"\n",
		"mise.base.toml": "[tools]\n[tools.\"npm:x\"]\nversion = \"3\"\n",
	} {
		if got := body(name); got != w {
			t.Errorf("%s:\n%s\nwant\n%s", name, got, w)
		}
	}

	// No tool declares own_install_folder.
	plain := openClone(t, source.Repo, map[string]string{"a/tools.toml": declaredTool})
	g2 := &Generator{Side: source.Repo, ToolsDir: plain.Source.ToolsDir(), Shown: "repo/tools", Values: vals, ValuesShown: "tools.toml", Index: plain,
		Envs: &Envs{Selected: []string{"base"}}}
	defer func() { _ = g2.Close() }()
	_, err = g2.OwnInstall(t.TempDir())
	const msg = `tools.toml has [install] entries with via = "mise", but no selected tool of repo/tools declares [runner] own_install_folder - declare it, or remove the entries`
	if m := source.Messages(err); len(m) != 1 || m[0].Msg != msg || m[0].Code != 2 {
		t.Errorf("undeclared: %v", m)
	}
}
