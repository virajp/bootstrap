package source

import (
	"reflect"
	"strings"
	"testing"
)

// envTool is a repo tool with default_envs <envs>, then <rest>.
func envTool(envs, rest string) string {
	return "summary = \"T\"\ncategory = \"core\"\ndefault_envs = " + envs + "\ndepends = []\nroot_only = false\n" + rest
}

func openSide(t *testing.T, side Side, files map[string]string) (*Index, []string) {
	t.Helper()
	root := t.TempDir()
	all := map[string]string{string(side) + "/categories.toml": catFile}
	for p, c := range files {
		all[string(side)+"/tools/"+p] = c
	}
	write(t, root, all)
	x, err := Source{Root: root, Side: side}.Open()
	return x, msgs(err)
}

func TestRunnerKeysRepo(t *testing.T) {
	x, got := openSide(t, Repo, map[string]string{
		"a/tools.toml": envTool(`[ "base" ]`, `env_names = [ "base", "ci", "q-1" ]
main_env = "base"
[runner]
exec = [ "r", "x", "--" ]
tasks = [ "r", "tasks", "--json" ]
own_folder = "yy-own"
`),
		"b/tools.toml": envTool(`[ "base", "q-1" ]`, ""),
	})
	if got != nil {
		t.Fatalf("open: %v", got)
	}
	if n, ok := x.EnvNames(); !ok || !reflect.DeepEqual(n, []string{"base", "ci", "q-1"}) || x.EnvNamesOwner != "a" {
		t.Errorf("env names = %v %v %q", n, ok, x.EnvNamesOwner)
	}
	if m, ok := x.MainEnv(); !ok || m != "base" || x.MainEnvOwner != "a" {
		t.Errorf("main env = %q %v %q", m, ok, x.MainEnvOwner)
	}
	if e, ok := x.RunnerExec(); !ok || !reflect.DeepEqual(e, []string{"r", "x", "--"}) {
		t.Errorf("exec = %v %v", e, ok)
	}
	if e, ok := x.RunnerTasks(); !ok || !reflect.DeepEqual(e, []string{"r", "tasks", "--json"}) {
		t.Errorf("tasks = %v %v", e, ok)
	}
	if f, ok := x.OwnFolder(); !ok || f != "yy-own" || x.RunnerOwner["own_folder"] != "a" {
		t.Errorf("own folder = %q %v", f, ok)
	}
	if _, ok := x.RunnerBootstrap(); ok {
		t.Error("bootstrap is declared")
	}
	if _, ok := x.RunnerPath(); ok {
		t.Error("path is declared")
	}
	if _, ok := x.RunnerInstallHint(); ok {
		t.Error("install_hint is declared")
	}
}

// TestRunnerKeysNone: a side where no tool declares a key gives no value,
// and the checks use the values of today.
func TestRunnerKeysNone(t *testing.T) {
	for _, side := range []Side{Repo, Macos} {
		tool := lspTool("")
		if side == Macos {
			tool = macTool("")
		}
		x, got := openSide(t, side, map[string]string{"a/tools.toml": tool})
		if got != nil {
			t.Fatalf("%s: open: %v", side, got)
		}
		if n, ok := x.EnvNames(); ok || n != nil {
			t.Errorf("%s: env names = %v %v", side, n, ok)
		}
		if m, ok := x.MainEnv(); ok || m != "" {
			t.Errorf("%s: main env = %q %v", side, m, ok)
		}
		for name, f := range map[string]func() ([]string, bool){"exec": x.RunnerExec, "tasks": x.RunnerTasks, "bootstrap": x.RunnerBootstrap} {
			if v, ok := f(); ok || v != nil {
				t.Errorf("%s: %s = %v %v", side, name, v, ok)
			}
		}
		for name, f := range map[string]func() (string, bool){"path": x.RunnerPath, "install_hint": x.RunnerInstallHint, "own_folder": x.OwnFolder} {
			if v, ok := f(); ok || v != "" {
				t.Errorf("%s: %s = %q %v", side, name, v, ok)
			}
		}
	}
}

func TestRunnerKeysRepoBad(t *testing.T) {
	const at = "repo/tools/a/tools.toml: "
	cases := []struct {
		name, rest string
		want       []string
	}{
		{"env_names empty", "env_names = []\nmain_env = \"dev\"\n", []string{at + "env_names must be a non-empty list of env names"}},
		{"env_names not a list", "env_names = \"dev\"\nmain_env = \"dev\"\n", []string{at + "env_names must be a non-empty list of env names"}},
		{"env_names twice", "env_names = [ \"dev\", \"dev\" ]\nmain_env = \"dev\"\n", []string{at + "env_names has 'dev' twice"}},
		{"env_names bad name", "env_names = [ \"dev\", \"Ci\", \"1x\" ]\nmain_env = \"dev\"\n", []string{
			at + "env_names: 'Ci' is not an env name - a name is [a-z][a-z0-9-]*",
			at + "env_names: '1x' is not an env name - a name is [a-z][a-z0-9-]*",
		}},
		{"main_env not in env_names", "env_names = [ \"dev\", \"ci\" ]\nmain_env = \"qa\"\n", []string{at + "main_env 'qa' is not one of env_names (dev, ci)"}},
		{"main_env not a string", "env_names = [ \"dev\" ]\nmain_env = 1\n", []string{at + "main_env must be the name of an env of env_names"}},
		{"env_names alone", "env_names = [ \"dev\" ]\n", []string{at + "env_names needs main_env in the same tool - declare both"}},
		{"main_env alone", "main_env = \"dev\"\n", []string{at + "main_env needs env_names in the same tool - declare both"}},
		{"runner not a table", "runner = 1\n", []string{at + "[runner] must be a table"}},
		{"exec empty", "[runner]\nexec = []\n", []string{at + "[runner] exec must be a non-empty list of strings that are not empty"}},
		{"exec empty string", "[runner]\nexec = [ \"r\", \"\" ]\n", []string{at + "[runner] exec must be a non-empty list of strings that are not empty"}},
		{"tasks not a list", "[runner]\ntasks = \"r\"\n", []string{at + "[runner] tasks must be a non-empty list of strings that are not empty"}},
		{"own_folder path", "[runner]\nown_folder = \"a/b\"\n", []string{at + "[runner] own_folder must be one folder name [a-z0-9][a-z0-9-]*"}},
		{"own_folder upper", "[runner]\nown_folder = \"Zz\"\n", []string{at + "[runner] own_folder must be one folder name [a-z0-9][a-z0-9-]*"}},
		{"Mac keys", "[runner]\npath = \"~/x\"\ninstall_hint = \"h\"\nbootstrap = [ \"r\" ]\n", []string{
			at + "[runner] bootstrap is for Mac tools only",
			at + "[runner] install_hint is for Mac tools only",
			at + "[runner] path is for Mac tools only",
		}},
		{"unknown key", "[runner]\nshell = \"x\"\n", []string{at + "[runner] shell is not a key of [runner] - the keys are exec, tasks and own_folder"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, got := openSide(t, Repo, map[string]string{"a/tools.toml": lspTool(c.rest)})
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("messages:\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(c.want, "\n"))
			}
		})
	}
}

func TestRunnerKeysSecondOwner(t *testing.T) {
	x, got := openSide(t, Repo, map[string]string{
		"a/tools.toml": lspTool("env_names = [ \"dev\" ]\nmain_env = \"dev\"\n[runner]\nexec = [ \"a\" ]\ntasks = [ \"a\" ]\nown_folder = \"zz-a\"\n"),
		"b/tools.toml": lspTool("env_names = [ \"dev\", \"ci\" ]\nmain_env = \"dev\"\n[runner]\nexec = [ \"b\" ]\ntasks = [ \"b\" ]\nown_folder = \"zz-b\"\n"),
	})
	want := []string{
		"env_names is declared in repo/tools/a and in repo/tools/b - keep one",
		"main_env is declared in repo/tools/a and in repo/tools/b - keep one",
		"[runner] exec is declared in repo/tools/a and in repo/tools/b - keep one",
		"[runner] tasks is declared in repo/tools/a and in repo/tools/b - keep one",
		"[runner] own_folder is declared in repo/tools/a and in repo/tools/b - keep one",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("messages:\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if e, _ := x.RunnerExec(); !reflect.DeepEqual(e, []string{"a"}) {
		t.Errorf("exec = %v, want the first owner's", e)
	}
}

func TestRunnerKeysEnvsInTwoTools(t *testing.T) {
	_, got := openSide(t, Repo, map[string]string{
		"a/tools.toml": lspTool("env_names = [ \"dev\" ]\n"),
		"b/tools.toml": lspTool("main_env = \"dev\"\n"),
	})
	want := []string{"env_names and main_env must be in the same tool: repo/tools/a declares env_names, repo/tools/b declares main_env"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("messages:\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestRunnerKeysMacos(t *testing.T) {
	x, got := openSide(t, Macos, map[string]string{
		"a/tools.toml": macTool(`[runner]
exec = [ "r", "x", "--" ]
path = "~/.local/bin/r"
install_hint = "get r"
bootstrap = [ "r", "bootstrap", "--yes" ]
own_folder = "yy-own"
`),
	})
	if got != nil {
		t.Fatalf("open: %v", got)
	}
	if e, ok := x.RunnerExec(); !ok || !reflect.DeepEqual(e, []string{"r", "x", "--"}) {
		t.Errorf("exec = %v %v", e, ok)
	}
	if b, ok := x.RunnerBootstrap(); !ok || !reflect.DeepEqual(b, []string{"r", "bootstrap", "--yes"}) {
		t.Errorf("bootstrap = %v %v", b, ok)
	}
	if p, ok := x.RunnerPath(); !ok || p != "~/.local/bin/r" {
		t.Errorf("path = %q %v", p, ok)
	}
	if h, ok := x.RunnerInstallHint(); !ok || h != "get r" {
		t.Errorf("install_hint = %q %v", h, ok)
	}
	if f, ok := x.OwnFolder(); !ok || f != "yy-own" {
		t.Errorf("own folder = %q %v", f, ok)
	}
	if _, ok := x.RunnerTasks(); ok {
		t.Error("tasks is declared")
	}
}

func TestRunnerKeysMacosBad(t *testing.T) {
	const at = "macos/tools/a/tools.toml: "
	cases := []struct {
		name, rest string
		want       []string
	}{
		{"env keys", "env_names = [ \"dev\" ]\nmain_env = \"dev\"\n", []string{
			at + "env_names is for repo tools only",
			at + "main_env is for repo tools only",
		}},
		{"repo key", "[runner]\ntasks = [ \"r\" ]\n", []string{at + "[runner] tasks is for repo tools only"}},
		{"unknown key", "[runner]\nshell = \"x\"\n", []string{at + "[runner] shell is not a key of [runner] - the keys are exec, path, install_hint, bootstrap and own_folder"}},
		{"path without ~/", "[runner]\npath = \"/usr/bin/r\"\ninstall_hint = \"h\"\n", []string{at + "[runner] path must be a string that starts with ~/ and names a file below it"}},
		{"path only ~/", "[runner]\npath = \"~/\"\ninstall_hint = \"h\"\n", []string{at + "[runner] path must be a string that starts with ~/ and names a file below it"}},
		{"path trailing slash", "[runner]\npath = \"~/.local/bin/\"\ninstall_hint = \"h\"\n", []string{at + "[runner] path must be a string that starts with ~/ and names a file below it"}},
		{"path ~/.", "[runner]\npath = \"~/.\"\ninstall_hint = \"h\"\n", []string{at + "[runner] path must be a string that starts with ~/ and names a file below it"}},
		{"path ~/..", "[runner]\npath = \"~/..\"\ninstall_hint = \"h\"\n", []string{at + "[runner] path must be a string that starts with ~/ and names a file below it"}},
		{"path ~/a/..", "[runner]\npath = \"~/a/..\"\ninstall_hint = \"h\"\n", []string{at + "[runner] path must be a string that starts with ~/ and names a file below it"}},
		{"path ~/a/.", "[runner]\npath = \"~/a/.\"\ninstall_hint = \"h\"\n", []string{at + "[runner] path must be a string that starts with ~/ and names a file below it"}},
		{"path ~/../x", "[runner]\npath = \"~/../x\"\ninstall_hint = \"h\"\n", []string{at + "[runner] path must be a string that starts with ~/ and names a file below it"}},
		{"path ~/a/../../x", "[runner]\npath = \"~/a/../../x\"\ninstall_hint = \"h\"\n", []string{at + "[runner] path must be a string that starts with ~/ and names a file below it"}},
		{"path ~/./.local/bin/mise", "[runner]\npath = \"~/./.local/bin/mise\"\ninstall_hint = \"h\"\n", []string{at + "[runner] path must be a string that starts with ~/ and names a file below it"}},
		{"path ~/a/../.local/bin/mise", "[runner]\npath = \"~/a/../.local/bin/mise\"\ninstall_hint = \"h\"\n", []string{at + "[runner] path must be a string that starts with ~/ and names a file below it"}},
		{"path ~//.local/bin/mise", "[runner]\npath = \"~//.local/bin/mise\"\ninstall_hint = \"h\"\n", []string{at + "[runner] path must be a string that starts with ~/ and names a file below it"}},
		{"path alone", "[runner]\npath = \"~/r\"\n", []string{at + "[runner] has path but no install_hint - declare both"}},
		{"install_hint alone", "[runner]\ninstall_hint = \"h\"\n", []string{at + "[runner] has install_hint but no path - declare both"}},
		{"install_hint empty", "[runner]\npath = \"~/r\"\ninstall_hint = \"\"\n", []string{at + "[runner] install_hint must be a string that is not empty"}},
		{"bootstrap empty", "[runner]\nbootstrap = []\n", []string{at + "[runner] bootstrap must be a non-empty list of strings that are not empty"}},
		{"own_folder bad", "[runner]\nown_folder = \"-x\"\n", []string{at + "[runner] own_folder must be one folder name [a-z0-9][a-z0-9-]*"}},
		{"unknown top-level key", "runners = 1\n", []string{at + "runners is not a key of tools.toml - the keys are description, summary, category, selectable, stage, depends, parent, runtime, tasks_root, [defaults], [questions], [contributes], [files], [tasks], [mise], [runner] and [hints]"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, got := openSide(t, Macos, map[string]string{"a/tools.toml": macTool(c.rest)})
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("messages:\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(c.want, "\n"))
			}
		})
	}
}

func TestRunnerKeysMacosSecondOwner(t *testing.T) {
	_, got := openSide(t, Macos, map[string]string{
		"a/tools.toml": macTool("[runner]\npath = \"~/a\"\ninstall_hint = \"a\"\nbootstrap = [ \"a\" ]\n"),
		"b/tools.toml": macTool("[runner]\npath = \"~/b\"\ninstall_hint = \"b\"\nbootstrap = [ \"b\" ]\n"),
	})
	want := []string{
		"[runner] path is declared in macos/tools/a and in macos/tools/b - keep one",
		"[runner] install_hint is declared in macos/tools/a and in macos/tools/b - keep one",
		"[runner] bootstrap is declared in macos/tools/a and in macos/tools/b - keep one",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("messages:\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// TestRunnerKeysDefaultEnvs: each default_envs needs the declared main_env,
// and the message names it and quotes env_names; with none, dev and dev, ci.
func TestRunnerKeysDefaultEnvs(t *testing.T) {
	_, got := openSide(t, Repo, map[string]string{
		"a/tools.toml": envTool(`[ "base" ]`, "env_names = [ \"base\", \"ci\" ]\nmain_env = \"base\"\n"),
		"b/tools.toml": envTool(`[ "dev" ]`, ""),
	})
	want := []string{`default_envs of repo/tools/b/tools.toml has no base - each tool must be in base, for example default_envs = ["base", "ci"]`}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("messages:\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	_, got = openSide(t, Repo, map[string]string{"a/tools.toml": envTool(`[ "ci" ]`, "")})
	want = []string{`default_envs of repo/tools/a/tools.toml has no dev - each tool must be in dev, for example default_envs = ["dev", "ci"]`}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("messages:\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// TestRunnerKeysOwnFolder: no tool folder sorts after the declared
// own_folder or has its name; a folder after zz-repo or zz-macos is then
// valid. Without own_folder, the folders of today hold.
func TestRunnerKeysOwnFolder(t *testing.T) {
	cases := []struct {
		name string
		side Side
		own  string // own_folder of tool a, or empty.
		late string // The late folder.
		want []string
	}{
		{"repo declared", Repo, "m-own", "n", []string{"tool folder repo/tools/n sorts after m-own or is named m-own - rename it, because conf.d/m-own/ must load last"}},
		{"repo declared name", Repo, "m-own", "m-own", []string{"tool folder repo/tools/m-own sorts after m-own or is named m-own - rename it, because conf.d/m-own/ must load last"}},
		{"repo declared after", Repo, "zzz", "zz-repo", nil},
		{"repo fallback", Repo, "", "zz-repo", []string{"tool folder repo/tools/zz-repo sorts after zz-repo or is named zz-repo - rename it, because conf.d/zz-repo/ must load last"}},
		{"macos declared", Macos, "m-own", "n", []string{"tool folder macos/tools/n sorts after m-own or is named m-own - rename it, because conf.d/m-own/ must load last"}},
		{"macos declared after", Macos, "zzz", "zz-macos", nil},
		{"macos fallback", Macos, "", "zz-macos", []string{"tool folder macos/tools/zz-macos sorts after zz-macos or is named zz-macos - rename it, because conf.d/zz-macos/ must load last"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tool := lspTool
			if c.side == Macos {
				tool = macTool
			}
			rest := ""
			if c.own != "" {
				rest = "[runner]\nown_folder = \"" + c.own + "\"\n"
			}
			_, got := openSide(t, c.side, map[string]string{
				"a/tools.toml":         tool(rest),
				c.late + "/tools.toml": tool(""),
			})
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("messages:\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(c.want, "\n"))
			}
		})
	}
}

// TestRunnerKeysLoadBeforeSort: own_folder is known only after the
// manifests load, so a load error of a tool comes before the sort error.
func TestRunnerKeysLoadBeforeSort(t *testing.T) {
	_, got := openSide(t, Repo, map[string]string{
		"a/tools.toml":       "summary = ",
		"zz-repo/tools.toml": lspTool(""),
	})
	want := []string{"cannot read repo/tools/a/tools.toml"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("messages:\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// TestRunnerKeysBadMainEnvFirst: a main_env or env_names that is not valid
// leaves no main env, so the problem of that key shows, not a default_envs
// error against dev.
func TestRunnerKeysBadMainEnvFirst(t *testing.T) {
	_, got := openSide(t, Repo, map[string]string{
		"a/tools.toml": envTool(`[ "base" ]`, "env_names = [ \"base\" ]\nmain_env = \"Base\"\n"),
	})
	want := []string{"repo/tools/a/tools.toml: main_env 'Base' is not one of env_names (base)"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("messages:\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	_, got = openSide(t, Repo, map[string]string{
		"a/tools.toml": envTool(`[ "base" ]`, "env_names = [ \"Base\" ]\nmain_env = \"base\"\n"),
	})
	want = []string{"repo/tools/a/tools.toml: env_names: 'Base' is not an env name - a name is [a-z][a-z0-9-]*"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("messages:\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// TestRunnerKeysOwnFolderTwoOwners: with two owners of own_folder, the
// owner error shows, not a late-folder error against one of them.
func TestRunnerKeysOwnFolderTwoOwners(t *testing.T) {
	for _, side := range []Side{Repo, Macos} {
		tool := lspTool
		if side == Macos {
			tool = macTool
		}
		_, got := openSide(t, side, map[string]string{
			"a/tools.toml": tool("[runner]\nown_folder = \"m-a\"\n"),
			"b/tools.toml": tool("[runner]\nown_folder = \"zz-b\"\n"),
			"n/tools.toml": tool(""),
		})
		want := []string{"[runner] own_folder is declared in " + string(side) + "/tools/a and in " + string(side) + "/tools/b - keep one"}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: messages:\n%s\nwant\n%s", side, strings.Join(got, "\n"), strings.Join(want, "\n"))
		}
	}
}

// TestRunnerKeysLateFolderOtherOwners: a second owner of another key than
// own_folder hides no late-folder error; both show, the owners first.
func TestRunnerKeysLateFolderOtherOwners(t *testing.T) {
	for _, side := range []Side{Repo, Macos} {
		tool := lspTool
		if side == Macos {
			tool = macTool
		}
		_, got := openSide(t, side, map[string]string{
			"a/tools.toml": tool("[runner]\nexec = [ \"a\" ]\nown_folder = \"m-own\"\n"),
			"b/tools.toml": tool("[runner]\nexec = [ \"b\" ]\n"),
			"n/tools.toml": tool(""),
		})
		sd := string(side)
		want := []string{
			"[runner] exec is declared in " + sd + "/tools/a and in " + sd + "/tools/b - keep one",
			"tool folder " + sd + "/tools/n sorts after m-own or is named m-own - rename it, because conf.d/m-own/ must load last",
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: messages:\n%s\nwant\n%s", side, strings.Join(got, "\n"), strings.Join(want, "\n"))
		}
	}
}

// TestRunnerKeysPairedEnvs: env_names and main_env of two tools never pair.
func TestRunnerKeysPairedEnvs(t *testing.T) {
	x, _ := openSide(t, Repo, map[string]string{
		"a/tools.toml": envTool(`[ "x" ]`, "env_names = [ \"x\", \"y\" ]\nmain_env = \"Z\"\n"),
		"b/tools.toml": envTool(`[ "p" ]`, "env_names = [ \"p\", \"q\" ]\nmain_env = \"p\"\n"),
	})
	if x.EnvNamesOwner != "a" || x.MainEnvOwner != "b" {
		t.Fatalf("owners: env_names %q, main_env %q, want a and b", x.EnvNamesOwner, x.MainEnvOwner)
	}
	if names, main, ok := x.PairedEnvs(); ok {
		t.Errorf("PairedEnvs() = %v, %q, true, want not ok", names, main)
	}
	x, _ = openSide(t, Repo, map[string]string{
		"a/tools.toml": envTool(`[ "p" ]`, "env_names = [ \"p\", \"q\" ]\nmain_env = \"p\"\n"),
	})
	if names, main, ok := x.PairedEnvs(); !ok || main != "p" || !reflect.DeepEqual(names, []string{"p", "q"}) {
		t.Errorf("PairedEnvs() = %v, %q, %v, want [p q], p, true", names, main, ok)
	}
}

// TestRunnerKeysLateFolderBadOwnFolder: an own_folder that is not valid
// leaves the fallback, and its problem shows with the late-folder error.
func TestRunnerKeysLateFolderBadOwnFolder(t *testing.T) {
	for _, side := range []Side{Repo, Macos} {
		tool, own := lspTool, "zz-repo"
		if side == Macos {
			tool, own = macTool, "zz-macos"
		}
		sd := string(side)
		_, got := openSide(t, side, map[string]string{
			"a/tools.toml":      tool("[runner]\nown_folder = \"-x\"\n"),
			own + "/tools.toml": tool(""),
		})
		want := []string{
			sd + "/tools/a/tools.toml: [runner] own_folder must be one folder name [a-z0-9][a-z0-9-]*",
			"tool folder " + sd + "/tools/" + own + " sorts after " + own + " or is named " + own + " - rename it, because conf.d/" + own + "/ must load last",
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: messages:\n%s\nwant\n%s", side, strings.Join(got, "\n"), strings.Join(want, "\n"))
		}
	}
}
