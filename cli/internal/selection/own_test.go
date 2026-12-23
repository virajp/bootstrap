package selection

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/source"
)

// ownFixture gives the index of a clone with the tools a and b and the packs
// base, cat and inner, and the path of a file with the own packs <text>.
func ownFixture(t *testing.T, text string) (*source.Index, *source.Packs, string) {
	t.Helper()
	clone := t.TempDir()
	file := filepath.Join(clone, "own.toml")
	keys := "summary = \"A tool\"\ncategory = \"core\"\ndefault_envs = []\ndepends = []\nroot_only = false\n"
	for path, body := range map[string]string{
		filepath.Join(clone, "repo/categories.toml"):    "[category.core]\ntitle = \"Core\"\n",
		filepath.Join(clone, "repo/packs.toml"):         "[pack.base]\na = { required = true }\n[pack.inner]\na = {}\n[pack.cat]\n\"pack:inner\" = {}\nb = {}\n",
		filepath.Join(clone, "repo/tools/a/tools.toml"): keys,
		filepath.Join(clone, "repo/tools/b/tools.toml"): keys + valueTool,
		file: text,
	} {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(clone, "repo/tools/a/files"), 0o755); err != nil {
		t.Fatal(err)
	}
	idx, err := source.Source{Root: clone, Side: source.Repo}.Open()
	if err != nil {
		t.Fatal(err)
	}
	packs, err := idx.Source.ReadPacks()
	if err != nil {
		t.Fatal(err)
	}
	return idx, packs, file
}

// TestReadOwn: the packs that are valid, and one warning for each problem.
func TestReadOwn(t *testing.T) {
	left := func(why, name string) string { return "own.toml: " + why + " - the own pack " + name + " is left out" }
	for _, c := range []struct {
		name, text string
		valid      []string
		warnings   []string
	}{
		{name: "an empty file"},
		{name: "a tool, a catalog pack and an own pack", valid: []string{"p", "q"},
			text: "[pack.p]\ndescription = \"P\"\nlabels = { x = 1 }\na = {}\n\"pack:cat\" = {}\n\"pack:q\" = {}\n[pack.q.b]\nskills = [\n  \"x\",\n]\n"},
		{name: "another top-level key", text: "format = 4\n[pack.p]\na = {}\n[own]\nx = 1\n", valid: []string{"p"},
			warnings: []string{"own.toml: format is not a key of the own packs - it has no effect", "own.toml: own is not a key of the own packs - it has no effect"}},
		{name: "the name base", text: "[pack.base]\na = {}\n",
			warnings: []string{left("[pack.base] an own pack cannot have the name base - rename it", "base")}},
		{name: "the name of a tool", text: "[pack.a]\nb = {}\n",
			warnings: []string{left("pack 'a' is also a tool folder - rename one", "a")}},
		{name: "required = true", text: "[pack.p]\na = { required = true }\n[pack.q]\na = {}\n", valid: []string{"q"},
			warnings: []string{left("[pack.p] a: required is not a value that a pack can give", "p")}},
		{name: "required = false", text: "[pack.p]\na = { required = false }\n",
			warnings: []string{left("[pack.p] a: required is not a value that a pack can give", "p")}},
		{name: "required of a pack", text: "[pack.p]\n\"pack:cat\" = { required = true }\n",
			warnings: []string{left("[pack.p] pack:cat has the entry key 'required' - a member is {}", "p")}},
		{name: "a pack that is not a table", text: "[pack]\np = 1\nq = { a = {} }\n", valid: []string{"q"},
			warnings: []string{left("[pack.p] must be a table", "p")}},
		{name: "a member that is not a table", text: "[pack.p]\na = 1\n",
			warnings: []string{left("[pack.p] a must be a table", "p")}},
		{name: "an unknown tool and an unknown pack", text: "[pack.p]\nnope = {}\n[pack.q]\n\"pack:nope\" = {}\n",
			warnings: []string{left("nope is not a bootstrap tool (named in pack p)", "p"), left("nope is not a bootstrap pack (named in pack q)", "q")}},
		{name: "names that are a folder on the disk", text: "[pack.p]\nA = {}\n[pack.q]\n\"a/files\" = {}\n[pack.r]\n\".\" = {}\n[pack.s]\n\"..\" = {}\n[pack.t]\n\"../../repo/tools/a\" = {}\n",
			warnings: []string{left("A is not a bootstrap tool (named in pack p)", "p"), left(`"a/files" is not a bootstrap tool (named in pack q)`, "q"),
				left(`"." is not a bootstrap tool (named in pack r)`, "r"), left(`".." is not a bootstrap tool (named in pack s)`, "s"),
				left(`"../../repo/tools/a" is not a bootstrap tool (named in pack t)`, "t")}},
		{name: "names of a pack that are not valid", text: "[pack.\"a b\"]\n[pack.\"..\"]\n[pack.\"x/y\"]\n",
			warnings: []string{left(`[pack.".."] is not a name of a pack - rename it`, `".."`), left(`[pack."a b"] is not a name of a pack - rename it`, `"a b"`),
				left(`[pack."x/y"] is not a name of a pack - rename it`, `"x/y"`)}},
		{name: "control characters", text: "\"t\\u001b\\u0007\\n[OK]\" = 1\n[pack.\"n\\u001b\\u0007\\n[OK]\"]\n[pack.p]\n\"m\\u001b\\u0007\\n[OK]\" = {}\n[pack.q]\nb = { \"k\\u001b\\n\" = \"x\" }\n[pack.r]\nb = { skills = [ \"v\\u001b\\u009b\\n\" ] }\n",
			warnings: []string{`own.toml: "t\x1b\a\n[OK]" is not a key of the own packs - it has no effect`,
				left(`[pack."n\x1b\a\n[OK]"] is not a name of a pack - rename it`, `"n\x1b\a\n[OK]"`),
				left(`"m\x1b\a\n[OK]" is not a bootstrap tool (named in pack p)`, "p"),
				left(`[pack.q] b: "k\x1b\n" is not a value key of the tool b - its value keys are its questions and defaults`, "q"),
				left(`[pack.r] b: skills has "v\u001b\u009b\n", not one of its choices - the choices are "x" and "y"`, "r")}},
		{name: "a value that is not a choice", text: "[pack.p]\nb = { skills = [ \"z\" ] }\n",
			warnings: []string{left("[pack.p] b: skills has \"z\", not one of its choices - the choices are \"x\" and \"y\"", "p")}},
		{name: "a loop, and a pack that names it", text: "[pack.p]\n\"pack:q\" = {}\n[pack.q]\n\"pack:p\" = {}\n[pack.r]\na = {}\n", valid: []string{"r"},
			warnings: []string{left("a pack loop: p -> q -> p", "p"), left("a pack loop: q -> p -> q", "q")}},
		{name: "an own pack that names an own pack that is not valid", text: "[pack.p]\n\"pack:q\" = {}\n[pack.q]\n\"pack:r\" = {}\n[pack.r]\nnope = {}\n",
			warnings: []string{left("[pack.p] names the own pack q, which is not valid", "p"),
				left("[pack.q] names the own pack r, which is not valid", "q"), left("nope is not a bootstrap tool (named in pack r)", "r")}},
		{name: "the name of a catalog pack", text: "[pack.cat]\n\"pack:cat\" = {}\na = {}\n", valid: []string{"cat"},
			warnings: []string{"own.toml: the own pack cat has the name of a catalog pack - the own pack wins"}},
		{name: "its own name, with no catalog pack", text: "[pack.p]\n\"pack:p\" = {}\n",
			warnings: []string{left("a pack loop: p -> p", "p")}},
		{name: "a loop through the name of a catalog pack", text: "[pack.cat]\n\"pack:p\" = {}\n[pack.p]\n\"pack:cat\" = {}\n",
			warnings: []string{left("a pack loop: cat -> p -> cat", "cat"), left("a pack loop: p -> cat -> p", "p")}},
	} {
		t.Run(c.name, func(t *testing.T) {
			idx, packs, file := ownFixture(t, c.text)
			own := ReadOwn(idx, packs, file, "own.toml")
			if own.Err != nil || !slices.Equal(own.Packs.Names, c.valid) {
				t.Errorf("valid %v, error %v", own.Packs.Names, own.Err)
			}
			if !slices.Equal(own.Warnings, c.warnings) {
				t.Errorf("warnings:\n%s\nwant:\n%s", strings.Join(own.Warnings, "\n"), strings.Join(c.warnings, "\n"))
			}
			for n, err := range own.Bad {
				if _, ferr := own.Find(n); ferr == nil || fail.CodeOf(err) != fail.Usage {
					t.Errorf("%s: %v, code %d", n, ferr, fail.CodeOf(err))
				}
			}
		})
	}
}

// TestReadOwnOrder: the members are in name order, also when they are on more
// than one line.
func TestReadOwnOrder(t *testing.T) {
	idx, packs, file := ownFixture(t, "[pack.p.b]\nkind = \"k\"\n[pack.p.a]\n[pack.p.\"pack:cat\"]\n")
	own := ReadOwn(idx, packs, file, "own.toml")
	want := []source.Order{{Pack: "p", Key: "a"}, {Pack: "p", Key: "b"}, {Pack: "p", Key: "pack:cat"}}
	if !slices.Equal(own.Packs.Order, want) {
		t.Errorf("order %v", own.Packs.Order)
	}
}

// TestNested: a catalog pack names the catalog pack, an own pack the own pack
// first, and an own pack with the same name the catalog pack.
func TestNested(t *testing.T) {
	idx, packs, file := ownFixture(t, "[pack.inner]\nb = {}\n\"pack:inner\" = {}\n[pack.p]\n\"pack:inner\" = {}\n\"pack:cat\" = {}\n")
	own := ReadOwn(idx, packs, file, "own.toml").Packs
	for _, c := range []struct {
		from      *source.Packs
		pack, key string
		want      *source.Packs
	}{
		{packs, "cat", "pack:inner", packs},
		{own, "p", "pack:inner", own},
		{own, "p", "pack:cat", packs},
		{own, "inner", "pack:inner", packs},
	} {
		if set, name, ok := c.from.Nested(c.pack, c.key); !ok || set != c.want || "pack:"+name != c.key {
			t.Errorf("%s %s: %s %v, own %v", c.pack, c.key, name, ok, set == own)
		}
	}
}

// TestReadOwnBroken: a file that does not parse gives one warning and no own
// pack. A name of the catalog stays, and another name is code 2.
func TestReadOwnBroken(t *testing.T) {
	for _, text := range []string{"[pack.p\n", "pack = 1\n"} {
		idx, packs, file := ownFixture(t, text)
		own := ReadOwn(idx, packs, file, "own.toml")
		if len(own.Warnings) != 1 || !strings.HasPrefix(own.Warnings[0], "cannot read own.toml: ") || !strings.HasSuffix(own.Warnings[0], " - the own packs are left out") {
			t.Errorf("warnings %v", own.Warnings)
		}
		if set, err := own.Find("cat"); err != nil || set != packs {
			t.Errorf("cat: %v", err)
		}
		if _, err := own.Find("p"); fail.CodeOf(err) != fail.Usage {
			t.Errorf("p: %v", err)
		}
	}
	// The message of the TOML reader shows no control character.
	idx, packs, file := ownFixture(t, "\"a\\u001b\\n\" = 1\n\"a\\u001b\\n\" = 2\n")
	if own := ReadOwn(idx, packs, file, "own.toml"); own.Err == nil || strings.ContainsAny(own.Warnings[0], "\x1b\n") {
		t.Errorf("a key two times: %q", own.Warnings)
	}
	idx, packs, file = ownFixture(t, "")
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	own := ReadOwn(idx, packs, file, "own.toml")
	if _, err := own.Find("p"); len(own.Warnings) != 0 || own.Err != nil || fail.CodeOf(err) != fail.Missing {
		t.Errorf("no file: %v %v %v", own.Warnings, own.Err, err)
	}
}
