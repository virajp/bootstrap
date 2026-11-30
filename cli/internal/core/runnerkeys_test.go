package core

import (
	"reflect"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/source"
)

// TestPlanInitMainEnv: the repo.toml of init has main_env of the catalog as
// its environment.
func TestPlanInitMainEnv(t *testing.T) {
	rd := fixture(t, source.Repo, map[string]string{"a": "default_envs = [ \"base\" ]\ndepends = []\nroot_only = false\nenv_names = [ \"base\", \"ship\" ]\nmain_env = \"base\"\n"},
		"[pack.base]\na = { required = true }\n", "")
	(&fakeSync{}).install(t, rd)
	p, err := Plan(rd, List{Init: true}, Options{})
	if err != nil {
		t.Fatal(problems(err))
	}
	if repoNew := string(p.RepoNew); !strings.Contains(repoNew, `environments = [ "base" ]`) {
		t.Errorf("repo.toml:\n%s", repoNew)
	}
}

// TestInitEnvProblem: initEnv takes main_env of an index that opened with a
// problem unrelated to the env keys (a folder after zz-repo).
func TestInitEnvProblem(t *testing.T) {
	rd := fixture(t, source.Repo, map[string]string{
		"a":        "default_envs = [ \"base\" ]\ndepends = []\nroot_only = false\nenv_names = [ \"base\" ]\nmain_env = \"base\"\n",
		"zzz-late": "default_envs = [ \"base\" ]\ndepends = []\nroot_only = false\n",
	}, "", "")
	if _, err := (source.Source{Root: rd.Clone, Side: source.Repo}).Open(); err == nil {
		t.Fatal("the index opened with no problem")
	}
	if got := initEnv(rd.Clone); got != "base" {
		t.Errorf("initEnv = %q, want base", got)
	}
	if got := initEnv(""); got != "dev" {
		t.Errorf("initEnv without a clone = %q, want dev", got)
	}
}

// TestTaskNamesCommand: TaskNames runs the command of tasks of [runner].
func TestTaskNamesCommand(t *testing.T) {
	got, err := TaskNames(t.TempDir(), []string{"sh", "-c", `echo '[{"name":"b"},{"name":"a"}]'`})
	if err != nil || !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Errorf("names %v, %v", got, err)
	}
}
