package source

import (
	"reflect"
	"strings"
	"testing"
)

// TestInstallers: the [installers] tables of the Mac side, in the order of the
// tools, then of each file; the frame installer comes from the engine.
func TestInstallers(t *testing.T) {
	x, got := openSide(t, Macos, map[string]string{
		"a/tools.toml":        macTool("[installers.p]\nkind = \"terminal app\"\nrank = 1\nnote = \"stays.\"\n[installers.o]\nkind = \"terminal app\"\nrank = 1\n"),
		"b/tools.toml":        macTool("[installers.q]\nkind = \"desktop app\"\nrank = 2\nnote = \"uninstall it.\"\n"),
		"b/scripts/inventory": "#!/bin/bash\n",
		"b/scripts/before":    "#!/bin/bash\n",
	})
	if got != nil {
		t.Fatalf("open: %v", got)
	}
	want := []Installer{
		{Via: "p", Label: "terminal app", Rank: 1, Note: "stays.", Tool: "a"},
		{Via: "o", Label: "terminal app", Rank: 1, Tool: "a"},
		{Via: "q", Label: "desktop app", Rank: 2, Note: "uninstall it.", Tool: "b"},
	}
	if k := x.Installers(); !reflect.DeepEqual(k, want) {
		t.Errorf("installers = %+v, want %+v", k, want)
	}
	if k, ok := x.Installer(MiseVia); !ok || k != MiseInstaller {
		t.Errorf("Installer(mise) = %+v %v, want the frame installer", k, ok)
	}
	if k, ok := x.Installer("q"); !ok || k.Tool != "b" {
		t.Errorf("Installer(q) = %+v %v", k, ok)
	}
	if _, ok := x.Installer("r"); ok {
		t.Error("Installer(r) found an installer that no tool declares")
	}
}

func TestInstallersBad(t *testing.T) {
	const at = "macos/tools/a/tools.toml: "
	cases := []struct {
		name string
		side Side
		tree map[string]string
		want []string
	}{
		{"not a table", Macos, map[string]string{"a/tools.toml": macTool("installers = 1\n")},
			[]string{at + "[installers] must be a table of [installers.<via>] tables"}},
		{"entry not a table", Macos, map[string]string{"a/tools.toml": macTool("[installers]\np = 1\n")},
			[]string{at + "[installers.p] must be a table"}},
		{"bad keys", Macos, map[string]string{"a/tools.toml": macTool("[installers.p]\nkind = \"\"\nrank = \"1\"\nnote = 2\ncolour = 1\n")}, []string{
			at + "[installers.p] colour is not a key of an installer - the keys are kind, rank and note",
			at + "[installers.p] kind must be a string that is not empty",
			at + "[installers.p] rank must be an integer",
			at + "[installers.p] note must be a string",
		}},
		{"missing keys", Macos, map[string]string{"a/tools.toml": macTool("[installers.p]\n")}, []string{
			at + "[installers.p] kind must be a string that is not empty",
			at + "[installers.p] rank must be an integer",
		}},
		{"the frame value", Macos, map[string]string{"a/tools.toml": macTool("[installers.mise]\nkind = \"k\"\nrank = 1\n")},
			[]string{at + "[installers.mise] - mise is the frame installer of the engine; remove the table"}},
		{"two owners", Macos, map[string]string{
			"a/tools.toml": macTool("[installers.p]\nkind = \"k\"\nrank = 1\n"),
			"b/tools.toml": macTool("[installers.p]\nkind = \"k\"\nrank = 2\n"),
		}, []string{"[installers.p] is declared in macos/tools/a and in macos/tools/b - keep one"}},
		{"repo installers", Repo, map[string]string{"a/tools.toml": envTool(`[ "dev" ]`, "[installers.p]\nkind = \"k\"\nrank = 1\n")},
			[]string{"repo/tools/a/tools.toml: installers is for Mac tools only"}},
		{"repo inventory", Repo, map[string]string{"a/tools.toml": envTool(`[ "dev" ]`, ""), "a/scripts/inventory": "#!/bin/bash\n"},
			[]string{"repo/tools/a/tools.toml: scripts/inventory is for Mac tools only"}},
		{"repo before", Repo, map[string]string{"a/tools.toml": envTool(`[ "dev" ]`, ""), "a/scripts/before": "#!/bin/bash\n"},
			[]string{"repo/tools/a/tools.toml: scripts/before is for Mac tools only"}},
		{"mac script list", Macos, map[string]string{"a/tools.toml": macTool(""), "a/scripts/build": "#!/bin/bash\n"},
			[]string{at + "scripts/build is not a script of a tool - the scripts are scripts/derive, scripts/check, scripts/after, scripts/detect, scripts/inventory, scripts/before, scripts/migrate-<tool>, scripts/default-<feature> and scripts/question-<name>"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, got := openSide(t, c.side, c.tree)
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("messages:\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(c.want, "\n"))
			}
		})
	}
}

// TestInstallRead: the [install] entries in the order of the file, the
// [install_env] entries, and the mise view of the via = "mise" entries.
func TestInstallRead(t *testing.T) {
	x, got := openSide(t, Repo, map[string]string{
		"a/tools.toml": envTool(`[ "dev" ]`, `[install.zz]
via = "mise"
version = "1"
envs = [ "dev" ]

[install."npm:aa"]
via = "mise"
version = "2"
requires_found = [ "package.json" ]

[install_env.dev.da]
via = "mise"
version = "3"
requires_found = [ "tsconfig.json" ]

[install_env.dev.db]
via = "mise"
version = "4"
`),
	})
	if got != nil {
		t.Fatalf("open: %v", got)
	}
	m := x.Manifests["a"]
	if !reflect.DeepEqual(m.MiseOrder, []string{"zz", "npm:aa"}) {
		t.Errorf("MiseOrder = %v, want the order of the file", m.MiseOrder)
	}
	wantMise := []MiseTool{{Name: "zz", Envs: []string{"dev"}}, {Name: "npm:aa", RequiresFound: []string{"package.json"}}}
	if !reflect.DeepEqual(m.Mise, wantMise) {
		t.Errorf("Mise = %+v, want %+v", m.Mise, wantMise)
	}
	wantEnv := []MiseEnvTool{{Env: "dev", Name: "da", RequiresFound: []string{"tsconfig.json"}}}
	if !reflect.DeepEqual(m.MiseEnv, wantEnv) {
		t.Errorf("MiseEnv = %+v, want %+v", m.MiseEnv, wantEnv)
	}
	if len(m.InstallEnv) != 2 || m.InstallEnv[1].Key != "db" || m.InstallEnv[1].Env != "dev" {
		t.Errorf("InstallEnv = %+v", m.InstallEnv)
	}
	if !m.PinsMise("da") || !m.PinsMise("zz") || m.PinsMise("x") {
		t.Error("PinsMise does not read the via = \"mise\" entries")
	}
	if m.Version != 1 {
		t.Errorf("Version = %d, want 1 for no key", m.Version)
	}
}

func TestInstallBad(t *testing.T) {
	const at = "repo/tools/a/tools.toml: "
	const mac = "macos/tools/a/tools.toml: "
	cases := []struct {
		name string
		side Side
		tree map[string]string
		want []string
	}{
		{"not a table", Repo, map[string]string{"a/tools.toml": envTool(`[ "dev" ]`, "install = 1\n")},
			[]string{at + "[install] must be a table of [install.\"<key>\"] tables"}},
		{"a string entry", Repo, map[string]string{"a/tools.toml": envTool(`[ "dev" ]`, "[install]\nx = \"1\"\n")},
			[]string{at + "[install.\"x\"] must be a table with via, for example via = \"mise\""}},
		{"no via", Repo, map[string]string{"a/tools.toml": envTool(`[ "dev" ]`, "[install.x]\nversion = \"1\"\n")},
			[]string{at + "[install.\"x\"] needs via, a string: \"mise\" or the via of an [installers.<via>] table"}},
		{"repo via", Repo, map[string]string{"a/tools.toml": envTool(`[ "dev" ]`, "[install.x]\nvia = \"p\"\n")},
			[]string{at + "[install.\"x\"] via = \"p\" - a repo tool installs only through \"mise\""}},
		{"old keys", Repo, map[string]string{"a/tools.toml": envTool(`[ "dev" ]`, "[install.x]\nvia = \"mise\"\ndepends = [ \"y\" ]\nrequires = \"r\"\nfiles = [ \"f\" ]\n")}, []string{
			at + "depends of [install.\"x\"] - the sync computes it from depends and parent of the tool; remove it",
			at + "[install.\"x\"] requires is not a key of an install entry - write requires_found = [...] with the file names",
			at + "[install.\"x\"] files is not a key of an install entry - write requires_found = [...] with the file names",
		}},
		{"requires_found", Repo, map[string]string{"a/tools.toml": envTool(`[ "dev" ]`, "[install.x]\nvia = \"mise\"\nrequires_found = [ \"a/b\" ]\n[install.y]\nvia = \"mise\"\nrequires_found = []\n")}, []string{
			at + "[install.\"x\"] requires_found: 'a/b' must be a file name, with no /",
			at + "[install.\"y\"] requires_found must be a non-empty list of file names",
		}},
		{"install_env keys", Repo, map[string]string{"a/tools.toml": envTool(`[ "dev" ]`, "[install_env.dev.x]\nvia = \"mise\"\nenvs = [ \"dev\" ]\n[install_env.dev.y]\nvia = \"p\"\n")}, []string{
			at + "[install_env.dev.\"x\"] envs is valid only in [install]",
			at + "[install_env.dev.\"y\"] via = \"p\" - a repo tool installs only through \"mise\"",
		}},
		{"version", Repo, map[string]string{"a/tools.toml": envTool(`[ "dev" ]`, "version = 0\n"), "b/tools.toml": envTool(`[ "dev" ]`, "version = \"2\"\n")}, []string{
			at + "version = 0 - the version of a tool is an integer of 1 or more",
			"repo/tools/b/tools.toml: version = \"2\" - the version of a tool is an integer of 1 or more",
		}},
		{"old tables", Repo, map[string]string{"a/tools.toml": envTool(`[ "dev" ]`, "[mise.tools.x]\nversion = \"1\"\n[mise_env.dev.tools.y]\nversion = \"1\"\n[kinds.\"p:\"]\nkind = \"k\"\nrank = 1\n")}, []string{
			at + "[mise.tools] is the old table - write each mise tool as [install.\"<key>\"] with via = \"mise\"",
			at + "[mise_env.dev.tools] is the old table - write each mise tool as [install_env.dev.\"<key>\"] with via = \"mise\"",
			at + "[kinds] is the old table - write [installers.<via>] with kind, rank and note",
		}},
		{"mac old tables", Macos, map[string]string{"a/tools.toml": macTool("[mise.bootstrap.packages]\nx = \"latest\"\n[mise.bootstrap.brew.taps]\nt = \"u\"\n")}, []string{
			mac + "[mise.bootstrap.packages] is the old table - write each package as [install.\"<key>\"] with its via",
			mac + "[mise.bootstrap.brew] is the old table - the key of an [install.\"<key>\"] entry names its tap",
		}},
		{"mac install_env", Macos, map[string]string{"a/tools.toml": macTool("[install_env.dev.x]\nvia = \"mise\"\n")},
			[]string{mac + "install_env is for repo tools only - the Mac side has no environments; write [install.\"<key>\"]"}},
		{"mac envs", Macos, map[string]string{"a/tools.toml": macTool("[install.x]\nvia = \"mise\"\nenvs = [ \"dev\" ]\nrequires_found = [ \"f\" ]\n")}, []string{
			mac + "[install.\"x\"] envs is for repo tools only - the Mac side has no environments",
			mac + "[install.\"x\"] requires_found is for repo tools only",
		}},
		{"mac envs of another via", Macos, map[string]string{"a/tools.toml": macTool("depends = [ \"b\" ]\n[install.x]\nvia = \"p\"\n"), "b/tools.toml": macTool("[installers.p]\nkind = \"k\"\nrank = 1\n")}, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, got := openSide(t, c.side, c.tree)
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("messages:\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(c.want, "\n"))
			}
		})
	}
}

// TestInstallCollision: two tools with the same key and the same via stop
// the check (D33) on each side; the same key with two vias is two entries
// (D47).
func TestInstallCollision(t *testing.T) {
	cases := []struct {
		name string
		side Side
		tree map[string]string
		want []string
	}{
		{"repo", Repo, map[string]string{
			"a/tools.toml": envTool(`[ "dev" ]`, "[install.x]\nvia = \"mise\"\n"),
			"b/tools.toml": envTool(`[ "dev" ]`, "[install.x]\nvia = \"mise\"\n"),
		}, []string{"[install.\"x\"] with via = \"mise\" is defined in repo/tools/a and in repo/tools/b - keep one"}},
		{"repo install_env", Repo, map[string]string{
			"a/tools.toml": envTool(`[ "dev" ]`, "[install_env.dev.x]\nvia = \"mise\"\n"),
			"b/tools.toml": envTool(`[ "dev" ]`, "[install_env.dev.x]\nvia = \"mise\"\n"),
		}, []string{"[install_env.dev.\"x\"] with via = \"mise\" is defined in repo/tools/a and in repo/tools/b - keep one"}},
		{"repo other env", Repo, map[string]string{
			"a/tools.toml": envTool(`[ "dev" ]`, "[install_env.dev.x]\nvia = \"mise\"\n"),
			"b/tools.toml": envTool(`[ "dev" ]`, "[install_env.ci.x]\nvia = \"mise\"\n"),
		}, nil},
		{"mac", Macos, map[string]string{
			"a/tools.toml": macTool("depends = [ \"c\" ]\n[install.x]\nvia = \"p\"\n"),
			"b/tools.toml": macTool("depends = [ \"c\" ]\n[install.x]\nvia = \"p\"\n"),
			"c/tools.toml": macTool("[installers.p]\nkind = \"k\"\nrank = 1\n[installers.q]\nkind = \"k\"\nrank = 1\n"),
		}, []string{"[install.\"x\"] with via = \"p\" is defined in macos/tools/a and in macos/tools/b - keep one"}},
		{"mac two vias", Macos, map[string]string{
			"a/tools.toml": macTool("depends = [ \"c\" ]\n[install.x]\nvia = \"p\"\n"),
			"b/tools.toml": macTool("depends = [ \"c\" ]\n[install.x]\nvia = \"q\"\n[install.y]\nvia = \"mise\"\n"),
			"c/tools.toml": macTool("[installers.p]\nkind = \"k\"\nrank = 1\n[installers.q]\nkind = \"k\"\nrank = 1\n"),
		}, nil},
		{"mac template keys", Macos, map[string]string{
			"a/tools.toml": macTool("[install.\"<% .config.x %>\"]\nvia = \"mise\"\n"),
			"b/tools.toml": macTool("[install.\"<% .config.x %>\"]\nvia = \"mise\"\n"),
		}, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, got := openSide(t, c.side, c.tree)
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("messages:\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(c.want, "\n"))
			}
		})
	}
}

// TestInstallVia: a literal via must be declared by a tool in the closure of
// the depends of the tool, or by a required member of the pack base (D6).
func TestInstallVia(t *testing.T) {
	const at = "macos/tools/a/tools.toml: "
	cases := []struct {
		name  string
		packs string
		tree  map[string]string
		want  []string
	}{
		{"undeclared", "", map[string]string{
			"a/tools.toml": macTool("[install.x]\nvia = \"p\"\n"),
		}, []string{at + "[install.\"x\"] has via = \"p\", but no tool in its depends or in the required members of the pack base declares [installers.p] - add the tool that declares it to depends"}},
		{"a tool that is not a dependency", "", map[string]string{
			"a/tools.toml": macTool("[install.x]\nvia = \"p\"\n"),
			"b/tools.toml": macTool("[installers.p]\nkind = \"k\"\nrank = 1\n"),
		}, []string{at + "[install.\"x\"] has via = \"p\", but no tool in its depends or in the required members of the pack base declares [installers.p] - add the tool that declares it to depends"}},
		{"the tool itself", "", map[string]string{
			"a/tools.toml": macTool("[install.x]\nvia = \"p\"\n[installers.p]\nkind = \"k\"\nrank = 1\n"),
		}, nil},
		{"a depends of a depends", "", map[string]string{
			"a/tools.toml": macTool("depends = [ \"b\" ]\n[install.x]\nvia = \"p\"\n"),
			"b/tools.toml": macTool("depends = [ \"c\" ]\n"),
			"c/tools.toml": macTool("[installers.p]\nkind = \"k\"\nrank = 1\n"),
		}, nil},
		{"a required member of base", "[pack.base]\nb = { required = true }\n", map[string]string{
			"a/tools.toml": macTool("[install.x]\nvia = \"p\"\n"),
			"b/tools.toml": macTool("[installers.p]\nkind = \"k\"\nrank = 1\n"),
		}, nil},
		{"a member of base that is not required", "[pack.base]\nb = {}\n", map[string]string{
			"a/tools.toml": macTool("[install.x]\nvia = \"p\"\n"),
			"b/tools.toml": macTool("[installers.p]\nkind = \"k\"\nrank = 1\n"),
		}, []string{at + "[install.\"x\"] has via = \"p\", but no tool in its depends or in the required members of the pack base declares [installers.p] - add the tool that declares it to depends"}},
		{"a template via", "", map[string]string{
			"a/tools.toml": macTool("[install.x]\nvia = \"<% .config.v %>\"\n"),
		}, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			all := map[string]string{"macos/categories.toml": catFile}
			if c.packs != "" {
				all["macos/packs.toml"] = c.packs
			}
			for p, body := range c.tree {
				all["macos/tools/"+p] = body
			}
			write(t, root, all)
			_, err := Source{Root: root, Side: Macos}.Open()
			if got := msgs(err); !reflect.DeepEqual(got, c.want) {
				t.Errorf("messages:\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(c.want, "\n"))
			}
		})
	}
}

// TestMigrations: a tool folder can hold migrations/<N>.py,
// migrations/remove.py and names that start with _ or . (library files,
// __pycache__/, D51); the highest step is the version of the tool (D30).
func TestMigrations(t *testing.T) {
	const at = "repo/tools/a/tools.toml: "
	cases := []struct {
		name string
		tree map[string]string
		want []string
	}{
		{"no version key", map[string]string{"a/tools.toml": envTool(`[ "dev" ]`, ""), "a/migrations/remove.py": "#\n"}, nil},
		{"the version", map[string]string{"a/tools.toml": envTool(`[ "dev" ]`, "version = 3\n"), "a/migrations/2.py": "#\n", "a/migrations/3.py": "#\n"}, nil},
		{"a step above", map[string]string{"a/tools.toml": envTool(`[ "dev" ]`, "version = 2\n"), "a/migrations/3.py": "#\n"},
			[]string{at + "the highest migration is migrations/3.py, but the version of the tool is 2 - write version = 3"}},
		{"a step and no key", map[string]string{"a/tools.toml": envTool(`[ "dev" ]`, ""), "a/migrations/2.py": "#\n"},
			[]string{at + "the highest migration is migrations/2.py, but the version of the tool is 1 - write version = 2"}},
		{"a library file", map[string]string{"a/tools.toml": envTool(`[ "dev" ]`, "version = 2\n"), "a/migrations/2.py": "#\n", "a/migrations/_lib.py": "#\n"}, nil},
		{"the cache of Python", map[string]string{"a/tools.toml": envTool(`[ "dev" ]`, "version = 2\n"), "a/migrations/2.py": "#\n", "a/migrations/__pycache__/_lib.cpython-313.pyc": "x"}, nil},
		{"a dot name", map[string]string{"a/tools.toml": envTool(`[ "dev" ]`, "version = 2\n"), "a/migrations/2.py": "#\n", "a/migrations/.DS_Store": "x"}, nil},
		{"a library file is not a step", map[string]string{"a/tools.toml": envTool(`[ "dev" ]`, ""), "a/migrations/_9.py": "#\n"}, nil},
		{"bad names", map[string]string{"a/tools.toml": envTool(`[ "dev" ]`, ""), "a/migrations/1.py": "#\n", "a/migrations/02.py": "#\n", "a/migrations/lib.py": "#\n"}, []string{
			at + "migrations/02.py is not a migration of a tool - the migrations are migrations/<N>.py, with an integer N of 2 or more, and migrations/remove.py; a library file starts with _",
			at + "migrations/1.py is not a migration of a tool - the migrations are migrations/<N>.py, with an integer N of 2 or more, and migrations/remove.py; a library file starts with _",
			at + "migrations/lib.py is not a migration of a tool - the migrations are migrations/<N>.py, with an integer N of 2 or more, and migrations/remove.py; a library file starts with _",
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, got := openSide(t, Repo, c.tree)
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("messages:\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(c.want, "\n"))
			}
		})
	}
}
