package yqedit

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"

	"github.com/virajp/bootstrap/cli/internal/fail"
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
func yqEdit(in []byte, e Edit) ([]byte, error) { return EditTOML(in, e.kind, e.path, e.expr) }

// TestYQ: yq reads each text exactly, as a value, in a list, as a key of a
// path and as a key of a table, and evaluates no part of it.
func TestYQ(t *testing.T) {
	for _, s := range yqTexts(t) {
		k := "k" + strings.ReplaceAll(s, "*", "")
		out, err := []byte("x = \"old\"\n"), error(nil)
		for _, e := range []Edit{
			SetEdit(s, "v"),
			SetEdit([]any{"a", s}, "l"),
			AddEdit([]any{s}, "l"),
			SetEdit(json.Number("1"), "t", k, "n"),
			SetEdit(map[string]any{k: s, "b": true}, "o"),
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
		if out, err = yqEdit(out, DelEdit("t", k)); err != nil || len(decode(t, out)["t"].(map[string]any)) != 0 {
			t.Errorf("%q: del: %v\n%s", s, err, out)
		}
	}
}

// TestYQPathPattern: a key that yq reads as a pattern or as a merge key stops
// the edit.
func TestYQPathPattern(t *testing.T) {
	const in = "[t]\nab = 1\nac = 2\n"
	for _, k := range []string{"a*", "a?", "*", "<<"} {
		for _, e := range []Edit{SetEdit(9, "t", k), DelEdit("t", k), SetEdit(9, "new", k, "x")} {
			if out, err := yqEdit([]byte(in), e); fail.CodeOf(err) != fail.Usage || !strings.Contains(err.Error(), "cannot change the key") {
				t.Errorf("%s: %v\n%s", e.expr, err, out)
			}
		}
	}
	if out, err := yqEdit([]byte(in), SetEdit(map[string]any{"<<": "x"}, "v")); fail.CodeOf(err) != fail.Usage {
		t.Errorf("a table with <<: %v\n%s", err, out)
	}
}

// TestEditTOMLControl: a control character gets an escape of TOML 1.0, and a
// comment stays.
func TestEditTOMLControl(t *testing.T) {
	const s = "\x00\x07\x0b\x1b\x7f\u009b\\x1b\\a"
	out, err := yqEdit([]byte("x = 1 # C:\\a \"\\x1b\"\n"), SetEdit(s, "v"))
	want := "x = 1  # C:\\a \"\\x1b\"\nv = \"\\u0000\\u0007\\u000b\\u001b\\u007f\\u009b\\\\x1b\\\\a\"\n"
	if err != nil || string(out) != want || decode(t, out)["v"] != s {
		t.Errorf("%v\n%s\nwant\n%s", err, out, want)
	}
}

// The removal of an empty table keeps the comment above the next header.
func TestPruneEditComment(t *testing.T) {
	in := "[tools.n]\nkind = \"k\"\n\n[tools.n.pick]\n\n# why\n[tools.z]\n"
	out, ok := PruneEdit("tools", "n", "pick").line([]byte(in))
	if want := "[tools.n]\nkind = \"k\"\n\n# why\n[tools.z]\n"; !ok || string(out) != want {
		t.Errorf("ok %v, got\n%s\nwant\n%s", ok, out, want)
	}
}

// TestApplyEdits: yq does an edit that the line editor refuses, or whose
// result is not valid TOML, and only that edit.
func TestApplyEdits(t *testing.T) {
	for _, c := range []struct {
		in    string
		edits []Edit
		want  map[string]any
	}{
		{"tools.a = {}\n", []Edit{TableEdit("tools", "m")}, map[string]any{"tools": map[string]any{"a": map[string]any{}, "m": map[string]any{}}}},
		{"[d.e]\na = 1\n", []Edit{SetEdit("x", "d")}, map[string]any{"d": "x"}},
		{"d.e = 1\n", []Edit{SetEdit("x", "d"), SetEdit("y", "z")}, map[string]any{"d": "x", "z": "y"}},
	} {
		out, err := Apply([]byte(c.in), c.edits)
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
		var edits []Edit
		for _, n := range c.tools {
			edits = append(edits, DelEdit("tools", n))
		}
		out, err := Apply([]byte(c.in), append(edits, PruneEdit("tools")))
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
		e        Edit
		ok       bool
	}{
		{"pattern keys at another path", "d.e = 1\n" + all, SetEdit("x", "d"), true},
		{"a new key next to them", all, SetEdit("x", "tools", "git", "files", ".gitignore", "z"), true},
		{"a new table above", all, SetEdit("x", "new", "t", "z"), true},
		{"a removed key, its table stays", "[t]\nx = 1\n" + all, DelEdit("t", "x"), true},
		{"an item", "[t]\nx = [ { y = 1 } ]\n" + all, AddEdit([]any{"i"}, "t", "x"), true},
		{"a table that is there", "[t]\nx = 1\n" + all, TableEdit("t"), true},
		{"a pattern key that changes the table before it", jq, SetEdit("c", "install", "jq", "via"), false},
		{"a list of tables before another key", "e = [ {} ]\nf = 1\n", SetEdit("x", "d"), false},
		{"a value above the path", "a = 1\n", SetEdit("x", "a", "b"), false},
		{"<<", "d.e = 1\n[t.\"<<\"]\na = 1\n", SetEdit("x", "d"), false},
		{"[] as a table", "d.e = 1\n[t.\"[]\"]\na = 1\n", SetEdit("x", "d"), false},
		{"[] in a dotted key", "d.e = 1\nt.\"[]\" = 1\n", SetEdit("x", "d"), false},
		{"[] in an inline table", "d.e = 1\nt = { k.\"[]\" = 1 }\n", SetEdit("x", "d"), false},
		{"[] in an array of tables", "d.e = 1\n[[l]]\nt.\"[]\" = 1\n", SetEdit("x", "d"), false},
		{"[] in the table of the call", "[t]\nk.\"[]\" = 1\n", TableEdit("t"), false},
		{"[] in the list of the call", "l = [ { k.\"[]\" = 1 } ]\n", AddEdit([]any{"i"}, "l"), false},
		{"a key two times", "d.e = 1\na = 1\na = 2\n", SetEdit("x", "d"), false},
		{"a table two times", "d.e = 1\n[t]\na = 1\n[t]\nb = 1\n", SetEdit("x", "d"), false},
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
