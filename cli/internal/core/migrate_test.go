package core

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/migrate"
	"github.com/virajp/bootstrap/cli/internal/report"
	"github.com/virajp/bootstrap/cli/internal/source"
	"github.com/virajp/bootstrap/cli/internal/values"
)

// repoTool is the tools.toml text of the repo tool of a fixture.
const repoTool = "default_envs = [ \"dev\" ]\ndepends = []\nroot_only = false\n"

// oldRepo is a repo fixture with the old values file <old> and a commit on
// main.
func oldRepo(t *testing.T, old string) Side {
	t.Helper()
	sd := fixture(t, source.Repo, map[string]string{"a": "default_envs = [ \"dev\" ]\ndepends = []\nroot_only = false\n"},
		"[pack.base]\na = { required = true }\n", "")
	cmd := exec.Command("git", "-C", sd.Root, "-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false", "commit", "-q", "--allow-empty", "-m", "init")
	cmd.Env = GitEnv()
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git: %s", out)
	}
	writeTest(t, OldValuesOf(sd.Root), old)
	return sd
}

func writeTest(t *testing.T, p, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

const oldValues = `# The header.
format = 3
repo_name = "x"
environments = [ "dev" ]

[tools.a]
`

// stepClone adds the format step 5 of the repo side to the clone of <sd>:
// it writes a file and sets format = 5 in repo.toml, or stops with an item
// when <stop>.
func stepClone(t *testing.T, sd Side, stop bool) {
	t.Helper()
	body := "import os, re\n" +
		"p = os.path.join(os.environ['BOOTSTRAP_VALUES'], 'repo.toml')\n" +
		"t = open(p).read()\n" +
		"open(p, 'w').write(re.sub(r'(?m)^format = .*$', 'format = 5', t))\n" +
		"open('step.txt', 'w').write('ran\\n')\n"
	if stop {
		body = "print('BOOTSTRAP-ITEM {\"id\": \"x\", \"text\": \"decide x\"}')\nimport sys\nsys.exit(6)\n"
	}
	writeTest(t, filepath.Join(sd.Clone, "repo", "migrations", "5.py"), "#!/usr/bin/env python3\n# PATHS .\n"+body)
}

func TestStepsPending(t *testing.T) {
	sd := fixture(t, source.Repo, map[string]string{"a": repoTool}, "[pack.base]\na = { required = true }\n", "format = 4\n")
	if msg, err := StepsPending(sd); msg != "" || err != nil {
		t.Errorf("no step: %q %v", msg, err)
	}
	writeTest(t, values.RepoFile(sd.Values), "format = 3\nrepo_name = \"x\"\ncore_branches = [ \"main\" ]\n")
	msg, err := StepsPending(sd)
	if err != nil || !strings.Contains(msg, "has format = 3, and this bootstrap needs format = 4") {
		t.Errorf("old format: %q %v", msg, err)
	}
	err = PendingProblem(sd)
	if fail.CodeOf(err) != fail.Usage || problemFix(err) != migrate.Hint(migrate.Repo) {
		t.Errorf("problem: %v", err)
	}
	// A tool whose recorded version is below its catalog version.
	sd = fixture(t, source.Repo, map[string]string{"a": repoTool + "version = 2\n"}, "[pack.base]\na = { required = true }\n", "format = 4\n\n[tools.a]\n")
	writeTest(t, values.ManifestFile(sd.Values), "#version\ta\t1\n")
	if msg, err := StepsPending(sd); err != nil || !strings.Contains(msg, "the tool step a 1 to 2 did not run") {
		t.Errorf("tool step: %q %v", msg, err)
	}
	// File rows with no version row: the catch-up step from version 1 (D44).
	writeTest(t, values.ManifestFile(sd.Values), "a\tx.txt\n")
	if msg, err := StepsPending(sd); err != nil || !strings.Contains(msg, "the tool step a 1 to 2 did not run") {
		t.Errorf("file rows: %q %v", msg, err)
	}
	// No row of the tool: a new tool, no step.
	writeTest(t, values.ManifestFile(sd.Values), "b\tx.txt\n")
	if msg, err := StepsPending(sd); msg != "" || err != nil {
		t.Errorf("new tool: %q %v", msg, err)
	}
}

func TestWriteChangesUndo(t *testing.T) {
	dir := t.TempDir()
	keep, gone, made := filepath.Join(dir, "keep"), filepath.Join(dir, "gone"), filepath.Join(dir, "sub", "made")
	writeTest(t, keep, "old\n")
	writeTest(t, gone, "here\n")
	undo, err := WriteChanges([]Change{{Path: keep, Content: []byte("new\n")}, {Path: gone, Remove: true}, {Path: made, Content: []byte("x\n")}})
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(keep); string(b) != "new\n" || Exists(gone) || !Exists(made) {
		t.Fatalf("write: %q %v %v", b, Exists(gone), Exists(made))
	}
	if err := undo(); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(keep); string(b) != "old\n" || !Exists(gone) || Exists(made) || Exists(filepath.Dir(made)) {
		t.Errorf("undo: %q %v %v", b, Exists(gone), Exists(made))
	}
}

// A file that moves into a folder at its own path: the change list removes
// the file, then writes the part below it (the M42 move of test/golden to
// test/golden/50-local), and the undo puts the file back.
func TestWriteChangesFileToFolder(t *testing.T) {
	dir := t.TempDir()
	old, part := filepath.Join(dir, "golden"), filepath.Join(dir, "golden", "50-local")
	writeTest(t, old, "own\n")
	undo, err := WriteChanges([]Change{{Path: old, Remove: true}, {Path: part, Content: []byte("own\n")}})
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(part); string(b) != "own\n" {
		t.Fatalf("write: %q", b)
	}
	if err := undo(); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(old); string(b) != "own\n" {
		t.Errorf("undo: %q", b)
	}
}

func TestPlanMigrateRunsSteps(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 is not available")
	}
	sd := fixture(t, source.Repo, map[string]string{"a": repoTool}, "[pack.base]\na = { required = true }\n", "format = 4\n")
	stepClone(t, sd, false)
	(&fakeSync{}).install(t, sd)
	t.Setenv("BOOTSTRAP_CACHE", t.TempDir())
	// The clone has the format step 5: the engine needs format 4, so the
	// step is not pending, and Plan runs none.
	p, err := Plan(sd, List{Init: true}, Options{})
	if err != nil {
		t.Fatal(problems(err))
	}
	if p.Migrated || Exists(filepath.Join(sd.Root, "step.txt")) {
		t.Errorf("migrated = %v", p.Migrated)
	}
}

func TestCheckLayout(t *testing.T) {
	sd := oldRepo(t, oldValues)
	// D28: the old file alone stops each command but init.
	if err := CheckLayout(sd, false); fail.CodeOf(err) != fail.Usage || !strings.Contains(problemFix(err), "run bootstrap migrate") {
		t.Errorf("old form: %v", err)
	}
	if err := CheckLayout(sd, true); err != nil {
		t.Errorf("old form, init: %v", err)
	}
	// D29: both stop each command, init too.
	if err := os.MkdirAll(sd.Values, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, initCmd := range []bool{false, true} {
		if err := CheckLayout(sd, initCmd); fail.CodeOf(err) != fail.Usage || problemFix(err) != folderHint {
			t.Errorf("both, init %v: %v", initCmd, err)
		}
	}
	// D88: a folder without repo.toml stops each command but init.
	if err := os.Remove(OldValuesOf(sd.Root)); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(values.ToolsFile(sd.Values), []byte("format = 4\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := CheckLayout(sd, false); fail.CodeOf(err) != fail.Usage || !strings.Contains(err.Error(), "has no repo.toml") {
		t.Errorf("no repo.toml: %v", err)
	}
	if err := CheckLayout(sd, true); err != nil {
		t.Errorf("no repo.toml, init: %v", err)
	}
	// The Mac side has no folder.
	if err := CheckLayout(Side{Mac: true}, false); err != nil {
		t.Errorf("mac: %v", err)
	}
}

// problemFix gives the fix of the problem <err>.
func problemFix(err error) string {
	if p, ok := err.(*Problem); ok {
		return p.Fix
	}
	return ""
}

// TestMigrateStalePlanned runs the real sync of the repo side: the dry run
// of migrate reads the manifest of the values folder, so it lists the stale
// removals that the sync then makes (D94).
func TestMigrateStalePlanned(t *testing.T) {
	if _, err := exec.LookPath("mise"); err != nil {
		t.Skip("mise is not available")
	}
	sd := fixture(t, source.Repo, map[string]string{"a": "default_envs = [ \"dev\" ]\ndepends = []\nroot_only = false\n"},
		"[pack.base]\na = { required = true }\n", "format = 4\n\n[tools.a]\n")
	writeTest(t, values.ManifestFile(sd.Values), "a\tstale.txt\n")
	stale := filepath.Join(sd.Root, "stale.txt")
	text := "# Synced from bootstrap: a. Do not edit this file.\n"
	if err := os.WriteFile(stale, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	// The sync takes a clone with a commit.
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"add", "-A"}, {"-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false", "commit", "-q", "-m", "init"}} {
		cmd := exec.Command("git", append([]string{"-C", sd.Clone}, args...)...)
		cmd.Env = GitEnv()
		if b, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s", args, b)
		}
	}
	t.Setenv("MISE_PROJECT_ROOT", sd.Root)
	t.Setenv("PWD", sd.Root)
	t.Setenv("BOOTSTRAP_CLONE", sd.Clone)
	var out strings.Builder
	p, err := Plan(sd, List{Init: true}, Options{Stdout: &out, Stderr: &out})
	if err != nil {
		t.Fatalf("%v %v\n%s", err, problems(err), out.String())
	}
	var removed []string
	for _, f := range p.Files {
		if f.Kind == report.Removed {
			removed = append(removed, f.Path)
		}
	}
	if !reflect.DeepEqual(removed, []string{stale}) {
		t.Errorf("planned removals = %v, want %v", removed, []string{stale})
	}
	if code, putBack, _, err := Apply(p, Options{}); code != fail.OK || putBack || err != nil {
		t.Fatalf("apply: %d %v %v", code, putBack, err)
	}
	if Exists(stale) {
		t.Errorf("the sync did not remove %s", stale)
	}
	// Without a migration, the plan reads the manifest of the values folder.
	if err := os.WriteFile(stale, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(values.ManifestFile(sd.Values), []byte("a\tstale.txt\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if p, err = Plan(sd, List{Init: true}, Options{Stdout: &out, Stderr: &out}); err != nil {
		t.Fatalf("%v %v\n%s", err, problems(err), out.String())
	}
	removed = nil
	for _, f := range p.Files {
		if f.Kind == report.Removed {
			removed = append(removed, f.Path)
		}
	}
	if !reflect.DeepEqual(removed, []string{stale}) {
		t.Errorf("second plan: migrated = %v, removals = %v", p.Migrated, removed)
	}
	// A manifest that is a link stops the dry run, as it stops the sync.
	real := filepath.Join(sd.Root, "real.tsv")
	if err := os.WriteFile(real, []byte("a\tstale.txt\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(values.ManifestFile(sd.Values)); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(real, values.ManifestFile(sd.Values)); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if _, err = Plan(sd, List{Init: true}, Options{Stdout: &out, Stderr: &out}); err == nil {
		t.Errorf("a linked manifest: the plan did not stop\n%s", out.String())
	} else if !strings.Contains(out.String(), "the manifest is a link") {
		t.Errorf("a linked manifest: %v %v\n%s", err, problems(err), out.String())
	}
}

// TestRealPaths: an error that names the temporary copy of the values names
// the real values, and keeps its exit code (D60).
func TestRealPaths(t *testing.T) {
	tmp := t.TempDir()
	err := errors.Join(
		problem(fail.Usage, "packs in "+tmp+"/repo.toml is not a key", "fix "+tmp+"/repo.toml"),
		fail.New(fail.Other, "cannot read %s/tools.toml", tmp),
	)
	got := realPaths(err, tmp, "/real/.config/bootstrap")
	msg := got.Error()
	if strings.Contains(msg, tmp) {
		t.Errorf("the temporary path stays: %s", msg)
	}
	for _, want := range []string{"packs in /real/.config/bootstrap/repo.toml is not a key - fix /real/.config/bootstrap/repo.toml", "cannot read /real/.config/bootstrap/tools.toml"} {
		if !strings.Contains(msg, want) {
			t.Errorf("no %q in %s", want, msg)
		}
	}
	if fail.CodeOf(got) != fail.CodeOf(err) {
		t.Errorf("code %d, want %d", fail.CodeOf(got), fail.CodeOf(err))
	}
	if realPaths(nil, tmp, "/real") != nil {
		t.Error("a nil error is not nil")
	}
}

// TestWritesOutside: a change list with a file outside the values folder
// (also a removal) runs the check scripts in the sync of Apply, not in the
// dry run of the plan (repo.Unchecked).
func TestWritesOutside(t *testing.T) {
	inside := Change{Path: "/r/.config/bootstrap/tools.toml"}
	outside := Change{Path: "/r/.config/mise/conf.d/zz-repo/mise.dev.toml"}
	prefix := Change{Path: "/r/.config/bootstrap-other/x.toml"}
	for _, c := range []struct {
		name             string
		changes, removal []Change
		want             bool
	}{
		{"no change", nil, nil, false},
		{"the values folder only", []Change{inside}, nil, false},
		{"a file outside", []Change{inside, outside}, nil, true},
		{"a folder with the values folder as prefix", []Change{prefix}, nil, true},
		{"a removal outside", nil, []Change{outside}, true},
	} {
		p := &PlanResult{Side: Side{Values: "/r/.config/bootstrap"}, Changes: c.changes, Removal: c.removal}
		if got := p.writesOutside(); got != c.want {
			t.Errorf("%s: writesOutside = %v, want %v", c.name, got, c.want)
		}
	}
}
