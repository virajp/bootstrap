package core

import (
	"os"
	"path/filepath"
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
	if got := initEnv(""); got != "" {
		t.Errorf("initEnv without a clone = %q, want none", got)
	}
}

// TestTaskNamesCommand: TaskNames runs the command of tasks of [runner].
func TestTaskNamesCommand(t *testing.T) {
	got, err := TaskNames(t.TempDir(), []string{"sh", "-c", `echo '[{"name":"b"},{"name":"a"}]'`})
	if err != nil || !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Errorf("names %v, %v", got, err)
	}
}

// TestTaskNamesUndeclared: with no tasks of [runner], there is no task and
// no command runs (D7).
func TestTaskNamesUndeclared(t *testing.T) {
	got, err := TaskNames(t.TempDir(), nil)
	if err != nil || got == nil || len(got) != 0 {
		t.Errorf("names %#v, %v", got, err)
	}
}

// TestPlanInitNoMainEnv: with a catalog that declares no main_env, the
// repo.toml of init has no environments line (D8).
func TestPlanInitNoMainEnv(t *testing.T) {
	rd := fixture(t, source.Repo, map[string]string{"a": "default_envs = []\ndepends = []\nroot_only = false\nenv_names = [ \"base\" ]\n"},
		"[pack.base]\na = { required = true }\n", "")
	if got := initEnv(rd.Clone); got != "" {
		t.Errorf("initEnv = %q, want none", got)
	}
	plain := t.TempDir()
	for p, text := range map[string]string{
		"repo/categories.toml":    catalogFile,
		"repo/tools/a/tools.toml": catalogKeys + "default_envs = []\ndepends = []\nroot_only = false\n",
	} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(plain, p)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(plain, p), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if got := initEnv(plain); got != "" {
		t.Errorf("initEnv of a catalog with no env keys = %q, want none", got)
	}
}
