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

// TestYQ: yq reads each text exactly, as a value, in a list, as a key of a
// path and as a key of a table, and evaluates no part of it.
func TestYQ(t *testing.T) {
	for _, s := range yqTexts(t) {
		k := "k" + strings.ReplaceAll(s, "*", "")
		out, err := EditTOML([]byte("x = \"old\"\n"), []string{
			YQPath("v") + " = " + YQ(s),
			YQPath("l") + " = " + YQ([]any{"a", s}),
			YQPath("l") + " += " + YQ([]string{s}),
			YQPath("t", k, "n") + " = " + YQ(json.Number("1")),
			YQPath("o") + " = " + YQ(map[string]any{k: s, "b": true}),
		})
		if err != nil {
			t.Errorf("%q: %v", s, err)
			continue
		}
		want := map[string]any{"x": "old", "v": s, "l": []any{"a", s, s},
			"t": map[string]any{k: map[string]any{"n": int64(1)}}, "o": map[string]any{k: s, "b": true}}
		if got := decode(t, out); !reflect.DeepEqual(got, want) {
			t.Errorf("%q: got %q\nwant %q", s, got, want)
		}
		if out, err = EditTOML(out, []string{"del(" + YQPath("t", k) + ")"}); err != nil || len(decode(t, out)["t"].(map[string]any)) != 0 {
			t.Errorf("%q: del: %v\n%s", s, err, out)
		}
	}
}

// TestYQPathPattern: a key that yq reads as a pattern or as a merge key stops
// the edit.
func TestYQPathPattern(t *testing.T) {
	const in = "[t]\nab = 1\nac = 2\n"
	for _, k := range []string{"a*", "a?", "*", "<<"} {
		for _, e := range []string{YQPath("t", k) + " = 9", "del(" + YQPath("t", k) + ")", YQPath("new", k, "x") + " = 9"} {
			if out, err := EditTOML([]byte(in), []string{e}); fail.CodeOf(err) != fail.Usage || !strings.Contains(err.Error(), "cannot change the key") {
				t.Errorf("%s: %v\n%s", e, err, out)
			}
		}
	}
	if out, err := EditTOML([]byte(in), []string{".v = " + YQ(map[string]any{"<<": "x"})}); fail.CodeOf(err) != fail.Usage {
		t.Errorf("a table with <<: %v\n%s", err, out)
	}
}

// TestEditTOMLControl: a control character gets an escape of TOML 1.0, and a
// comment stays.
func TestEditTOMLControl(t *testing.T) {
	const s = "\x00\x07\x0b\x1b\x7f\u009b\\x1b\\a"
	out, err := EditTOML([]byte("x = 1 # C:\\a \"\\x1b\"\n"), []string{YQPath("v") + " = " + YQ(s)})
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
			"format = 4\n\n[tools.a]\n\n[tools.m]\nitems = [ \"i\" ]\n\n[tools.n]\n# why\nskills = [\n  \"a\",\n" + added + "]\nkind = \"k\"\n"},
		{"a required table before a commented header", only, l.Items,
			"format = 4\n\n[tools.n]\nskills = [\n  \"a\",\n]\n\n# mine\n[overrides.tools.n]\nwho = \"me\"\n",
			"format = 4\n\n[tools.n]\nskills = [\n  \"a\",\n  \"b\",\n]\n\n[tools.a]\n\n# mine\n[overrides.tools.n]\nwho = \"me\"\n"},
		{"a removed tool before a commented header", only,
			append([]Item{{Kind: RemoveTool, Names: []string{"m"}}}, l.Items...),
			"format = 4\n\n[tools.a]\n\n[tools.m]\n# of m\nitems = [ \"i\" ]\n\n# why\n[tools.n]\nskills = [\n  \"a\",\n]\n",
			"format = 4\n\n[tools.a]\n\n# why\n[tools.n]\nskills = [\n  \"a\",\n  \"b\",\n]\n"},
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

	// A form that the line editor does not edit goes through yq.
	sd, _ := setup(t, "format = 4\n[tools]\na = {}\nn = { skills = [ \"a\" ], kind = \"k\" }\n")
	p, err := Plan(sd, l, Options{})
	if err != nil {
		t.Fatal(problems(err))
	}
	n := decode(t, p.Next)["tools"].(map[string]any)["n"]
	if want := (map[string]any{"kind": "k", "skills": []any{"a", `\(strenv(CANARY))`, `\\(strenv(CANARY))`, `\\\(strenv(CANARY))`}}); !reflect.DeepEqual(n, want) {
		t.Errorf("an inline table: %q", n)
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
