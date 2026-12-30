package source

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func write(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for p, c := range files {
		full := filepath.Join(root, p)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestEntries(t *testing.T) {
	root := t.TempDir()
	write(t, root, map[string]string{
		"macos/categories.toml": "[category.core]\ntitle = \"Core\"\n",
		"macos/tools/a/tools.toml": `summary = "A"
category = "core"
tasks_root = ".config/mise/tasks"
[files."x.txt"]
source = "x.txt"
[files.".config/y.json"]
source = "y.json.tmpl"
mode = "template"
[files.".config/d"]
source = "d"
[files."s.md"]
source = "s.md"
mode = "seed"
render = true
[tasks."_scripts/lib"]
source = "lib"
library = true
[tasks."run/it"]
source = "run-it"
`,
		"macos/tools/a/files/x.txt":       "x",
		"macos/tools/a/files/y.json.tmpl": "y",
		"macos/tools/a/files/d/one":       "1",
		"macos/tools/a/files/d/sub/two":   "2",
		"macos/tools/a/files/s.md":        "s",
		"macos/tools/a/tasks/lib":         "l",
		"macos/tools/a/tasks/run-it":      "r",
		"macos/tools/b/tools.toml": `summary = "B"
category = "core"
[files."x"]
source = "x"
mode = "copy"
render = true
[tasks."lib"]
source = "lib"
library = true
`,
		"macos/tools/b/files/x":     "x",
		"macos/tools/b/files/extra": "e",
		"macos/tools/b/tasks/lib":   "l",
		"macos/tools/b/old.txt":     "o",
	})
	x, err := Source{Root: root, Side: Macos}.Open()
	want := []File{
		{"files/d/one", ".config/d/one", false, nil, 0, 0, "", nil, false},
		{"files/d/sub/two", ".config/d/sub/two", false, nil, 0, 0, "", nil, false},
		{"tasks/lib", ".config/mise/tasks/_scripts/lib", false, nil, 0, 0, "", nil, false},
		{"tasks/run-it", ".config/mise/tasks/run/it", false, nil, 0, 0, "", nil, false},
		{"files/y.json.tmpl", ".config/y.json", true, nil, 0, 0, "", nil, false},
		{"files/s.md", "s.md", true, nil, 0, 0, "", nil, false},
		{"files/x.txt", "x.txt", false, nil, 0, 0, "", nil, false},
	}
	if g := x.Files("a"); !reflect.DeepEqual(g, want) {
		t.Errorf("files = %v, want %v", g, want)
	}
	var got []string
	for _, e := range Messages(err) {
		got = append(got, e.Msg)
	}
	wantMsgs := []string{
		`macos/tools/b/tools.toml: [files."x"] render works only with mode = "seed" - a template has mode = "template"`,
		`macos/tools/b/tools.toml: files/extra has no entry - write a [files."<path>"] table with source = "extra"`,
		`macos/tools/b/tools.toml: old.txt is not below files/ or tasks/ - move it, and write an entry for it (the old form of a tool folder is gone)`,
	}
	if !reflect.DeepEqual(got, wantMsgs) {
		t.Errorf("messages:\n%v\nwant\n%v", got, wantMsgs)
	}
}

func TestObjJSON(t *testing.T) {
	o, err := ReadTOML(writeFile(t, "b = 1\na = \"q\\\"\\\\\\n\\t\\u007f\\u00e9<>&\"\nc = [ 1, 2.5, true ]\n[t]\nz = 1\ny = 2\n"))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"a":"q\"\\\n\t\u007fé<>&","b":1,"c":[1,2.5,true],"t":{"y":2,"z":1}}`
	if got := JSON(o); got != want {
		t.Errorf("JSON = %s, want %s", got, want)
	}
}

func writeFile(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "f.toml")
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestEqual(t *testing.T) {
	a, _ := ReadTOML(writeFile(t, "x = 1\ny = [ 1, 2 ]\n"))
	b, _ := ReadTOML(writeFile(t, "y = [ 1, 2 ]\nx = 1.0\n"))
	if !Equal(a, b) {
		t.Error("objects with the same values and numbers 1 and 1.0 must be equal")
	}
	c, _ := ReadTOML(writeFile(t, "y = [ 2, 1 ]\nx = 1\n"))
	if Equal(a, c) {
		t.Error("lists with another order must differ")
	}
}

func TestNameOK(t *testing.T) {
	for name, want := range map[string]bool{"a": true, "a-b": true, "": false, "a/b": false, ".a": false, "a b": false, "a\tb": false} {
		if got := NameOK(name); got != want {
			t.Errorf("NameOK(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestRootKey(t *testing.T) {
	root := t.TempDir()
	tool := `summary = "A"
category = "core"
[files."home.txt"]
source = "x"
root = "home"
[files.".claude/skills/s/SKILL.md"]
source = "x"
root = "config-repo"
[files."bad.txt"]
source = "x"
root = "backup"
[files."dotfiles/x"]
source = "x"
root = "config-repo"
[files."DotFiles/x"]
source = "x"
root = "config-repo"
[files."a/.Git/x"]
source = "x"
root = "config-repo"
[files."./dotfiles/x"]
source = "x"
root = "config-repo"
[files.".//dotfiles/y"]
source = "x"
root = "config-repo"
[files."m.json"]
source = "m.merge.toml"
mode = "merge"
root = "config-repo"
[files."@config-repo/x"]
source = "x"
[files."@backup/x"]
source = "x"
[files."r.txt"]
source = "x"
root = "config-repo"
requires = [ "/abs" ]
`
	write(t, root, map[string]string{
		"macos/categories.toml":            "[category.core]\ntitle = \"Core\"\n",
		"macos/tools/a/tools.toml":         tool,
		"macos/tools/a/files/x":            "x",
		"macos/tools/a/files/m.merge.toml": "",
		"repo/categories.toml":             "[category.core]\ntitle = \"Core\"\n",
		"repo/tools/a/tools.toml":          repoTool("summary = \"A\"\ncategory = \"core\"\n[files.\"home.txt\"]\nsource = \"x\"\nroot = \"home\"\n"),
		"repo/tools/a/files/x":             "x",
	})
	x, err := Source{Root: root, Side: Macos}.Open()
	var got []string
	for _, f := range x.Files("a") {
		got = append(got, f.Target+" "+map[bool]string{true: "config-repo", false: "home"}[f.ConfigRepo])
	}
	if want := []string{".claude/skills/s/SKILL.md config-repo", "home.txt home"}; !reflect.DeepEqual(got, want) {
		t.Errorf("files = %v, want %v", got, want)
	}
	var msgs []string
	for _, e := range Messages(err) {
		msgs = append(msgs, e.Msg)
	}
	const at = "macos/tools/a/tools.toml: "
	wantMsgs := []string{
		at + `[files.".//dotfiles/y"] a target of root = "config-repo" needs a clean path, with no empty or . part`,
		at + `[files."./dotfiles/x"] a target of root = "config-repo" needs a clean path, with no empty or . part`,
		at + `[files."@backup/x"] must be a path relative to the target root, with no .. part`,
		at + `[files."@config-repo/x"] must be a path relative to the target root, with no .. part`,
		at + `[files."DotFiles/x"] a target of root = "config-repo" cannot be below dotfiles/ or a .git folder of the config repo`,
		at + `[files."a/.Git/x"] a target of root = "config-repo" cannot be below dotfiles/ or a .git folder of the config repo`,
		at + `[files."bad.txt"] root must be "home" or "config-repo"`,
		at + `[files."dotfiles/x"] a target of root = "config-repo" cannot be below dotfiles/ or a .git folder of the config repo`,
		at + `[files."m.json"] root = "config-repo" works only with mode = "copy", "template" or "seed"`,
		at + `[files."r.txt"] requires: '/abs' must be a path relative to the config repo, with no .. part`,
	}
	if !reflect.DeepEqual(msgs, wantMsgs) {
		t.Errorf("messages:\n%v\nwant\n%v", strings.Join(msgs, "\n"), strings.Join(wantMsgs, "\n"))
	}

	// On the repo side, root is an unknown key, with the list of the repo
	// keys.
	_, err = Source{Root: root, Side: Repo}.Open()
	msgs = nil
	for _, e := range Messages(err) {
		msgs = append(msgs, e.Msg)
	}
	want := `repo/tools/a/tools.toml: [files."home.txt"] root is not a key of a files entry - the keys are source, mode, render, format, requires, requires_found, when, perm, dir_perm`
	if !slices.Contains(msgs, want) {
		t.Errorf("repo messages = %v, want %s", msgs, want)
	}
}

// TestCoreBranchCandidates: core_branch_candidates is a repo key, a list of
// branch names with no empty name and no name twice, that one tool of the
// side declares; the index gives it in the order of the list.
func TestCoreBranchCandidates(t *testing.T) {
	x, got := openSide(t, Repo, map[string]string{"a/tools.toml": lspTool("core_branch_candidates = [ \"trunk\", \"next\" ]\n")})
	if got != nil {
		t.Fatalf("messages: %v", got)
	}
	if c := x.CoreBranchCandidates(); !reflect.DeepEqual(c, []string{"trunk", "next"}) || x.CandidatesOwner != "a" {
		t.Errorf("candidates = %v %q", c, x.CandidatesOwner)
	}
	x, _ = openSide(t, Repo, map[string]string{"a/tools.toml": lspTool("")})
	if c := x.CoreBranchCandidates(); c != nil {
		t.Errorf("candidates with no key = %v", c)
	}
	const at = "repo/tools/a/tools.toml: "
	const listMsg = "core_branch_candidates must be a non-empty list of branch names"
	cases := []struct {
		name  string
		side  Side
		files map[string]string
		want  []string
	}{
		{"empty list", Repo, map[string]string{"a/tools.toml": lspTool("core_branch_candidates = []\n")}, []string{at + listMsg}},
		{"not a list", Repo, map[string]string{"a/tools.toml": lspTool("core_branch_candidates = \"trunk\"\n")}, []string{at + listMsg}},
		{"not strings", Repo, map[string]string{"a/tools.toml": lspTool("core_branch_candidates = [ 1 ]\n")}, []string{at + listMsg}},
		{"empty name", Repo, map[string]string{"a/tools.toml": lspTool("core_branch_candidates = [ \"trunk\", \"\" ]\n")}, []string{at + "core_branch_candidates has an empty name - each item is a branch name"}},
		{"twice", Repo, map[string]string{"a/tools.toml": lspTool("core_branch_candidates = [ \"trunk\", \"trunk\" ]\n")}, []string{at + "core_branch_candidates has 'trunk' twice"}},
		{"second tool", Repo, map[string]string{
			"a/tools.toml": lspTool("core_branch_candidates = [ \"trunk\" ]\n"),
			"b/tools.toml": lspTool("core_branch_candidates = [ \"next\" ]\n"),
		}, []string{"core_branch_candidates is declared in repo/tools/a and in repo/tools/b - keep one"}},
		{"mac side", Macos, map[string]string{"a/tools.toml": macTool("core_branch_candidates = [ \"trunk\" ]\n")}, []string{"macos/tools/a/tools.toml: core_branch_candidates is for repo tools only"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, got := openSide(t, c.side, c.files)
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("messages:\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(c.want, "\n"))
			}
		})
	}
}
