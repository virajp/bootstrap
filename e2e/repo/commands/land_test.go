package commands

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
	rc "github.com/virajp/bootstrap/e2e/internal/repocase"
)

// The git:land:* tasks (D8, D9, D10, D32, D36, D38): the safe write to a core
// branch, with the real tasks of the git tool and the real git:merge:develop.
// The cases port the cases of git-land.test.ts of land.mjs (vwf-v26.2.0).
// git:worktree:setup is a stub, because the real setup installs each
// dependency. The cases remove the hook config, so the hook safety net of the
// merge does not run. A second worktree that holds develop makes the checkout
// of the merge fail, in place of the hook marker of the source.

// landSetupStub is the stub of git:worktree:setup: it logs MISE_ENV, writes
// the ignored file .installed, prints a line on stdout, and runs the file
// .stub-setup of the main checkout when it exists.
const landSetupStub = `#!/bin/bash
common=$(git rev-parse --path-format=absolute --git-common-dir)
main=$(dirname "$common")
echo "setup MISE_ENV=$MISE_ENV" >> "$common/stub.log"
echo installed > .installed
echo "setup text on stdout"
if [ -f "$main/.stub-setup" ]; then . "$main/.stub-setup"; fi
exit 0
`

const (
	landValues   = bothCore
	landPrValues = bothCore + "\n[branches.develop]\nlanding = \"pr\""
	landName     = "change-one"
)

// landPrep gives a Call: the sync, then the stub setup, the file notes.md, a
// commit, develop at main, and with <remote> a bare origin with main and
// develop.
func landPrep(remote bool) func(c *rc.Case) int {
	return synced(func(c *rc.Case) int {
		landSeed(c, c.Consumer, remote)
		return 0
	})
}

// landSeed prepares the synced repository <dir> as landPrep does.
func landSeed(c *rc.Case, dir string, remote bool) {
	_ = os.Remove(filepath.Join(dir, ".config/pre-commit-config.yaml"))
	writeScript(c, filepath.Join(dir, tasksPath, "git/worktree/setup.py"), landSetupStub)
	harness.WriteFile(c.T, filepath.Join(dir, "notes.md"), "one\n")
	exclude := plainGit(dir, "rev-parse", "--path-format=absolute", "--git-path", "info/exclude")
	mkdir(c, filepath.Dir(exclude))
	harness.AppendFile(c.T, exclude, "/.installed\n/.stub-setup\n")
	git(c, dir, "add", "-A")
	git(c, dir, "commit", "--quiet", "--no-verify", "-m", "seed")
	git(c, dir, "branch", "--force", "develop", "main")
	if remote {
		origin := filepath.Join(c.Dir, "origin.git")
		git(c, c.Dir, "init", "--quiet", "--bare", "-b", "main", origin)
		git(c, dir, "remote", "add", "origin", origin)
		git(c, dir, "push", "--quiet", "--no-verify", "-u", "origin", "main", "develop")
	}
}

// landResult is one run of a git:land:* task.
type landResult struct {
	code   int
	stdout string
	json   map[string]any // nil when stdout is not one JSON object
}

// landRun runs `mise run <args>` in <dir> (the consumer when empty), with the
// fake gh of <bin> first on PATH (none when empty) and <extra> in the
// environment. stdout goes to its own file, stderr to the log of the case.
func landRun(c *rc.Case, bin, dir string, extra []string, args ...string) landResult {
	c.T.Helper()
	if dir == "" {
		dir = c.Consumer
	}
	env := harness.SetEnv(harness.Env(), "MISE_ENV", "MISE_ORIGINAL_CWD", "MISE_TASK_NAME", "MISE_TASK_DIR",
		"MISE_TASK_FILE", "MISE_CONFIG_ROOT", "MISE_PROJECT_ROOT", "FORCE_COLOR", "BOOTSTRAP_BIN="+harness.Bin)
	if bin != "" {
		env = prependPath(env, bin)
	}
	env = harness.SetEnv(env, extra...)
	var out strings.Builder
	logFile, err := os.OpenFile(c.Log, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		c.T.Fatal(err)
	}
	defer func() { _ = logFile.Close() }()
	cmd := exec.Command("mise", append([]string{"run"}, args...)...)
	cmd.Dir = dir
	cmd.Env = env
	cmd.Stdout = &out
	cmd.Stderr = logFile
	r := landResult{}
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if !errors.As(err, &ee) {
			c.T.Fatal(err)
		}
		r.code = ee.ExitCode()
	}
	r.stdout = out.String()
	_, _ = logFile.WriteString("STDOUT " + r.stdout + "\n")
	text := strings.TrimSuffix(r.stdout, "\n")
	if text != "" && !strings.Contains(text, "\n") {
		var m map[string]any
		if json.Unmarshal([]byte(text), &m) == nil {
			r.json = m
		}
	}
	return r
}

// str gives the string value of <key> of the result, else "".
func (r landResult) str(key string) string {
	s, _ := r.json[key].(string)
	return s
}

// has tells whether the result has the key.
func (r landResult) has(key string) bool {
	_, ok := r.json[key]
	return ok
}

// landOpen runs git:land:open for <name> into develop.
func landOpen(c *rc.Case, bin, name string) landResult {
	return landRun(c, bin, "", nil, "git:land:open", name, "--into", "develop")
}

// landClose runs git:land:close for <name> into develop.
func landClose(c *rc.Case, bin, name string, extra ...string) landResult {
	return landRun(c, bin, "", extra, "git:land:close", name, "--into", "develop", "--message", "docs: change one")
}

// opened opens <name> and writes <text> into notes.md of its worktree.
func opened(c *rc.Case, bin, name, text string) string {
	c.T.Helper()
	r := landOpen(c, bin, name)
	if !c.CheckThat("open "+name+": exits 0", r.code == 0 && r.json != nil) {
		c.T.FailNow()
	}
	wt := r.str("worktree")
	harness.WriteFile(c.T, filepath.Join(wt, "notes.md"), text)
	return wt
}

// realPath gives <p> with each symlink of the folder of the case resolved,
// as git gives a path.
func realPath(c *rc.Case, p string) string {
	dir, err := filepath.EvalSymlinks(c.Dir)
	if err != nil || !strings.HasPrefix(p, c.Dir+string(filepath.Separator)) {
		return p
	}
	return dir + strings.TrimPrefix(p, c.Dir)
}

// lockOf gives the lock reason of the worktree <wt>, "" with no lock, and
// "none" when git lists no such worktree.
func lockOf(c *rc.Case, wt string) string {
	wt = realPath(c, wt)
	out := plainGit(c.Consumer, "worktree", "list", "--porcelain")
	in := false
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, "worktree ") {
			in = strings.TrimPrefix(line, "worktree ") == wt
			continue
		}
		if in && strings.HasPrefix(line, "locked") {
			return strings.TrimSpace(strings.TrimPrefix(line, "locked"))
		}
	}
	if strings.Contains(out, "worktree "+wt+"\n") {
		return ""
	}
	return "none"
}

// holdDevelop checks out develop in the worktree .worktrees/hold, so the
// checkout of the merge fails; the function that it gives removes it.
func holdDevelop(c *rc.Case) func() {
	hold := c.Path(".worktrees/hold")
	git(c, c.Consumer, "worktree", "add", "--quiet", hold, "develop")
	return func() { git(c, c.Consumer, "worktree", "remove", "--force", hold) }
}

// pushOther pushes a commit to origin/develop from another clone that writes
// <text> into the file <file>.
func pushOther(c *rc.Case, file, text string) {
	o := filepath.Join(c.Dir, "o")
	if !isDir(o) {
		git(c, c.Dir, "clone", "--quiet", "-b", "develop", filepath.Join(c.Dir, "origin.git"), o)
	} else {
		git(c, o, "pull", "--quiet", "origin", "develop")
	}
	harness.WriteFile(c.T, filepath.Join(o, file), text)
	git(c, o, "add", "-A")
	git(c, o, "commit", "--quiet", "--no-verify", "-m", "other")
	git(c, o, "push", "--quiet", "--no-verify", "origin", "develop")
}

// branchGone tells whether the consumer has no local branch <b>.
func branchGone(c *rc.Case, b string) bool { return !hasRef(c.Consumer, "refs/heads/"+b) }

// The open step: the worktree, the lock, the marks and each refusal.
func TestLandOpen(t *testing.T) {
	rc.Run(t, rc.Spec{Name: "git:land:open", Values: landValues, Change: precommitBothBranches, Call: landPrep(true),
		Check: func(c *rc.Case) {
			origin := filepath.Join(c.Dir, "origin.git")
			wt := realPath(c, c.Path(".worktrees/"+landName))
			r := landOpen(c, "", landName)
			c.CheckThat("open: exits 0", r.code == 0)
			c.CheckThat("open: stdout is one JSON object, also when the setup prints text", r.json != nil)
			c.CheckThat("open: the result", r.str("worktree") == wt && r.str("branch") == landName &&
				r.str("into") == "develop" && r.str("base") == "origin/develop" && !r.has("warning") && len(r.json) == 4)
			c.CheckThat("open: the worktree is on the branch", plainGit(wt, "symbolic-ref", "--short", "HEAD") == landName)
			c.CheckThat("open: origin has no branch", !hasRef(origin, "refs/heads/"+landName))
			c.CheckThat("open: no upstream", plainGit(c.Consumer, "rev-parse", "--abbrev-ref", landName+"@{upstream}") == "")
			c.CheckThat("open: landBase is origin/develop",
				plainGit(c.Consumer, "config", "branch."+landName+".landBase") == plainGit(c.Consumer, "rev-parse", "origin/develop"))
			c.CheckThat("open: the lock", lockOf(c, wt) == "git:land: "+landName)
			c.CheckThat("open: the setup ran under MISE_ENV=dev",
				strings.Contains(harness.ReadFile(c.Path(".git/stub.log")), "setup MISE_ENV=dev"))
			c.CheckThat("open: the setup output is on stderr", c.LogHas("setup text on stdout"))
			c.CheckThat("open: the ignored file of the setup stays", isFile(filepath.Join(wt, ".installed")))

			r = landOpen(c, "", landName)
			c.CheckThat("existing branch: exits 2", r.code == 2 && r.stdout == "")
			c.CheckThat("existing branch: the reason", c.LogHas("already exists"))

			git(c, c.Consumer, "push", "--quiet", "--no-verify", "origin", "develop:refs/heads/on-origin")
			r = landOpen(c, "", "on-origin")
			c.CheckThat("name on origin: exits 2", r.code == 2 && r.stdout == "")
			c.CheckThat("name on origin: the reason", c.LogHas("origin/on-origin already exists"))
			c.CheckThat("name on origin: no worktree", !isDir(c.Path(".worktrees/on-origin")))

			r = landRun(c, "", "", nil, "git:land:open", "x", "--into", "nope")
			c.CheckThat("no such branch to land on: exits 2", r.code == 2 && r.stdout == "")
			c.CheckThat("no such branch to land on: the reason", c.LogHas("origin/nope does not exist"))

			for name, args := range map[string][]string{
				"no name":    {"git:land:open", "--into", "develop"},
				"no --into":  {"git:land:open", "y"},
				"a bad name": {"git:land:open", "a..b", "--into", "develop"},
			} {
				r = landRun(c, "", "", nil, args...)
				c.CheckThat("usage, "+name+": exits 2 with nothing on stdout", r.code == 2 && r.stdout == "")
			}
		}})
	rc.Run(t, rc.Spec{Name: "git:land:open with no remote", Values: landValues, Change: precommitBothBranches, Call: landPrep(false),
		Check: func(c *rc.Case) {
			r := landOpen(c, "", landName)
			c.CheckThat("no remote: exits 0", r.code == 0)
			c.CheckThat("no remote: the base is develop", r.str("base") == "develop")
		}})
	rc.Run(t, rc.Spec{Name: "git:land:open under the pr landing", Values: landPrValues, Change: precommitBothBranches, Call: landPrep(true),
		Check: func(c *rc.Case) {
			origin := filepath.Join(c.Dir, "origin.git")
			r := landOpen(c, "", landName)
			c.CheckThat("pr: exits 0", r.code == 0)
			c.CheckThat("pr: open pushes nothing", !hasRef(origin, "refs/heads/"+landName))
			c.CheckThat("pr: no upstream", plainGit(c.Consumer, "rev-parse", "--abbrev-ref", landName+"@{upstream}") == "")
		}})
	rc.Run(t, rc.Spec{Name: "git:land:open, a failed create and a missing task", Values: landValues, Change: precommitBothBranches, Call: landPrep(true),
		Check: func(c *rc.Case) {
			// A file .worktrees makes git worktree add fail.
			harness.WriteFile(c.T, c.Path(".worktrees"), "")
			r := landOpen(c, "", landName)
			c.CheckThat("failed create: exits 2", r.code == 2 && r.stdout == "")
			c.CheckThat("failed create: the reason", c.LogHas("git:worktree:create failed"))
			c.CheckThat("failed create: no branch", branchGone(c, landName))
			c.CheckThat("failed create: no landBase", plainGit(c.Consumer, "config", "branch."+landName+".landBase") == "")
			_ = os.Remove(c.Path(".worktrees"))

			_ = os.Remove(c.Path(tasksPath + "/git/worktree/create.py"))
			r = landOpen(c, "", landName)
			c.CheckThat("missing task: exits 2", r.code == 2 && r.stdout == "")
			c.CheckThat("missing task: the migrate hint", c.LogHas("run `bootstrap migrate`"))
			c.CheckThat("missing task: no branch", branchGone(c, landName))
		}})
}

// The setup of open: a failed setup is a warning, the changes of the setup
// go back, and a long output does not stop it.
func TestLandSetup(t *testing.T) {
	rc.Run(t, rc.Spec{Name: "git:land, a failed setup", Values: landValues, Change: precommitBothBranches, Call: landPrep(true),
		Check: func(c *rc.Case) {
			harness.WriteFile(c.T, c.Path(".stub-setup"), "echo 'sec: a finding' >&2; exit 1\n")
			r := landOpen(c, "", landName)
			c.CheckThat("failed setup: exits 0", r.code == 0)
			c.CheckThat("failed setup: the warning",
				strings.Contains(r.str("warning"), "git:worktree:setup failed in") && strings.Contains(r.str("warning"), "sec: a finding"))
			wt := r.str("worktree")
			c.CheckThat("failed setup: the worktree stays", isDir(wt))
			harness.WriteFile(c.T, filepath.Join(wt, "notes.md"), "two\n")

			// The merge fails: the reason repeats the warning of the setup.
			release := holdDevelop(c)
			r = landClose(c, "", landName)
			c.CheckThat("failed merge after a failed setup: exits 1", r.code == 1 && r.str("kind") == "failed")
			c.CheckThat("failed merge after a failed setup: the reason names the setup",
				strings.Contains(r.str("reason"), "git:merge:develop failed") && strings.Contains(r.str("reason"), "sec: a finding"))
			release()
			r = landClose(c, "", landName)
			c.CheckThat("failed setup: the change still lands", r.code == 0 && r.json["landed"] == true)
			c.CheckThat("failed setup: no landSetup stays", plainGit(c.Consumer, "config", "branch."+landName+".landSetup") == "")
		}})
	rc.Run(t, rc.Spec{Name: "git:land, the files of the setup", Values: landValues, Change: precommitBothBranches, Call: landPrep(true),
		Check: func(c *rc.Case) {
			origin := filepath.Join(c.Dir, "origin.git")
			harness.WriteFile(c.T, c.Path(".stub-setup"),
				"echo moved > lock.txt; echo x > added.txt; git add lock.txt\nhead -c 2000000 /dev/zero | tr '\\0' 'x'\n")
			harness.WriteFile(c.T, c.Path("lock.txt"), "locked\n")
			git(c, c.Consumer, "add", "lock.txt")
			git(c, c.Consumer, "commit", "--quiet", "--no-verify", "-m", "lock")
			git(c, c.Consumer, "push", "--quiet", "--no-verify", "origin", "main:develop")
			wt := opened(c, "", landName, "two\n")
			c.CheckThat("long setup output: no warning", c.LogLacks(`"warning"`))
			r := landClose(c, "", landName)
			c.CheckThat("setup files: lands", r.code == 0)
			c.CheckThat("setup files: the change commit has only notes.md",
				plainGit(origin, "show", "--name-only", "--format=", "develop^2") == "notes.md")
			c.CheckThat("setup files: lock.txt is as it was", plainGit(origin, "show", "develop:lock.txt") == "locked")
			c.CheckThat("setup files: the worktree is gone", rc.NoFile(wt))
		}})
	rc.Run(t, rc.Spec{Name: "git:land, a setup that moves a submodule", Values: landValues, Change: precommitBothBranches, Call: landPrep(true),
		Check: func(c *rc.Case) {
			origin := filepath.Join(c.Dir, "origin.git")
			withSub(c, false)
			git(c, c.Consumer, "push", "--quiet", "--no-verify", "origin", "main:develop")
			git(c, c.Consumer, "branch", "--force", "develop", "main")
			harness.WriteFile(c.T, c.Path(".stub-setup"),
				"git -c protocol.file.allow=always submodule update -q --init --recursive\n"+
					"git -C sub commit -q --no-verify --allow-empty -m moved\necho x > sub/cache.txt\n"+
					// An ignored file: a file inside a submodule that is not ignored keeps
					// the worktree (the case "a change inside a submodule").
					"echo /cache.txt >> \"$(git -C sub rev-parse --path-format=absolute --git-path info/exclude)\"\n")
			pointer := plainGit(c.Consumer, "rev-parse", "HEAD:sub")
			wt := opened(c, "", landName, "two\n")
			c.CheckThat("submodule: the setup filled it", isFile(filepath.Join(wt, "sub", ".git")))
			r := landClose(c, "", landName)
			c.CheckThat("submodule: lands", r.code == 0 && r.json["landed"] == true && !r.has("warning"))
			c.CheckThat("submodule: no moved pointer", plainGit(origin, "rev-parse", "develop:sub") == pointer)
			c.CheckThat("submodule: the worktree is gone", rc.NoFile(wt))
			c.CheckThat("submodule: the branch is gone", branchGone(c, landName))
		}})
}

// The close step under a direct landing.
func TestLandClose(t *testing.T) {
	rc.Run(t, rc.Spec{Name: "git:land:close lands", Values: landValues, Change: precommitBothBranches, Call: landPrep(true),
		Check: func(c *rc.Case) {
			origin := filepath.Join(c.Dir, "origin.git")
			git(c, c.Consumer, "checkout", "--quiet", "-b", "feature")
			harness.WriteFile(c.T, c.Path("scratch.txt"), "mine\n")
			wt := opened(c, "", landName, "two\n")
			r := landClose(c, "", landName)
			c.CheckThat("lands: exits 0", r.code == 0)
			c.CheckThat("lands: the result", r.json["landed"] == true && r.str("commit") == plainGit(c.Consumer, "rev-parse", "develop") &&
				len(r.json) == 2)
			c.CheckThat("lands: a merge commit on origin",
				len(strings.Fields(plainGit(origin, "log", "-1", "--format=%P", "develop"))) == 2)
			c.CheckThat("lands: the subject", plainGit(origin, "log", "-1", "--format=%s", "develop^2") == "docs: change one")
			c.CheckThat("lands: the trailer",
				plainGit(origin, "log", "-1", "--format=%(trailers:key=Git-Land,valueonly)", "develop^2") == "close")
			c.CheckThat("lands: the content", plainGit(origin, "show", "develop:notes.md") == "two")
			c.CheckThat("lands: the worktree is gone", rc.NoFile(wt) && lockOf(c, wt) == "none")
			c.CheckThat("lands: the branch is gone", branchGone(c, landName))
			c.CheckThat("lands: the main checkout stays on its branch", plainGit(c.Consumer, "symbolic-ref", "--short", "HEAD") == "feature")
			c.CheckThat("lands: the own file of the main checkout stays", harness.ReadFile(c.Path("scratch.txt")) == "mine\n")
			c.CheckThat("lands: the own file is not in the change",
				!strings.Contains(plainGit(origin, "show", "--name-only", "--format=", "develop^2"), "scratch"))

			// A message with quotes, $HOME, backticks, an em dash and a line break.
			message := "docs: \"it's\" $HOME `x` — y\n\nbody line"
			wt = opened(c, "", "msg", "three\n")
			r = landRun(c, "", "", nil, "git:land:close", "msg", "--into", "develop", "--message", message)
			c.CheckThat("message: lands", r.code == 0)
			c.CheckThat("message: the subject is unchanged",
				plainGit(origin, "log", "-1", "--format=%s", "develop^2") == "docs: \"it's\" $HOME `x` — y")
			c.CheckThat("message: the body is unchanged",
				strings.HasPrefix(plainGit(origin, "log", "-1", "--format=%b", "develop^2"), "body line"))
			c.CheckThat("message: the worktree is gone", rc.NoFile(wt))

			r = landRun(c, "", "", nil, "git:land:close", landName, "--into", "develop")
			c.CheckThat("usage, no --message: exits 2 with nothing on stdout", r.code == 2 && r.stdout == "")
			r = landClose(c, "", "nowt")
			c.CheckThat("no worktree for the name: exits 2 with nothing on stdout", r.code == 2 && r.stdout == "")
		}})
	rc.Run(t, rc.Spec{Name: "git:land:close with no remote", Values: landValues, Change: precommitBothBranches, Call: landPrep(false),
		Check: func(c *rc.Case) {
			wt := opened(c, "", landName, "two\n")
			r := landClose(c, "", landName)
			c.CheckThat("no remote: lands", r.code == 0 && r.json["landed"] == true)
			c.CheckThat("no remote: develop has the change", plainGit(c.Consumer, "show", "develop:notes.md") == "two")
			c.CheckThat("no remote: the worktree is gone", rc.NoFile(wt))
		}})
	rc.Run(t, rc.Spec{Name: "git:land:close, a failed merge and a retry", Values: landValues, Change: precommitBothBranches, Call: landPrep(true),
		Check: func(c *rc.Case) {
			origin := filepath.Join(c.Dir, "origin.git")
			wt := opened(c, "", landName, "two\n")
			release := holdDevelop(c)
			r := landClose(c, "", landName)
			c.CheckThat("failed merge: exits 1", r.code == 1 && r.json["landed"] == false && r.str("kind") == "failed")
			c.CheckThat("failed merge: no unpushed key", !r.has("unpushed"))
			c.CheckThat("failed merge: the worktree stays", isDir(wt))
			c.CheckThat("failed merge: the lock stays", lockOf(c, wt) == "git:land: "+landName)
			c.CheckThat("failed merge: origin did not move", plainGit(origin, "log", "-1", "--format=%s", "develop") == "seed")
			c.CheckThat("failed merge: the change is committed", plainGit(wt, "status", "--porcelain") == "")
			release()
			pushOther(c, "other.md", "x\n")
			r = landClose(c, "", landName)
			c.CheckThat("retry: lands from its own commit", r.code == 0 && r.json["landed"] == true)
			c.CheckThat("retry: one change commit",
				plainGit(origin, "rev-list", "--count", "--no-merges", "--grep=change one", "develop") == "1")
			c.CheckThat("retry: the push of the other session stays", plainGit(origin, "show", "develop:other.md") == "x")
			c.CheckThat("retry: the worktree is gone", rc.NoFile(wt))
			c.CheckThat("retry: the branch is gone", branchGone(c, landName))

			_ = landOpen(c, "", "empty")
			r = landClose(c, "", "empty")
			c.CheckThat("nothing to commit: exits 1", r.code == 1 && strings.Contains(r.str("reason"), "nothing to commit"))

			wt = opened(c, "", "own", "four\n")
			git(c, wt, "commit", "--quiet", "--no-verify", "-am", "mine")
			r = landClose(c, "", "own")
			c.CheckThat("a commit that is not its own: nothing to commit",
				r.code == 1 && strings.Contains(r.str("reason"), "nothing to commit"))
		}})
	rc.Run(t, rc.Spec{Name: "git:land:close, a rebase conflict", Values: landValues, Change: precommitBothBranches, Call: landPrep(true),
		Check: func(c *rc.Case) {
			origin := filepath.Join(c.Dir, "origin.git")
			wt := opened(c, "", landName, "two\n")
			pushOther(c, "notes.md", "three\n")
			before := plainGit(c.Consumer, "rev-parse", "HEAD")
			r := landClose(c, "", landName)
			files, _ := r.json["files"].([]any)
			c.CheckThat("conflict: exits 1", r.code == 1 && r.str("kind") == "conflict")
			c.CheckThat("conflict: the files", len(files) == 1 && files[0] == "notes.md")
			c.CheckThat("conflict: the worktree stays on the branch", plainGit(wt, "symbolic-ref", "--short", "HEAD") == landName)
			c.CheckThat("conflict: the lock stays", lockOf(c, wt) == "git:land: "+landName)
			c.CheckThat("conflict: the main checkout is untouched",
				plainGit(c.Consumer, "rev-parse", "HEAD") == before && !hasRef(c.Consumer, "MERGE_HEAD"))
			c.CheckThat("conflict: origin has only the other commit", plainGit(origin, "log", "-1", "--format=%s", "develop") == "other")
		}})
	rc.Run(t, rc.Spec{Name: "git:land:close, the main checkout mid-merge", Values: landValues, Change: precommitBothBranches, Call: landPrep(true),
		Check: func(c *rc.Case) {
			origin := filepath.Join(c.Dir, "origin.git")
			git(c, c.Consumer, "checkout", "--quiet", "develop")
			harness.WriteFile(c.T, c.Path("notes.md"), "mine\n")
			git(c, c.Consumer, "commit", "--quiet", "--no-verify", "-am", "mine, unpushed")
			wt := opened(c, "", landName, "two\n")
			r := landClose(c, "", landName)
			c.CheckThat("task conflict: exits 1", r.code == 1 && r.str("kind") == "failed")
			c.CheckThat("task conflict: the reason", strings.Contains(r.str("reason"), "mid-merge") &&
				strings.Contains(r.str("reason"), "notes.md") && strings.Contains(r.str("reason"), "git merge --abort"))
			c.CheckThat("task conflict: the main checkout is mid-merge", plainGit(c.Consumer, "rev-parse", "-q", "--verify", "MERGE_HEAD") != "")
			c.CheckThat("task conflict: the worktree stays", isDir(wt))
			c.CheckThat("task conflict: origin did not move", plainGit(origin, "log", "-1", "--format=%s", "develop") == "seed")

			harness.WriteFile(c.T, filepath.Join(wt, "notes.md"), "five\n")
			r = landClose(c, "", landName)
			c.CheckThat("mid-merge before: exits 1", r.code == 1 && strings.Contains(r.str("reason"), "was mid-merge before the landing"))
			c.CheckThat("mid-merge before: the change stays uncommitted", plainGit(wt, "status", "--porcelain") != "")
		}})
	rc.Run(t, rc.Spec{Name: "git:land:close, a failed push", Values: landValues, Change: precommitBothBranches, Call: landPrep(true),
		Check: func(c *rc.Case) {
			origin := filepath.Join(c.Dir, "origin.git")
			hook := filepath.Join(origin, "hooks", "pre-receive")
			writeScript(c, hook, "#!/bin/sh\necho rejected >&2\nexit 1\n")
			wt := opened(c, "", landName, "two\n")
			r := landClose(c, "", landName)
			c.CheckThat("failed push: exits 1", r.code == 1 && r.str("kind") == "failed" && r.json["unpushed"] == true)
			c.CheckThat("failed push: the push command", strings.Contains(r.str("reason"), "git push origin develop"))
			c.CheckThat("failed push: origin did not move", plainGit(origin, "log", "-1", "--format=%s", "develop") == "seed")
			c.CheckThat("failed push: the worktree stays", isDir(wt))
			_ = os.Remove(hook)
			merge := plainGit(c.Consumer, "rev-parse", "develop")
			r = landClose(c, "", landName)
			c.CheckThat("again: still unpushed", r.code == 1 && r.json["unpushed"] == true)
			c.CheckThat("again: no second merge", plainGit(c.Consumer, "rev-parse", "develop") == merge)
			git(c, c.Consumer, "push", "--quiet", "--no-verify", "origin", "develop")
			r = landClose(c, "", landName)
			c.CheckThat("after the push: lands", r.code == 0 && r.str("commit") == merge)
			c.CheckThat("after the push: the worktree is gone", rc.NoFile(wt))
		}})
	rc.Run(t, rc.Spec{Name: "git:land:close, a missing merge task and the shell in the worktree", Values: landValues,
		Change: precommitBothBranches, Call: landPrep(true),
		Check: func(c *rc.Case) {
			wt := opened(c, "", landName, "two\n")
			rel := tasksPath + "/git/merge/develop.py"
			_ = os.Remove(c.Path(rel))
			_ = os.Remove(filepath.Join(wt, rel))
			r := landClose(c, "", landName)
			c.CheckThat("missing merge task: exits 1", r.code == 1 && r.str("kind") == "failed")
			c.CheckThat("missing merge task: the migrate hint", strings.Contains(r.str("reason"), "run `bootstrap migrate`"))
			c.CheckThat("missing merge task: the worktree stays", isDir(wt))
			git(c, wt, "checkout", "--quiet", "HEAD~1", "--", rel)
			git(c, c.Consumer, "checkout", "--quiet", "--", rel)

			// The shell is inside the worktree (D38). The restored task file
			// is a change, so the branch gets one more change commit.
			r = landRun(c, "", wt, nil, "git:land:close", landName, "--into", "develop", "--message", "docs: change one")
			c.CheckThat("shell in the worktree: lands", r.code == 0 && r.json["landed"] == true)
			c.CheckThat("shell in the worktree: the worktree is gone", rc.NoFile(wt))
		}})
}

// The pr landing, abandon and finish.
func TestLandPr(t *testing.T) {
	rc.Run(t, rc.Spec{Name: "git:land under pr, then finish", Values: landPrValues, Change: precommitBothBranches, Call: landPrep(true),
		Check: func(c *rc.Case) {
			origin := filepath.Join(c.Dir, "origin.git")
			bin := fakeBin(c)
			ghAnswer(c, bin, "", `[{"url":"https://forge/pr/7"}]`)
			wt := opened(c, bin, landName, "two\n")
			r := landClose(c, bin, landName)
			c.CheckThat("pr: exits 1", r.code == 1)
			c.CheckThat("pr: the result", r.str("kind") == "pr" && r.str("url") == "https://forge/pr/7" && r.str("branch") == landName &&
				r.json["landed"] == false && !r.has("warning"))
			c.CheckThat("pr: origin has the branch", hasRef(origin, "refs/heads/"+landName))
			c.CheckThat("pr: develop did not move", plainGit(origin, "log", "-1", "--format=%s", "develop") == "seed")
			c.CheckThat("pr: the worktree is gone", rc.NoFile(wt) && lockOf(c, wt) == "none")
			c.CheckThat("pr: the branch stays", hasRef(c.Consumer, "refs/heads/"+landName))
			c.CheckThat("pr: the main checkout is clean", plainGit(c.Consumer, "status", "--porcelain") == "")

			finish := func() landResult {
				return landRun(c, bin, "", nil, "git:land:finish", landName, "--into", "develop")
			}
			ghAnswer(c, bin, "", `[]`)
			r = finish()
			c.CheckThat("not merged: exits 1", r.code == 1 && r.json["finished"] == false &&
				r.str("command") == "git branch -D "+landName)
			c.CheckThat("not merged: the branch stays", hasRef(c.Consumer, "refs/heads/"+landName) &&
				hasRef(origin, "refs/heads/"+landName))

			// The forge squashes: develop gets a new commit, not the branch.
			tip := plainGit(c.Consumer, "rev-parse", landName)
			forge := filepath.Join(c.Dir, "forge")
			git(c, c.Dir, "clone", "--quiet", "-b", "develop", origin, forge)
			git(c, forge, "merge", "--quiet", "--squash", "origin/"+landName)
			git(c, forge, "commit", "--quiet", "--no-verify", "-m", "squash")
			git(c, forge, "push", "--quiet", "--no-verify", "origin", "develop")
			old := plainGit(c.Consumer, "rev-parse", landName+"~1")
			ghAnswer(c, bin, "", `[{"headRefOid":"`+old+`","baseRefName":"develop","url":"https://forge/pr/7"}]`)
			r = finish()
			c.CheckThat("head does not hold the tip: exits 1", r.code == 1 && strings.Contains(r.str("reason"), "does not hold the tip"))
			c.CheckThat("head does not hold the tip: the branch stays", plainGit(c.Consumer, "rev-parse", landName) == tip)

			harness.WriteFile(c.T, filepath.Join(bin, "code"), "1\n")
			r = finish()
			c.CheckThat("a failed gh: exits 1", r.code == 1 && strings.Contains(r.str("reason"), "gh failed"))
			_ = os.Remove(filepath.Join(bin, "code"))

			ghAnswer(c, bin, "", `[{"headRefOid":"`+tip+`","baseRefName":"develop","url":"https://forge/pr/7"}]`)
			git(c, c.Consumer, "checkout", "--quiet", "develop")
			r = finish()
			c.CheckThat("merged: exits 0", r.code == 0 && r.json["finished"] == true && len(r.json) == 1)
			c.CheckThat("merged: the local branch is gone", branchGone(c, landName))
			c.CheckThat("merged: the branch on origin is gone", !hasRef(origin, "refs/heads/"+landName))
			c.CheckThat("merged: develop is fast-forwarded", plainGit(c.Consumer, "rev-parse", "develop") == plainGit(origin, "rev-parse", "develop"))
		}})
	rc.Run(t, rc.Spec{Name: "git:land under pr, a retry with the branch on origin", Values: landPrValues, Change: precommitBothBranches, Call: landPrep(true),
		Check: func(c *rc.Case) {
			origin := filepath.Join(c.Dir, "origin.git")
			bin := fakeBin(c)
			wt := opened(c, bin, landName, "two\n")
			// gh fails: the merge task pushed the branch, then fails.
			harness.WriteFile(c.T, filepath.Join(bin, "code"), "1\n")
			r := landClose(c, bin, landName)
			c.CheckThat("failed request: exits 1", r.code == 1 && r.str("kind") == "failed")
			c.CheckThat("failed request: origin has the branch", hasRef(origin, "refs/heads/"+landName))
			c.CheckThat("failed request: the lock stays", lockOf(c, wt) == "git:land: "+landName)
			_ = os.Remove(filepath.Join(bin, "code"))
			pushOther(c, "other.md", "x\n")
			pushed := plainGit(c.Consumer, "rev-parse", landName)
			r = landClose(c, bin, landName)
			c.CheckThat("retry: a request", r.code == 1 && r.str("kind") == "pr")
			c.CheckThat("retry: no rebase", plainGit(c.Consumer, "rev-parse", landName) == pushed &&
				plainGit(origin, "rev-parse", landName) == pushed)
		}})
	// landed opens a request for <name>, then merges its branch into develop on
	// origin (no squash) and fetches, so origin/develop proves the branch.
	landed := func(c *rc.Case, bin string) string {
		origin := filepath.Join(c.Dir, "origin.git")
		ghAnswer(c, bin, "", `[{"url":"https://forge/pr/7"}]`)
		_ = opened(c, bin, landName, "two\n")
		r := landClose(c, bin, landName)
		if !c.CheckThat("pr: a request", r.code == 1 && r.str("kind") == "pr") {
			c.T.FailNow()
		}
		git(c, c.Consumer, "push", "--quiet", "--no-verify", "origin", "refs/heads/"+landName+":refs/heads/develop")
		git(c, c.Consumer, "fetch", "--quiet", "origin")
		return origin
	}
	rc.Run(t, rc.Spec{Name: "git:land:finish, a failed fetch keeps the branch on origin", Values: landPrValues, Change: precommitBothBranches, Call: landPrep(true),
		Check: func(c *rc.Case) {
			bin := fakeBin(c)
			origin := landed(c, bin)
			git(c, c.Consumer, "remote", "set-url", "origin", filepath.Join(c.Dir, "missing.git"))
			r := landRun(c, bin, "", nil, "git:land:finish", landName, "--into", "develop")
			git(c, c.Consumer, "remote", "set-url", "origin", origin)
			c.CheckThat("failed fetch: finished with a warning", r.code == 0 && r.json["finished"] == true &&
				strings.Contains(r.str("warning"), "git fetch origin failed, so the branch "+landName+" on origin is kept"))
			c.CheckThat("failed fetch: the branch on origin stays", hasRef(origin, "refs/heads/"+landName))
			c.CheckThat("failed fetch: the local branch is gone", branchGone(c, landName))
		}})
	rc.Run(t, rc.Spec{Name: "git:land:finish, a commit on origin that no proof holds", Values: landPrValues, Change: precommitBothBranches, Call: landPrep(true),
		Check: func(c *rc.Case) {
			bin := fakeBin(c)
			origin := landed(c, bin)
			// Someone pushes to the request branch after the merge.
			o := filepath.Join(c.Dir, "late")
			git(c, c.Dir, "clone", "--quiet", "-b", landName, origin, o)
			harness.WriteFile(c.T, filepath.Join(o, "late.md"), "x\n")
			git(c, o, "add", "-A")
			git(c, o, "commit", "--quiet", "--no-verify", "-m", "late")
			git(c, o, "push", "--quiet", "--no-verify", "origin", landName)
			late := plainGit(origin, "rev-parse", landName)
			r := landRun(c, bin, "", nil, "git:land:finish", landName, "--into", "develop")
			c.CheckThat("late commit: finished with a warning", r.code == 0 && r.json["finished"] == true &&
				strings.Contains(r.str("warning"), "origin/"+landName+" has commits that the local branch "+landName+" does not have"))
			c.CheckThat("late commit: the branch on origin stays", plainGit(origin, "rev-parse", landName) == late)
			c.CheckThat("late commit: the local branch is gone", branchGone(c, landName))
		}})
	rc.Run(t, rc.Spec{Name: "git:land:abandon", Values: landValues, Change: precommitBothBranches, Call: landPrep(true),
		Check: func(c *rc.Case) {
			wt := opened(c, "", landName, "two\n")
			release := holdDevelop(c)
			_ = landClose(c, "", landName)
			release()
			harness.WriteFile(c.T, filepath.Join(wt, "notes.md"), "dirty\n")
			r := landRun(c, "", "", nil, "git:land:abandon", landName)
			c.CheckThat("scratch: exits 0", r.code == 0 && r.json["abandoned"] == true && r.str("branch") == landName && len(r.json) == 2)
			c.CheckThat("scratch: the worktree is gone", rc.NoFile(wt))
			c.CheckThat("scratch: the branch is gone", branchGone(c, landName))

			wt = opened(c, "", "mine", "two\n")
			git(c, wt, "commit", "--quiet", "--no-verify", "-am", "mine")
			r = landRun(c, "", "", nil, "git:land:abandon", "mine")
			c.CheckThat("own commit: exits 0", r.code == 0 && r.json["abandoned"] == true)
			c.CheckThat("own commit: the warning names git branch -D", strings.Contains(r.str("warning"), "git branch -D mine"))
			c.CheckThat("own commit: the worktree is gone", rc.NoFile(wt))
			c.CheckThat("own commit: the branch stays", hasRef(c.Consumer, "refs/heads/mine"))

			wt = opened(c, "", "keep", "two\n")
			git(c, wt, "commit", "--quiet", "--no-verify", "-am", "mine")
			harness.WriteFile(c.T, filepath.Join(wt, "notes.md"), "dirty\n")
			r = landRun(c, "", "", nil, "git:land:abandon", "keep")
			c.CheckThat("worktree stays: exits 1", r.code == 1 && r.json["abandoned"] == false && r.str("reason") != "")
			c.CheckThat("worktree stays: the lock comes back", lockOf(c, wt) == "git:land: keep")

			r = landRun(c, "", "", nil, "git:land:abandon", "nowt")
			c.CheckThat("no worktree for the name: exits 2", r.code == 2 && r.stdout == "")
		}})
}

// The limits of close, abandon and finish (D9, D32).
func TestLandLimits(t *testing.T) {
	rc.Run(t, rc.Spec{Name: "git:land, the old marks and a foreign lock", Values: landValues, Change: precommitBothBranches, Call: landPrep(true),
		Check: func(c *rc.Case) {
			// The marks of the old land.mjs.
			wt := c.Path(".worktrees/old")
			git(c, c.Consumer, "worktree", "add", "--quiet", "-b", "old", wt, "develop")
			git(c, c.Consumer, "config", "branch.old.vwfLandBase", plainGit(c.Consumer, "rev-parse", "develop"))
			harness.WriteFile(c.T, filepath.Join(wt, "notes.md"), "two\n")
			git(c, wt, "commit", "--quiet", "--no-verify", "-am", "old", "-m", "Vwf-Land: close")
			r := landClose(c, "", "old")
			c.CheckThat("old marks: close fails", r.code == 1 && r.str("kind") == "failed" &&
				strings.Contains(r.str("reason"), "not a branch of git:land:open"))
			r = landRun(c, "", "", nil, "git:land:abandon", "old")
			c.CheckThat("old marks: abandon keeps the branch", r.code == 0 && r.json["abandoned"] == true &&
				hasRef(c.Consumer, "refs/heads/old"))

			// A lock that git:land did not set.
			wt = opened(c, "", landName, "two\n")
			git(c, c.Consumer, "worktree", "unlock", wt)
			git(c, c.Consumer, "worktree", "lock", "--reason", "busy run", wt)
			r = landClose(c, "", landName)
			c.CheckThat("foreign lock: close fails", r.code == 1 && r.str("kind") == "failed" && strings.Contains(r.str("reason"), "busy run"))
			r = landRun(c, "", "", nil, "git:land:abandon", landName)
			c.CheckThat("foreign lock: abandon refuses", r.code == 1 && r.json["abandoned"] == false)
			c.CheckThat("foreign lock: the lock stays", lockOf(c, wt) == "busy run")
			c.CheckThat("foreign lock: the worktree stays", isDir(wt))
		}})
	rc.Run(t, rc.Spec{Name: "git:land, a refused removal", Values: landValues + "\n[worktree]\nfiles = [ \".env.local\" ]",
		Change: precommitBothBranches, Call: landPrep(true),
		Check: func(c *rc.Case) {
			harness.AppendFile(c.T, c.Path(".git/info/exclude"), ".env.local\n")
			harness.WriteFile(c.T, c.Path(".env.local"), "A=1\n")
			wt := opened(c, "", landName, "two\n")
			harness.WriteFile(c.T, filepath.Join(wt, ".env.local"), "A=2\n")
			r := landClose(c, "", landName)
			c.CheckThat("changed copy: lands with a warning", r.code == 0 && r.json["landed"] == true &&
				strings.Contains(r.str("warning"), ".env.local is different from the file in the main checkout"))
			c.CheckThat("changed copy: the worktree stays", isDir(wt))
			c.CheckThat("changed copy: the lock does not come back", lockOf(c, wt) == "")

			// finish: the worktree that is left stays while the copy differs.
			r = landRun(c, "", "", nil, "git:land:finish", landName, "--into", "develop")
			c.CheckThat("finish, a worktree that stays: exits 1", r.code == 1 &&
				r.str("command") == "mise run git:worktree:delete "+landName)
			harness.WriteFile(c.T, filepath.Join(wt, ".env.local"), "A=1\n")
			r = landRun(c, "", "", nil, "git:land:finish", landName, "--into", "develop")
			c.CheckThat("finish, a worktree that is left: exits 0", r.code == 0 && r.json["finished"] == true)
			c.CheckThat("finish: the worktree is gone", rc.NoFile(wt))
			c.CheckThat("finish: the branch is gone", branchGone(c, landName))
		}})
	rc.Run(t, rc.Spec{Name: "git:land, a change inside a submodule", Values: landValues, Change: precommitBothBranches, Call: landPrep(true),
		Check: func(c *rc.Case) {
			// git add -A does not stage a file inside a submodule, so close lands,
			// and the worktree stays with that file; finish keeps it too.
			withSub(c, false)
			git(c, c.Consumer, "push", "--quiet", "--no-verify", "origin", "main:develop")
			git(c, c.Consumer, "branch", "--force", "develop", "main")
			harness.WriteFile(c.T, c.Path(".stub-setup"), "git -c protocol.file.allow=always submodule update -q --init\n")
			r := landOpen(c, "", landName)
			wt := r.str("worktree")
			harness.WriteFile(c.T, filepath.Join(wt, "notes.md"), "two\n")
			kept := filepath.Join(wt, "sub", "kept.txt")
			harness.WriteFile(c.T, kept, "x\n")
			r = landClose(c, "", landName)
			c.CheckThat("submodule change: lands with a warning", r.code == 0 && r.json["landed"] == true &&
				strings.Contains(r.str("warning"), "has changes"))
			c.CheckThat("submodule change: the worktree and the file stay", isDir(wt) && harness.ReadFile(kept) == "x\n")
			c.CheckThat("submodule change: the branch stays", hasRef(c.Consumer, "refs/heads/"+landName))

			r = landRun(c, "", "", nil, "git:land:finish", landName, "--into", "develop")
			c.CheckThat("finish, a submodule change: exits 1", r.code == 1 && r.json["finished"] == false &&
				strings.Contains(r.str("reason"), "has changes") &&
				r.str("command") == "mise run git:worktree:delete "+landName)
			c.CheckThat("finish, a submodule change: the file stays", harness.ReadFile(kept) == "x\n")
			c.CheckThat("finish, a submodule change: the branch stays", hasRef(c.Consumer, "refs/heads/"+landName))
		}})
	rc.Run(t, rc.Spec{Name: "git:land:abandon, a submodule stash", Values: landValues, Change: precommitBothBranches, Call: landPrep(true),
		Check: func(c *rc.Case) {
			// A submodule stash keeps the worktree, and the lock comes back.
			withSub(c, false)
			git(c, c.Consumer, "push", "--quiet", "--no-verify", "origin", "main:develop")
			git(c, c.Consumer, "branch", "--force", "develop", "main")
			harness.WriteFile(c.T, c.Path(".stub-setup"), "git -c protocol.file.allow=always submodule update -q --init\n")
			r := landOpen(c, "", "st")
			wt := r.str("worktree")
			harness.WriteFile(c.T, filepath.Join(wt, "sub", "stashed.txt"), "x\n")
			git(c, filepath.Join(wt, "sub"), "stash", "push", "--quiet", "--include-untracked")
			r = landRun(c, "", "", nil, "git:land:abandon", "st")
			c.CheckThat("submodule stash: abandon refuses", r.code == 1 && r.json["abandoned"] == false &&
				strings.Contains(r.str("reason"), "the submodule sub has a stash"))
			c.CheckThat("submodule stash: the lock comes back", lockOf(c, wt) == "git:land: st")
			c.CheckThat("submodule stash: the branch stays", hasRef(c.Consumer, "refs/heads/st"))
		}})
	rc.Run(t, rc.Spec{Name: "git:land:abandon, a submodule commit", Values: landValues, Change: precommitBothBranches, Call: landPrep(true),
		Check: func(c *rc.Case) {
			// A submodule commit that origin does not have keeps the worktree, and
			// the lock comes back.
			withSub(c, false)
			git(c, c.Consumer, "push", "--quiet", "--no-verify", "origin", "main:develop")
			git(c, c.Consumer, "branch", "--force", "develop", "main")
			harness.WriteFile(c.T, c.Path(".stub-setup"), "git -c protocol.file.allow=always submodule update -q --init\n")
			r := landOpen(c, "", "sc")
			wt := r.str("worktree")
			git(c, filepath.Join(wt, "sub"), "commit", "--quiet", "--no-verify", "--allow-empty", "-m", "local")
			r = landRun(c, "", "", nil, "git:land:abandon", "sc")
			c.CheckThat("submodule commit: abandon refuses", r.code == 1 && r.json["abandoned"] == false &&
				strings.Contains(r.str("reason"), "HEAD of the submodule sub has 1 commit(s) that origin and no local branch have"))
			c.CheckThat("submodule commit: the lock comes back", lockOf(c, wt) == "git:land: sc")
			c.CheckThat("submodule commit: the worktree stays", isDir(wt))
			c.CheckThat("submodule commit: the branch stays", hasRef(c.Consumer, "refs/heads/sc"))
		}})
}

// The D25 rule and --cd: from another repository the tasks work, and in a
// nested repository without the task they stop with exit 2.
func TestLandRunCd(t *testing.T) {
	rc.Run(t, rc.Spec{Name: "git:land with --cd and in a nested repository", Values: landValues, Change: precommitBothBranches, Call: landPrep(true),
		Check: func(c *rc.Case) {
			other := filepath.Join(c.Dir, "other")
			mkdir(c, other)
			git(c, other, "init", "--quiet", "-b", "main")
			r := landRun(c, "", other, nil, "--cd", c.Consumer, "git:land:open", landName, "--into", "develop")
			c.CheckThat("run --cd: open exits 0", r.code == 0 && r.json != nil)
			harness.WriteFile(c.T, filepath.Join(r.str("worktree"), "notes.md"), "two\n")
			r = landRun(c, "", other, nil, "--cd", c.Consumer, "git:land:close", landName, "--into", "develop", "--message", "docs: x")
			c.CheckThat("run --cd: close lands", r.code == 0 && r.json["landed"] == true)

			nested := c.Path("nested")
			mkdir(c, nested)
			git(c, nested, "init", "--quiet", "-b", "main")
			harness.WriteFile(c.T, filepath.Join(nested, "mise.toml"), "[tools]\n")
			for _, args := range [][]string{
				{"git:land:open", "n", "--into", "develop"},
				{"git:land:close", "n", "--into", "develop", "--message", "x"},
				{"git:land:abandon", "n"},
				{"git:land:finish", "n", "--into", "develop"},
			} {
				r = landRun(c, "", nested, nil, args...)
				c.CheckThat("nested: "+args[0]+" exits 2 with nothing on stdout", r.code == 2 && r.stdout == "")
				c.CheckThat("nested: "+args[0]+" names the other repository", c.LogHas("is a task of"))
			}
			c.CheckThat("nested: no branch n", branchGone(c, "n"))
		}})
	rc.Run(t, rc.Spec{Name: "git:land in a submodule", Values: landValues, Change: precommitBothBranches, Call: landPrep(true),
		Check: func(c *rc.Case) {
			origin := filepath.Join(c.Dir, "origin.git")
			sup := filepath.Join(c.Dir, "super")
			git(c, c.Dir, "init", "--quiet", "-b", "main", sup)
			git(c, sup, "-c", "protocol.file.allow=always", "submodule", "add", "--quiet", "-b", "develop", origin, "sub")
			git(c, sup, "commit", "--quiet", "--no-verify", "-m", "add sub")
			sub := filepath.Join(sup, "sub")
			git(c, sub, "branch", "--force", "main", "origin/main")
			r := landRun(c, "", sub, nil, "git:land:open", landName, "--into", "develop")
			c.CheckThat("submodule: open exits 0", r.code == 0)
			c.CheckThat("submodule: the worktree is in the submodule", r.str("worktree") == realPath(c, filepath.Join(sub, ".worktrees", landName)))
			c.CheckThat("submodule: no branch in the superproject", !hasRef(sup, "refs/heads/"+landName))
			harness.WriteFile(c.T, filepath.Join(r.str("worktree"), "notes.md"), "two\n")
			r = landRun(c, "", sub, nil, "git:land:close", landName, "--into", "develop", "--message", "docs: sub")
			c.CheckThat("submodule: close lands on the origin of the submodule", r.code == 0 &&
				plainGit(origin, "show", "develop:notes.md") == "two")
			c.CheckThat("submodule: the superproject did not change", plainGit(sup, "log", "-1", "--format=%s") == "add sub")

			r = landRun(c, "", sub, nil, "git:land:open", "two", "--into", "develop")
			wt := r.str("worktree")
			r = landRun(c, "", sub, nil, "git:land:abandon", "two")
			c.CheckThat("submodule: abandon exits 0", r.code == 0 && rc.NoFile(wt) && !hasRef(sub, "refs/heads/two"))
		}})
}
