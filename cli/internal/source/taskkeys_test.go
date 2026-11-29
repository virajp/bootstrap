package source

import (
	"reflect"
	"strings"
	"testing"
)

const catFile = "[category.core]\ntitle = \"Core\"\n"

// macTool is a Mac tool with the keys that the checks need, then <rest>.
func macTool(rest string) string {
	return "summary = \"T\"\ncategory = \"core\"\n" + rest
}

func msgs(err error) []string {
	var out []string
	for _, e := range Messages(err) {
		out = append(out, e.Msg)
	}
	return out
}

func TestTaskKeysRead(t *testing.T) {
	root := t.TempDir()
	write(t, root, map[string]string{
		"repo/categories.toml": catFile,
		"repo/tools/a/tools.toml": lspTool(`ports = [ "code:lint", "git:merge:<branch>", "b:c" ]
tasks_root = "x/tasks"
part_pattern = "^[0-9][0-9]-."
[hints]
next = "run next"
[tasks."code/lint/_default"]
source = "lint"
dispatches = [ "code/lint" ]
[tasks."setup/_default"]
source = "setup"
dispatches = [ "setup/deps", "setup/secrets" ]
[tasks."run/lib"]
source = "lib"
library = true
[tasks."_scripts/plain"]
source = "plain"
`),
		"repo/tools/a/tasks/lint":  "l",
		"repo/tools/a/tasks/setup": "s",
		"repo/tools/a/tasks/lib":   "l",
		"repo/tools/a/tasks/plain": "p",
		"repo/tools/b/tools.toml": lspTool(`ports = [ "a:b" ]
[tasks."code/lint/_default"]
source = "lint"
dispatches = [ "code/lint", "test" ]
`),
		"repo/tools/b/tasks/lint": "l",
		"repo/tools/c/tools.toml": lspTool("[hints]\n"),
	})
	x, err := Source{Root: root, Side: Repo}.Open()
	if err != nil {
		t.Fatalf("open: %v", msgs(err))
	}
	ports, declared := x.Ports()
	if want := []string{"a:b", "b:c", "code:lint", "git:merge:<branch>"}; !declared || !reflect.DeepEqual(ports, want) {
		t.Errorf("ports = %v %v, want %v", ports, declared, want)
	}
	if r, ok := x.TasksRoot(); r != "x/tasks" || !ok || x.TasksRootOwner != "a" {
		t.Errorf("tasks root = %q %v %q", r, ok, x.TasksRootOwner)
	}
	if re, tool := x.PartRule(); re == nil || tool != "a" || !re.MatchString("10-a") || re.MatchString("10-") {
		t.Errorf("part rule = %v %q", re, tool)
	}
	if h, ok := x.Hint("next"); h != "run next" || !ok || x.HintOwner["next"] != "a" {
		t.Errorf("hint = %q %v", h, ok)
	}
	if g, want := x.DispatchGroups(), []string{"code/lint", "setup/deps", "setup/secrets", "test"}; !reflect.DeepEqual(g, want) {
		t.Errorf("groups = %v, want %v", g, want)
	}
	if g, want := x.DispatchGroupsOf([]string{"b"}), []string{"code/lint", "test"}; !reflect.DeepEqual(g, want) {
		t.Errorf("groups of b = %v, want %v", g, want)
	}
	if d, want := x.Dispatch["code/lint"], []Dispatcher{{"a", "x/tasks/code/lint/_default"}, {"b", "x/tasks/code/lint/_default"}}; !reflect.DeepEqual(d, want) {
		t.Errorf("dispatchers = %v, want %v", d, want)
	}
	var targets []string
	for _, tool := range []string{"a", "b"} {
		for _, f := range x.Files(tool) {
			targets = append(targets, f.Target)
		}
	}
	want := []string{"x/tasks/_scripts/plain", "x/tasks/code/lint/_default", "x/tasks/run/lib", "x/tasks/setup/_default", "x/tasks/code/lint/_default"}
	if !reflect.DeepEqual(targets, want) {
		t.Errorf("targets = %v, want %v", targets, want)
	}
}

// TestTaskKeysNone: a catalog with no task key declares no port, no tasks
// root, no part rule, no hint and no group (D16).
func TestTaskKeysNone(t *testing.T) {
	root := t.TempDir()
	write(t, root, map[string]string{
		"repo/categories.toml":    catFile,
		"repo/tools/a/tools.toml": lspTool(""),
	})
	x, err := Source{Root: root, Side: Repo}.Open()
	if err != nil {
		t.Fatalf("open: %v", msgs(err))
	}
	if p, ok := x.Ports(); p != nil || ok {
		t.Errorf("ports = %v %v", p, ok)
	}
	if r, ok := x.TasksRoot(); r != "" || ok {
		t.Errorf("tasks root = %q %v", r, ok)
	}
	if re, tool := x.PartRule(); re != nil || tool != "" {
		t.Errorf("part rule = %v %q", re, tool)
	}
	if _, ok := x.Hint("next"); ok {
		t.Error("hint next is declared")
	}
	if g := x.DispatchGroups(); len(g) != 0 {
		t.Errorf("groups = %v", g)
	}
}

// TestTaskKeysNoRoot: a [tasks] entry in a catalog side where no tool
// declares tasks_root is an error that names the entry (D16).
func TestTaskKeysNoRoot(t *testing.T) {
	for _, side := range []struct {
		side Side
		dir  string
		tool string
	}{{Repo, "repo", lspTool("[tasks.\"run/x\"]\nsource = \"x\"\n")}, {Macos, "macos", macTool("[tasks.\"run/x\"]\nsource = \"x\"\n")}} {
		root := t.TempDir()
		write(t, root, map[string]string{
			side.dir + "/categories.toml":    catFile,
			side.dir + "/tools/a/tools.toml": side.tool,
			side.dir + "/tools/a/tasks/x":    "x",
		})
		_, err := Source{Root: root, Side: side.side}.Open()
		want := []string{side.dir + `/tools/a/tools.toml: [tasks."run/x"] has no task root, because no tool declares tasks_root - the clone is older than the engine, or the mise tool lacks tasks_root`}
		if got := msgs(err); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: messages:\n%s\nwant\n%s", side.dir, strings.Join(got, "\n"), strings.Join(want, "\n"))
		}
	}
}

func TestTaskKeysBad(t *testing.T) {
	const at = "repo/tools/a/tools.toml: "
	const rootMsg = `tasks_root must be a clean path relative to the target root, with no . or .. part`
	cases := []struct {
		name, rest string
		want       []string
	}{
		{"ports empty", "ports = []\n", []string{at + "ports must be a non-empty list of task ports - omit the key for none"}},
		{"ports not a list", "ports = \"a\"\n", []string{at + "ports must be a non-empty list of task ports - omit the key for none"}},
		{"ports bad", "ports = [ \"a::b\", \"A\", \"<B>\", \"a:<b\" ]\n", []string{
			at + "ports: 'a::b' is not a task port - a port is segments joined by :, each [a-z0-9][a-z0-9-]* or <[a-z][a-z-]*>",
			at + "ports: 'A' is not a task port - a port is segments joined by :, each [a-z0-9][a-z0-9-]* or <[a-z][a-z-]*>",
			at + "ports: '<B>' is not a task port - a port is segments joined by :, each [a-z0-9][a-z0-9-]* or <[a-z][a-z-]*>",
			at + "ports: 'a:<b' is not a task port - a port is segments joined by :, each [a-z0-9][a-z0-9-]* or <[a-z][a-z-]*>",
		}},
		{"ports twice", "ports = [ \"a\", \"a\" ]\n", []string{at + "ports has 'a' twice"}},
		{"tasks_root empty", "tasks_root = \"\"\n", []string{at + rootMsg}},
		{"tasks_root dot", "tasks_root = \".\"\n", []string{at + rootMsg}},
		{"tasks_root dot slash", "tasks_root = \"./x\"\n", []string{at + rootMsg}},
		{"tasks_root double slash", "tasks_root = \"a//b\"\n", []string{at + rootMsg}},
		{"tasks_root trailing slash", "tasks_root = \"x/\"\n", []string{at + rootMsg}},
		{"tasks_root dot dot", "tasks_root = \"a/../b\"\n", []string{at + rootMsg}},
		{"tasks_root absolute", "tasks_root = \"/a\"\n", []string{at + rootMsg}},
		{"tasks_root not a string", "tasks_root = 1\n", []string{at + rootMsg}},
		{"part_pattern empty", "part_pattern = \"\"\n", []string{at + "part_pattern must be a regular expression that is not empty"}},
		{"part_pattern bad", "part_pattern = \"(\"\n", []string{at + "part_pattern '(' is not a regular expression: error parsing regexp: missing closing ): `(`"}},
		{"hints not a table", "hints = 1\n", []string{at + "[hints] must be a table"}},
		{"hints key", "[hints]\nsync = \"x\"\n", []string{at + "[hints] sync is not a key of [hints] - the keys are next"}},
		{"hints next empty", "[hints]\nnext = \"\"\n", []string{at + "[hints] next must be a string that is not empty"}},
		{"hints empty", "[hints]\n", nil},
		{"dispatches empty", "[tasks.\"g/_default\"]\nsource = \"x\"\ndispatches = []\n", []string{
			at + `[tasks."g/_default"] dispatches must be a non-empty list of group folders - omit the key for none`,
		}},
		{"dispatches bad", "[tasks.\"g/_default\"]\nsource = \"x\"\ndispatches = [ \"../a\", \"/a\", \"a/_b\", \"a//b\", \"A\" ]\n", []string{
			at + `[tasks."g/_default"] dispatches: '../a' must be a folder relative to the task root, of segments [a-z0-9][a-z0-9-]* joined by /`,
			at + `[tasks."g/_default"] dispatches: '/a' must be a folder relative to the task root, of segments [a-z0-9][a-z0-9-]* joined by /`,
			at + `[tasks."g/_default"] dispatches: 'a/_b' must be a folder relative to the task root, of segments [a-z0-9][a-z0-9-]* joined by /`,
			at + `[tasks."g/_default"] dispatches: 'a//b' must be a folder relative to the task root, of segments [a-z0-9][a-z0-9-]* joined by /`,
			at + `[tasks."g/_default"] dispatches: 'A' must be a folder relative to the task root, of segments [a-z0-9][a-z0-9-]* joined by /`,
		}},
		{"dispatches twice", "[tasks.\"g/_default\"]\nsource = \"x\"\ndispatches = [ \"g\", \"g\" ]\n", []string{
			at + `[tasks."g/_default"] dispatches has 'g' twice`,
		}},
		{"library on any path", "tasks_root = \"r\"\n[tasks.\"run/lib\"]\nsource = \"x\"\nlibrary = true\n[tasks.\"_scripts/y\"]\nsource = \"x\"\n", nil},
		{"library not a bool", "[tasks.\"run/lib\"]\nsource = \"x\"\nlibrary = 1\n", []string{at + `[tasks."run/lib"] library must be true or false`}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			files := map[string]string{
				"repo/categories.toml":    catFile,
				"repo/tools/a/tools.toml": lspTool(c.rest),
			}
			if strings.Contains(c.rest, "[tasks.") {
				files["repo/tools/a/tasks/x"] = "x"
			}
			write(t, root, files)
			_, err := Source{Root: root, Side: Repo}.Open()
			if got := msgs(err); !reflect.DeepEqual(got, c.want) {
				t.Errorf("messages:\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(c.want, "\n"))
			}
		})
	}
}

func TestTaskKeysSecondOwner(t *testing.T) {
	root := t.TempDir()
	write(t, root, map[string]string{
		"repo/categories.toml":    catFile,
		"repo/tools/a/tools.toml": lspTool("ports = [ \"a:b\", \"c\" ]\ntasks_root = \"x\"\npart_pattern = \"^a\"\n[hints]\nnext = \"n\"\n"),
		"repo/tools/b/tools.toml": lspTool("ports = [ \"c\" ]\ntasks_root = \"y\"\npart_pattern = \"^b\"\n[hints]\nnext = \"m\"\n"),
	})
	x, err := Source{Root: root, Side: Repo}.Open()
	want := []string{
		"task port 'c' is declared in repo/tools/a and in repo/tools/b - keep one",
		"tasks_root is declared in repo/tools/a and in repo/tools/b - keep one",
		"part_pattern is declared in repo/tools/a and in repo/tools/b - keep one",
		"the hint next is declared in repo/tools/a and in repo/tools/b - keep one",
	}
	if got := msgs(err); !reflect.DeepEqual(got, want) {
		t.Errorf("messages:\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if r, _ := x.TasksRoot(); r != "x" {
		t.Errorf("tasks root = %q, want the first owner's", r)
	}
}

func TestTaskKeysMacos(t *testing.T) {
	root := t.TempDir()
	write(t, root, map[string]string{
		"macos/categories.toml": catFile,
		"macos/tools/a/tools.toml": macTool(`ports = [ "a" ]
part_pattern = "^a"
tasks_root = "m/tasks"
[hints]
next = "open a new terminal"
[tasks."g/_default"]
source = "x"
dispatches = [ "g" ]
`),
		"macos/tools/a/tasks/x":    "x",
		"macos/tools/b/tools.toml": macTool("[hints]\nother = \"x\"\n"),
	})
	x, err := Source{Root: root, Side: Macos}.Open()
	want := []string{
		"macos/tools/a/tools.toml: part_pattern is for repo tools only",
		"macos/tools/a/tools.toml: ports is for repo tools only",
		`macos/tools/a/tools.toml: [tasks."g/_default"] dispatches is for repo tools only`,
		"macos/tools/b/tools.toml: [hints] other is not a key of [hints] - the keys are next",
	}
	if got := msgs(err); !reflect.DeepEqual(got, want) {
		t.Errorf("messages:\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if r, ok := x.TasksRoot(); r != "m/tasks" || !ok {
		t.Errorf("tasks root = %q %v", r, ok)
	}
	if h, ok := x.Hint("next"); h != "open a new terminal" || !ok {
		t.Errorf("hint = %q %v", h, ok)
	}
	if p, ok := x.Ports(); p != nil || ok {
		t.Errorf("ports = %v %v", p, ok)
	}
	if re, _ := x.PartRule(); re != nil {
		t.Errorf("part rule = %v", re)
	}
}
