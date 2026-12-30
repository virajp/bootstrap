package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/virajp/bootstrap/cli/internal/fail"
)

// tomlRun runs `bootstrap toml <args>` in the folder <dir>, with the
// environment <env>.
func tomlRun(t *testing.T, dir string, env map[string]string, args ...string) (fail.Code, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	a := &app{stdout: &stdout, stderr: &stderr, getenv: func(k string) string { return env[k] }, pwd: dir}
	code := a.tomlCmd(args)
	return code, stdout.String(), stderr.String()
}

func realTemp(t *testing.T) string {
	t.Helper()
	d, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// TestTomlEdits: set, delete and table keep each comment, take a quoted part
// with dots and slashes, and write a new file.
func TestTomlEdits(t *testing.T) {
	src := "# the values\nformat = 4 # beside\n\n# the taps\n[install.\"virajp/tap/x\"]\nvia = \"formula\" # the via\n\n[tools.go]\nv.w = 1\n"
	cases := []struct {
		name string
		args []string
		want string
	}{
		{"set a string", []string{"set", "f.toml", `install."virajp/tap/x".via`, `"cask"`},
			strings.Replace(src, `via = "formula"`, `via = "cask"`, 1)},
		{"set an array", []string{"set", "f.toml", "format", `[1, "a"]`},
			strings.Replace(src, "format = 4", `format = [ 1, "a" ]`, 1)},
		{"set a dotted key", []string{"set", "f.toml", "tools.go.v.w", `2`},
			strings.Replace(src, "v.w = 1", "v.w = 2", 1)},
		{"set an object", []string{"set", "f.toml", "x", `{"a":true}`}, src + "\n[x]\na = true\n"},
		{"delete a key and its empty table", []string{"delete", "f.toml", `install."virajp/tap/x".via`},
			"# the values\nformat = 4 # beside\n\n# the taps\n[tools.go]\nv.w = 1\n"},
		{"make a table", []string{"table", "f.toml", `install.'a.b'`},
			strings.Replace(src, "via = \"formula\" # the via\n", "via = \"formula\" # the via\n\n[install.\"a.b\"]\n", 1)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := realTemp(t)
			p := filepath.Join(dir, "f.toml")
			if err := os.WriteFile(p, []byte(src), 0o600); err != nil {
				t.Fatal(err)
			}
			code, _, stderr := tomlRun(t, dir, nil, c.args...)
			if code != fail.OK {
				t.Fatalf("code %d: %s", code, stderr)
			}
			got, _ := os.ReadFile(p)
			if string(got) != c.want {
				t.Errorf("got\n%s\nwant\n%s", got, c.want)
			}
			if fi, _ := os.Stat(p); fi.Mode().Perm() != 0o600 {
				t.Errorf("mode %v, want 0600", fi.Mode().Perm())
			}
		})
	}
	dir := realTemp(t)
	if code, _, stderr := tomlRun(t, dir, nil, "set", "sub/new.toml", "a.b", `"x"`); code != fail.OK {
		t.Fatalf("a new file: code %d: %s", code, stderr)
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "sub/new.toml")); string(got) != "[a]\nb = \"x\"\n" {
		t.Errorf("a new file: %q", got)
	}
}

// TestTomlNoChange: a value that is there, a missing key to delete, and a
// table that is there write nothing; the file time stays.
func TestTomlNoChange(t *testing.T) {
	dir := realTemp(t)
	p := filepath.Join(dir, "f.toml")
	src := "a = 1\nb = [ \"x\" ]\nc = { d = 1.5 }\n\n[t]\nk = \"v\"\n"
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-time.Hour).Truncate(time.Second)
	if err := os.Chtimes(p, old, old); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"set", "f.toml", "a", "1"}, {"set", "f.toml", "b", `["x"]`}, {"set", "f.toml", "c", `{"d":1.5}`},
		{"set", "f.toml", "t.k", `"v"`}, {"delete", "f.toml", "nothing.here"}, {"table", "f.toml", "t"},
		{"table", "f.toml", "c"},
	} {
		if code, _, stderr := tomlRun(t, dir, nil, args...); code != fail.OK {
			t.Errorf("%v: code %d: %s", args, code, stderr)
		}
	}
	fi, _ := os.Stat(p)
	if got, _ := os.ReadFile(p); string(got) != src || !fi.ModTime().Equal(old) {
		t.Errorf("the file changed: %q, time %v", got, fi.ModTime())
	}
}

// TestTomlRefuses: a file outside the folder, a link, a link on the way, a
// bad path, a bad value (also one JSON value with text after it, as a yq
// operator), a value as a table, and a bad call are code 2.
func TestTomlRefuses(t *testing.T) {
	base := realTemp(t)
	dir := filepath.Join(base, "root")
	for _, d := range []string{dir, filepath.Join(base, "out")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, f := range []string{"root/f.toml", "out/o.toml"} {
		if err := os.WriteFile(filepath.Join(base, f), []byte("a = 1\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(dir, "f.toml"), filepath.Join(dir, "link.toml")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(base, "out"), filepath.Join(dir, "linkdir")); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"set", "../out/o.toml", "a", "2"}, {"set", filepath.Join(base, "out/o.toml"), "a", "2"},
		{"set", "link.toml", "a", "2"}, {"set", "linkdir/o.toml", "a", "2"},
		{"set", "f.toml", "a..b", "2"}, {"set", "f.toml", "a/b", "2"}, {"set", "f.toml", `"a`, "2"},
		{"set", "f.toml", "a", "nope"}, {"set", "f.toml", "a", `"x" | load("/etc/hosts")`},
		{"set", "f.toml", "a", `"x" | env(HOME)`}, {"set", "f.toml", "a", `1 2`}, {"table", "f.toml", "a"},
		{"set", "f.toml", "a"}, {"move", "f.toml", "a"}, {},
	} {
		if code, _, _ := tomlRun(t, dir, nil, args...); code != fail.Usage {
			t.Errorf("%v: code %d, want 2", args, code)
		}
	}
	if got, _ := os.ReadFile(filepath.Join(base, "out/o.toml")); string(got) != "a = 1\n" {
		t.Errorf("the file outside changed: %q", got)
	}
}

// TestTomlValuesRoot: a file below BOOTSTRAP_VALUES is a file of the call,
// also when that folder is a link outside the current folder.
func TestTomlValuesRoot(t *testing.T) {
	base := realTemp(t)
	home, configRepo := filepath.Join(base, "home"), filepath.Join(base, "config-repo")
	for _, d := range []string{home, configRepo} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(configRepo, filepath.Join(home, "values")); err != nil {
		t.Fatal(err)
	}
	env := map[string]string{"BOOTSTRAP_VALUES": filepath.Join(home, "values")}
	for _, f := range []string{filepath.Join(home, "values/macos.toml"), filepath.Join(configRepo, "macos.toml")} {
		if code, _, stderr := tomlRun(t, home, env, "set", f, "format", "3"); code != fail.OK {
			t.Errorf("%s: code %d: %s", f, code, stderr)
		}
	}
	if got, _ := os.ReadFile(filepath.Join(configRepo, "macos.toml")); string(got) != "format = 3\n" {
		t.Errorf("got %q", got)
	}
}

// TestTomlHelp: --help prints the usage of toml and exits 0.
func TestTomlHelp(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Run("1.0.0", []string{"toml", "--help"}, strings.NewReader(""), &stdout, &stderr)
	if code != fail.OK || !strings.Contains(stdout.String(), "bootstrap toml set <file> <path> <json-value>") {
		t.Errorf("code %d, stdout %q", code, stdout.String())
	}
}

// TestTomlPath: the parts of a key path.
func TestTomlPath(t *testing.T) {
	for in, want := range map[string]string{
		`a.b`: "a|b", `install."virajp/tap/x"`: "install|virajp/tap/x", `a.'b.c'.d`: "a|b.c|d",
		`"a\"b"`: `a"b`, ` a . b `: "a|b",
	} {
		got, err := tomlPath(in)
		if err != nil || strings.Join(got, "|") != want {
			t.Errorf("%s: %q (%v), want %s", in, got, err, want)
		}
	}
}

// TestTomlSetOnDottedTable: a value in place of a table of dotted keys goes
// through yq, and the file is valid TOML.
func TestTomlSetOnDottedTable(t *testing.T) {
	for _, c := range []struct{ src, path, want string }{
		{"# c\nd.e = 1\n", "d", "# c\nd = 5\n"},
		{"d.a = 1\nz = 1\n", "d", "d = 5\nz = 1\n"},
		{"[t]\nd.a = 1\n", "t.d", "[t]\nd = 5\n"},
	} {
		dir := realTemp(t)
		p := filepath.Join(dir, "f.toml")
		if err := os.WriteFile(p, []byte(c.src), 0o600); err != nil {
			t.Fatal(err)
		}
		if code, _, stderr := tomlRun(t, dir, nil, "set", "f.toml", c.path, "5"); code != fail.OK {
			t.Errorf("%q: code %d: %s", c.src, code, stderr)
		}
		if got, _ := os.ReadFile(p); string(got) != c.want {
			t.Errorf("%q:\n got %q\nwant %q", c.src, got, c.want)
		}
	}
}

// TestTomlKeepsOther: an edit that needs yq, in a file where yq would change or
// lose another value, gives code 2 and no write.
func TestTomlKeepsOther(t *testing.T) {
	for _, in := range []string{
		"[install.jq]\nvia = \"a\"\n\n[install.\"*\"]\nvia = \"evil\"\n",
		"[t.\"<<\"]\na = 1\n",
		"[t.\"[]\"]\na = 1\n",
		"a = 1\na = 2\n",
		"[t]\na = 1\n\n[t]\nb = 1\n",
	} {
		src := "d.e = 1\n" + in
		dir := realTemp(t)
		p := filepath.Join(dir, "f.toml")
		if err := os.WriteFile(p, []byte(src), 0o600); err != nil {
			t.Fatal(err)
		}
		if code, _, stderr := tomlRun(t, dir, nil, "set", "f.toml", "d", "5"); code != fail.Usage || strings.Contains(stderr, "cannot change the key") {
			t.Errorf("%q: code %d: %s", in, code, stderr)
		}
		if got, _ := os.ReadFile(p); string(got) != src {
			t.Errorf("%q: the file changed: %q", in, got)
		}
	}
}

// TestTomlNull: TOML has no null, so a null in the value gives code 2 and no
// write, also in a file that the line editor does not edit.
func TestTomlNull(t *testing.T) {
	for _, src := range []string{"a = 1\n", "a = 1\n\n[[l]]\nx = 1\n"} {
		for _, v := range []string{`null`, `[1, null]`, `{"x": null}`, `{"x": [{"y": null}], "z": 1}`} {
			dir := realTemp(t)
			p := filepath.Join(dir, "f.toml")
			if err := os.WriteFile(p, []byte(src), 0o600); err != nil {
				t.Fatal(err)
			}
			for _, path := range []string{"a", "b", "t.u"} {
				if code, _, stderr := tomlRun(t, dir, nil, "set", "f.toml", path, v); code != fail.Usage || !strings.Contains(stderr, "null") {
					t.Errorf("%q: %s = %s: code %d: %s", src, path, v, code, stderr)
				}
			}
			if got, _ := os.ReadFile(p); string(got) != src {
				t.Errorf("%q: %s: the file changed: %q", src, v, got)
			}
		}
	}
}
