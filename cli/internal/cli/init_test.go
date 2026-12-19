package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/migrate"
)

// TestMigrateEntries: the change list of a migration run marks a new, a
// changed and a removed file.
func TestMigrateEntries(t *testing.T) {
	dir := realTemp(t)
	if err := os.WriteFile(filepath.Join(dir, "old.toml"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	a := &app{stdout: &stdout, stderr: &stderr, pwd: dir}
	a.printChanges(a.migrateEntries([]migrate.Change{
		{Path: filepath.Join(dir, "new.toml")}, {Path: filepath.Join(dir, "old.toml")},
		{Path: filepath.Join(dir, "gone.toml"), Remove: true},
	}))
	want := "\nChanges\n  new     new.toml\n  changed old.toml\n  removed gone.toml\n\n"
	if stdout.String() != want {
		t.Errorf("got %q, want %q", stdout.String(), want)
	}
}

// TestDecision: a stop for a decision prints the rendered prompt in one
// block and gives code 6; with --json the prompt and the items go into the
// data.
func TestDecision(t *testing.T) {
	clone := realTemp(t)
	p := filepath.Join(clone, "repo/migrations/prompt.md.tmpl")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("Ask:<% range .items %> <% .question %><% end %>\nThen run <% .command %>.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	items := []migrate.Item{{Step: "repo/migrations/4.py", ID: "a", File: "x", Question: "keep x?"}}
	for _, asJSON := range []bool{false, true} {
		var stdout, stderr bytes.Buffer
		a := &app{stdout: &stdout, stderr: &stderr, json: asJSON}
		code := a.decision(clone, migrate.Repo, "bootstrap migrate", "/r", items, writeData{})
		if code != fail.Decision {
			t.Errorf("code %d, want 6", code)
		}
		if !strings.Contains(stdout.String(), "\nAsk: keep x?\nThen run bootstrap migrate.\n\n") {
			t.Errorf("stdout %q", stdout.String())
		}
		d, ok := a.data.(decisionData)
		if asJSON != ok || ok && (d.Prompt != "Ask: keep x?\nThen run bootstrap migrate.\n" || len(d.Items) != 1) {
			t.Errorf("json %v: data %+v", asJSON, a.data)
		}
	}
	var stderr bytes.Buffer
	a := &app{stdout: &stderr, stderr: &stderr}
	if code := a.decision(clone, migrate.Macos, "bootstrap mac migrate", "/h", items, writeData{}); code != fail.Usage {
		t.Errorf("a missing template: code %d, want 2", code)
	}
}
