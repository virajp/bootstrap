package core

import (
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/repo"
	"github.com/virajp/bootstrap/cli/internal/source"
)

// checkEnv sets each variable that Check changes, and gives a function that
// fails the test when one is not as before.
func checkEnv(t *testing.T) func() {
	t.Helper()
	t.Setenv("BOOTSTRAP_CLONE", "/other/clone")
	t.Setenv("MISE_PROJECT_ROOT", "/other/root")
	t.Setenv("BOOTSTRAP_VALUES", "x") // t.Setenv puts the variable back.
	_ = os.Unsetenv("BOOTSTRAP_VALUES")
	return func() {
		t.Helper()
		if _, ok := os.LookupEnv("BOOTSTRAP_VALUES"); ok || os.Getenv("BOOTSTRAP_CLONE") != "/other/clone" || os.Getenv("MISE_PROJECT_ROOT") != "/other/root" {
			t.Error("Check did not put the environment back")
		}
	}
}

func TestCheckRepo(t *testing.T) {
	if _, err := exec.LookPath("mise"); err != nil {
		t.Skip("mise is not available")
	}
	sd := fixture(t, source.Repo, map[string]string{"a": repoTool, "b": repoTool + "selectable = false\n"},
		"[pack.base]\na = { required = true }\n", "format = 4\n\n[tools.a]\n")
	same := checkEnv(t)
	r := Check(sd, false)
	if r.Code != fail.OK || len(r.Stages) == 0 || r.Lines != nil || r.Warnings != nil {
		t.Errorf("valid: %+v", r)
	}
	same()
	writeTest(t, sd.EditFile(), "format = 4\n\n[tools.a]\n[tools.b]\n[tools.zz]\n")
	r = Check(sd, false)
	failed := slices.ContainsFunc(r.Stages, func(s repo.Stage) bool {
		return s.Status == repo.StageFail && len(s.Findings) > 0
	})
	if r.Code == fail.OK || !failed {
		t.Errorf("not valid: %+v", r)
	}
	if want := []string{"b is not selectable - remove [tools.b] from .config/bootstrap/tools.toml; a tool that needs it selects it"}; !slices.Equal(r.Warnings, want) {
		t.Errorf("warnings %q", r.Warnings)
	}
	same()
}

func TestCheckMac(t *testing.T) {
	sd := fixture(t, source.Macos, map[string]string{"a": ""}, "[pack.base]\na = { required = true }\n", "format = 2\n")
	t.Setenv("HOME", sd.Root)
	if err := os.MkdirAll(sd.Clone+"/"+source.CLIDir, 0o755); err != nil {
		t.Fatal(err)
	}
	same := checkEnv(t)
	r := Check(sd, true)
	if r.Code != fail.Usage || r.Stages != nil || r.Loose != nil || !strings.Contains(strings.Join(r.Lines, "\n"), "format = 2") {
		t.Errorf("an old format: %+v", r)
	}
	if n := len(r.Lines); n > 0 && r.Lines[n-1] == "" {
		t.Errorf("an empty last line: %q", r.Lines)
	}
	same()
}

func TestNotSelectable(t *testing.T) {
	sd := fixture(t, source.Macos, map[string]string{"base": "selectable = false\n", "u": "depends = [\"base\"]\n"}, "", "[tools.base]\n[tools.u]\n")
	want := []string{"base is not selectable - remove [tools.base] from macos.toml; a tool that needs it selects it"}
	if got := NotSelectable(sd); !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	sd.Values += ".gone"
	if got := NotSelectable(sd); got != nil {
		t.Errorf("no file: %q", got)
	}
}
