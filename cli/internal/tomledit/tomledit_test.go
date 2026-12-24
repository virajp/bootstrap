package tomledit

import (
	"testing"

	"github.com/BurntSushi/toml"
)

// member is a repo.toml of a member in the layout of dprint: groups, blank
// lines, comments and arrays with spaces.
const member = `# The values of this repository.

format = 4

# The bootstrap commit of the last sync. The sync writes it.
bootstrap_commit = "abc"
core_branches = [ "main", "develop" ]
environments = [ "dev" ]
repo_name = "backend"

[branches.main]
landing = "direct-merge"
merge_from = [
  "develop",
]

[commits]
scopes = [ "api" ]
`

func decode(t *testing.T, text string) any {
	t.Helper()
	v, ok := Decode(text)
	if !ok {
		t.Fatalf("decode %s", text)
	}
	return v
}

func TestSet(t *testing.T) {
	cases := []struct {
		name, src  string
		path       []string
		value, out string
	}{
		{"a new table goes at the end, its keys sorted", member, []string{"home"},
			`{"url":"https://example.com/root","type":"submodule","folder":".."}`,
			member + "\n[home]\nfolder = \"..\"\ntype = \"submodule\"\nurl = \"https://example.com/root\"\n"},
		{"a table in place of the old one", "a = 1\n\n[home]\nfolder = \"x\"\n\n[z]\nb = 2\n", []string{"home"},
			`{"folder":".."}`, "a = 1\n\n[home]\nfolder = \"..\"\n\n[z]\nb = 2\n"},
		{"a table and its sub-table go, the new one comes", "[home]\nx = 1\n\n[home.sub]\ny = 2\n\n[z]\nb = 2\n", []string{"home"},
			`{"x":3}`, "[home]\nx = 3\n\n[z]\nb = 2\n"},
		{"a table in place of the old one, the comment above the next header stays",
			"[home]\nx = 1\n\n# sub\n[home.sub]\ny = 2\n\n# z 1\n# z 2\n[z]\nb = 2\n", []string{"home"},
			`{"x":3}`, "[home]\nx = 3\n\n# z 1\n# z 2\n[z]\nb = 2\n"},
		{"a table in place of the old one, a separate comment block stays",
			"[home]\nx = 1\n# own\n\n# [later]\n# y = 2\n\n[z]\nb = 2\n", []string{"home"},
			`{"x":3}`, "[home]\nx = 3\n\n# [later]\n# y = 2\n\n[z]\nb = 2\n"},
		{"the last table in place of the old one, a separate comment stays",
			"[home]\nx = 1\n\n[home.sub]\ny = 2\n\n# end\n", []string{"home"},
			`{"x":3}`, "[home]\nx = 3\n\n# end\n"},
		{"a top-level key changes in place", member, []string{"repo_name"}, `"api"`,
			replace(member, `repo_name = "backend"`, `repo_name = "api"`)},
		{"an array on more lines becomes one line", member, []string{"branches", "main", "merge_from"}, `["develop","release"]`,
			replace(member, "merge_from = [\n  \"develop\",\n]", `merge_from = [ "develop", "release" ]`)},
		{"a new top-level key goes to its sorted place", member, []string{"default_branch"}, `"develop"`,
			replace(member, "core_branches = [ \"main\", \"develop\" ]\n", "core_branches = [ \"main\", \"develop\" ]\ndefault_branch = \"develop\"\n")},
		{"a new key of a table goes to its sorted place", member, []string{"commits", "style"}, `"conventional"`,
			replace(member, "scopes = [ \"api\" ]\n", "scopes = [ \"api\" ]\nstyle = \"conventional\"\n")},
		{"a key of a new table", member, []string{"worktree", "files"}, `[]`,
			member + "\n[worktree]\nfiles = []\n"},
		{"a key of an empty table goes after its header", "[tools.go]\n\n[tools.rust]\n", []string{"tools", "go", "v"}, `1`,
			"[tools.go]\nv = 1\n\n[tools.rust]\n"},
		{"a new key goes above the comment of the next key",
			"[t]\na = 1\n\n# of m\nm = 1\nz = 1\n", []string{"t", "k"}, `2`,
			"[t]\na = 1\n\nk = 2\n# of m\nm = 1\nz = 1\n"},
		{"a new key goes above the comment of the last key",
			"[t]\n# of m\nm = 1\n\n[z]\nb = 2\n", []string{"t", "k"}, `2`,
			"[t]\nk = 2\n# of m\nm = 1\n\n[z]\nb = 2\n"},
		{"a new top-level key goes above the comment of the next key",
			"# the file\nformat = 4\n\n# the name 1\n# the name 2\nrepo_name = \"x\"\n", []string{"default_branch"}, `"main"`,
			"# the file\nformat = 4\n\ndefault_branch = \"main\"\n# the name 1\n# the name 2\nrepo_name = \"x\"\n"},
		{"a comment between two keys does not end the group",
			"b = 1\n# of m\nm = 1\n# of p\np = 1\n", []string{"c"}, `2`,
			"b = 1\nc = 2\n# of m\nm = 1\n# of p\np = 1\n"},
		{"a dotted key with a comment sorts by all its parts",
			"[p]\n# c\nd.x = 1\n", []string{"p", "e"}, `5`,
			"[p]\n# c\nd.x = 1\ne = 5\n"},
		{"a dotted key with no comment sorts by all its parts",
			"[p]\nb = 1\nd.a = 1\nz = 1\n", []string{"p", "c"}, `5`,
			"[p]\nb = 1\nc = 5\nd.a = 1\nz = 1\n"},
		{"a dotted key at the top of the file sorts by all its parts",
			"# c0\nd.x = \"s\"\nunder_s = 1\n", []string{"m"}, `5`,
			"# c0\nd.x = \"s\"\nm = 5\nunder_s = 1\n"},
		{"a table of dotted keys sorts part by part",
			"d.x = 1\nd_a = 1\n", []string{"d-a"}, `5`,
			"d.x = 1\nd-a = 5\nd_a = 1\n"},
		{"a capital letter sorts before each small letter",
			"B = 1\na = 1\nb = 1\n", []string{"Z"}, `5`,
			"B = 1\nZ = 5\na = 1\nb = 1\n"},
		{"a quoted key sorts without its quotes",
			"b = 1\n\"c.d\" = 1\n'e' = 1\n", []string{"c/d"}, `5`,
			"b = 1\n\"c.d\" = 1\n\"c/d\" = 5\n'e' = 1\n"},
		{"a new first key goes below the comment at the top of the file",
			"# the file 1\n# the file 2\nm = 1\nz = 1\n", []string{"k"}, `2`,
			"# the file 1\n# the file 2\nk = 2\nm = 1\nz = 1\n"},
		{"a new first key goes at the top of a file with no comment",
			"m = 1\n", []string{"k"}, `2`, "k = 2\nm = 1\n"},
		{"a key of an empty table, above the comment of the next header",
			"[t]\n# z\n[z]\nb = 2\n", []string{"t", "k"}, `2`,
			"[t]\nk = 2\n\n# z\n[z]\nb = 2\n"},
		{"a key of an empty table, above a separate comment",
			"[t]\n# own\n\n[z]\nb = 2\n", []string{"t", "k"}, `2`,
			"[t]\nk = 2\n\n# own\n\n[z]\nb = 2\n"},
		{"a key of an empty table, above the comment at the end of the file",
			"[t]\n# end\n", []string{"t", "k"}, `2`,
			"[t]\nk = 2\n\n# end\n"},
		{"a quoted key and an escaped string", "", []string{"branches", "release.1", "landing"}, `"a\"b"`,
			"[branches.\"release.1\"]\nlanding = \"a\\\"b\"\n"},
		{"an inline table in an array", "", []string{"x"}, `[{"b":1,"a":"y"}]`,
			"x = [ { a = \"y\", b = 1 } ]\n"},
		// The quoted key of a tap, with dots and slashes, and a comment above
		// and beside the key.
		{"a quoted key with dots and slashes, the comments stay",
			"# the taps\n[install.\"virajp/tap/claude-status\"] # a tap\n# the via\nvia = \"formula\" # beside\n",
			[]string{"install", "virajp/tap/claude-status", "via"}, `"cask"`,
			"# the taps\n[install.\"virajp/tap/claude-status\"] # a tap\n# the via\nvia = \"cask\" # beside\n"},
		{"a new key of a quoted table with dots", "[install.\"a.b/c\"]\nvia = \"mise\"\n",
			[]string{"install", "a.b/c", "version"}, `"1.2"`,
			"[install.\"a.b/c\"]\nversion = \"1.2\"\nvia = \"mise\"\n"},
		{"a dotted key changes in place, the comments stay",
			"# above\nhome.folder = \"..\" # beside\nhome.type = \"x\"\n",
			[]string{"home", "folder"}, `"up"`,
			"# above\nhome.folder = \"up\" # beside\nhome.type = \"x\"\n"},
		{"a new key of a table of dotted keys is dotted too",
			"[tools]\n# above\ngo.v = 1 # beside\n\n[z]\nb = 2\n",
			[]string{"tools", "go", "w"}, `2`,
			"[tools]\n# above\ngo.v = 1 # beside\ngo.w = 2\n\n[z]\nb = 2\n"},
		{"a key of the top level next to a dotted key", "home.folder = \"..\"\n", []string{"repo_name"}, `"x"`,
			"home.folder = \"..\"\nrepo_name = \"x\"\n"},
		{"a key in an inline table on the path, the comments stay",
			"# above\nhome = { folder = \"..\", type = \"x\" } # beside\n",
			[]string{"home", "folder"}, `"up"`,
			"# above\nhome = { folder = \"up\", type = \"x\" } # beside\n"},
		{"a new key below an inline table", "home = { a = 1.0 }\n", []string{"home", "sub", "b"}, `true`,
			"home = { a = 1.0, sub = { b = true } }\n"},
		{"an inline table at the path stays inline", "home = { folder = \"..\" } # beside\n", []string{"home"}, `{"folder":"x"}`,
			"home = { folder = \"x\" } # beside\n"},
	}
	for _, c := range cases {
		got, ok := Set([]byte(c.src), c.path, decode(t, c.value))
		if !ok {
			t.Errorf("%s: not ok", c.name)
			continue
		}
		if string(got) != c.out {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.out)
		}
	}
}

func TestSetNotOk(t *testing.T) {
	cases := []struct {
		name, src string
		path      []string
	}{
		{"an array of tables", "[[x]]\na = 1\n", []string{"repo_name"}},
		{"a string that does not end", "a = \"x\n", []string{"b"}},
		{"a value inside an array", "a = [ { b = 1 } ]\n", []string{"a", "b"}},
		{"a date in the inline table", "a = { d = 1979-05-27 }\n", []string{"a", "b"}},
		{"a table on a dotted key outside it", "home.folder = \"..\"\n\n[z]\nb = 1\n", []string{"home"}},
	}
	for _, c := range cases {
		value := any("v")
		if c.name == "a table on a dotted key outside it" {
			value = map[string]any{"folder": "x"}
		}
		if _, ok := Set([]byte(c.src), c.path, value); ok {
			t.Errorf("%s: ok, want not ok", c.name)
		}
	}
}

func TestDelete(t *testing.T) {
	cases := []struct {
		name, src string
		path      []string
		prune     bool
		out       string
	}{
		{"a key, the rest stays", member, []string{"environments"}, false,
			replace(member, "environments = [ \"dev\" ]\n", "")},
		{"a key on more lines", member, []string{"branches", "main", "merge_from"}, false,
			replace(member, "merge_from = [\n  \"develop\",\n]\n", "")},
		{"the last key, and its empty table with prune", member, []string{"commits", "scopes"}, true,
			replace(member, "\n[commits]\nscopes = [ \"api\" ]\n", "")},
		{"the last key, and the table stays without prune", member, []string{"commits", "scopes"}, false,
			replace(member, "scopes = [ \"api\" ]\n", "")},
		{"a table and its sub-tables", "a = 1\n\n[p]\nx = 1\n\n[p.q]\ny = 2\n\n[z]\nb = 2\n", []string{"p"}, false,
			"a = 1\n\n[z]\nb = 2\n"},
		{"a key alone between blank lines takes one", "a = 1\n\nb = 2\n\nc = 3\n", []string{"b"}, false,
			"a = 1\n\nc = 3\n"},
		{"a missing key changes nothing", member, []string{"nothing"}, true, member},
		{"a dotted key, the comments stay", "# above\na.b = 1 # beside\na.c = 2\n", []string{"a", "b"}, false,
			"# above\na.c = 2\n"},
		{"a table of dotted keys", "x = 0\na.b = 1\na.c = 2\n", []string{"a"}, false, "x = 0\n"},
		{"the last dotted key, and its empty header with prune", "[t]\na.b = 1\n\n[z]\nc = 1\n", []string{"t", "a", "b"}, true,
			"[z]\nc = 1\n"},
		{"a key of an inline table, the comments stay", "# above\nh = { a = 1, b = 2 } # beside\n", []string{"h", "a"}, false,
			"# above\nh = { b = 2 } # beside\n"},
		{"the last key of an inline table, and the key with prune", "x = 1\nh = { a = 1 }\n", []string{"h", "a"}, true,
			"x = 1\n"},
		{"the last key of an inline table stays without prune", "h = { a = 1 }\n", []string{"h", "a"}, false,
			"h = {}\n"},
		{"a missing key of an inline table changes nothing", "h = { a = 1 }\n", []string{"h", "b"}, true,
			"h = { a = 1 }\n"},
		{"the comment above the next header stays", "[p]\nx = 1\n\n# z 1\n# z 2\n[z]\nb = 1\n", []string{"p"}, false,
			"# z 1\n# z 2\n[z]\nb = 1\n"},
		{"the comment above the next header stays with prune", "a = 1\n\n[p.q]\nx = 1\n\n# z\n[z]\nb = 1\n", []string{"p", "q", "x"}, true,
			"a = 1\n\n# z\n[z]\nb = 1\n"},
		{"a comment of the table goes with it", "[p]\n# own\nx = 1\n# own\n\n[z]\nb = 1\n", []string{"p"}, false,
			"[z]\nb = 1\n"},
		{"the comment of a sub-table goes with it", "[p]\nx = 1\n\n# q\n[p.q]\ny = 1\n\n# z\n[z]\nb = 1\n", []string{"p"}, false,
			"# z\n[z]\nb = 1\n"},
		{"only a comment between two headers stays", "[p]\n# z\n[z]\nb = 1\n", []string{"p"}, false,
			"# z\n[z]\nb = 1\n"},
		{"the last table of the file, a separate comment stays", "a = 1\n\n[p]\nx = 1\n\n# end\n", []string{"p"}, false,
			"a = 1\n\n# end\n"},
		{"the last table of the file, with the comment below its last key", "a = 1\n\n[p]\nx = 1\n# own\n", []string{"p"}, false,
			"a = 1\n"},
		{"a comment block below a table with no key stays", "[p]\n\n# [q]\n# y = 1\n\n[z]\nb = 1\n", []string{"p"}, false,
			"# [q]\n# y = 1\n\n[z]\nb = 1\n"},
		{"a comment block directly below a table with no key stays", "[p]\n# [q]\n# y = 1\n\n[z]\nb = 1\n", []string{"p"}, false,
			"# [q]\n# y = 1\n\n[z]\nb = 1\n"},
		{"a comment block stays separate from the table above", "[a]\nk = 1\n[p]\nx = 1\n\n# [q]\n\n[z]\nb = 1\n", []string{"p"}, false,
			"[a]\nk = 1\n\n# [q]\n\n[z]\nb = 1\n"},
		{"the comment above the last table stays separate from the table above", "[a]\nx = 1\n# b 1\n# b 2\n[b]\ny = 1\n", []string{"b"}, false,
			"[a]\nx = 1\n\n# b 1\n# b 2\n"},
		{"the comment above a table stays separate from the table above", "[a]\nx = 1\n# b\n[b]\ny = 1\n# z\n[z]\nb = 1\n", []string{"b"}, false,
			"[a]\nx = 1\n\n# b\n\n# z\n[z]\nb = 1\n"},
		{"a separate comment block stays", "[p]\nx = 1\n# own\n\n# [q]\n# y = 1\n\n# z\n[z]\nb = 1\n", []string{"p"}, false,
			"# [q]\n# y = 1\n\n# z\n[z]\nb = 1\n"},
		{"no blank line between an empty table and the comment below it", "[a]\n\n[p]\nx = 1\n\n# z\n[z]\nb = 1\n", []string{"p"}, false,
			"[a]\n# z\n[z]\nb = 1\n"},
		{"a blank line that the file has below a header stays", "[a]\n\n# z\n[z]\nb = 1\nc = 1\n", []string{"z", "b"}, false,
			"[a]\n\n# z\n[z]\nc = 1\n"},
		{"a quoted key with slashes", "[install.\"a/b/c\"]\nvia = \"cask\"\n\n[z]\nb = 1\n", []string{"install", "a/b/c"}, true,
			"[z]\nb = 1\n"},
	}
	for _, c := range cases {
		got, ok := Delete([]byte(c.src), c.path, c.prune)
		if !ok {
			t.Errorf("%s: not ok", c.name)
			continue
		}
		if string(got) != c.out {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.out)
		}
	}
}

// TestDeleteTwo: the comment directly above a removed table stays, in each
// order of two removes, with no blank line between the tables.
func TestDeleteTwo(t *testing.T) {
	const two = "[t.a]\nx = 1\n# for b\n[t.b]\ny = 1\n"
	for _, c := range []struct{ src, out string }{
		{two, "# for b\n"},
		{two + "[z]\nq = 1\n", "# for b\n[z]\nq = 1\n"},
		{two + "# for z\n[z]\nq = 1\n", "# for b\n\n# for z\n[z]\nq = 1\n"},
		{"k = 1\n" + two, "k = 1\n\n# for b\n"},
		{"[t.a]\n# for b\n[t.b]\ny = 1\n", "# for b\n"},
	} {
		for _, order := range [][]string{{"a", "b"}, {"b", "a"}} {
			got, ok := []byte(c.src), true
			for _, n := range order {
				if ok {
					got, ok = Delete(got, []string{"t", n}, false)
				}
			}
			if !ok || string(got) != c.out {
				t.Errorf("%q, %v: ok %v\n got %q\nwant %q", c.src, order, ok, got, c.out)
			}
		}
	}
}

func TestEnsureTable(t *testing.T) {
	tools := "format = 4\n\n[tools.go]\n\n[tools.mise]\nx = 1\n\n[overrides.tools.mise]\ny = 2\n"
	cases := []struct {
		name, src string
		path      []string
		out       string
	}{
		{"after the last tools table", tools, []string{"tools", "rust"},
			"format = 4\n\n[tools.go]\n\n[tools.mise]\nx = 1\n\n[tools.rust]\n\n[overrides.tools.mise]\ny = 2\n"},
		{"a table that is there", tools, []string{"tools", "go"}, tools},
		{"a table with only a sub-table is there", "[tools.go.env]\na = 1\n", []string{"tools", "go"}, "[tools.go.env]\na = 1\n"},
		{"no tools table: at the end", "format = 4\n", []string{"tools", "go"}, "format = 4\n\n[tools.go]\n"},
		{"the last table of the file", "[tools.go]\n", []string{"tools", "rust"}, "[tools.go]\n\n[tools.rust]\n"},
		{"a table of dotted keys is there", "tools.go.v = 1\n", []string{"tools", "go"}, "tools.go.v = 1\n"},
		{"a table in an inline table, the comments stay", "# above\nh = { a = 1 } # beside\n", []string{"h", "s"},
			"# above\nh = { a = 1, s = {} } # beside\n"},
		{"an inline table that has the table", "h = { s = { a = 1 } }\n", []string{"h", "s"}, "h = { s = { a = 1 } }\n"},
		{"above the comment of the next header", "[tools.go]\n\n# o 1\n# o 2\n[o]\ny = 2\n", []string{"tools", "rust"},
			"[tools.go]\n\n[tools.rust]\n# o 1\n# o 2\n[o]\ny = 2\n"},
		{"below a comment with a blank line after it", "[tools.go]\nx = 1\n# go\n\n[o]\ny = 2\n", []string{"tools", "rust"},
			"[tools.go]\nx = 1\n# go\n\n[tools.rust]\n\n[o]\ny = 2\n"},
		{"at the end, for a comment directly between a key and the next header", "[tools.go]\nx = 1\n# y = 2\n[o]\nz = 3\n", []string{"tools", "rust"},
			"[tools.go]\nx = 1\n# y = 2\n[o]\nz = 3\n\n[tools.rust]\n"},
		{"only a comment between two headers, at the top of the file", "[tools.go]\n# o\n[o]\ny = 2\n", []string{"tools", "rust"},
			"[tools.go]\n\n[tools.rust]\n# o\n[o]\ny = 2\n"},
		{"a quoted key with dots and slashes", "", []string{"install", "virajp/tap/x.y"}, "[install.\"virajp/tap/x.y\"]\n"},
	}
	for _, c := range cases {
		got, ok := EnsureTable([]byte(c.src), c.path)
		if !ok {
			t.Errorf("%s: not ok", c.name)
			continue
		}
		if string(got) != c.out {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.out)
		}
	}
}

func replace(s, old, new string) string {
	for i := 0; i+len(old) <= len(s); i++ {
		if s[i:i+len(old)] == old {
			return s[:i] + new + s[i+len(old):]
		}
	}
	panic("no " + old)
}

// TestDecodeTrailing: a text with other text after its one JSON value does
// not decode; space after the value does.
func TestDecodeTrailing(t *testing.T) {
	for _, text := range []string{`"x" | load("/etc/hosts")`, `"x" | env(HOME)`, `1 2`, `{"a":1}}`, `[1] x`} {
		if v, ok := Decode(text); ok {
			t.Errorf("%s: decoded as %v", text, v)
		}
	}
	for _, text := range []string{`"x"`, " [1, 2] \n", `{"a":1}`} {
		if _, ok := Decode(text); !ok {
			t.Errorf("%q: does not decode", text)
		}
	}
}

// TestAppend: the items go to the end of the list, and each other byte stays.
func TestAppend(t *testing.T) {
	const two = `["x", "y"]`
	cases := []struct{ name, src, items, want string }{
		{"a one-line list", "l = [ \"a\" ] # c\n", two, "l = [ \"a\", \"x\", \"y\" ] # c\n"},
		{"no spaces, no line end", `l=["a"]`, two, `l=["a", "x", "y"]`},
		{"a trailing comma", "l = [ \"a\", ]\n", two, "l = [ \"a\", \"x\", \"y\", ]\n"},
		{"an empty list", "l = [] # c\n", two, "l = [ \"x\", \"y\" ] # c\n"},
		{"an empty list with a space", "l = [ ]\n", two, "l = [ \"x\", \"y\" ]\n"},
		{"an empty list on two lines", "  l = [\n  ]\n", two, "  l = [\n    \"x\",\n    \"y\",\n  ]\n"},
		{"a comment after the ]", "l = [\n  \"a\",\n] # c\nz = 1\n", two, "l = [\n  \"a\",\n  \"x\",\n  \"y\",\n] # c\nz = 1\n"},
		{"a comment after each item", "l = [ # c0\n\t\"a\", # c1\n\t\"b\", # c2\n]\n", two, "l = [ # c0\n\t\"a\", # c1\n\t\"b\", # c2\n\t\"x\",\n\t\"y\",\n]\n"},
		{"no comma before the comment", "l = [\n  \"a\" # c, ]\n]\n", two, "l = [\n  \"a\", # c, ]\n  \"x\",\n  \"y\"\n]\n"},
		{"comments on their own line", "l = [\n    # c1\n    \"a\",\n    # c2\n]\n", two, "l = [\n    # c1\n    \"a\",\n    # c2\n    \"x\",\n    \"y\",\n]\n"},
		{"only a comment", "l = [\n  # c\n]\n", two, "l = [\n  # c\n  \"x\",\n  \"y\",\n]\n"},
		{"only a comment after the [", "l = [ # c\n]\n", two, "l = [ # c\n  \"x\",\n  \"y\",\n]\n"},
		{"the ] on the line of the last item", "l = [\n  \"a\",\n  \"b\" ] # c\n", two, "l = [\n  \"a\",\n  \"b\", \"x\", \"y\" ] # c\n"},
		{"] and # in strings", "l = [ \"]#\\\"\", ']#\\' ] # ]\n", two, "l = [ \"]#\\\"\", ']#\\', \"x\", \"y\" ] # ]\n"},
		{"a string on more lines", "l = [\n  \"\"\"a ] #\n\"b\"\"\",\n  '''c\n]''' # c\n]\n", two, "l = [\n  \"\"\"a ] #\n\"b\"\"\",\n  '''c\n]''', # c\n  \"x\",\n  \"y\"\n]\n"},
		{"nested lists", "l = [\n  [ \"a\" ],\n  [ # c\n  ]\n]\n", `[["x"], []]`, "l = [\n  [ \"a\" ],\n  [ # c\n  ],\n  [ \"x\" ],\n  []\n]\n"},
		{"inline tables", "l = [ { a = [ 1 ] }, 2 ]\n", `[{"b":1}]`, "l = [ { a = [ 1 ] }, 2, { b = 1 } ]\n"},
		{"CRLF", "l = [\r\n  \"a\" # c\r\n]\r\nz = 1\r\n", two, "l = [\r\n  \"a\", # c\r\n  \"x\",\r\n  \"y\"\r\n]\r\nz = 1\r\n"},
		{"backslashes", "l = [ \"a\" ]\n", `["\\(b)", "\\\\(b)", "\\\\\\(b)"]`, "l = [ \"a\", \"\\\\(b)\", \"\\\\\\\\(b)\", \"\\\\\\\\\\\\(b)\" ]\n"},
		{"no item", "l = [ ]\n", `[]`, "l = [ ]\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			items := decode(t, c.items).([]any)
			for _, at := range []struct {
				pre  string
				path []string
			}{{"", []string{"l"}}, {"# é\nz.l = 0\n\n[t.\"a.b\"]\nk = 1\n", []string{"t", "a.b", "l"}}, {"[t]\nd . ", []string{"t", "d", "l"}}} {
				got, ok := Append([]byte(at.pre+c.src), at.path, items)
				if !ok || string(got) != at.pre+c.want {
					t.Fatalf("%v: ok %v, got\n%q\nwant\n%q", at.path, ok, got, at.pre+c.want)
				}
				var m map[string]any
				if _, err := toml.Decode(string(got), &m); err != nil {
					t.Error(err)
				}
			}
		})
	}
}

// TestAppendNotOk: a form that Append does not edit exactly.
func TestAppendInline(t *testing.T) {
	for _, c := range []struct{ src, want string }{
		{"t = { l = [] } # c\n# d\n", "t = { l = [ \"x\" ] } # c\n# d\n"},
		{"t = { b = 1, l = [ 1 ] } # c\n", "t = { b = 1, l = [ 1, \"x\" ] } # c\n"},
	} {
		for _, at := range []struct {
			pre  string
			path []string
		}{{"", []string{"t", "l"}}, {"# é\n[p]\n", []string{"p", "t", "l"}}} {
			if got, ok := Append([]byte(at.pre+c.src), at.path, []any{"x"}); !ok || string(got) != at.pre+c.want {
				t.Errorf("%q: ok %v, got %q", at.pre+c.src, ok, got)
			}
			if got, ok := Append([]byte(at.pre+c.src), at.path, nil); !ok || string(got) != at.pre+c.src {
				t.Errorf("%q, no item: ok %v, got %q", at.pre+c.src, ok, got)
			}
		}
	}
	if got, ok := Append([]byte("t = { u = { l = [] } }\n"), []string{"t", "u", "l"}, []any{"x"}); !ok || string(got) != "t = { u = { l = [ \"x\" ] } }\n" {
		t.Errorf("two levels: ok %v, got %q", ok, got)
	}
}

func TestAppendNotOk(t *testing.T) {
	for _, src := range []string{
		"x = 1\n", "l = 1\n", "l = \"[ ]\"\n", "l = { a = [ 1 ] }\n", "[l]\na = 1\n", "[[l]]\na = 1\n", "[[x]]\n[t]\nl = []\n",
		"l = [ nan ]\n", "l = [ 1 ] x\n", "l = [ 1\n",
	} {
		if got, ok := Append([]byte(src), []string{"l"}, []any{"x"}); ok {
			t.Errorf("%q: ok, got %q", src, got)
		}
	}
	for _, src := range []string{"t = { l = 1 }\n", "t = { k = [ 1 ] }\n", "t = { l = { a = 1 } }\n", "t = [ { l = [] } ]\n"} {
		if got, ok := Append([]byte(src), []string{"t", "l"}, []any{"x"}); ok {
			t.Errorf("%q: ok, got %q", src, got)
		}
	}
	if got, ok := Append([]byte("l = []\n"), []string{"l"}, []any{nil}); ok {
		t.Errorf("null: ok, got %q", got)
	}
}

// A value in place of a table of dotted keys is not for this editor: the key
// next to the dotted keys is not valid TOML.
func TestSetOnDottedTable(t *testing.T) {
	for _, src := range []string{"# c\nd.e = 1\n", "d.a = 1\n", "x = 1\nd.e.f = 1\n"} {
		if out, ok := Set([]byte(src), []string{"d"}, decode(t, "5")); ok || out != nil {
			t.Errorf("%q: ok %v, %q", src, ok, out)
		}
	}
	if out, ok := Set([]byte("[t]\nd.a = 1\n"), []string{"t", "d"}, decode(t, "5")); ok || out != nil {
		t.Errorf("in a table: ok %v, %q", ok, out)
	}
}

// TestSetKeepsBlock: a new key in an empty table, or new values of the whole
// table, and then the removal of the table keep the comment block below it.
func TestSetKeepsBlock(t *testing.T) {
	for _, block := range []string{"# [later]\n# v = 2\n\n[z]\nb = 2\n", "# end\n"} {
		for _, c := range []struct {
			path  []string
			value string
		}{{[]string{"t", "k"}, "2"}, {[]string{"t"}, `{"k":2}`}} {
			out, ok := Set([]byte("[t]\n"+block), c.path, decode(t, c.value))
			if want := "[t]\nk = 2\n\n" + block; !ok || string(out) != want {
				t.Errorf("set %v: %v, got %q, want %q", c.path, ok, out, want)
			}
			if out, ok = Delete(out, []string{"t"}, true); !ok || string(out) != block {
				t.Errorf("set %v, then delete: %v, got %q, want %q", c.path, ok, out, block)
			}
		}
	}
}
