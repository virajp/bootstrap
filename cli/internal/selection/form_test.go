package selection

import (
	"strings"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/source"
)

// The cases of the tool folder form and of `required` in the packs file. Each
// case holds its own expected output.

type formCase struct {
	name string
	side source.Side
	over tree
	want string
}

// valueTool is a tool with value keys that a pack can set.
const valueTool = "[defaults]\nskills = [ \"x\" ]\nkind = \"\"\nflag = true\ncount = 1\n" +
	"[choices]\nskills = [ \"x\", \"y\" ]\nkind = [ \"\", \"k\" ]\n[questions.who]\nquestion = \"Who?\"\n"

var formCases = []formCase{
	{name: "repo-pack-entry-keys", side: source.Repo,
		over: tree{"repo/packs.toml": "[pack.base]\na = { required = true, env = 1 }\n"},
		want: "rc=2\n--- stderr\nrepo-sync: repo/packs.toml: [pack.base] a has the entry key 'env' - a member is {}, or { required = true } in pack base\n--- stdout\n"},
	{name: "repo-pack-default-key", side: source.Repo,
		over: tree{"repo/packs.toml": "[pack.base]\na = { default = true }\n"},
		want: "rc=2\n--- stderr\nrepo-sync: repo/packs.toml: [pack.base] a has the entry key 'default', the old form - each member is a default: write a = {}\n--- stdout\n"},
	{name: "repo-pack-description", side: source.Repo,
		over: tree{"repo/packs.toml": "[pack.base]\ndescription = \"The base.\"\na = { required = true }\n"},
		want: "rc=0\n--- stderr\n--- stdout\ntools: a\nsel:\na - default\ndeps:\nvalues:\n{\"a\":{}}\n"},
	{name: "repo-pack-description-type", side: source.Repo,
		over: tree{"repo/packs.toml": "[pack.base]\ndescription = 1\na = { required = true }\n"},
		want: "rc=2\n--- stderr\nrepo-sync: repo/packs.toml: [pack.base] description must be a string\n--- stdout\n"},
	{name: "repo-pack-string-member", side: source.Repo,
		over: tree{"repo/packs.toml": "[pack.base]\ndescription = \"The base.\"\na = \"x\"\n"},
		want: "rc=2\n--- stderr\nrepo-sync: repo/packs.toml: [pack.base] a must be a table, {} or { required = true }\n--- stdout\n"},
	{name: "repo-required-ok", side: source.Repo,
		over: tree{"repo/packs.toml": "[pack.base]\na = { required = true }\nb = {}\n"},
		want: "rc=0\n--- stderr\n--- stdout\ntools: a\nsel:\na - default\ndeps:\nvalues:\n{\"a\":{}}\n"},
	{name: "repo-required-not-base", side: source.Repo,
		over: tree{"repo/packs.toml": "[pack.base]\na = { required = true }\n[pack.p]\nb = { required = true }\n"},
		want: "rc=2\n--- stderr\nrepo-sync: repo/packs.toml: [pack.p] b: required = true is only for a tool of pack base\n--- stdout\n"},
	{name: "repo-no-base-ok", side: source.Repo,
		over: tree{"repo/packs.toml": "[pack.p]\na = {}\n"},
		want: "rc=0\n--- stderr\n--- stdout\ntools:\nsel:\ndeps:\nvalues:\n{}\n"},
	{name: "repo-required-no-base", side: source.Repo,
		over: tree{"repo/packs.toml": "[pack.p]\na = { required = true }\n"},
		want: "rc=2\n--- stderr\nrepo-sync: repo/packs.toml: [pack.p] a: required = true is only for a tool of pack base\n--- stdout\n"},
	{name: "repo-required-type", side: source.Repo,
		over: tree{"repo/packs.toml": "[pack.base]\na = { required = 1 }\n"},
		want: "rc=2\n--- stderr\nrepo-sync: repo/packs.toml: [pack.base] a: required must be true or false, not int64\n--- stdout\n"},
	{name: "repo-entries-ok", side: source.Repo,
		over: tree{
			"repo/tools/a/tools.toml": rt("tasks_root = \".config/mise/tasks\"\nparent = \"b\"\n[files.\"x.json\"]\nsource = \"x.json.merge.toml\"\nmode = \"merge\"\n" +
				"[files.\"y.txt\"]\nsource = \"y.txt.tmpl\"\nmode = \"seed\"\nrender = true\nrequires = [ \"go.mod\" ]\nrequires_found = [ \"pubspec.yaml\" ]\n" +
				"[files.\".config/d\"]\nsource = \"d\"\n" +
				"[tasks.\"code/lint/10-a\"]\nsource = \"code-lint-a.tmpl\"\nmode = \"template\"\nrequires_found = [ \"go.mod\" ]\n" +
				"[tasks.\"_scripts/lib\"]\nsource = \"lib\"\nlibrary = true\n"),
			"repo/tools/a/files/x.json.merge.toml": "",
			"repo/tools/a/files/y.txt.tmpl":        "y",
			"repo/tools/a/files/d/one":             "1",
			"repo/tools/a/tasks/code-lint-a.tmpl":  "a",
			"repo/tools/a/tasks/lib":               "l",
			"repo/tools/b/tools.toml":              rt(""),
			"repo/tools/c/tools.toml":              rt(""),
			"repo/tools/d/tools.toml":              rt(""),
			"repo/tools/a/files/d/sub/.hidden.txt": "h",
		},
		want: "rc=0\n--- stderr\n--- stdout\ntools: a\nsel:\na - default\ndeps:\nvalues:\n{\"a\":{}}\n"},
	{name: "repo-entries-bad", side: source.Repo,
		over: tree{
			"repo/tools/a/tools.toml": rt("tasks_root = \".config/mise/tasks\"\nparent = \"a\"\n[files.\"x.txt\"]\nmode = \"copy\"\nformat = \"ini\"\nzzz = 1\n" +
				"[files.\"y.txt\"]\nsource = \"y.txt\"\nmode = \"merge\"\n" +
				"[files.\"../z\"]\nsource = \"../z\"\nrequires = [ \"/abs\" ]\nrequires_found = [ \"a/b\" ]\n" +
				"[files.\"w.txt\"]\nsource = \"w.txt\"\nmode = \"template\"\nrender = true\n" +
				"[files.\"v.txt\"]\nsource = \"nope\"\n" +
				"[tasks.\"run/x\"]\nsource = \"run-x\"\nmode = \"seed\"\nlibrary = true\n" +
				"[tasks.\"_scripts/y\"]\nsource = \"y\"\n"),
			"repo/tools/a/files/y.txt": "y",
			"repo/tools/a/files/w.txt": "w",
			"repo/tools/a/files/u.txt": "u",
			"repo/tools/a/tasks/run-x": "r",
			"repo/tools/a/tasks/y":     "y",
			"repo/tools/a/old.txt":     "o",
		},
		want: "rc=2\n--- stderr\n" +
			"repo-sync: repo/tools/a/tools.toml: [files.\"../z\"] must be a path relative to the target root, with no .. part\n" +
			"repo-sync: repo/tools/a/tools.toml: [files.\"../z\"] needs source, a path below files/ with no .. part\n" +
			"repo-sync: repo/tools/a/tools.toml: [files.\"../z\"] requires: '/abs' must be a path relative to the repository root, with no .. part\n" +
			"repo-sync: repo/tools/a/tools.toml: [files.\"../z\"] requires_found: 'a/b' must be a file name, with no /\n" +
			"repo-sync: repo/tools/a/tools.toml: [files.\"v.txt\"] source: files/nope is not there\n" +
			"repo-sync: repo/tools/a/tools.toml: [files.\"w.txt\"] render works only with mode = \"seed\" - a template has mode = \"template\"\n" +
			"repo-sync: repo/tools/a/tools.toml: [files.\"x.txt\"] zzz is not a key of a files entry - the keys are source, mode, render, format, requires, requires_found, when, perm, dir_perm\n" +
			"repo-sync: repo/tools/a/tools.toml: [files.\"x.txt\"] needs source, a path below files/ with no .. part\n" +
			"repo-sync: repo/tools/a/tools.toml: [files.\"x.txt\"] format must be \"text\", \"json\", \"jsonc\", \"yaml\" or \"toml\"\n" +
			"repo-sync: repo/tools/a/tools.toml: [files.\"y.txt\"] the source of a shared file is a merge spec <name>.merge.toml\n" +
			"repo-sync: repo/tools/a/tools.toml: [tasks.\"run/x\"] mode must be \"copy\" or \"template\"\n" +
			"repo-sync: repo/tools/a/tools.toml: files/u.txt has no entry - write a [files.\"<path>\"] table with source = \"u.txt\"\n" +
			"repo-sync: repo/tools/a/tools.toml: old.txt is not below files/ or tasks/ - move it, and write an entry for it (the old form of a tool folder is gone)\n" +
			"repo-sync: repo/tools/a/tools.toml: parent must be the name of another tool of repo/tools\n" +
			"--- stdout\n"},
	{name: "repo-mise-depends", side: source.Repo,
		over: tree{"repo/tools/a/tools.toml": rt("[install.ta]\nvia = \"mise\"\nversion = \"1\"\ndepends = [ \"tb\" ]\n[install_env.ci.tc]\nvia = \"mise\"\ndepends = [ \"ta\" ]\n")},
		want: "rc=2\n--- stderr\n" +
			"repo-sync: repo/tools/a/tools.toml: depends of [install.\"ta\"] - the sync computes it from depends and parent of the tool; remove it\n" +
			"repo-sync: repo/tools/a/tools.toml: depends of [install_env.ci.\"tc\"] - the sync computes it from depends and parent of the tool; remove it\n" +
			"--- stdout\n"},
	{name: "repo-new-keys-ok", side: source.Repo,
		over: tree{
			"repo/tools/a/tools.toml": rt("tasks_root = \".config/mise/tasks\"\n[files.\"x.txt\"]\nsource = \"x.txt\"\nwhen = \"!a.flag\"\nperm = \"600\"\ndir_perm = \"0700\"\n" +
				"[tasks.\"run/x\"]\nsource = \"run-x\"\nwhen = \"b.pair.on\"\n"),
			"repo/tools/a/files/x.txt":    "x",
			"repo/tools/a/tasks/run-x":    "r",
			"repo/tools/a/scripts/derive": "d",
			"repo/tools/a/scripts/check":  "c",
			"repo/tools/a/scripts/after":  "a",
		},
		want: "rc=0\n--- stderr\n--- stdout\ntools: a\nsel:\na - default\ndeps:\nvalues:\n{\"a\":{}}\n"},
	{name: "repo-new-keys-bad", side: source.Repo,
		over: tree{
			"repo/tools/a/tools.toml": rt("[files.\"x.txt\"]\nsource = \"x.txt\"\nwhen = \"a..b\"\nperm = \"800\"\ndir_perm = 700\n" +
				"[tasks.\"run/x\"]\nsource = \"run-x\"\nwhen = true\nperm = \"644\"\n"),
			"repo/tools/a/files/x.txt":   "x",
			"repo/tools/a/tasks/run-x":   "r",
			"repo/tools/a/scripts/build": "d",
		},
		want: "rc=2\n--- stderr\n" +
			"repo-sync: repo/tools/a/tools.toml: [files.\"x.txt\"] when must be a value path, for example \"git.branch_pair\", with an optional ! at the start\n" +
			"repo-sync: repo/tools/a/tools.toml: [files.\"x.txt\"] perm must be an octal mode string, for example \"700\"\n" +
			"repo-sync: repo/tools/a/tools.toml: [files.\"x.txt\"] dir_perm must be an octal mode string, for example \"700\"\n" +
			"repo-sync: repo/tools/a/tools.toml: [tasks.\"run/x\"] perm is not a key of a tasks entry - the keys are source, mode, requires, requires_found, library, when, replaces, each, dispatches\n" +
			"repo-sync: repo/tools/a/tools.toml: [tasks.\"run/x\"] when must be a value path, for example \"git.branch_pair\", with an optional ! at the start\n" +
			"repo-sync: repo/tools/a/tools.toml: scripts/build is not a script of a tool - the scripts are scripts/derive, scripts/check, scripts/after, scripts/detect, scripts/migrate-<tool>, scripts/default-<feature> and scripts/question-<name>\n" +
			"--- stdout\n"},
	{name: "repo-pack-values-ok", side: source.Repo,
		over: tree{"repo/packs.toml": "[pack.base]\na = { required = true }\n[pack.p]\nlabels = { axis = \"web\" }\nb = { skills = [ \"y\" ], kind = \"k\", flag = false, count = 2, who = \"me\" }\n", "repo/tools/b/tools.toml": rt(valueTool)},
		want: "rc=0\n--- stderr\n--- stdout\ntools: a\nsel:\na - default\ndeps:\nvalues:\n{\"a\":{}}\n"},
	{name: "repo-pack-labels-table", side: source.Repo,
		over: tree{"repo/packs.toml": "[pack.base]\na = { required = true }\n[pack.p]\nlabels.x = {}\nb = {}\n[pack.p.labels.more]\ny = [ 1 ]\n", "repo/tools/b/tools.toml": rt(valueTool)},
		want: "rc=0\n--- stderr\n--- stdout\ntools: a\nsel:\na - default\ndeps:\nvalues:\n{\"a\":{}}\n"},
	{name: "repo-pack-labels-type", side: source.Repo,
		over: tree{"repo/packs.toml": "[pack.base]\na = { required = true }\n[pack.p]\nlabels = \"web\"\nb = {}\n", "repo/tools/b/tools.toml": rt(valueTool)},
		want: "rc=2\n--- stderr\nrepo-sync: repo/packs.toml: [pack.p] labels must be a table\n--- stdout\n"},
	{name: "repo-pack-value-env", side: source.Repo,
		over: tree{"repo/packs.toml": "[pack.base]\na = { required = true }\n[pack.p]\nb = { env = [ \"dev\" ] }\n", "repo/tools/b/tools.toml": rt(valueTool)},
		want: "rc=2\n--- stderr\nrepo-sync: repo/packs.toml: [pack.p] b: env is not a value that a pack can give\n--- stdout\n"},
	{name: "repo-pack-value-files", side: source.Repo,
		over: tree{"repo/packs.toml": "[pack.base]\na = { required = true }\n[pack.p]\nb = { files = {} }\n", "repo/tools/b/tools.toml": rt(valueTool)},
		want: "rc=2\n--- stderr\nrepo-sync: repo/packs.toml: [pack.p] b: files is not a value that a pack can give\n--- stdout\n"},
	{name: "repo-pack-value-projects", side: source.Repo,
		over: tree{"repo/packs.toml": "[pack.base]\na = { required = true }\n[pack.p]\nb = { projects = [ \"x\" ] }\n", "repo/tools/b/tools.toml": rt(valueTool)},
		want: "rc=2\n--- stderr\nrepo-sync: repo/packs.toml: [pack.p] b: projects is not a value that a pack can give\n--- stdout\n"},
	{name: "repo-pack-value-nested-pack", side: source.Repo,
		over: tree{"repo/packs.toml": "[pack.base]\na = { required = true }\n[pack.p]\n\"pack:q\" = { skills = [ \"x\" ] }\n[pack.q]\nb = {}\n", "repo/tools/b/tools.toml": rt(valueTool)},
		want: "rc=2\n--- stderr\nrepo-sync: repo/packs.toml: [pack.p] pack:q has the entry key 'skills' - a member is {}, or { required = true } in pack base\n--- stdout\n"},
	{name: "repo-pack-value-float", side: source.Repo,
		over: tree{"repo/packs.toml": "[pack.base]\na = { required = true }\n[pack.p]\nb = { count = 1.5 }\n", "repo/tools/b/tools.toml": rt(valueTool)},
		want: "rc=2\n--- stderr\nrepo-sync: repo/packs.toml: [pack.p] b: count must be a string, a boolean, an integer or a list of strings\n--- stdout\n"},
	{name: "repo-pack-value-list-item", side: source.Repo,
		over: tree{"repo/packs.toml": "[pack.base]\na = { required = true }\n[pack.p]\nb = { skills = [ 1 ] }\n", "repo/tools/b/tools.toml": rt(valueTool)},
		want: "rc=2\n--- stderr\nrepo-sync: repo/packs.toml: [pack.p] b: skills must be a string, a boolean, an integer or a list of strings\n--- stdout\n"},
	{name: "repo-pack-value-unknown", side: source.Repo,
		over: tree{"repo/packs.toml": "[pack.base]\na = { required = true }\n[pack.p]\nb = { nope = \"x\" }\n", "repo/tools/b/tools.toml": rt(valueTool)},
		want: "rc=2\n--- stderr\nrepo-sync: repo/packs.toml: [pack.p] b: nope is not a value key of the tool b - its value keys are its questions and defaults\n--- stdout\n"},
	{name: "repo-pack-value-choice", side: source.Repo,
		over: tree{"repo/packs.toml": "[pack.base]\na = { required = true }\n[pack.p]\nb = { kind = \"z\" }\n", "repo/tools/b/tools.toml": rt(valueTool)},
		want: "rc=2\n--- stderr\nrepo-sync: repo/packs.toml: [pack.p] b: kind has \"z\", not one of its choices - the choices are \"\" and \"k\"\n--- stdout\n"},
	{name: "repo-pack-value-choice-item", side: source.Repo,
		over: tree{"repo/packs.toml": "[pack.base]\na = { required = true }\n[pack.p]\nb = { skills = [ \"x\", \"z\" ] }\n", "repo/tools/b/tools.toml": rt(valueTool)},
		want: "rc=2\n--- stderr\nrepo-sync: repo/packs.toml: [pack.p] b: skills has \"z\", not one of its choices - the choices are \"x\" and \"y\"\n--- stdout\n"},
	{name: "repo-pack-value-kind", side: source.Repo,
		over: tree{"repo/packs.toml": "[pack.base]\na = { required = true }\n[pack.p]\nb = { skills = \"x\" }\n", "repo/tools/b/tools.toml": rt(valueTool)},
		want: "rc=2\n--- stderr\nrepo-sync: repo/packs.toml: [pack.p] b: skills is a string, but it is a list in [defaults] of the tool\n--- stdout\n"},
	{name: "repo-pack-value-question", side: source.Repo,
		over: tree{"repo/packs.toml": "[pack.base]\na = { required = true }\n[pack.p]\nb = { who = true }\n", "repo/tools/b/tools.toml": rt(valueTool)},
		want: "rc=2\n--- stderr\nrepo-sync: repo/packs.toml: [pack.p] b: who must be a string - the tool has no default for it\n--- stdout\n"},
	{name: "macos-pack-values", side: source.Macos,
		over: tree{"macos/packs.toml": "[pack.p]\nm1 = { nope = \"x\" }\n"},
		want: "rc=2\n--- stderr\nbootstrap: macos/packs.toml: [pack.p] m1: nope is not a value key of the tool m1 - its value keys are its questions and defaults\n--- stdout\n"},
	{name: "macos-pack-value-dotted-key", side: source.Macos,
		over: tree{"macos/packs.toml": "[pack.p]\nm1 = { \"defaults.f.x\" = \"zzz\" }\n",
			"macos/tools/m1/tools.toml": "[defaults.defaults.f]\nx = \"\"\n[choices]\n\"defaults.f.x\" = { from = \"f.x\" }\n"},
		want: "rc=2\n--- stderr\nbootstrap: macos/packs.toml: [pack.p] m1: defaults.f.x is not a value key of the tool m1 - its value keys are its questions and defaults\n--- stdout\n"},
	{name: "macos-no-macos-setup", side: source.Macos,
		over: tree{"macos/packs.toml": "[pack.base]\nm1 = { required = true }\n"},
		want: "rc=0\n--- stderr\n--- stdout\ntools: m1\ninit:\nkeep:\nm1\nvalues:\n{\"m1\":{}}\n"},
	{name: "macos-required-ok", side: source.Macos,
		over: tree{"macos/packs.toml": "[pack.base]\nmacos-setup = { required = true }\nm1 = { required = true }\nm2 = {}\n"},
		want: "rc=0\n--- stderr\n--- stdout\ntools: m1 macos-setup\ninit:\nkeep:\nmacos-setup\nm1\nvalues:\n{\"m1\":{},\"macos-setup\":{}}\n"},
	{name: "macos-required-not-base", side: source.Macos,
		over: tree{"macos/packs.toml": "[pack.base]\nm1 = { required = true }\n[pack.p]\nm2 = { required = true }\n"},
		want: "rc=2\n--- stderr\nbootstrap: macos/packs.toml: [pack.p] m2: required = true is only for a tool of pack base\n--- stdout\n"},
	{name: "macos-required-no-base", side: source.Macos,
		over: tree{"macos/packs.toml": "[pack.p]\nm1 = { required = true }\n"},
		want: "rc=2\n--- stderr\nbootstrap: macos/packs.toml: [pack.p] m1: required = true is only for a tool of pack base\n--- stdout\n"},
	{name: "macos-manifest-keys", side: source.Macos,
		over: tree{"macos/tools/m1/tools.toml": "description = 1\nparent = \"m2\"\nfoo = 1\n[tasks.\"x\"]\nsource = \"x\"\nrequires_found = [ \"a\" ]\n", "macos/tools/m1/tasks/x": "x"},
		want: "rc=2\n--- stderr\n" +
			"bootstrap: macos/tools/m1/tools.toml: description must be a string\n" +
			"bootstrap: macos/tools/m1/tools.toml: foo is not a key of tools.toml - the keys are description, summary, category, selectable, stage, depends, parent, runtime, tasks_root, version, [defaults], [choices], [questions], [contributes], [files], [tasks], [install], [installers], [mise], [runner] and [hints]\n" +
			"bootstrap: macos/tools/m1/tools.toml: [tasks.\"x\"] requires_found is for repo tools only\n" +
			"--- stdout\n"},
}

func TestFormCases(t *testing.T) {
	for _, c := range formCases {
		t.Run(c.name, func(t *testing.T) {
			base := repoBase
			if c.side == source.Macos {
				base = macosBase
			}
			clone := writeTree(t, base.with(withCatalog(c.over)))
			values, shown := "", "bootstrap"
			if c.side == source.Macos {
				// The Mac side reads <values>/macos.toml; this case has none.
				values, shown = t.TempDir(), "config/macos.toml"
			} else {
				values = repoFolder(t, repoValues)
			}
			got := pcase{name: c.name, side: c.side, clone: clone, values: values, shown: shown}.golang()
			if got != c.want {
				t.Errorf("%s:\n--- got\n%s\n--- want\n%s", c.name, got, c.want)
			}
		})
	}
}

// TestMissingTablesNoBase: with no pack base, no member is required, so no
// table is missing.
func TestMissingTablesNoBase(t *testing.T) {
	clone := writeTree(t, repoBase.with(withCatalog(tree{"repo/packs.toml": "[pack.p]\na = {}\n"})))
	idx, err := source.Source{Root: clone, Side: source.Repo}.Open()
	if err != nil {
		t.Fatal(err)
	}
	got, err := MissingTables(idx, BasePack, nil, false)
	if err != nil || len(got) != 0 {
		t.Errorf("MissingTables: %v %v, want none", got, err)
	}
}

func TestMissingTables(t *testing.T) {
	clone := writeTree(t, repoBase.with(withCatalog(tree{
		"repo/packs.toml": "[pack.base]\na = { required = true }\nb = { required = true }\nc = { required = true }\nd = { required = true }\n" +
			"\"pack:p\" = {}\n\n[pack.p]\ne = {}\n",
		"repo/tools/b/tools.toml": rt("selectable = false\n"),
		"repo/tools/c/tools.toml": rt("hosts = [ \"windows\", \"linux\" ]\n"),
		"repo/tools/d/tools.toml": "default_envs = [ \"dev\" ]\ndepends = []\nroot_only = true\n",
		"repo/tools/e/tools.toml": rt(""),
	})))
	idx, err := source.Source{Root: clone, Side: source.Repo}.Open()
	if err != nil {
		t.Fatal(err)
	}
	old := source.GOOS
	source.GOOS = "darwin"
	defer func() { source.GOOS = old }()
	for _, c := range []struct {
		named map[string]bool
		sub   bool
		want  string
	}{
		{nil, false, "a d"},
		{map[string]bool{"a": true}, false, "d"},
		{nil, true, "a"},
	} {
		got, err := MissingTables(idx, BasePack, c.named, c.sub)
		if err != nil || strings.Join(got, " ") != c.want {
			t.Errorf("named %v sub %v: %v %v, want %s", c.named, c.sub, got, err, c.want)
		}
	}
}
