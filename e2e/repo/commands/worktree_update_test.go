package commands

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
	rc "github.com/virajp/bootstrap/e2e/internal/repocase"
)

// The task git:worktree:update (D13 to D17, D20, D30, D31, D35, D39): a merge
// of origin/<default branch> into the work branch of a worktree, of its
// submodules with a work branch and of its sibling worktrees. The cases use
// the stub git:worktree:setup of the land cases, and remove the hook config.

// fileProtocol lets git clone a submodule from a folder, through the entries
// of the environment that the task keeps for the setup.
var fileProtocol = []string{"GIT_CONFIG_COUNT=1", "GIT_CONFIG_KEY_0=protocol.file.allow", "GIT_CONFIG_VALUE_0=always"}

// updResult is one run of git:worktree:update.
type updResult struct {
	code  int
	repos []map[string]any
}

// updRun runs git:worktree:update in <dir> with <args>, the fake bin <bin>
// first on PATH and the file protocol.
func updRun(c *rc.Case, bin, dir string, args ...string) updResult {
	c.T.Helper()
	r := landRun(c, bin, dir, fileProtocol, append([]string{"git:worktree:update"}, args...)...)
	u := updResult{code: r.code}
	if list, ok := r.json["repositories"].([]any); ok {
		for _, item := range list {
			if m, ok := item.(map[string]any); ok {
				u.repos = append(u.repos, m)
			}
		}
	}
	return u
}

// repo gives the result of the repository at <path>, else nil.
func (u updResult) repo(c *rc.Case, path string) map[string]any {
	path = realPath(c, path)
	for _, m := range u.repos {
		if m["path"] == path {
			return m
		}
	}
	return nil
}

// field gives the string value of <key> of the result of <path>.
func (u updResult) field(c *rc.Case, path, key string) string {
	s, _ := u.repo(c, path)[key].(string)
	return s
}

// featWorktree adds the worktree .worktrees/<b> on the new branch <b> from
// develop, with one commit of the file <b>.md, and gives its folder.
func featWorktree(c *rc.Case, b string) string {
	wt := c.Path(".worktrees/" + b)
	git(c, c.Consumer, "worktree", "add", "--quiet", "-b", b, wt, "develop")
	harness.WriteFile(c.T, filepath.Join(wt, b+".md"), b+"\n")
	git(c, wt, "add", "-A")
	git(c, wt, "commit", "--quiet", "--no-verify", "-m", "work "+b)
	return wt
}

// commitIn commits the file <file> with <text> in the repository <dir>.
func commitIn(c *rc.Case, dir, file, text string) {
	harness.WriteFile(c.T, filepath.Join(dir, file), text)
	git(c, dir, "add", "-A")
	git(c, dir, "commit", "--quiet", "--no-verify", "-m", "change "+file)
}

// addSub makes the repository <name>src with one commit and adds it as the
// submodule <name> of <dir>, with a commit.
func addSub(c *rc.Case, dir, name string) string {
	src := filepath.Join(c.Dir, name+"src")
	git(c, c.Dir, "init", "--quiet", "-b", "main", "--", src)
	commitIn(c, src, "c.txt", "one\n")
	git(c, dir, "-c", "protocol.file.allow=always", "submodule", "add", "--quiet", src, name)
	git(c, dir, "commit", "--quiet", "--no-verify", "-m", "add "+name)
	return src
}

// subSeed adds the submodules of <add> to main, then sets develop to main on
// the consumer and on origin.
func subSeed(c *rc.Case, add func()) {
	add()
	git(c, c.Consumer, "branch", "--force", "develop", "main")
	git(c, c.Consumer, "push", "--quiet", "--no-verify", "origin", "main", "develop")
}

// subTree adds the worktree .worktrees/<b> on the new branch <b> from develop,
// with each submodule checked out.
func subTree(c *rc.Case, b string) string {
	wt := c.Path(".worktrees/" + b)
	git(c, c.Consumer, "worktree", "add", "--quiet", "-b", b, wt, "develop")
	git(c, wt, "-c", "protocol.file.allow=always", "submodule", "update", "--quiet", "--init", "--recursive")
	return wt
}

func head(dir string) string { return plainGit(dir, "rev-parse", "HEAD") }

func onBranch(dir string) string { return plainGit(dir, "symbolic-ref", "--short", "-q", "HEAD") }

func TestWorktreeUpdate(t *testing.T) {
	rc.Run(t, rc.Spec{Name: "git:worktree:update: moved, current, setup", Values: landValues,
		Change: precommitBothBranches, Call: landPrep(true),
		Check: func(c *rc.Case) {
			wt := featWorktree(c, "feat")
			before := head(wt)
			pushOther(c, "other.md", "one\n")
			u := updRun(c, "", wt)
			c.CheckThat("moved: exits 0", u.code == 0 && len(u.repos) == 1)
			c.CheckThat("moved: the result", u.field(c, wt, "result") == "moved" && u.field(c, wt, "type") == "root" &&
				u.field(c, wt, "branch") == "feat" && u.field(c, wt, "ref") == "origin/develop" &&
				u.field(c, wt, "before") == before && u.field(c, wt, "after") == head(wt))
			c.CheckThat("moved: a merge commit keeps the commit of the branch",
				plainGit(wt, "rev-parse", "HEAD^1") == before &&
					plainGit(wt, "rev-parse", "HEAD^2") == plainGit(wt, "rev-parse", "origin/develop"))
			c.CheckThat("moved: the setup ran", u.field(c, wt, "setup") == "ran")
			c.CheckThat("moved: no push without pr", u.repo(c, wt)["pushed"] == false)
			c.CheckThat("moved: no reason, no files", u.repo(c, wt)["reason"] == nil && u.repo(c, wt)["files"] == nil)

			u = updRun(c, "", wt)
			c.CheckThat("a second update in a row: current", u.code == 0 && u.field(c, wt, "result") == "current" &&
				u.field(c, wt, "setup") == "skipped" && u.field(c, wt, "before") == u.field(c, wt, "after"))

			ff := c.Path(".worktrees/ff")
			git(c, c.Consumer, "worktree", "add", "--quiet", "-b", "ff", ff, "develop")
			pushOther(c, "other.md", "two\n")
			u = updRun(c, "", ff)
			c.CheckThat("a fast-forward: moved to origin/develop", u.code == 0 && u.field(c, ff, "result") == "moved" &&
				head(ff) == plainGit(ff, "rev-parse", "origin/develop"))

			pushOther(c, "other.md", "three\n")
			u = updRun(c, "", wt, "--no-setup")
			c.CheckThat("--no-setup: moved, setup skipped", u.code == 0 && u.field(c, wt, "result") == "moved" &&
				u.field(c, wt, "setup") == "skipped")

			harness.WriteFile(c.T, c.Path(".stub-setup"), "exit 3\n")
			pushOther(c, "other.md", "four\n")
			u = updRun(c, "", wt)
			c.CheckThat("a failed setup: exit 0, moved", u.code == 0 && u.field(c, wt, "result") == "moved")
			c.CheckThat("a failed setup: setup failed with a warning", u.field(c, wt, "setup") == "failed" &&
				strings.Contains(u.field(c, wt, "warning"), "git:worktree:setup failed"))

			harness.WriteFile(c.T, c.Path(".stub-setup"), "echo changed >> notes.md\n")
			pushOther(c, "other.md", "five\n")
			u = updRun(c, "", wt)
			c.CheckThat("a setup that changes a file: the warning names it", u.code == 0 &&
				strings.Contains(u.field(c, wt, "warning"), "notes.md"))
			c.CheckThat("a setup that changes a file: the change stays", strings.Contains(harness.ReadFile(filepath.Join(wt, "notes.md")), "changed"))
			git(c, wt, "checkout", "--quiet", "--", "notes.md")
			_ = os.Remove(c.Path(".stub-setup"))

			git(c, c.Consumer, "worktree", "lock", "--reason", "busy run", wt)
			pushOther(c, "other.md", "six\n")
			u = updRun(c, "", wt)
			c.CheckThat("another lock: moved", u.code == 0 && u.field(c, wt, "result") == "moved")
			git(c, c.Consumer, "worktree", "unlock", wt)

			u = updRun(c, "", c.Consumer)
			c.CheckThat("a core branch: exit 2 with nothing on stdout", u.code == 2 && u.repos == nil)
			git(c, ff, "checkout", "--quiet", "--detach")
			u = updRun(c, "", ff)
			c.CheckThat("a detached HEAD: exit 2 with nothing on stdout", u.code == 2 && u.repos == nil)
		}})
	rc.Run(t, rc.Spec{Name: "git:worktree:update: the checks, a conflict, a hook", Values: landValues,
		Change: precommitBothBranches, Call: landPrep(true),
		Check: func(c *rc.Case) {
			wt := featWorktree(c, "feat")
			before := head(wt)
			pushOther(c, "other.md", "one\n")
			nothing := func(name string, u updResult, reason string) {
				c.CheckThat(name+": exit 1", u.code == 1)
				c.CheckThat(name+": failed with the reason", u.field(c, wt, "result") == "failed" &&
					strings.Contains(u.field(c, wt, "reason"), reason))
				c.CheckThat(name+": nothing moves", head(wt) == before)
			}

			harness.WriteFile(c.T, filepath.Join(wt, "notes.md"), "edit\n")
			nothing("an uncommitted file", updRun(c, "", wt), "notes.md")
			git(c, wt, "checkout", "--quiet", "--", "notes.md")
			harness.WriteFile(c.T, filepath.Join(wt, "new.md"), "x\n")
			nothing("an untracked file", updRun(c, "", wt), "new.md")
			_ = os.Remove(filepath.Join(wt, "new.md"))

			gitDir := plainGit(wt, "rev-parse", "--absolute-git-dir")
			harness.WriteFile(c.T, filepath.Join(gitDir, "MERGE_HEAD"), before+"\n")
			nothing("a merge in progress", updRun(c, "", wt), "a merge is in progress")
			_ = os.Remove(filepath.Join(gitDir, "MERGE_HEAD"))

			git(c, c.Consumer, "worktree", "lock", "--reason", "git:land: feat", wt)
			nothing("a git:land lock", updRun(c, "", wt), "git:land: feat")
			git(c, c.Consumer, "worktree", "unlock", wt)

			origin := filepath.Join(c.Dir, "origin.git")
			git(c, c.Consumer, "remote", "set-url", "origin", filepath.Join(c.Dir, "missing.git"))
			nothing("a failed fetch", updRun(c, "", wt), "git fetch origin failed")
			git(c, c.Consumer, "remote", "set-url", "origin", origin)

			git(c, wt, "push", "--quiet", "--no-verify", "-u", "origin", "feat")
			git(c, wt, "reset", "--quiet", "--hard", "HEAD~1")
			before = head(wt)
			nothing("origin/feat is ahead", updRun(c, "", wt), "origin/feat has 1 commit(s)")
			git(c, wt, "reset", "--quiet", "--hard", "origin/feat")
			before = head(wt)

			develop := plainGit(origin, "rev-parse", "develop")
			git(c, origin, "update-ref", "-d", "refs/heads/develop")
			nothing("no origin/develop", updRun(c, "", wt), "origin has no branch develop")
			git(c, origin, "update-ref", "refs/heads/develop", develop)

			// A conflict: the merge is aborted, and the worktree is clean.
			commitIn(c, wt, "other.md", "mine\n")
			before = head(wt)
			u := updRun(c, "", wt)
			c.CheckThat("a conflict: exit 1", u.code == 1)
			files, _ := u.repo(c, wt)["files"].([]any)
			c.CheckThat("a conflict: the files", u.field(c, wt, "result") == "conflict" && len(files) == 1 && files[0] == "other.md")
			c.CheckThat("a conflict: a reason", strings.Contains(u.field(c, wt, "reason"), "conflicts on other.md"))
			c.CheckThat("a conflict: clean after it", head(wt) == before && plainGit(wt, "status", "--porcelain") == "" &&
				!hasRef(wt, "MERGE_HEAD"))
			git(c, wt, "reset", "--quiet", "--hard", "HEAD~1")

			// A hook that fails: no unmerged file, so the result is failed.
			oldHooks := plainGit(c.Consumer, "config", "--get", "core.hooksPath")
			hooks := filepath.Join(c.Dir, "hooks")
			mkdir(c, hooks)
			git(c, c.Consumer, "config", "core.hooksPath", hooks)
			writeScript(c, filepath.Join(hooks, "pre-merge-commit"), "#!/bin/sh\necho hook says no >&2\nexit 1\n")
			before = head(wt)
			u = updRun(c, "", wt)
			c.CheckThat("a failed hook: exit 1, failed", u.code == 1 && u.field(c, wt, "result") == "failed" &&
				strings.Contains(u.field(c, wt, "reason"), "git merge origin/develop failed"))
			c.CheckThat("a failed hook: clean after it", head(wt) == before && plainGit(wt, "status", "--porcelain") == "")
			if oldHooks != "" {
				git(c, c.Consumer, "config", "core.hooksPath", oldHooks)
			} else {
				git(c, c.Consumer, "config", "--unset", "core.hooksPath")
			}
		}})
	rc.Run(t, rc.Spec{Name: "git:worktree:update: no remote", Values: landValues,
		Change: precommitBothBranches, Call: landPrep(false),
		Check: func(c *rc.Case) {
			wt := featWorktree(c, "feat")
			commitIn(c, c.Consumer, "x.md", "x\n")
			git(c, c.Consumer, "branch", "--force", "develop", "main")
			u := updRun(c, "", wt)
			c.CheckThat("no remote: moved with the local develop", u.code == 0 && u.field(c, wt, "result") == "moved" &&
				u.field(c, wt, "ref") == "develop" && isFile(filepath.Join(wt, "x.md")))
		}})
	rc.Run(t, rc.Spec{Name: "git:worktree:update: pr", Values: landPrValues,
		Change: precommitBothBranches, Call: landPrep(true),
		Check: func(c *rc.Case) {
			origin := filepath.Join(c.Dir, "origin.git")
			wt := featWorktree(c, "feat")
			git(c, wt, "push", "--quiet", "--no-verify", "-u", "origin", "feat")
			pushOther(c, "other.md", "one\n")
			u := updRun(c, "", wt)
			c.CheckThat("pr: moved and pushed", u.code == 0 && u.field(c, wt, "result") == "moved" &&
				u.repo(c, wt)["pushed"] == true && plainGit(origin, "rev-parse", "feat") == head(wt))

			git(c, c.Consumer, "config", "remote.origin.pushurl", filepath.Join(c.Dir, "missing.git"))
			pushOther(c, "other.md", "two\n")
			u = updRun(c, "", wt)
			c.CheckThat("pr, a failed push: moved, not pushed, a warning", u.code == 0 &&
				u.field(c, wt, "result") == "moved" && u.repo(c, wt)["pushed"] == false &&
				strings.Contains(u.field(c, wt, "warning"), "git push origin feat failed"))
			git(c, c.Consumer, "config", "--unset", "remote.origin.pushurl")

			git(c, origin, "update-ref", "-d", "refs/heads/feat")
			pushOther(c, "other.md", "three\n")
			u = updRun(c, "", wt)
			c.CheckThat("pr, the branch is gone from origin: moved, no push, a warning", u.code == 0 &&
				u.field(c, wt, "result") == "moved" && u.repo(c, wt)["pushed"] == false &&
				strings.Contains(u.field(c, wt, "warning"), "origin no longer has the branch") && !hasRef(origin, "refs/heads/feat"))
		}})
	rc.Run(t, rc.Spec{Name: "git:worktree:update: submodules", Values: landValues,
		Change: precommitBothBranches, Call: landPrep(true),
		Check: func(c *rc.Case) {
			var src string
			subSeed(c, func() { src = addSub(c, c.Consumer, "sub") })

			// A submodule with a work branch moves first, and stays on its
			// branch after the setup.
			harness.WriteFile(c.T, c.Path(".stub-setup"),
				"echo \"update=$(git config --get submodule.sub.update)\" >> \"$common/stub.log\"\n"+
					"git -c protocol.file.allow=always submodule update -q --init --recursive\n")
			wt := subTree(c, "feat")
			sub := filepath.Join(wt, "sub")
			git(c, sub, "checkout", "--quiet", "-b", "subwork")
			commitIn(c, sub, "s.txt", "work\n")
			commitIn(c, src, "c.txt", "two\n")
			u := updRun(c, "", wt)
			c.CheckThat("work submodule: exit 0, two results", u.code == 0 && len(u.repos) == 2)
			c.CheckThat("work submodule: the submodule comes first", len(u.repos) == 2 && u.repos[0]["path"] == realPath(c, sub))
			c.CheckThat("work submodule: moved", u.field(c, sub, "result") == "moved" && u.field(c, sub, "type") == "submodule" &&
				u.field(c, sub, "ref") == "origin/main" && u.field(c, sub, "setup") == "skipped")
			c.CheckThat("work submodule: the root is current, and the setup ran",
				u.field(c, wt, "result") == "current" && u.field(c, wt, "setup") == "ran")
			c.CheckThat("work submodule: the setup had update=none", strings.Contains(harness.ReadFile(c.Path(".git/stub.log")), "update=none"))
			c.CheckThat("work submodule: still on its work branch", onBranch(sub) == "subwork")
			c.CheckThat("work submodule: no pointer commit", plainGit(wt, "rev-parse", "HEAD") == plainGit(wt, "rev-parse", "develop"))
			_ = os.Remove(c.Path(".stub-setup"))

			// A submodule with no work branch moves to the commit that the
			// updated branch records, and is not listed.
			nw := subTree(c, "nw")
			tmp := c.Path(".worktrees/tmp")
			git(c, c.Consumer, "worktree", "add", "--quiet", tmp, "develop")
			git(c, tmp, "-c", "protocol.file.allow=always", "submodule", "update", "--quiet", "--init")
			git(c, filepath.Join(tmp, "sub"), "checkout", "--quiet", "--detach", "origin/main")
			newSub := head(filepath.Join(tmp, "sub"))
			git(c, tmp, "add", "sub")
			git(c, tmp, "commit", "--quiet", "--no-verify", "-m", "move sub")
			git(c, tmp, "push", "--quiet", "--no-verify", "origin", "develop")
			git(c, c.Consumer, "worktree", "remove", "--force", tmp)
			u = updRun(c, "", nw)
			c.CheckThat("no work branch: exit 0, one result", u.code == 0 && len(u.repos) == 1)
			c.CheckThat("no work branch: the root moved", u.field(c, nw, "result") == "moved")
			c.CheckThat("no work branch: the submodule moved", head(filepath.Join(nw, "sub")) == newSub)

			// A submodule with no work branch and a commit that origin does
			// not have stops each repository.
			commitIn(c, filepath.Join(nw, "sub"), "local.txt", "x\n")
			git(c, filepath.Join(nw, "sub"), "checkout", "--quiet", "--detach", "HEAD")
			git(c, nw, "add", "sub")
			git(c, nw, "commit", "--quiet", "--no-verify", "-m", "record")
			pushOther(c, "other.md", "one\n")
			u = updRun(c, "", nw)
			c.CheckThat("a local submodule commit: failed, the reason names the submodule", u.code == 1 &&
				u.field(c, nw, "result") == "failed" && strings.Contains(u.field(c, nw, "reason"), "commit(s) that origin does not have"))
		}})
	rc.Run(t, rc.Spec{Name: "git:worktree:update: a nested work branch", Values: landValues,
		Change: precommitBothBranches, Call: landPrep(true),
		Check: func(c *rc.Case) {
			subSeed(c, func() { withSub(c, true) })
			wt := subTree(c, "feat")
			inner := filepath.Join(wt, "sub", "inner")
			git(c, inner, "checkout", "--quiet", "-b", "innerwork")
			commitIn(c, inner, "i.txt", "work\n")
			commitIn(c, filepath.Join(c.Dir, "innersrc"), "c.txt", "two\n")
			pushOther(c, "other.md", "one\n")
			u := updRun(c, "", wt)
			c.CheckThat("nested: exit 0, two results", u.code == 0 && len(u.repos) == 2)
			c.CheckThat("nested: the inner submodule moved", u.field(c, inner, "result") == "moved")
			c.CheckThat("nested: the root moved", u.field(c, wt, "result") == "moved")
			c.CheckThat("nested: the outer submodule is not listed", u.repo(c, filepath.Join(wt, "sub")) == nil)
			c.CheckThat("nested: the inner submodule stays on its branch", onBranch(inner) == "innerwork")
		}})
	rc.Run(t, rc.Spec{Name: "git:worktree:update: a submodule conflict and a sibling", Values: landValues + `
[members.api]
folder = "../api"
type = "sibling"
url = "https://example.com/api"`,
		Change: precommitBothBranches, Call: landPrep(true),
		Check: func(c *rc.Case) {
			var src, src2 string
			subSeed(c, func() {
				src = addSub(c, c.Consumer, "sub")
				src2 = addSub(c, c.Consumer, "sub2")
			})
			wt := subTree(c, "feat")
			sub, sub2 := filepath.Join(wt, "sub"), filepath.Join(wt, "sub2")
			git(c, sub, "checkout", "--quiet", "-b", "subwork")
			commitIn(c, sub, "c.txt", "mine\n")
			commitIn(c, src, "c.txt", "theirs\n")
			git(c, sub2, "checkout", "--quiet", "-b", "sub2work")
			commitIn(c, src2, "d.txt", "two\n")
			pushOther(c, "other.md", "one\n")

			// The sibling api, with its own submodule lib on a work branch.
			apisrc := filepath.Join(c.Dir, "apisrc")
			git(c, c.Dir, "init", "--quiet", "-b", "main", "--", apisrc)
			commitIn(c, apisrc, "a.txt", "one\n")
			api := filepath.Join(c.Dir, "api")
			git(c, c.Dir, "clone", "--quiet", apisrc, api)
			libsrc := addSub(c, api, "lib")
			git(c, api, "checkout", "--quiet", "-b", "feat")
			lib := filepath.Join(api, "lib")
			git(c, lib, "checkout", "--quiet", "-b", "libwork")
			commitIn(c, libsrc, "c.txt", "two\n")
			commitIn(c, apisrc, "b.txt", "two\n")

			u := updRun(c, "", wt)
			c.CheckThat("submodule conflict: exit 1", u.code == 1)
			c.CheckThat("submodule conflict: the conflict", u.field(c, sub, "result") == "conflict")
			c.CheckThat("submodule conflict: a second submodule still moves", u.field(c, sub2, "result") == "moved")
			c.CheckThat("submodule conflict: the outer worktree is skipped", u.field(c, wt, "result") == "skipped" &&
				strings.Contains(u.field(c, wt, "reason"), realPath(c, sub)+" stopped"))
			c.CheckThat("submodule conflict: the outer worktree did not move", head(wt) == plainGit(wt, "rev-parse", "develop"))
			c.CheckThat("sibling: its submodule moved first", u.field(c, lib, "result") == "moved" &&
				indexOfRepo(c, u, lib) < indexOfRepo(c, u, api))
			c.CheckThat("sibling: moved", u.field(c, api, "result") == "moved" && u.field(c, api, "type") == "sibling" &&
				isFile(filepath.Join(api, "b.txt")))
			c.CheckThat("sibling: its submodule stays on its branch", onBranch(lib) == "libwork")
		}})
}

// indexOfRepo gives the place of the result of <path> in the list, else -1.
func indexOfRepo(c *rc.Case, u updResult, path string) int {
	path = realPath(c, path)
	for i, m := range u.repos {
		if m["path"] == path {
			return i
		}
	}
	return -1
}
