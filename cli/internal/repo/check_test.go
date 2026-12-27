package repo

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/values"
)

// checkRepo writes a repo with <repoToml> and <toolsToml> in its values
// folder, sets the environment of a check without a clone, and gives its
// root.
func checkRepo(t *testing.T, repoToml, toolsToml string) string {
	t.Helper()
	root, bin := t.TempDir(), t.TempDir()
	writeFile(t, values.RepoFile(values.FolderOf(root)), repoToml)
	writeFile(t, values.ToolsFile(values.FolderOf(root)), toolsToml)
	// lookPath needs a mise; the check does not run it.
	if err := os.WriteFile(filepath.Join(bin, "mise"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	for k, v := range map[string]string{
		"MISE_PROJECT_ROOT": root, "PWD": root, "BOOTSTRAP_VALUES": "", "BOOTSTRAP_CLONE": "",
		"BOOTSTRAP_VERBOSE": "", "NO_COLOR": "1", "PATH": bin + ":" + os.Getenv("PATH"),
	} {
		t.Setenv(k, v)
	}
	return root
}

// statuses gives the name and the status of each stage, as "name=status".
func statuses(stages []Stage) string {
	var out []string
	for _, s := range stages {
		out = append(out, s.Name+"="+s.Status)
	}
	return strings.Join(out, " ")
}

// stageOf gives the stage <name> of <stages>.
func stageOf(t *testing.T, stages []Stage, name string) Stage {
	t.Helper()
	for _, s := range stages {
		if s.Name == name {
			return s
		}
	}
	t.Fatalf("no stage %s in %s", name, statuses(stages))
	return Stage{}
}

// runCheck runs Check and Run --check on the same repo, and gives the
// stages, the lines outside a stage, the code and the lines of Check. The
// lines of the two runs must be the same.
func runCheck(t *testing.T) ([]Stage, []Finding, fail.Code, string) {
	t.Helper()
	var out, errs, plainOut, plainErrs bytes.Buffer
	stages, loose, code := Check(&out, &errs)
	plainCode := Run([]string{"--check"}, &plainOut, &plainErrs)
	if code != plainCode || out.String() != plainOut.String() || errs.String() != plainErrs.String() {
		t.Errorf("Check: code %d, stderr %q; Run: code %d, stderr %q", code, errs.String(), plainCode, plainErrs.String())
	}
	return stages, loose, code, errs.String()
}

func TestCheckPass(t *testing.T) {
	checkRepo(t, repoHead+"environments = [\"dev\"]\n", "format = 4\n")
	stages, loose, code, errText := runCheck(t)
	if code != fail.OK || len(loose) != 0 {
		t.Fatalf("code %d, loose %+v, stderr %q", code, loose, errText)
	}
	want := "envs=pass values=pass old-forms=pass env-rules=pass core-tools=pass overrides=pass members=pass releases=pass packs=pass projects=pass scripts=pass project-links=pass"
	if got := statuses(stages); got != want {
		t.Errorf("stages %s, want %s", got, want)
	}
	// Without a clone, the scripts stage passes with one warning.
	f := stageOf(t, stages, "scripts").Findings
	if len(f) != 1 || f[0].Severity != SevWarning || f[0].Code != fail.OK || !strings.Contains(f[0].Message, "no clone of bootstrap") {
		t.Errorf("scripts findings %+v", f)
	}
	if f := stageOf(t, stages, "envs").Findings; f == nil || len(f) != 0 {
		t.Errorf("envs findings %#v, want an empty list", f)
	}
}

func TestCheckFailAndSkipped(t *testing.T) {
	clone := declaredClone(t, "")
	checkRepo(t, repoHead+"environments = [\"prod\"]\n", "format = 4\n")
	t.Setenv("BOOTSTRAP_CLONE", clone)
	stages, _, code, errText := runCheck(t)
	if code != fail.Usage {
		t.Fatalf("code %d, stderr %q", code, errText)
	}
	want := "envs=fail values=pass old-forms=pass env-rules=skipped core-tools=pass overrides=pass members=pass releases=pass packs=pass projects=pass scripts=skipped project-links=skipped"
	if got := statuses(stages); got != want {
		t.Errorf("stages %s, want %s", got, want)
	}
	envs := stageOf(t, stages, "envs")
	if len(envs.Findings) == 0 || envs.Findings[0].Code != fail.Usage || envs.Findings[0].Severity != SevError {
		t.Errorf("envs findings %+v", envs.Findings)
	}
	for _, name := range []string{"env-rules", "scripts"} {
		if s := stageOf(t, stages, name); s.Status != StageSkipped || len(s.Findings) != 0 {
			t.Errorf("stage %+v, want skipped", s)
		}
	}
}

func TestCheckUnknownKey(t *testing.T) {
	checkRepo(t, repoHead+"unknown_key = 1\n", "format = 4\n")
	stages, loose, code, errText := runCheck(t)
	if code != fail.Usage || len(loose) != 0 {
		t.Fatalf("code %d, loose %+v, stderr %q", code, loose, errText)
	}
	want := "envs=pass values=fail old-forms=skipped env-rules=skipped core-tools=pass overrides=pass members=pass releases=pass packs=pass projects=skipped scripts=skipped project-links=skipped"
	if got := statuses(stages); got != want {
		t.Errorf("stages %s, want %s", got, want)
	}
	f := stageOf(t, stages, "values").Findings
	if len(f) != 1 || f[0].Code != fail.Usage || f[0].Severity != SevError ||
		f[0].Path != ".config/bootstrap/repo.toml" || !strings.Contains(f[0].Message, "unknown_key") {
		t.Errorf("values findings %+v", f)
	}
}

func TestCheckEarlyFailure(t *testing.T) {
	root := checkRepo(t, repoHead, "format = 4\n")
	if err := os.Remove(values.ToolsFile(values.FolderOf(root))); err != nil {
		t.Fatal(err)
	}
	stages, loose, code, _ := runCheck(t)
	if code != fail.Usage || stages != nil || len(loose) != 1 || loose[0].Severity != SevError ||
		!strings.Contains(loose[0].Message, "tools.toml not found") {
		t.Errorf("code %d, stages %+v, loose %+v", code, stages, loose)
	}
}

func TestCheckCoreTools(t *testing.T) {
	checkRepo(t, repoHead+"environments = [\"dev\"]\ncore_tools = [\"x\"]\n", "format = 4\n")
	stages, loose, code, errText := runCheck(t)
	if len(loose) != 0 || !strings.Contains(errText, "core_tools in") {
		t.Fatalf("code %d, loose %+v, stderr %q", code, loose, errText)
	}
	s := stageOf(t, stages, "core-tools")
	if s.Status != StagePass || len(s.Findings) != 1 || s.Findings[0].Severity != SevWarning ||
		s.Findings[0].Code != fail.OK || s.Findings[0].Path != ".config/bootstrap/repo.toml" ||
		!strings.Contains(s.Findings[0].Message, "core_tools in") {
		t.Errorf("core-tools stage %+v", s)
	}
}

func TestCheckUnnamedPart(t *testing.T) {
	// D10: without BOOTSTRAP_CLONE, check skips the NN- check, and the one
	// warning of the scripts stage says so; code 0.
	root := checkRepo(t, repoHead+"environments = [\"dev\"]\n", "format = 4\n")
	p := root + "/.config/mise/tasks/code/lint/mylint"
	writeFile(t, p, "#!/bin/bash\n")
	if err := os.Chmod(p, 0o755); err != nil {
		t.Fatal(err)
	}
	stages, _, code, errText := runCheck(t)
	if code != fail.OK {
		t.Fatalf("code %d, stderr %q", code, errText)
	}
	if s := stageOf(t, stages, "old-forms"); s.Status != StagePass || len(s.Findings) != 0 {
		t.Errorf("old-forms stage %+v", s)
	}
	f := stageOf(t, stages, "scripts").Findings
	if len(f) != 1 || f[0].Severity != SevWarning || f[0].Code != fail.OK ||
		f[0].Message != "no clone of bootstrap - the check scripts of the tools and the NN- check of the task groups were skipped" {
		t.Errorf("scripts findings %+v", f)
	}
}

// partsClone writes a clone whose tool m declares the tasks root
// .config/mise/tasks, has the keys <keys> and ships the task
// code/check/_default, which dispatches code/check (D2, D6). It gives the
// clone.
func partsClone(t *testing.T, keys string) string {
	t.Helper()
	clone := t.TempDir()
	writeFile(t, filepath.Join(clone, "cli", "VERSION"), "0.0.1\n")
	writeFile(t, filepath.Join(clone, "repo", "categories.toml"), "[category.core]\ntitle = \"Core\"\n")
	writeFile(t, filepath.Join(clone, "repo", "packs.toml"), "[pack.base]\n")
	writeFile(t, filepath.Join(clone, "repo", "tools", "m", "tools.toml"), contribKeys+"tasks_root = \".config/mise/tasks\"\n"+keys+
		"\n[tasks.\"code/check/_default\"]\nsource = \"check\"\ndispatches = [ \"code/check\" ]\n")
	writeFile(t, filepath.Join(clone, "repo", "tools", "m", "tasks", "check"), "#!/bin/bash\n")
	return clone
}

func TestCheckUnnamedPartDeclared(t *testing.T) {
	// D6 and D10: with BOOTSTRAP_CLONE, the groups and the part rule are
	// those of the catalog, and the warning names the pattern and its tool.
	root := checkRepo(t, repoHead+"environments = [\"dev\"]\n", "format = 4\n")
	for _, rel := range []string{"code/check/mycheck", "code/check/p1-ok", "code/lint/mylint"} {
		p := root + "/.config/mise/tasks/" + rel
		writeFile(t, p, "#!/bin/bash\n")
		if err := os.Chmod(p, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("BOOTSTRAP_CLONE", partsClone(t, "part_pattern = \"^p[0-9]-\"\n"))
	stages, _, _, errText := runCheck(t)
	s := stageOf(t, stages, "old-forms")
	if s.Status != StagePass || len(s.Findings) != 1 || s.Findings[0].Severity != SevWarning ||
		!strings.Contains(s.Findings[0].Message, ".config/mise/tasks/code/check/mycheck has no name that matches ^p[0-9]- (part_pattern of m), so its dispatcher does not run it") {
		t.Errorf("old-forms stage %+v, stderr %q", s, errText)
	}
	// A catalog that does not open: old-forms reports no catalog error and
	// skips the NN- check (D10); the scripts stage reports the error.
	t.Setenv("BOOTSTRAP_CLONE", partsClone(t, "part_pattern = \"(\"\n"))
	stages, _, _, errText = runCheck(t)
	s = stageOf(t, stages, "old-forms")
	if s.Status != StagePass || len(s.Findings) != 0 {
		t.Errorf("a bad catalog: old-forms stage %+v, stderr %q", s, errText)
	}
	if sc := stageOf(t, stages, "scripts"); sc.Status != StageFail || !strings.Contains(errText, "part_pattern '(' is not a regular expression") {
		t.Errorf("a bad catalog: scripts stage %+v, stderr %q", sc, errText)
	}
}

// TestCheckOwnPacks: each problem but a loop is a warning of the packs
// stage with the code 0, with a clone and with no clone.
func TestCheckOwnPacks(t *testing.T) {
	clone := declaredClone(t, "")
	for _, c := range []struct {
		name, text, clone string
		want              []string
	}{
		{"broken", "[pack.p\n", clone, []string{"cannot read "}},
		{"not valid", "x = 1\n[pack.p]\nnope = {}\n[pack.q]\nown = {}\n", clone, []string{"x is not a key of the own packs", "nope is not a bootstrap tool (named in pack p)"}},
		{"names, no clone", "[pack.p]\n\"..\" = {}\n[pack.q]\n\"m\\u001b\\n[OK]\" = {}\n", "",
			[]string{`".." is not a bootstrap tool (named in pack p)`, `"m\x1b\n[OK]" is not a bootstrap tool (named in pack q)`}},
		{"names", "\"t\\u001b\" = 1\n[pack.\"n\\u001b\\n[OK]\"]\n[pack.p]\n\"..\" = {}\n[pack.q]\nA = {}\n[pack.r]\n\"a/files\" = {}\n[pack.s]\n\".\" = {}\n", clone,
			[]string{`"t\x1b" is not a key`, `[pack."n\x1b\n[OK]"] is not a name of a pack`, `".." is not a bootstrap tool`, "A is not a bootstrap tool", `"a/files" is not a bootstrap tool`, `"." is not a bootstrap tool`}},
		{"no clone", "[pack.p]\nnope = {}\n[pack.q]\nnope = 1\n", "", []string{"[pack.q] nope must be a table"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := checkRepo(t, repoHead+"environments = [\"base\"]\n", "format = 4\n")
			t.Setenv("BOOTSTRAP_CLONE", c.clone)
			writeFile(t, values.PacksFile(values.FolderOf(root)), c.text)
			stages, _, _, _ := runCheck(t)
			s := stageOf(t, stages, "packs")
			if s.Status != StagePass || len(s.Findings) != len(c.want) {
				t.Fatalf("stage %+v", s)
			}
			for i, f := range s.Findings {
				if f.Severity != SevWarning || f.Code != fail.OK || f.Path != ".config/bootstrap/packs.toml" || !strings.Contains(f.Message, c.want[i]) {
					t.Errorf("finding %+v", f)
				}
			}
		})
	}
}

// TestCheckOwnPacksLoop: a loop of own packs is one error with code 2, with a
// clone and with no clone. A pack that names it, and each other problem, stays
// a warning.
func TestCheckOwnPacksLoop(t *testing.T) {
	const two = "[pack.p]\n\"pack:q\" = {}\n[pack.q]\n\"pack:p\" = {}\n"
	base := declaredClone(t, "")
	for _, c := range []struct {
		name, text, clone string
		errors, warnings  []string
	}{
		{"a loop", two, base, []string{"a pack loop: p -> q -> p"}, nil},
		{"a loop, no clone", two, "", []string{"a pack loop: p -> q -> p"}, nil},
		{"two loops", two + "[pack.x]\n\"pack:y\" = {}\n[pack.y]\n\"pack:z\" = {}\n[pack.z]\n\"pack:x\" = {}\n", base,
			[]string{"a pack loop: p -> q -> p", "a pack loop: x -> y -> z -> x"}, nil},
		{"two loops with one pack in both", two + "\"pack:r\" = {}\n[pack.r]\n\"pack:q\" = {}\n", base,
			[]string{"a pack loop: p -> q -> p", "a pack loop: r -> q -> r"}, nil},
		{"itself", "[pack.p]\n\"pack:p\" = {}\n", base, []string{"a pack loop: p -> p"}, nil},
		{"a pack that names a loop, and another problem", "x = 1\n" + two + "nope = {}\n[pack.r]\n\"pack:p\" = {}\n", base,
			[]string{"a pack loop: p -> q -> p"},
			[]string{"x is not a key of the own packs", "nope is not a bootstrap tool (named in pack q)", "the own pack r is left out"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := checkRepo(t, repoHead+"environments = [\"base\"]\n", "format = 4\n")
			t.Setenv("BOOTSTRAP_CLONE", c.clone)
			writeFile(t, values.PacksFile(values.FolderOf(root)), c.text)
			stages, _, code, errText := runCheck(t)
			s := stageOf(t, stages, "packs")
			if code != fail.Usage || s.Status != StageFail || strings.Contains(errText, " is valid") {
				t.Errorf("code %d, stage %s, stderr %q", code, s.Status, errText)
			}
			var errs, warns []Finding
			for _, f := range s.Findings {
				if f.Severity == SevError {
					errs = append(errs, f)
				} else {
					warns = append(warns, f)
				}
			}
			if len(errs) != len(c.errors) || len(warns) != len(c.warnings) {
				t.Fatalf("findings %+v", s.Findings)
			}
			for i, f := range errs {
				if f.Code != fail.Usage || f.Path != ".config/bootstrap/packs.toml" || !strings.Contains(f.Message, c.errors[i]+" - ") {
					t.Errorf("error %+v", f)
				}
			}
			for i, f := range warns {
				if f.Code != fail.OK || !strings.Contains(f.Message, c.warnings[i]) {
					t.Errorf("warning %+v", f)
				}
			}
		})
	}
}

// TestCheckRecordedPacks: a recorded name that is not a pack is an error of the
// scripts stage; with no clone, check examines no name (D5).
func TestCheckRecordedPacks(t *testing.T) {
	clone := declaredClone(t, "")
	for _, c := range []struct{ name, packs, own, clone, want string }{
		{"a catalog pack, broken own packs", "base", "[pack.p\n", clone, ""},
		{"an own pack that is not valid", "p", "[pack.p]\nnope = {}\n", clone, ""},
		{"an unknown name", "x", "", clone, "bootstrap/repo.toml names x, which is not a pack of bootstrap or of this repository - remove it, or add the own pack"},
		{"an unknown name, broken own packs", "p", "[pack.p\n", clone, "bootstrap/packs.toml: toml: "},
		{"an unknown name, no clone", "x", "", "", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := checkRepo(t, repoHead+"environments = [\"base\"]\n[projects.web]\nfolder = \".\"\npacks = [ \""+c.packs+"\" ]\n", "format = 4\n")
			t.Setenv("BOOTSTRAP_CLONE", c.clone)
			writeFile(t, values.PacksFile(values.FolderOf(root)), c.own)
			stages, _, code, errText := runCheck(t)
			s := stageOf(t, stages, "scripts")
			if c.want == "" {
				if code != fail.OK || s.Status != StagePass {
					t.Errorf("code %d, stage %+v, stderr %q", code, s, errText)
				}
				return
			}
			if code != fail.Usage || s.Status != StageFail || len(s.Findings) != 1 || !strings.Contains(s.Findings[0].Message, c.want) {
				t.Errorf("code %d, stage %+v, stderr %q", code, s, errText)
			}
		})
	}
}
