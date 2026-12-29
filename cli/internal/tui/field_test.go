package tui

import (
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/source"
)

// TestFieldText: each type in both directions (D13). The text input keeps the text
// of each value, and the text gives the value again.
func TestFieldText(t *testing.T) {
	txt, num, list := fieldType{kind: textKind}, fieldType{kind: numberKind}, fieldType{kind: listKind}
	yes, js := typeOf(true), fieldType{kind: jsonKind}
	table := source.NewObj()
	table.Set("b", int64(1))
	table.Set("a", []any{"x", true})
	for _, c := range []struct {
		name string
		typ  fieldType
		val  any
		want string
	}{
		{"a text", txt, "a b", "a b"},
		{"a text with a quote in it", txt, `a "b"`, `a "b"`},
		{"an empty text", txt, "", `""`},
		{"a text with a line break", txt, "a\nb", `"a\nb"`},
		{"a text with a delete character", txt, "a\x7fb", `"a\u007fb"`},
		{"a text with a C1 character", txt, "a\u0085b", `"a\u0085b"`},
		{"a text with a replacement character", txt, "a\ufffdb", `"a\ufffdb"`},
		{"a text that starts with a quote", txt, `"a`, `"\"a"`},
		{"a text that starts with a space", txt, " a", `" a"`},
		{"a text that ends with a space", txt, "a ", `"a "`},
		{"a text that looks like a list", txt, "[a]", "[a]"},
		{"true", yes, true, "true"},
		{"false", yes, false, "false"},
		{"an integer", num, int64(-12), "-12"},
		{"a decimal number", num, 2.5, "2.5"},
		{"a decimal number with no fraction", num, 2.0, "2.0"},
		{"a list", list, []any{"a", "b c"}, "a, b c"},
		{"a list of one item", list, []any{"a"}, "a"},
		{"an empty list", list, []any{}, "[]"},
		{"a list with a number", list, []any{"a", int64(1)}, `["a", 1]`},
		{"a list with an empty item", list, []any{""}, `[""]`},
		{"a list with a comma in an item", list, []any{"a,b"}, `["a,b"]`},
		{"a list with a space at the start of an item", list, []any{" a"}, `[" a"]`},
		{"a list with a space at the end of an item", list, []any{"a "}, `["a "]`},
		{"a list with an item that starts with [", list, []any{"[a", "b"}, `["[a", "b"]`},
		{"a list with a [ in an item", list, []any{"a[", "b"}, "a[, b"},
		{"a list with a line break in an item", list, []any{"a\nb"}, `["a\nb"]`},
		{"a table", js, table, `{"b": 1, "a": ["x", true]}`},
		{"a text as JSON", js, "a", `"a"`},
		{"a list as JSON", js, []any{"a", "b"}, `["a", "b"]`},
	} {
		in := newInput()
		in.SetValue(c.typ.text(c.val))
		if got := in.Value(); got != c.want {
			t.Errorf("%s: the text %q, want %q", c.name, got, c.want)
		}
		v, refused := c.typ.value(strings.TrimSpace(in.Value()))
		if refused != "" || !source.Equal(source.FromMap(v), c.val) {
			t.Errorf("%s: the value %#v (%s), want %#v", c.name, v, refused, c.val)
		}
	}
}

// TestFieldValue: the texts of a user that no value shows, and the ones that have
// no value of the type.
func TestFieldValue(t *testing.T) {
	for _, c := range []struct {
		kind    fieldKind
		text    string
		want    any
		refused string
	}{
		{textKind, "[a", "[a", ""},
		{textKind, `"a`, nil, "JSON string"},
		{textKind, `"a" b`, nil, "JSON string"},
		{boolKind, "yes", nil, "Give one of: true, false"},
		{numberKind, "2", int64(2), ""},
		{numberKind, "1e3", 1000.0, ""},
		{numberKind, "NaN", nil, "Give a number"},
		{numberKind, "2 x", nil, "Give a number"},
		{listKind, "a,b ,  c", []any{"a", "b", "c"}, ""},
		{listKind, "a,,b", nil, "between the commas"},
		{listKind, "a,", nil, "between the commas"},
		{listKind, `["a", 2]`, []any{"a", int64(2)}, ""},
		{listKind, "[a", nil, "JSON list"},
		{jsonKind, "[1, 2.0]", []any{int64(1), 2.0}, ""},
		{jsonKind, "a", nil, "JSON value"},
	} {
		v, refused := fieldType{kind: c.kind}.value(c.text)
		if c.refused == "" && (refused != "" || !source.Equal(source.FromMap(v), c.want)) {
			t.Errorf("%q: the value %#v (%s), want %#v", c.text, v, refused, c.want)
		}
		if c.refused != "" && !strings.Contains(refused, c.refused) {
			t.Errorf("%q: refused %q, want %q", c.text, refused, c.refused)
		}
	}
}

// TestFieldNext: ctrl+n and ctrl+p move through the choices. In a list, they
// replace the last item, and leave out each choice that the list has.
func TestFieldNext(t *testing.T) {
	abc := []string{"a", "b", "c"}
	one, list := fieldType{choices: abc}, fieldType{kind: listKind, choices: abc}
	odd := fieldType{choices: []string{"", "beta", " x"}} // Two choices need JSON.
	for _, c := range []struct {
		typ        fieldType
		text       string
		next, prev string
	}{
		{one, "", "a", "c"},
		{one, "a", "b", "c"},
		{one, "c", "a", "b"},
		{one, "x", "a", "c"},
		{odd, "beta", `" x"`, `""`},
		{odd, `""`, "beta", `" x"`},
		{odd, "", `""`, `" x"`},
		{fieldType{kind: listKind, choices: []string{"", "a", "b,c", "d"}}, "a, ", "a, d", "a, d"},
		{typeOf(true), "true", "false", "false"},
		{fieldType{}, "x", "x", "x"},
		{list, "", "a", "c"},
		{list, "[]", "a", "c"},
		{list, "a", "b", "c"},
		{list, "a, ", "a, b", "a, c"},
		{list, "a, b", "a, c", "a, c"},
		{list, "b,c", "b, a", "b, a"},
		{list, "a, b, c", "a, b, c", "a, b, c"},
		{list, "a, b, c, ", "a, b, c, ", "a, b, c, "},
		{list, `["a"]`, `["a"]`, `["a"]`},
	} {
		if got := c.typ.next(c.text, true); got != c.next {
			t.Errorf("ctrl+n in %q: %q, want %q", c.text, got, c.next)
		}
		if got := c.typ.next(c.text, false); got != c.prev {
			t.Errorf("ctrl+p in %q: %q, want %q", c.text, got, c.prev)
		}
	}
}

// TestFieldLabel: the line under the label shows the type or the choices.
func TestFieldLabel(t *testing.T) {
	for want, typ := range map[string]fieldType{
		"text": {}, "true or false": typeOf(true), "number": typeOf(int64(1)), "list": typeOf([]any{}), "JSON": typeOf(source.NewObj()),
		`one of: "", beta`: {choices: []string{"", "beta"}}, `list of: "", a, "b,c"`: {kind: listKind, choices: []string{"", "a", "b,c"}},
		"one of: a, b": {choices: []string{"a", "b"}}, "list of: a, b": {kind: listKind, choices: []string{"a", "b"}},
	} {
		if got := typ.label(); got != want {
			t.Errorf("the label %q, want %q", got, want)
		}
	}
}

// TestShellWord: a value is one word, and each shell reads the word as the value.
func TestShellWord(t *testing.T) {
	for in, want := range map[string]string{
		"a-b.c": "a-b.c", "pack:x": "pack:x", "": "''", "a b": "'a b'", "it's": `'it'\''s'`, "$x": "'$x'", `["a"]`: `'["a"]'`, "~/a": "'~/a'",
		"%self": "'%self'", `a\b`: `'a'\\'b'`, `a\`: `'a'\\''`, `\'`: `''\\''\'''`, `a\\'b`: `'a'\\''\\''\''b'`,
		`x\';id;#`: `'x'\\''\'';id;#'`, `x';id;'`: `'x'\'';id;'\'''`, "$(id)`id`!": "'$(id)`id`!'", "a\nb": "'a\nb'",
	} {
		if got := shellWord(in); got != want {
			t.Errorf("%q: %s, want %s", in, got, want)
		}
		sameInShells(t, shellWord(in), in)
	}
}

// sameInShells fails when a shell does not read <words>, a part of a command, as the
// arguments <want>. The shells only print them. A shell that is not on PATH is left out.
func sameInShells(t *testing.T, words string, want ...string) {
	t.Helper()
	home := t.TempDir()
	for _, sh := range [][]string{{"sh", "-c"}, {"bash", "--noprofile", "--norc", "-c"}, {"zsh", "-f", "-c"}, {"fish", "--no-config", "-c"}} {
		bin, err := exec.LookPath(sh[0])
		if err != nil {
			continue
		}
		cmd := exec.Command(bin, append(sh[1:], `printf '<%s>' `+words)...)
		cmd.Dir = home
		cmd.Env = []string{
			"PATH=" + os.Getenv("PATH"), "HOME=" + home, "XDG_CONFIG_HOME=" + home + "/config", "XDG_CACHE_HOME=" + home + "/cache",
			"XDG_STATE_HOME=" + home + "/state", "XDG_DATA_HOME=" + home + "/data", "XDG_RUNTIME_DIR=" + home,
		}
		out, err := cmd.CombinedOutput()
		if w := "<" + strings.Join(want, "><") + ">"; err != nil || string(out) != w {
			t.Errorf("%s: %s prints %q, %v, want %q", sh[0], words, out, err, w)
		}
	}
}

// TestCommandLines: a cut never comes after a backslash, and the lines keep the text.
func TestCommandLines(t *testing.T) {
	for in, want := range map[string]string{
		"abcdefgh": "abcd|efgh", "": "", `abc\'d`: `abc|\'d`, `ab\\'d`: `ab|\\'d`, `\\\\\\a`: `\|\|\|\\\a`,
	} {
		if got := strings.Join(commandLines(in, 4), "|"); got != want {
			t.Errorf("%q: %s, want %s", in, got, want)
		}
	}
}
