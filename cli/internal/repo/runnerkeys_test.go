package repo

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/fail"
)

// declaredKeys are the keys of the tool own of the declared clone: the
// environments base and ship, with base as the main environment.
const declaredKeys = "summary = \"A tool\"\ncategory = \"core\"\ndefault_envs = [\"base\", \"ship\"]\ndepends = []\nroot_only = false\nenv_names = [\"base\", \"ship\"]\nmain_env = \"base\"\n"

// declaredClone writes a git clone with the tool own, which declares
// env_names, main_env and <rest>.
func declaredClone(t *testing.T, rest string) string {
	t.Helper()
	clone := t.TempDir()
	writeFile(t, filepath.Join(clone, "cli", "VERSION"), "0.0.1\n")
	writeFile(t, filepath.Join(clone, "repo", "categories.toml"), "[category.core]\ntitle = \"Core\"\n")
	writeFile(t, filepath.Join(clone, "repo", "packs.toml"), "[pack.base]\n")
	writeFile(t, filepath.Join(clone, "repo", "tools", "own", "tools.toml"), declaredKeys+rest)
	for _, args := range [][]string{
		{"init", "-q", "-b", "main"}, {"add", "-A"},
		{"-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false", "commit", "-q", "-m", "c"},
	} {
		if out, err := exec.Command("git", append([]string{"-C", clone}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s", args, out)
		}
	}
	return clone
}

// TestCheckDeclaredEnvs: with BOOTSTRAP_CLONE, the envs and env-rules stages
// of check read the environment names and the main environment of the
// catalog (D9), with the texts of today (D8).
func TestCheckDeclaredEnvs(t *testing.T) {
	clone := declaredClone(t, "")
	for _, c := range []struct{ envs, tools, stage, want string }{
		{"environments = [\"base\", \"ship\"]\n", "format = 4\n", "", ""},
		{"environments = [\"dev\"]\n", "format = 4\n", "envs", "bootstrap/repo.toml is not one of base, ship"},
		{"environments = [\"ship\"]\n", "format = 4\n", "envs", "bootstrap/repo.toml must include base"},
		{"environments = [\"base\", \"ship\"]\n", "format = 4\n[tools.own]\nenv = [\"ship\"]\n", "env-rules", "bootstrap/tools.toml has no base - each tool must be in base, for example env = [\"base\", \"ship\"]"},
		{"environments = [\"base\"]\n", "format = 4\n[tools.own]\nenv = [\"dev\"]\n", "env-rules", "bootstrap/tools.toml: 'dev' is not one of base, ship"},
		{"", "format = 4\n", "envs", "lists no environments - using base only; add environments = [\"base\", ...]"},
	} {
		t.Run(c.want, func(t *testing.T) {
			checkRepo(t, repoHead+c.envs, c.tools)
			t.Setenv("BOOTSTRAP_CLONE", clone)
			var out, errs bytes.Buffer
			stages, _, _ := Check(&out, &errs)
			for _, name := range []string{"envs", "env-rules"} {
				st := stageOf(t, stages, name)
				var msgs []string
				for _, f := range st.Findings {
					msgs = append(msgs, f.Message)
				}
				text := strings.Join(msgs, "\n")
				if name == c.stage {
					if !strings.Contains(text, c.want) {
						t.Errorf("stage %s: %q, want %q", name, text, c.want)
					}
				} else if st.Status == StageFail {
					t.Errorf("stage %s fails: %q", name, text)
				}
			}
		})
	}
}

// TestCheckDeclaredEnvsProblem: an index that opens with a problem outside
// the env keys (a tool folder after own_folder) still gives the environment
// names and the main environment to the envs stage of check (D9).
func TestCheckDeclaredEnvsProblem(t *testing.T) {
	clone := declaredClone(t, "\n[runner]\nown_folder = \"zz-repo\"\n")
	writeFile(t, filepath.Join(clone, "repo", "tools", "zzz-late", "tools.toml"), "summary = \"A tool\"\ncategory = \"core\"\ndefault_envs = [\"base\"]\ndepends = []\nroot_only = false\n")
	checkRepo(t, repoHead+"environments = [\"ship\"]\n", "format = 4\n")
	t.Setenv("BOOTSTRAP_CLONE", clone)
	var out, errs bytes.Buffer
	stages, _, _ := Check(&out, &errs)
	var msgs []string
	for _, f := range stageOf(t, stages, "envs").Findings {
		msgs = append(msgs, f.Message)
	}
	if text := strings.Join(msgs, "\n"); !strings.Contains(text, "must include base") {
		t.Errorf("envs: %q, want the main environment base", text)
	}
}

// TestCheckDeclaredEnvsBadMain: an index whose main_env is not one of its
// env_names keeps env_names but no main_env, so check takes neither from it
// and checks only that environments is a list of strings (D9):
// environments = ["dev"] passes the envs stage.
func TestCheckDeclaredEnvsBadMain(t *testing.T) {
	clone := declaredClone(t, "")
	writeFile(t, filepath.Join(clone, "repo", "tools", "own", "tools.toml"), strings.Replace(declaredKeys, "main_env = \"base\"", "main_env = \"Base\"", 1))
	checkRepo(t, repoHead+"environments = [\"dev\"]\n", "format = 4\n")
	t.Setenv("BOOTSTRAP_CLONE", clone)
	var out, errs bytes.Buffer
	stages, _, _ := Check(&out, &errs)
	if st := stageOf(t, stages, "envs"); st.Status == StageFail || len(st.Findings) != 0 {
		t.Errorf("envs: %v %+v, want a pass with no name rule", st.Status, st.Findings)
	}
}

// TestCheckDeclaredEnvsTwoTools: env_names and main_env of two tools never
// pair, so an index that opened with that problem gives neither to check,
// which checks only that environments is a list of strings (D9):
// environments = ["dev"] passes the envs stage.
func TestCheckDeclaredEnvsTwoTools(t *testing.T) {
	clone := declaredClone(t, "")
	writeFile(t, filepath.Join(clone, "repo", "tools", "own", "tools.toml"), strings.Replace(strings.Replace(declaredKeys, "env_names = [\"base\", \"ship\"]", "env_names = [\"x\", \"y\"]", 1), "main_env = \"base\"", "main_env = \"Z\"", 1))
	writeFile(t, filepath.Join(clone, "repo", "tools", "p-tool", "tools.toml"), "summary = \"A tool\"\ncategory = \"core\"\ndefault_envs = [\"p\"]\ndepends = []\nroot_only = false\nenv_names = [\"p\", \"q\"]\nmain_env = \"p\"\n")
	checkRepo(t, repoHead+"environments = [\"dev\"]\n", "format = 4\n")
	t.Setenv("BOOTSTRAP_CLONE", clone)
	var out, errs bytes.Buffer
	stages, _, _ := Check(&out, &errs)
	if st := stageOf(t, stages, "envs"); st.Status == StageFail || len(st.Findings) != 0 {
		t.Errorf("envs: %v %+v, want a pass with no name rule", st.Status, st.Findings)
	}
}

// TestSyncDeclared: the sync opens the catalog before it reads the
// environments (D9), writes a file for each declared environment with the
// $devonly sections in the main one only, and runs the formatter with the
// exec prefix of [runner].
func TestSyncDeclared(t *testing.T) {
	bin := t.TempDir()
	log := filepath.Join(t.TempDir(), "log")
	rx := filepath.Join(bin, "rx")
	if err := os.WriteFile(rx, []byte("#!/bin/bash\necho \"$*\" >> '"+log+"'\nshift 1\nexec \"$@\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "fmtx"), []byte("#!/bin/sh\ncat > /dev/null\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	clone := declaredClone(t, "\n[runner]\nexec = [\""+rx+"\", \"run\"]\n\n[formatter]\ncommand = \"fmtx\"\nconfigs = []\n\n[mise.settings]\nk = 1\n\n[mise.vars]\nv = \"1\"\n")
	root := checkRepo(t, repoHead+"environments = [\"base\", \"ship\"]\n", "format = 4\n\n[tools.own]\n")
	if out, err := exec.Command("git", "-C", root, "init", "-q", "-b", "main").CombinedOutput(); err != nil {
		t.Fatalf("git init: %s", out)
	}
	t.Setenv("BOOTSTRAP_CLONE", clone)
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	var out, errs bytes.Buffer
	if code := Run(nil, &out, &errs); code != fail.OK {
		t.Fatalf("code %d:\n%s", code, errs.String())
	}
	conf := filepath.Join(root, ".config", "mise", "conf.d", "own")
	if got := lines(t, filepath.Join(conf, "mise.base.toml")); strings.Join(got, " ") != "[settings] k = 1 [vars] v = \"1\"" {
		t.Errorf("mise.base.toml: %q", got)
	}
	if got := lines(t, filepath.Join(conf, "mise.ship.toml")); strings.Join(got, " ") != "[settings] k = 1" {
		t.Errorf("mise.ship.toml: %q", got)
	}
	b, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "run which fmtx\n") || !strings.Contains(string(b), "run bash -c cd \"$1\" && fmtx _ ") {
		t.Errorf("exec calls:\n%s", b)
	}
}

// TestCheckNoIndexEnvs: with no catalog, the envs and env-rules stages run
// no name and no main environment rule: any names pass, an empty list gives
// no environment and no warning, and an env must still name an environment
// of environments (D9).
func TestCheckNoIndexEnvs(t *testing.T) {
	for _, c := range []struct{ envs, tools, stage, want string }{
		{"environments = [\"prod\", \"qa\"]\n", "format = 4\n[tools.own]\nenv = [\"qa\"]\n", "", ""},
		{"", "format = 4\n", "", ""},
		{"environments = [\"prod\"]\n", "format = 4\n[tools.own]\nenv = [\"qa\"]\n", "env-rules", "bootstrap/tools.toml is not in environments: prod"},
	} {
		t.Run(c.envs+c.tools, func(t *testing.T) {
			checkRepo(t, repoHead+c.envs, c.tools)
			var out, errs bytes.Buffer
			stages, _, _ := Check(&out, &errs)
			for _, name := range []string{"envs", "env-rules"} {
				st := stageOf(t, stages, name)
				var msgs []string
				for _, f := range st.Findings {
					msgs = append(msgs, f.Message)
				}
				text := strings.Join(msgs, "\n")
				if name == c.stage {
					if !strings.Contains(text, c.want) {
						t.Errorf("stage %s: %q, want %q", name, text, c.want)
					}
				} else if st.Status == StageFail || len(st.Findings) != 0 {
					t.Errorf("stage %s: %v %q", name, st.Status, text)
				}
			}
		})
	}
}

// TestCheckUndeclaredEnvs: a catalog that opens with no env_names and
// main_env has no envs: a name in environments is not one of the empty
// list, and no environments gives no environment and no warning (D7).
func TestCheckUndeclaredEnvs(t *testing.T) {
	clone := declaredClone(t, "")
	writeFile(t, filepath.Join(clone, "repo", "tools", "own", "tools.toml"), "summary = \"A tool\"\ncategory = \"core\"\ndefault_envs = []\ndepends = []\nroot_only = false\n")
	for _, c := range []struct{ envs, want string }{
		{"environments = [\"dev\"]\n", "bootstrap/repo.toml is not one of "},
		{"", ""},
	} {
		checkRepo(t, repoHead+c.envs, "format = 4\n")
		t.Setenv("BOOTSTRAP_CLONE", clone)
		var out, errs bytes.Buffer
		stages, _, _ := Check(&out, &errs)
		var msgs []string
		for _, f := range stageOf(t, stages, "envs").Findings {
			msgs = append(msgs, f.Message)
		}
		text := strings.Join(msgs, "\n")
		if (c.want == "" && text != "") || !strings.Contains(text, c.want) {
			t.Errorf("%q: envs %q, want %q", c.envs, text, c.want)
		}
	}
}

// TestCheckNoIndexMiseEnvOverride: with no catalog, the overrides stage runs
// no name rule on [overrides.mise_env.<env>] (D9): an env of environments
// passes, and the env and lock rules still run.
func TestCheckNoIndexMiseEnvOverride(t *testing.T) {
	for _, c := range []struct{ name, values, want string }{
		{"prod", "[overrides.mise_env.prod.settings]\nexperimental = true\n", ""},
		{"staging", "[overrides.mise_env.staging.settings]\nexperimental = true\n", "is not in environments: prod"},
		{"lock", "[overrides.install_env.prod.node]\nenvs = [\"prod\"]\n", "cannot be overridden"},
		{"install_env staging", "[overrides.install_env.staging.node]\nversion = \"1\"\n", "is not in environments: prod"},
		{"old path", "[overrides.mise_env.prod.tools.node]\nversion = \"1\"\n", "is the old path - write [overrides.install_env.prod.\"<key>\"]"},
	} {
		checkRepo(t, repoHead+"environments = [\"prod\"]\n", "format = 4\n"+c.values)
		var out, errs bytes.Buffer
		stages, _, _ := Check(&out, &errs)
		st := stageOf(t, stages, "overrides")
		var msgs []string
		for _, f := range st.Findings {
			msgs = append(msgs, f.Message)
		}
		text := strings.Join(msgs, "\n")
		if c.want == "" {
			if st.Status == StageFail || text != "" {
				t.Errorf("%s: overrides %v %q, want a pass", c.name, st.Status, text)
			}
		} else if st.Status != StageFail || !strings.Contains(text, c.want) {
			t.Errorf("%s: overrides %v %q, want %q", c.name, st.Status, text, c.want)
		}
	}
}
