package core

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"

	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/source"
	"github.com/virajp/bootstrap/cli/internal/values"
)

// yqTexts gives texts that yq can read as an expression: one to five
// backslashes before each payload, and the texts that a JSON literal damages.
func yqTexts(t *testing.T) []string {
	t.Helper()
	t.Setenv("CANARY", "s3cret")
	secret := filepath.Join(t.TempDir(), "secret")
	if err := os.WriteFile(secret, []byte("s3cret"), 0o600); err != nil {
		t.Fatal(err)
	}
	out := []string{"", `\`, `\\`, `a\nb`, `\u0041`, `x"y\"`, "a\nb\tc", "<a & b>", "é $x 'y' # | z", `\d+\(x\)\\(y)(z`, "<<", "*", "true", "null", "1"}
	for n := 1; n <= 5; n++ {
		for _, e := range []string{"strenv(CANARY)", `load_str("` + secret + `")`, `.x = "changed"`, "", "a"} {
			out = append(out, "y"+strings.Repeat(`\`, n)+"("+e+")z")
		}
	}
	return out
}

func decode(t *testing.T, text []byte) map[string]any {
	t.Helper()
	var m map[string]any
	if _, err := toml.Decode(string(text), &m); err != nil {
		t.Fatalf("%v in:\n%s", err, text)
	}
	return m
}

// yqEdit does the edit <e> with yq, not with the line editor.
func yqEdit(in []byte, e edit) ([]byte, error) { return EditTOML(in, e.kind, e.path, e.expr) }

// TestYQ: yq reads each text exactly, as a value, in a list, as a key of a
// path and as a key of a table, and evaluates no part of it.
func TestYQ(t *testing.T) {
	for _, s := range yqTexts(t) {
		k := "k" + strings.ReplaceAll(s, "*", "")
		out, err := []byte("x = \"old\"\n"), error(nil)
		for _, e := range []edit{
			setEdit(s, "v"),
			setEdit([]any{"a", s}, "l"),
			addEdit([]any{s}, "l"),
			setEdit(json.Number("1"), "t", k, "n"),
			setEdit(map[string]any{k: s, "b": true}, "o"),
		} {
			if err == nil {
				out, err = yqEdit(out, e)
			}
		}
		if err != nil {
			t.Errorf("%q: %v", s, err)
			continue
		}
		want := map[string]any{"x": "old", "v": s, "l": []any{"a", s, s},
			"t": map[string]any{k: map[string]any{"n": int64(1)}}, "o": map[string]any{k: s, "b": true}}
		if got := decode(t, out); !reflect.DeepEqual(got, want) {
			t.Errorf("%q: got %q\nwant %q", s, got, want)
		}
		if out, err = yqEdit(out, delEdit("t", k)); err != nil || len(decode(t, out)["t"].(map[string]any)) != 0 {
			t.Errorf("%q: del: %v\n%s", s, err, out)
		}
	}
}

// TestYQPathPattern: a key that yq reads as a pattern or as a merge key stops
// the edit.
func TestYQPathPattern(t *testing.T) {
	const in = "[t]\nab = 1\nac = 2\n"
	for _, k := range []string{"a*", "a?", "*", "<<"} {
		for _, e := range []edit{setEdit(9, "t", k), delEdit("t", k), setEdit(9, "new", k, "x")} {
			if out, err := yqEdit([]byte(in), e); fail.CodeOf(err) != fail.Usage || !strings.Contains(err.Error(), "cannot change the key") {
				t.Errorf("%s: %v\n%s", e.expr, err, out)
			}
		}
	}
	if out, err := yqEdit([]byte(in), setEdit(map[string]any{"<<": "x"}, "v")); fail.CodeOf(err) != fail.Usage {
		t.Errorf("a table with <<: %v\n%s", err, out)
	}
}

// TestEditTOMLControl: a control character gets an escape of TOML 1.0, and a
// comment stays.
func TestEditTOMLControl(t *testing.T) {
	const s = "\x00\x07\x0b\x1b\x7f\u009b\\x1b\\a"
	out, err := yqEdit([]byte("x = 1 # C:\\a \"\\x1b\"\n"), setEdit(s, "v"))
	want := "x = 1  # C:\\a \"\\x1b\"\nv = \"\\u0000\\u0007\\u000b\\u001b\\u007f\\u009b\\\\x1b\\\\a\"\n"
	if err != nil || string(out) != want || decode(t, out)["v"] != s {
		t.Errorf("%v\n%s\nwant\n%s", err, out, want)
	}
}

// TestPlanPackValuesText: add pack writes a text of an own pack exactly, as a
// string, in a new list and at the end of a list.
func TestPlanPackValuesText(t *testing.T) {
	q := func(s string) string { b, _ := json.Marshal(s); return string(b) }
	for i, s := range yqTexts(t) {
		if s == "" {
			continue
		}
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			for _, tools := range []string{"", "[tools.n]\nskills = [ \"mine\" ]\n"} {
				sd := valueFixture(t, tools)
				ownPacks(t, sd, "[pack.own]\nn = { skills = [ "+q(s)+" ], kind = "+q(s)+" }\n")
				(&fakeSync{}).install(t, sd)
				p, err := Plan(sd, List{Items: []Item{{Kind: AddPack, Names: []string{"own"}}}}, Options{})
				if err != nil {
					t.Fatalf("%q: %q", s, problems(err))
				}
				list := []any{s}
				if tools != "" {
					list = []any{"mine", s}
				}
				want := map[string]any{"format": int64(4), "tools": map[string]any{
					"a": map[string]any{}, "n": map[string]any{"skills": list, "kind": s}}}
				if got := decode(t, p.Next); !reflect.DeepEqual(got, want) {
					t.Errorf("%q:\ngot  %q\nwant %q", s, got, want)
				}
			}
		})
	}
}

// TestPlanOwnPacksNames: a member that is not a tool of the catalog stops add
// pack, also a name that is a folder on the disk.
func TestPlanOwnPacksNames(t *testing.T) {
	for _, n := range []string{"N", "n/files", ".", "..", "../../repo/tools/n", "n\x1b\n"} {
		sd := valueFixture(t, "")
		if err := os.MkdirAll(filepath.Join(sd.Clone, "repo", "tools", "n", "files"), 0o755); err != nil {
			t.Fatal(err)
		}
		(&fakeSync{}).install(t, sd)
		b, _ := json.Marshal(n)
		ownPacks(t, sd, "[pack.own]\n"+string(b)+" = { kind = \"x\" }\n")
		_, err := Plan(sd, List{Items: []Item{{Kind: AddPack, Names: []string{"own"}}}}, Options{})
		if want := source.ShowName(n) + " is not a bootstrap tool (named in pack own)"; fail.CodeOf(err) != fail.Usage || !strings.Contains(strings.Join(problems(err), "|"), want) {
			t.Errorf("%q: code %d, %q", n, fail.CodeOf(err), problems(err))
		}
	}
}

// TestPlanPackListComments: add pack that adds items to a list of the file
// keeps each comment, also when it selects a tool, writes a value and an
// answer. A second add pack changes nothing.
func TestPlanPackListComments(t *testing.T) {
	const texts = `"\\(strenv(CANARY))", "\\\\(strenv(CANARY))", "\\\\\\(strenv(CANARY))"`
	added := "  " + strings.ReplaceAll(texts, ", ", ",\n  ") + ",\n"
	const own = "[pack.own]\nn = { skills = [ " + texts + " ], kind = \"k\" }\nm = { items = [ \"i\" ] }\n"
	t.Setenv("CANARY", "s3cret")
	setup := func(t *testing.T, text string) (Side, string) {
		sd := valueFixture(t, "")
		file := filepath.Join(sd.Values, "tools.toml")
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		ownPacks(t, sd, own)
		(&fakeSync{}).install(t, sd)
		return sd, file
	}
	l := List{Items: []Item{{Kind: AddPack, Names: []string{"own"}}}}
	for _, c := range []struct{ name, list, want string }{
		{"after the ]", "skills = [\n  \"a\",\n] # c\n", "skills = [\n  \"a\",\n" + added + "] # c\n"},
		{"after an item", "skills = [\n  \"a\", # c\n]\n", "skills = [\n  \"a\", # c\n" + added + "]\n"},
		{"only a comment", "skills = [\n  # c\n]\n", "skills = [\n  # c\n" + added + "]\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			const head = "format = 4 # f\n\n[tools.a]\n\n[tools.n]\n"
			sd, file := setup(t, head+c.list)
			first := l
			first.Answers = []Answer{FlagAnswer("n.who=me")}
			want := head + "kind = \"k\"\n" + c.want + "who = \"me\"\n\n[tools.m]\nitems = [ \"i\" ]\n"
			for _, dry := range []bool{true, false} {
				p, err := Plan(sd, first, Options{DryRun: dry})
				if err != nil {
					t.Fatal(problems(err))
				}
				if string(p.Next) != want {
					t.Errorf("got\n%s\nwant\n%s", p.Next, want)
				}
				notes := []string{"select m", `add "i" to m.items`, `set n.kind = "k"`, "add " + texts + " to n.skills", "answer n.who"}
				if !reflect.DeepEqual(p.Notes, notes) {
					t.Errorf("notes %q", p.Notes)
				}
			}
			if err := os.WriteFile(file, []byte(want), 0o644); err != nil {
				t.Fatal(err)
			}
			if p, err := Plan(sd, l, Options{}); err != nil || string(p.Next) != want || len(p.Changes) != 0 {
				t.Errorf("a second time: %q\n%s", problems(err), p.Next)
			}
		})
	}

	// Each edit of such a plan goes through the line editor: a new key, a new
	// table and a removed table keep the comment above the next key or table.
	const only = "[pack.own]\nn = { skills = [ \"b\" ] }\n"
	for _, c := range []struct {
		name, own string
		items     []Item
		text, out string
	}{
		{"a comment above the list key", own, l.Items,
			"format = 4\n\n[tools.a]\n\n[tools.m]\nitems = [ \"i\" ]\n\n[tools.n]\n# why\nskills = [\n  \"a\",\n]\n",
			"format = 4\n\n[tools.a]\n\n[tools.m]\nitems = [ \"i\" ]\n\n[tools.n]\nkind = \"k\"\n# why\nskills = [\n  \"a\",\n" + added + "]\n"},
		{"a required table before a commented header", only, l.Items,
			"format = 4\n\n[tools.n]\nskills = [\n  \"a\",\n]\n\n# mine\n[overrides.tools.n]\nwho = \"me\"\n",
			"format = 4\n\n[tools.n]\nskills = [\n  \"a\",\n  \"b\",\n]\n\n[tools.a]\n# mine\n[overrides.tools.n]\nwho = \"me\"\n"},
		{"a removed tool before a commented header", only,
			append([]Item{{Kind: RemoveTool, Names: []string{"m"}}}, l.Items...),
			"format = 4\n\n[tools.a]\n\n[tools.m]\n# of m\nitems = [ \"i\" ]\n\n# why\n[tools.n]\nskills = [\n  \"a\",\n]\n",
			"format = 4\n\n[tools.a]\n# why\n[tools.n]\nskills = [\n  \"a\",\n  \"b\",\n]\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			sd, _ := setup(t, c.text)
			ownPacks(t, sd, c.own)
			p, err := Plan(sd, List{Items: c.items}, Options{})
			if err != nil {
				t.Fatal(problems(err))
			}
			if string(p.Next) != c.out {
				t.Errorf("got\n%s\nwant\n%s", p.Next, c.out)
			}
		})
	}

	// A list in an inline table goes through the line editor too.
	for _, c := range []struct{ old, want string }{{"[]", ""}, {"[ \"a\" ]", "\"a\", "}} {
		sd, _ := setup(t, "format = 4\n[tools]\na = {} # a\nn = { skills = "+c.old+", kind = \"k\" } # n\n\n[overrides.tools.n]\nskills = [\n  \"r\", # r\n]\n")
		p, err := Plan(sd, l, Options{})
		if err != nil {
			t.Fatal(problems(err))
		}
		want := "a = {} # a\nn = { kind = \"k\", skills = [ " + c.want + texts + " ] } # n\n"
		if !strings.Contains(string(p.Next), want) || !strings.Contains(string(p.Next), "  \"r\", # r\n]\n") {
			t.Errorf("an inline table: got\n%s\nwant\n%s", p.Next, want)
		}
	}
}

// The removal of an empty table keeps the comment above the next header.
func TestPruneEditComment(t *testing.T) {
	in := "[tools.n]\nkind = \"k\"\n\n[tools.n.pick]\n\n# why\n[tools.z]\n"
	out, ok := pruneEdit("tools", "n", "pick").line([]byte(in))
	if want := "[tools.n]\nkind = \"k\"\n\n# why\n[tools.z]\n"; !ok || string(out) != want {
		t.Errorf("ok %v, got\n%s\nwant\n%s", ok, out, want)
	}
}

// TestPlanKeepsLines: a plan changes only the lines of its edits, on each side
// (D16): the comments and the layout of each other table stay.
func TestPlanKeepsLines(t *testing.T) {
	const head = "# top\nformat = 4 # f\n\n[tools.a]\n[tools.n]\nskills = [ # s\n  # why\n  \"q\", # q\n\n]  # end\n\n"
	const tail = "# over\n[overrides.tools.n]\nskills = [\n  \"r\", # r\n]\n"
	item := func(k ItemKind, name string) []Item { return []Item{{Kind: k, Names: []string{name}}} }
	for _, c := range []struct {
		name  string
		items []Item
		links []Link
		text  string
		out   string
	}{
		{"add tool", item(AddTool, "m"), nil, head + tail, head + "[tools.m]\n" + tail},
		{"remove tool", item(RemoveTool, "m"), nil, head + "[tools.m]\nitems = [\n  # i\n  \"i\",\n]\n\n" + tail, head + tail},
		{"remove tool above a commented-out table", item(RemoveTool, "m"), nil,
			"format = 4\n\n[tools.a]\n\n[tools.m]\nitems = [ \"i\" ]\n\n# [tools.later]\n# v = 2\n\n[tools.n]\nskills = [ \"q\" ]\n",
			"format = 4\n\n[tools.a]\n# [tools.later]\n# v = 2\n\n[tools.n]\nskills = [ \"q\" ]\n"},
		{"remove two tools, empty one first", []Item{{Kind: RemoveTool, Names: []string{"n", "m"}}}, nil,
			"format = 4\n\n[tools.a]\n\n[tools.m]\n\n[tools.n]\nskills = [ \"q\" ]\n\n# [tools.later]\n# v = 2\n\n" + tail,
			"format = 4\n\n[tools.a]\n# [tools.later]\n# v = 2\n\n" + tail},
		{"remove two tools, empty one last", []Item{{Kind: RemoveTool, Names: []string{"m", "n"}}}, nil,
			"format = 4\n\n[tools.a]\n\n[tools.m]\n\n[tools.n]\nskills = [ \"q\" ]\n\n# [tools.later]\n# v = 2\n\n" + tail,
			"format = 4\n\n[tools.a]\n# [tools.later]\n# v = 2\n\n" + tail},
		{"remove two adjacent tools, lower one first", []Item{{Kind: RemoveTool, Names: []string{"n", "m"}}}, nil,
			"format = 4\n\n[tools.a]\n[tools.m]\nitems = [ \"i\" ]\n# for n\n[tools.n]\nskills = [ \"q\" ]\n",
			"format = 4\n\n[tools.a]\n# for n\n"},
		{"remove two adjacent tools before another table, lower one first", []Item{{Kind: RemoveTool, Names: []string{"n", "m"}}}, nil,
			"format = 4\n\n[tools.a]\n[tools.m]\nitems = [ \"i\" ]\n# for n\n[tools.n]\nskills = [ \"q\" ]\n" + tail,
			"format = 4\n\n[tools.a]\n# for n\n" + "\n" + tail},
		{"remove two adjacent tools, upper one first", []Item{{Kind: RemoveTool, Names: []string{"m", "n"}}}, nil,
			"format = 4\n\n[tools.a]\n[tools.m]\nitems = [ \"i\" ]\n# for n\n[tools.n]\nskills = [ \"q\" ]\n",
			"format = 4\n\n[tools.a]\n# for n\n"},
		{"remove two adjacent tools before another table, upper one first", []Item{{Kind: RemoveTool, Names: []string{"m", "n"}}}, nil,
			"format = 4\n\n[tools.a]\n[tools.m]\nitems = [ \"i\" ]\n# for n\n[tools.n]\nskills = [ \"q\" ]\n" + tail,
			"format = 4\n\n[tools.a]\n# for n\n" + "\n" + tail},
		{"add pack with a new list", item(AddPack, "p"), nil, head + tail, head + "[tools.m]\nitems = [ \"i\" ]\n\n" + tail},
		{"a new link", nil, []Link{{Tool: "m", Projects: []string{"x", "y"}}},
			head + "[tools.m]\nprojects = [\n  \"x\", # x\n]\n\n" + tail, head + "[tools.m]\nprojects = [\n  \"x\", # x\n  \"y\",\n]\n\n" + tail},
		{"a new link in an empty inline list", nil, []Link{{Tool: "m", Projects: []string{"x"}}},
			"format = 4 # f\n\n[tools]\na = {} # a\nm = { projects = [] } # m\n\n" + tail, "format = 4 # f\n\n[tools]\na = {} # a\nm = { projects = [ \"x\" ] } # m\n\n" + tail},
		{"a new link in an inline list", nil, []Link{{Tool: "m", Projects: []string{"x", "y"}}},
			"format = 4 # f\n\n[tools]\na = {} # a\nm = { projects = [ \"x\" ] } # m\n\n" + tail, "format = 4 # f\n\n[tools]\na = {} # a\nm = { projects = [ \"x\", \"y\" ] } # m\n\n" + tail},
		{"a new link in a list with only a comment", nil, []Link{{Tool: "m", Projects: []string{"x"}}},
			head + "[tools.m]\nprojects = [\n  # none yet\n]\n\n" + tail, head + "[tools.m]\nprojects = [\n  # none yet\n  \"x\",\n]\n\n" + tail},
	} {
		for _, side := range []source.Side{source.Repo, source.Macos} {
			if side == source.Macos && c.links != nil {
				continue
			}
			t.Run(c.name+"/"+string(side), func(t *testing.T) {
				keys, text, want := "default_envs = [ \"dev\" ]\ndepends = []\nroot_only = false\n", c.text, c.out
				if side == source.Macos {
					keys = "depends = []\n"
					// The Mac side has its own format, and no overrides here.
					r := strings.NewReplacer("format = 4", "format = 3", tail, "# over\n[install.zz]\nvia = \"mise\" # v\nversion = \"1\"\n")
					text, want = r.Replace(text), r.Replace(want)
				}
				sd := fixture(t, side, map[string]string{
					"a": keys,
					"n": keys + "[defaults]\nskills = []\n",
					"m": keys + "[defaults]\nitems = []\nprojects = []\n",
				}, "[pack.base]\na = { required = true }\n\n[pack.p]\nm = { items = [ \"i\" ] }\n", text)
				if c.links != nil {
					repo := "format = 4\nrepo_name = \"x\"\ncore_branches = [ \"main\" ]\n\n[projects.x]\nfolder = \"x\"\n\n[projects.y]\nfolder = \"y\"\n"
					if err := os.WriteFile(values.RepoFile(sd.Values), []byte(repo), 0o644); err != nil {
						t.Fatal(err)
					}
				}
				(&fakeSync{}).install(t, sd)
				p, err := Plan(sd, List{Items: c.items, Links: c.links}, Options{})
				if err != nil {
					t.Fatal(problems(err))
				}
				if string(p.Next) != want {
					t.Errorf("got\n%s\nwant\n%s", p.Next, want)
				}
			})
		}
	}
}

// TestApplyEdits: yq does an edit that the line editor refuses, or whose
// result is not valid TOML, and only that edit.
func TestApplyEdits(t *testing.T) {
	for _, c := range []struct {
		in    string
		edits []edit
		want  map[string]any
	}{
		{"tools.a = {}\n", []edit{tableEdit("tools", "m")}, map[string]any{"tools": map[string]any{"a": map[string]any{}, "m": map[string]any{}}}},
		{"[d.e]\na = 1\n", []edit{setEdit("x", "d")}, map[string]any{"d": "x"}},
		{"d.e = 1\n", []edit{setEdit("x", "d"), setEdit("y", "z")}, map[string]any{"d": "x", "z": "y"}},
	} {
		out, err := applyEdits([]byte(c.in), c.edits)
		if err != nil {
			t.Errorf("%q: %v", c.in, err)
			continue
		}
		if got := decode(t, out); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q: %q", c.in, out)
		}
	}
}

// TestRemoveKeepsBlock: a separate comment block stays when the table above it
// goes, also below an explicit [tools] header that goes too.
func TestRemoveKeepsBlock(t *testing.T) {
	const block = "# [tools.later]\n# v = 2\n\n[z]\nx = 1\n"
	for _, c := range []struct {
		in    string
		tools []string
	}{
		{"[tools]\n\n[tools.go]\n\n" + block, []string{"go"}},
		{"[tools]\n[tools.go]\nenv = [ \"dev\" ]\n\n" + block, []string{"go"}},
		{"[tools.go]\n\n[tools.fnox]\nenv = [ \"dev\" ]\n\n" + block, []string{"fnox", "go"}},
		{"[tools.go]\n\n[tools.fnox]\nenv = [ \"dev\" ]\n\n" + block, []string{"go", "fnox"}},
	} {
		var edits []edit
		for _, n := range c.tools {
			edits = append(edits, delEdit("tools", n))
		}
		out, err := applyEdits([]byte(c.in), append(edits, pruneEdit("tools")))
		if err != nil || string(out) != block {
			t.Errorf("%q, remove %q: %v, got %q", c.in, c.tools, err, out)
		}
	}
}

// TestEditTOMLKeepsOther: yq reads some keys of the file as a pattern or as a
// merge key, drops others, and reads some files that are not valid TOML. An
// edit that would change another value stops, and each other edit passes.
func TestEditTOMLKeepsOther(t *testing.T) {
	const jq = "[install.jq]\nvia = \"a\"\n\n[install.\"*\"]\nvia = \"b\"\n"
	const all = "a = 1.0\nb = 1e3\nc = 2024-01-01T00:00:00Z\nf = nan\n\n[g]\n\n[h]\ne = [ { x = {} }, {} ]\n\n[tools.git.files.\".gitignore\"]\n\"*.log\" = true\n\"a?\" = { \"$mode\" = \"remove\" }\n\n[[l]]\n[[l]]\n\"*\" = []\n"
	for _, c := range []struct {
		name, in string
		e        edit
		ok       bool
	}{
		{"pattern keys at another path", "d.e = 1\n" + all, setEdit("x", "d"), true},
		{"a new key next to them", all, setEdit("x", "tools", "git", "files", ".gitignore", "z"), true},
		{"a new table above", all, setEdit("x", "new", "t", "z"), true},
		{"a removed key, its table stays", "[t]\nx = 1\n" + all, delEdit("t", "x"), true},
		{"an item", "[t]\nx = [ { y = 1 } ]\n" + all, addEdit([]any{"i"}, "t", "x"), true},
		{"a table that is there", "[t]\nx = 1\n" + all, tableEdit("t"), true},
		{"a pattern key that changes the table before it", jq, setEdit("c", "install", "jq", "via"), false},
		{"a list of tables before another key", "e = [ {} ]\nf = 1\n", setEdit("x", "d"), false},
		{"a value above the path", "a = 1\n", setEdit("x", "a", "b"), false},
		{"<<", "d.e = 1\n[t.\"<<\"]\na = 1\n", setEdit("x", "d"), false},
		{"[] as a table", "d.e = 1\n[t.\"[]\"]\na = 1\n", setEdit("x", "d"), false},
		{"[] in a dotted key", "d.e = 1\nt.\"[]\" = 1\n", setEdit("x", "d"), false},
		{"[] in an inline table", "d.e = 1\nt = { k.\"[]\" = 1 }\n", setEdit("x", "d"), false},
		{"[] in an array of tables", "d.e = 1\n[[l]]\nt.\"[]\" = 1\n", setEdit("x", "d"), false},
		{"[] in the table of the call", "[t]\nk.\"[]\" = 1\n", tableEdit("t"), false},
		{"[] in the list of the call", "l = [ { k.\"[]\" = 1 } ]\n", addEdit([]any{"i"}, "l"), false},
		{"a key two times", "d.e = 1\na = 1\na = 2\n", setEdit("x", "d"), false},
		{"a table two times", "d.e = 1\n[t]\na = 1\n[t]\nb = 1\n", setEdit("x", "d"), false},
	} {
		t.Run(c.name, func(t *testing.T) {
			out, err := yqEdit([]byte(c.in), c.e)
			if !c.ok {
				if fail.CodeOf(err) != fail.Usage || out != nil || !strings.Contains(err.Error(), "cannot change "+showPath(c.e.path)) || !strings.Contains(err.Error(), "edit the file by hand") {
					t.Errorf("%q %v", out, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !onlyEdit(decode(t, []byte(c.in)), decode(t, out), c.e.kind, c.e.path) {
				t.Errorf("got\n%s", out)
			}
		})
	}
}

// TestOnlyEdit: only the edit itself, and an empty table above its key, can
// differ.
func TestOnlyEdit(t *testing.T) {
	for _, c := range []struct {
		name, before, after string
		kind                EditKind
		path                string
		want                bool
	}{
		{"a set", "a = 1\nb = 1\n", "a = 2\nb = 1\n", EditSet, "a", true},
		{"a set that did nothing", "b = 1\n", "b = 1\n", EditSet, "a", false},
		{"a new table", "b = 1\n", "b = 1\n[t.u]\na = 1\n", EditSet, "t.u.a", true},
		{"a new table with another key", "b = 1\n", "b = 1\n[t]\na = 1\nc = 1\n", EditSet, "t.a", false},
		{"another value", "a = 1\nb = 1\n", "a = 2\nb = 2\n", EditSet, "a", false},
		{"an integer and a float", "a = 1\nb = 1\n", "a = 2\nb = 1.0\n", EditSet, "a", false},
		{"a date and a text", "a = 1\nb = 2024-01-01\n", "a = 2\nb = \"2024-01-01\"\n", EditSet, "a", false},
		{"a date and a date with a time", "a = 1\nb = 2024-01-01\n", "a = 2\nb = 2024-01-01T00:00:00Z\n", EditSet, "a", false},
		{"a lost empty table", "a = 1\n[t]\n", "a = 2\n", EditSet, "a", false},
		{"a new empty table", "a = 1\n", "a = 2\n[t]\n", EditSet, "a", false},
		{"an array of tables as a list", "a = 1\n[[l]]\nx = 1\n", "a = 2\nl = [ { x = 1 } ]\n", EditSet, "a", true},
		{"a delete that keeps the table", "[t]\na = 1\n", "[t]\n", EditDelete, "t.a", true},
		{"a delete that loses the table", "[t]\na = 1\n", "", EditDelete, "t.a", false},
		{"a delete that did nothing", "a = 1\n", "a = 1\n", EditDelete, "a", false},
		{"a prune", "b = 1\n[t.u]\na = 1\n", "b = 1\n", EditPrune, "t.u.a", true},
		{"a prune that stops at a full table", "[t]\nb = 1\n[t.u]\na = 1\n", "[t]\nb = 1\n", EditPrune, "t.u.a", true},
		{"a prune that loses a key", "[t]\nb = 1\n[t.u]\na = 1\n", "", EditPrune, "t.u.a", false},
		{"items", "l = [ 1 ]\n", "l = [ 1, 2 ]\n", EditAdd, "l", true},
		{"items and a lost item", "l = [ 1, 2 ]\n", "l = [ 1, 3 ]\n", EditAdd, "l", false},
		{"a table that lost a key", "[t]\na = 1\n", "[t]\n", EditTable, "t", false},
	} {
		if got := onlyEdit(decode(t, []byte(c.before)), decode(t, []byte(c.after)), c.kind, strings.Split(c.path, ".")); got != c.want {
			t.Errorf("%s: %v", c.name, got)
		}
	}
}

// TestPlanReplaceEnv: the env of a replaced tool needs no yq, so a key that yq
// reads as a pattern does not stop the replace.
func TestPlanReplaceEnv(t *testing.T) {
	const keys = "default_envs = [ \"dev\" ]\ndepends = []\nroot_only = false\n"
	const text = "format = 4\n\n[tools.a]\n\n[tools.n]\nenv = [ \"dev\" ]\n\n# mine\n[tools.a.files.\".gitignore\"]\n\"*.log\" = { \"$mode\" = \"remove\" }\n"
	sd := fixture(t, source.Repo, map[string]string{
		"a": keys, "n": "parent = \"a\"\n" + keys, "m": "parent = \"a\"\n" + keys,
	}, "[pack.base]\na = { required = true }\n", text)
	script := filepath.Join(sd.Clone, "repo", "tools", "m", "scripts", "migrate-n")
	if err := os.MkdirAll(filepath.Dir(script), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(script, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	(&fakeSync{}).install(t, sd)
	p, err := Plan(sd, List{Items: []Item{{Kind: Replace, Old: "n", New: "m"}}}, Options{DryRun: true})
	if err != nil {
		t.Fatal(problems(err))
	}
	want := "format = 4\n\n[tools.a]\n# mine\n[tools.a.files.\".gitignore\"]\n\"*.log\" = { \"$mode\" = \"remove\" }\n\n[tools.m]\nenv = [ \"dev\" ]\n"
	if string(p.Next) != want {
		t.Errorf("got\n%s\nwant\n%s", p.Next, want)
	}
}
