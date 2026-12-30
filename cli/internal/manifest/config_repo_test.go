package manifest

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/report"
	"github.com/virajp/bootstrap/cli/internal/target"
)

// TestBadRow: the @config-repo segment of a manifest row. A Mac row can start
// with it; a repo row cannot; no row has it as another segment.
func TestBadRow(t *testing.T) {
	for _, c := range []struct {
		mode LinkMode
		path string
		bad  bool
	}{
		{Macos, "@config-repo/x", false},
		{Macos, "@config-repo/.claude/skills/s/SKILL.md", false},
		{Macos, "@config-repo", true},
		{Macos, "x/@config-repo/y", true},
		{Macos, "@config-repo/.git/x", true},
		{Macos, "@backup/x", false},
		{Macos, "@backup", true},
		{Macos, "x/@backup/y", true},
		{Macos, "@backup/@config-repo/x", true},
		{Macos, ".config/x", false},
		{Repo, "@config-repo/x", true},
		{Repo, "x/@config-repo/y", false},
		{Repo, "@backup/x", true},
		{Repo, "x/@backup/y", false},
		{Repo, ".config/x", false},
	} {
		if got := BadRow(c.mode, c.path); got != c.bad {
			t.Errorf("BadRow(%s, %q) = %v, want %v", c.mode, c.path, got, c.bad)
		}
	}
}

// TestReadConfigRepoRows: Read keeps a Mac @config-repo/ row, and skips the bad rows
// with a log line.
func TestReadConfigRepoRows(t *testing.T) {
	file := filepath.Join(t.TempDir(), "m.tsv")
	content := FirstLine + "\nt\t@config-repo/a.md\nt\tx/@config-repo/y\nt\tb.txt\n"
	if err := os.WriteFile(file, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		mode LinkMode
		want []Row
	}{
		{Macos, []Row{{"t", "@config-repo/a.md", ""}, {"t", "b.txt", ""}}},
		{Repo, []Row{{"t", "x/@config-repo/y", ""}, {"t", "b.txt", ""}}},
	} {
		var out bytes.Buffer
		e := &target.Env{Report: report.NewReport(&out, report.Options{Prefix: "bootstrap"})}
		rows, code := Read(e, c.mode, file, filepath.Dir(file))
		if code != 0 || !reflect.DeepEqual(rows, c.want) {
			t.Errorf("%s: rows = %v (code %d), want %v", c.mode, rows, code, c.want)
		}
		if !bytes.Contains(out.Bytes(), []byte("is not <tool><TAB><path> - skipped")) {
			t.Errorf("%s: no log line for the bad row: %q", c.mode, out.String())
		}
	}
}

// TestOldConfigRepoRow: Read gives an old Mac row @backup/<target> as
// @config-repo/<target>, also an item row, and Write writes the new form.
func TestOldConfigRepoRow(t *testing.T) {
	file := filepath.Join(t.TempDir(), "m.tsv")
	content := FirstLine + "\nt\t@backup/a.md\nt\t@backup/b.json\t{\"x\":1}\nt\tb.txt\n"
	if err := os.WriteFile(file, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	e := &target.Env{Report: report.NewReport(&out, report.Options{Prefix: "bootstrap"})}
	rows, code := Read(e, Macos, file, "")
	if want := []Row{{"t", "@config-repo/a.md", ""}, {"t", "@config-repo/b.json", `{"x":1}`}, {"t", "b.txt", ""}}; code != 0 || !reflect.DeepEqual(rows, want) {
		t.Fatalf("rows = %v (code %d), want %v", rows, code, want)
	}
	if code := Write(e, file, rows); code != 0 {
		t.Fatalf("write: code %d: %s", code, out.String())
	}
	got, err := os.ReadFile(file)
	if want := FirstLine + "\nt\t@config-repo/a.md\nt\t@config-repo/b.json\t{\"x\":1}\nt\tb.txt\n"; err != nil || string(got) != want {
		t.Errorf("the manifest is %q (%v), want %q", got, err, want)
	}
}
