package target

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"

	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/report"
)

func TestAddTables(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "v.toml")
	text := "# Head.\nformat = 3\n\n[tools.a]\n# own\nx = 1\n"
	if err := os.WriteFile(file, []byte(text), 0o640); err != nil {
		t.Fatal(err)
	}
	run := func(dry, listOnly bool, names ...string) (*Env, string) {
		var b bytes.Buffer
		e := &Env{Report: report.NewReport(&b, report.Options{Prefix: "bootstrap"}), Pwd: dir, DryRun: dry}
		if code := e.AddTables(file, names, "", listOnly); code != fail.OK {
			t.Fatalf("code %d: %s", code, b.String())
		}
		return e, b.String()
	}
	// A dry run plans the file and writes nothing; check lists only.
	e, out := run(true, false, "m", "g")
	if b, _ := os.ReadFile(file); string(b) != text || len(e.Planned) != 1 || !strings.Contains(out, "[tools.m] would be added to v.toml") {
		t.Errorf("dry run: %q, planned %v, out %q", b, e.Planned, out)
	}
	e, out = run(false, true, "m")
	if b, _ := os.ReadFile(file); string(b) != text || len(e.Planned) != 0 || !strings.Contains(out, "[tools.m] would be added to v.toml") {
		t.Errorf("check: %q, planned %v, out %q", b, e.Planned, out)
	}
	_, out = run(false, false, "m", "g")
	b, _ := os.ReadFile(file)
	for _, want := range []string{"# Head.", "# own", "[tools.m]", "[tools.g]", "x = 1"} {
		if !strings.Contains(string(b), want) {
			t.Errorf("%q is missing:\n%s", want, b)
		}
	}
	if !strings.Contains(out, "[tools.g] added to v.toml") {
		t.Errorf("out = %q", out)
	}
	if st, _ := os.Stat(file); st.Mode().Perm() != 0o640 {
		t.Errorf("mode = %v", st.Mode().Perm())
	}
}

func TestAddTablesNewFile(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "macos.toml")
	var b bytes.Buffer
	e := &Env{Report: report.NewReport(&b, report.Options{Prefix: "bootstrap"}), Pwd: dir}
	if code := e.AddTables(file, []string{"m"}, "# New.\n\nformat = 3\n", false); code != fail.OK {
		t.Fatalf("code %d: %s", code, b.String())
	}
	got, _ := os.ReadFile(file)
	// The blank line after the header stays, so bootstrap_commit goes after
	// the header and the header stays on line 1.
	if !strings.HasPrefix(string(got), "# New.\n\nformat = 3\n") || !strings.Contains(string(got), "[tools.m]") {
		t.Errorf("new file = %q", got)
	}
	if code := e.RecordCommit(file, "bootstrap_commit", "abc", "", ""); code != fail.OK {
		t.Fatalf("record: code %d: %s", code, b.String())
	}
	got, _ = os.ReadFile(file)
	if !strings.HasPrefix(string(got), "# New.\n\nbootstrap_commit = \"abc\"\n") {
		t.Errorf("after record = %q", got)
	}
	// Without a head, a missing file is an error.
	if code := e.AddTables(filepath.Join(dir, "nope.toml"), []string{"m"}, "", false); code != fail.Other {
		t.Errorf("code = %d", code)
	}
}

func TestRecordCommitFormatBlock(t *testing.T) {
	cases := []struct{ name, in, want string }{
		// A format block with more keys after it: the key goes before them.
		{"keys", "# Head.\n\nformat = 4\n\ncore = 1\n", "# Head.\n\nformat = 4\n\n# c\nbootstrap_commit = \"abc\"\ncore = 1\n"},
		// Only tables after the format block: the key goes before format.
		{"tables", "# Head.\n\nformat = 4\n\n[tools.a]\n", "# Head.\n\n# c\nbootstrap_commit = \"abc\"\nformat = 4\n\n[tools.a]\n"},
		// No blank line after format: the key goes before format.
		{"no blank", "# Head.\n\nformat = 4\ncore = 1\n", "# Head.\n\n# c\nbootstrap_commit = \"abc\"\nformat = 4\ncore = 1\n"},
	}
	for _, c := range cases {
		dir := t.TempDir()
		file := filepath.Join(dir, "repo.toml")
		if err := os.WriteFile(file, []byte(c.in), 0o644); err != nil {
			t.Fatal(err)
		}
		var b bytes.Buffer
		e := &Env{Report: report.NewReport(&b, report.Options{Prefix: "bootstrap"}), Pwd: dir}
		if code := e.RecordCommit(file, "bootstrap_commit", "abc", "# c", ""); code != fail.OK {
			t.Fatalf("%s: code %d: %s", c.name, code, b.String())
		}
		if got, _ := os.ReadFile(file); string(got) != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestHasValue(t *testing.T) {
	cases := []struct {
		name, in string
		want     bool
	}{
		{"set", "a = 1\nbootstrap_commit = \"abc\"\n", true},
		{"crlf", "bootstrap_commit = \"abc\"\r\n", true},
		{"empty", "bootstrap_commit = \"\"\n", false},
		{"missing", "a = 1\n", false},
		{"in a table only", "[t]\nbootstrap_commit = \"abc\"\n", false},
	}
	dir := t.TempDir()
	for _, c := range cases {
		file := filepath.Join(dir, "v.toml")
		if err := os.WriteFile(file, []byte(c.in), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := HasValue(file, "bootstrap_commit"); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
	if HasValue(filepath.Join(dir, "nope.toml"), "bootstrap_commit") {
		t.Error("a missing file has a value")
	}
}

// TestTablesKeepOther: an edit that needs yq, in a file where yq would change
// or lose another value, gives code 2 and no write.
func TestTablesKeepOther(t *testing.T) {
	for _, in := range []string{
		"[install.jq]\nvia = \"a\"\n\n[install.\"*\"]\nvia = \"b\"\n",
		"[install.jq]\nvia = \"a\"\n\n[install.\"j?\"]\nvia = \"b\"\n",
		"[t.\"<<\"]\na = 1\n",
		"[t.\"[]\"]\na = 1\n",
	} {
		src := in + "\n[[l]]\nx = 1\n" // The line editor edits no array of tables.
		for name, edit := range map[string]func(*Env, string) fail.Code{
			"AddTables": func(e *Env, file string) fail.Code { return e.AddTables(file, []string{"m"}, "", false) },
			"SetTable":  func(e *Env, file string) fail.Code { return e.SetTable(file, "home", `{"folder":".."}`) },
		} {
			file := filepath.Join(t.TempDir(), "v.toml")
			if err := os.WriteFile(file, []byte(src), 0o644); err != nil {
				t.Fatal(err)
			}
			var b bytes.Buffer
			e := &Env{Report: report.NewReport(&b, report.Options{}), Pwd: filepath.Dir(file)}
			if code := edit(e, file); code != fail.Usage || !strings.Contains(b.String(), "v.toml: cannot change ") {
				t.Errorf("%s in %q: code %d: %s", name, in, code, b.String())
			}
			if got, _ := os.ReadFile(file); string(got) != src {
				t.Errorf("%s in %q: the file changed:\n%s", name, in, got)
			}
		}
	}
}

// TestSetTableText: yq evaluates no part of a text of the value.
func TestSetTableText(t *testing.T) {
	t.Setenv("CANARY", "s3cret")
	for n := 1; n <= 5; n++ {
		text := strings.Repeat(`\`, n) + "(strenv(CANARY))"
		value, _ := json.Marshal(map[string]string{"url": text})
		file := filepath.Join(t.TempDir(), "repo.toml")
		if err := os.WriteFile(file, []byte("# Head.\n\n[[l]]\nx = 1\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		var b bytes.Buffer
		e := &Env{Report: report.NewReport(&b, report.Options{}), Pwd: filepath.Dir(file)}
		if code := e.SetTable(file, "home", string(value)); code != fail.OK {
			t.Errorf("%s: code %d: %s", text, code, b.String())
		}
		var got struct{ Home struct{ URL string } }
		if _, err := toml.DecodeFile(file, &got); err != nil || got.Home.URL != text {
			t.Errorf("%s: %v, got %q", text, err, got.Home.URL)
		}
	}
}
