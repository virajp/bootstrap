package source

import (
	"strings"
	"testing"
)

func TestWhen(t *testing.T) {
	all := FromMap(map[string]any{"git": map[string]any{"pair": true, "n": 1, "sub": map[string]any{"off": false}}}).(*Obj)
	if !When(all, nil, nil) {
		t.Error("When with no condition")
	}
	for path, want := range map[string]bool{
		"git.pair":     true,
		"!git.pair":    false,
		"git.n":        false,
		"git.sub.off":  false,
		"!git.sub.off": true,
		"git.nope":     false,
		"!nope.x.y":    true,
	} {
		if got := When(all, []string{path}, nil); got != want {
			t.Errorf("When(%q) = %v, want %v", path, got, want)
		}
	}
	if !When(nil, []string{"!a"}, nil) || When(nil, []string{"a"}, nil) {
		t.Error("When with no values")
	}
}

// The conditions of `when`: a test of a value and of an item of a list, each
// with a !, and the {name} of an expanded table.
func TestWhenList(t *testing.T) {
	all := FromMap(map[string]any{"a": map[string]any{"on": true, "s": "one", "items": []any{"one", "two", 3}, "run": []any{"web"}}}).(*Obj)
	web, api := map[string]any{"project": "web"}, map[string]any{"project": "api"}
	for _, c := range []struct {
		conds []string
		vars  map[string]any
		want  bool
	}{
		{nil, nil, true},
		{[]string{"a.on", "a.items:one"}, nil, true},
		{[]string{"a.on", "a.items:three"}, nil, false},
		{[]string{"!a.on", "a.items:one"}, nil, false},
		{[]string{"!a.items:one"}, nil, false},
		{[]string{"!a.items:three"}, nil, true},
		{[]string{"a.items"}, nil, false},
		{[]string{"a.items:3"}, nil, false},
		{[]string{"a.s:one"}, nil, false},
		{[]string{"!a.s:one"}, nil, true},
		{[]string{"a.nope:one"}, nil, false},
		{[]string{"!b.nope:one"}, nil, true},
		{[]string{"a.run:{project}"}, web, true},
		{[]string{"a.run:{project}"}, api, false},
		{[]string{"!a.run:{project}"}, web, false},
		{[]string{"!a.run:{project}"}, api, true},
		{[]string{"a.run:{project}"}, nil, true},
		{[]string{"!a.run:{project}"}, nil, true},
		{[]string{"!a.on", "a.run:{project}"}, nil, false},
	} {
		if got := When(all, c.conds, c.vars); got != c.want {
			t.Errorf("When(%q, %v) = %v, want %v", c.conds, c.vars, got, c.want)
		}
	}
}

// The forms of `when` of an entry, on each side.
func TestWhenEntry(t *testing.T) {
	const cond = `when: '%s' must be a value path <path> or <path>:<item>, with an optional ! at the start - an item is [a-z0-9][a-z0-9-]* or one {name}`
	bad := func(c string) string { return " " + strings.Replace(cond, "%s", c, 1) }
	for _, c := range []struct {
		when string
		each bool
		side Side
		want string // The message after the entry, or empty.
	}{
		{`"a.on"`, false, Repo, ""},
		{`["a.on", "!a.items:one-2"]`, false, Repo, ""},
		{`["a.on", "a.items:one"]`, false, Macos, ""},
		{`["a.run:{project}", "a.on"]`, true, Repo, ""},
		{`[]`, false, Repo, " when must be a non-empty list of conditions"},
		{`["a.on", 1]`, false, Repo, " when must be a non-empty list of conditions"},
		{`["a.on", "a.on"]`, false, Repo, " when has 'a.on' two times"},
		{`["a..on"]`, false, Repo, bad("a..on")},
		{`["!!a.on"]`, false, Repo, bad("!!a.on")},
		{`["a.items:"]`, false, Repo, bad("a.items:")},
		{`[":one"]`, false, Repo, bad(":one")},
		{`["a.items:One"]`, false, Repo, bad("a.items:One")},
		{`["a.items:one:two"]`, false, Repo, bad("a.items:one:two")},
		{`["a.items:x-{project}"]`, true, Repo, bad("a.items:x-{project}")},
		{`["a.{project}:x"]`, true, Repo, bad("a.{project}:x")},
		{`["!a.{project}:x"]`, true, Repo, bad("!a.{project}:x")},
		{`"a.items:one"`, false, Repo, ": a test of a list item needs the list form of when"},
		{`"!a.items:one"`, false, Macos, ": a test of a list item needs the list form of when"},
		{`["a.run:{project}"]`, false, Repo, " when: the {name} of 'a.run:{project}' is not a part of each"},
		{`["a.run:{kind}"]`, true, Repo, " when: the {name} of 'a.run:{kind}' is not a part of each"},
		{`["a.run:{value}"]`, true, Repo, " when: the {name} of 'a.run:{value}' is not a part of each"},
		{`["a.run:{project}"]`, false, Macos, " when: the {name} of 'a.run:{project}' is for repo tools only"},
	} {
		root := t.TempDir()
		side, key, extra, head := string(c.side), "x", "", "summary = \"T\"\ncategory = \"core\"\n"
		if c.side == Repo {
			head = lspTool("")
		}
		if c.each {
			key, extra = "x/{project}", "each = \"projects.{project}\"\nmode = \"template\"\n"
		}
		write(t, root, map[string]string{
			side + "/categories.toml":    "[category.core]\ntitle = \"Core\"\n",
			side + "/tools/a/tools.toml": head + "tasks_root = \".config/mise/tasks\"\n[tasks.\"" + key + "\"]\nsource = \"x\"\n" + extra + "when = " + c.when + "\n",
			side + "/tools/a/tasks/x":    "x",
		})
		_, err := Source{Root: root, Side: c.side}.Open()
		var got []string
		for _, e := range Messages(err) {
			got = append(got, e.Msg)
			if e.Code != 2 {
				t.Errorf("when = %s: code %d", c.when, e.Code)
			}
		}
		want := ""
		if c.want != "" {
			want = side + "/tools/a/tools.toml: [tasks.\"" + key + "\"]" + c.want
		}
		if strings.Join(got, "|") != want {
			t.Errorf("when = %s: %q, want %q", c.when, got, want)
		}
	}
}

func TestParsePerm(t *testing.T) {
	for p, want := range map[string]int{"700": 0o700, "0644": 0o644, "4755": 0o4755} {
		if m, ok := ParsePerm(p); !ok || int(m) != want {
			t.Errorf("ParsePerm(%q) = %o, %v", p, m, ok)
		}
	}
	for _, p := range []string{"", "7", "800", "07777x", "abc"} {
		if _, ok := ParsePerm(p); ok {
			t.Errorf("ParsePerm(%q) ok", p)
		}
	}
}
