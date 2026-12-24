package commands

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/virajp/bootstrap/e2e/internal/harness"
	rc "github.com/virajp/bootstrap/e2e/internal/repocase"
)

// The task git:worktree:clean (D4, D6, D7, D11, D12, D33, D34, D38, D40): the
// removal of the finished worktrees and branches, here and in each member.
// The cases use a fake gh and a fake lsof, and set the quiet time with
// os.Chtimes.

// fakeLsof is a fake lsof. It counts its calls in lsof-n, and prints one
// process with the folder /, the file procs, and from the second call the
// file procs2.
const fakeLsof = `#!/bin/bash
bin=$(cd "$(dirname "$0")" && pwd)
n=$(( $(cat "$bin/lsof-n" 2>/dev/null || echo 0) + 1 ))
echo "$n" > "$bin/lsof-n"
printf 'p1\ncinit\nn/\n'
if [ -f "$bin/procs" ]; then cat "$bin/procs"; fi
if [ "$n" -ge 2 ] && [ -f "$bin/procs2" ]; then cat "$bin/procs2"; fi
exit 0
`

// cleanBin gives the fake bin of fakeBin with the fake lsof.
func cleanBin(c *rc.Case) string {
	bin := fakeBin(c)
	writeScript(c, filepath.Join(bin, "lsof"), fakeLsof)
	return bin
}

// cleanResult is one run of git:worktree:clean.
type cleanResult struct {
	code  int
	lines []map[string]any
}

// cleanRun runs git:worktree:clean in <dir> (the consumer when empty) with
// <args>, the fake bin <bin> and the environment <extra>.
func cleanRun(c *rc.Case, bin, dir string, extra []string, args ...string) cleanResult {
	c.T.Helper()
	r := landRun(c, bin, dir, extra, append([]string{"git:worktree:clean"}, args...)...)
	out := cleanResult{code: r.code}
	for _, text := range strings.Split(strings.TrimSpace(r.stdout), "\n") {
		var m map[string]any
		if text != "" && json.Unmarshal([]byte(text), &m) == nil {
			out.lines = append(out.lines, m)
		}
	}
	return out
}

// line gives the line of the kind <kind> whose path (or branch, for the kind
// branch) is <what>, else nil.
func (r cleanResult) line(c *rc.Case, kind, what string) map[string]any {
	key := "path"
	if kind == "branch" {
		key = "branch"
	} else {
		what = realPath(c, what)
	}
	for _, m := range r.lines {
		if m["kind"] == kind && m[key] == what {
			return m
		}
	}
	return nil
}

// is tells whether the line of <kind> <what> has the result <result> and a
// reason with <reason>.
func (r cleanResult) is(c *rc.Case, kind, what, result, reason string) bool {
	m := r.line(c, kind, what)
	if m == nil || m["result"] != result {
		return false
	}
	text, _ := m["reason"].(string)
	return strings.Contains(text, reason)
}

// makeOld sets the modification time of each file to 48 hours ago.
func makeOld(c *rc.Case, files ...string) {
	old := time.Now().Add(-48 * time.Hour)
	for _, f := range files {
		if err := os.Chtimes(f, old, old); err != nil {
			c.T.Fatal(err)
		}
	}
}

// oldWorktree ends the quiet time of the worktree <wt> and of its checked-out
// submodules.
func oldWorktree(c *rc.Case, wt string, subs ...string) {
	for _, dir := range append([]string{wt}, subs...) {
		makeOld(c, filepath.Join(plainGit(dir, "rev-parse", "--absolute-git-dir"), "logs", "HEAD"))
	}
}

// oldBranch ends the quiet time of the branch <b> of the repository <dir>.
func oldBranch(c *rc.Case, dir, b string) {
	common := plainGit(dir, "rev-parse", "--path-format=absolute", "--git-common-dir")
	makeOld(c, filepath.Join(common, "logs", "refs", "heads", b))
}

// plainTree adds the worktree .worktrees/<b> on the new branch <b> from
// develop.
func plainTree(c *rc.Case, b string) string {
	wt := c.Path(".worktrees/" + b)
	git(c, c.Consumer, "worktree", "add", "--quiet", "-b", b, wt, "develop")
	return wt
}

// pathWithout gives the PATH of the test with no folder that has <name>.
func pathWithout(name string, first ...string) string {
	dirs := append([]string{}, first...)
	for _, d := range filepath.SplitList(harness.GetEnv(harness.Env(), "PATH")) {
		if !isFile(filepath.Join(d, name)) {
			dirs = append(dirs, d)
		}
	}
	return strings.Join(dirs, string(os.PathListSeparator))
}

func TestWorktreeClean(t *testing.T) {
	rc.Run(t, rc.Spec{Name: "git:worktree:clean: the conditions of a finished worktree",
		Values: landValues + "\n[worktree]\nfiles = [ \".env.local\" ]", Change: precommitBothBranches, Call: landPrep(true),
		Check: func(c *rc.Case) {
			bin := cleanBin(c)
			origin := filepath.Join(c.Dir, "origin.git")
			exclude := plainGit(c.Consumer, "rev-parse", "--path-format=absolute", "--git-path", "info/exclude")
			harness.AppendFile(c.T, exclude, "/.env.local\n")
			harness.WriteFile(c.T, c.Path(".env.local"), "main\n")

			done := featWorktree(c, "done")
			git(c, c.Consumer, "push", "--quiet", "--no-verify", "origin", "refs/heads/done:refs/heads/develop")
			open := featWorktree(c, "open")
			dirty := plainTree(c, "dirty")
			harness.WriteFile(c.T, filepath.Join(dirty, "notes.md"), "edit\n")
			untr := plainTree(c, "untr")
			harness.WriteFile(c.T, filepath.Join(untr, "new.md"), "x\n")
			lk := plainTree(c, "lk")
			git(c, c.Consumer, "worktree", "lock", "--reason", "busy run", lk)
			bare := plainTree(c, "bare")
			git(c, c.Consumer, "worktree", "lock", bare)
			proc := plainTree(c, "proc")
			harness.WriteFile(c.T, filepath.Join(bin, "procs"), "p42\ncvim\nn"+filepath.Join(proc, "deep")+"\n")
			fresh := plainTree(c, "fresh")
			cp := plainTree(c, "copy")
			harness.WriteFile(c.T, filepath.Join(cp, ".env.local"), "changed\n")
			slash := plainTree(c, "feat/x")
			det := c.Path(".worktrees/det")
			git(c, c.Consumer, "worktree", "add", "--quiet", "--detach", det, "develop")
			gone := plainTree(c, "gone")
			lb := plainTree(c, "lb")
			git(c, c.Consumer, "config", "branch.lb.landBase", plainGit(c.Consumer, "rev-parse", "develop"))
			chg := plainTree(c, "chg")
			sq := featWorktree(c, "sq")
			ghAnswer(c, bin, "", `[{"headRefOid":"`+head(sq)+`","baseRefName":"develop","url":"https://forge/pr/1"}]`)
			git(c, c.Consumer, "branch", "nb", "develop")
			git(c, c.Consumer, "branch", "nbold", "develop")
			mkdir(c, c.Path(".worktrees/stray"))
			for _, wt := range []string{done, open, dirty, untr, lk, bare, proc, cp, slash, lb, chg, sq} {
				oldWorktree(c, wt)
			}
			oldBranch(c, c.Consumer, "nbold")
			_ = os.RemoveAll(gone)

			// A failed fetch: one line, each item stays.
			git(c, c.Consumer, "remote", "set-url", "origin", filepath.Join(c.Dir, "missing.git"))
			r := cleanRun(c, bin, "", nil)
			c.CheckThat("a failed fetch: exit 1, one line", r.code == 1 && len(r.lines) == 1 &&
				r.lines[0]["kind"] == "repository" && r.lines[0]["result"] == "failed" &&
				r.lines[0]["repository"] == realPath(c, c.Consumer))
			c.CheckThat("a failed fetch: the worktree stays", isDir(done))
			git(c, c.Consumer, "remote", "set-url", "origin", origin)

			r = cleanRun(c, bin, "", nil, "--dry-run")
			c.CheckThat("--dry-run: exit 0", r.code == 0)
			c.CheckThat("--dry-run: would-remove", r.is(c, "worktree", done, "would-remove", "") &&
				r.is(c, "branch", "done", "would-remove", ""))
			c.CheckThat("--dry-run: nothing changes", isDir(done) && hasRef(c.Consumer, "refs/heads/done") &&
				hasRef(c.Consumer, "refs/heads/nbold"))

			harness.WriteFile(c.T, filepath.Join(bin, "procs2"), "p77\ncedit\nn"+chg+"\n")
			_ = os.Remove(filepath.Join(bin, "lsof-n"))
			r = cleanRun(c, bin, "", nil)
			c.CheckThat("a run: exit 0 also when items stay", r.code == 0)
			c.CheckThat("finished: the worktree and its branch go, two lines",
				r.is(c, "worktree", done, "removed", "") && r.is(c, "branch", "done", "removed", "") &&
					rc.NoFile(done) && !hasRef(c.Consumer, "refs/heads/done"))
			c.CheckThat("finished: no reason on a removed line", r.line(c, "worktree", done)["reason"] == nil)
			c.CheckThat("not merged: kept", r.is(c, "worktree", open, "kept", "no core branch has each commit of open") && isDir(open))
			c.CheckThat("uncommitted: kept", r.is(c, "worktree", dirty, "kept", "uncommitted change") && isDir(dirty))
			c.CheckThat("untracked: kept", r.is(c, "worktree", untr, "kept", "untracked file") && isDir(untr))
			c.CheckThat("locked: kept with the lock", r.is(c, "worktree", lk, "kept", "locked") &&
				r.line(c, "worktree", lk)["lock"] == "busy run" && isDir(lk))
			_, hasLock := r.line(c, "worktree", bare)["lock"]
			c.CheckThat("locked with no reason: kept, no key lock", r.is(c, "worktree", bare, "kept", "locked") &&
				!hasLock && isDir(bare))
			c.CheckThat("a process in a subfolder: kept", r.is(c, "worktree", proc, "kept", "vim (pid 42)") && isDir(proc))
			c.CheckThat("the quiet time: kept", r.is(c, "worktree", fresh, "kept", "quiet time") && isDir(fresh))
			c.CheckThat("a changed copy: kept, the file named", r.is(c, "worktree", cp, "kept", ".env.local") && isDir(cp))
			c.CheckThat("a branch name with /: removed, the empty parent folder too",
				r.is(c, "worktree", slash, "removed", "") && rc.NoFile(c.Path(".worktrees/feat")))
			c.CheckThat("a detached worktree: reported", r.is(c, "worktree", det, "reported", "no branch") && isDir(det))
			c.CheckThat("a gone folder: kept, the reason names git worktree prune",
				r.is(c, "worktree", gone, "kept", "git worktree prune") && hasRef(c.Consumer, "refs/heads/gone"))
			c.CheckThat("landBase: kept, the reason names git:land:finish",
				r.is(c, "worktree", lb, "kept", "git:land:finish") && isDir(lb))
			c.CheckThat("a change between the checks: kept", r.is(c, "worktree", chg, "kept", "edit (pid 77)") && isDir(chg))
			c.CheckThat("a squash merge with a merged request: removed", r.is(c, "worktree", sq, "removed", "") &&
				!hasRef(c.Consumer, "refs/heads/sq"))
			c.CheckThat("a new branch in the quiet time: kept", r.is(c, "branch", "nb", "kept", "quiet time") &&
				hasRef(c.Consumer, "refs/heads/nb"))
			c.CheckThat("a new branch after the quiet time: removed", r.is(c, "branch", "nbold", "removed", "") &&
				!hasRef(c.Consumer, "refs/heads/nbold"))
			c.CheckThat("an unlisted folder: reported", r.is(c, "folder", c.Path(".worktrees/stray"), "reported", "") &&
				isDir(c.Path(".worktrees/stray")))
			c.CheckThat("the core branches stay", hasRef(c.Consumer, "refs/heads/main") && hasRef(c.Consumer, "refs/heads/develop"))
			c.CheckThat("no branch of origin goes", hasRef(origin, "refs/heads/develop") && hasRef(origin, "refs/heads/main"))

			// No lsof: the check cannot run, so each worktree stays.
			ghonly := filepath.Join(c.Dir, "ghonly")
			mkdir(c, ghonly)
			writeScript(c, filepath.Join(ghonly, "gh"), fakeGh)
			r = cleanRun(c, "", "", []string{"PATH=" + pathWithout("lsof", ghonly)})
			c.CheckThat("no lsof: exit 0", r.code == 0)
			c.CheckThat("no lsof: the worktree stays", r.is(c, "worktree", chg, "kept", "lsof is not on PATH") && isDir(chg))
		}})
	rc.Run(t, rc.Spec{Name: "git:worktree:clean: submodules and members", Values: landValues + `
[members.api]
folder = "../api"
type = "sibling"
url = "https://example.com/api"`,
		Change: precommitBothBranches, Call: landPrep(true),
		Check: func(c *rc.Case) {
			bin := cleanBin(c)
			subSeed(c, func() { addSub(c, c.Consumer, "sub") })

			sl := subTree(c, "sl")
			slSub := filepath.Join(sl, "sub")
			git(c, slSub, "checkout", "--quiet", "-b", "subwork")
			commitIn(c, slSub, "s.txt", "x\n")
			git(c, slSub, "checkout", "--quiet", "--detach", "HEAD~1")
			oldWorktree(c, sl, slSub)
			ni := plainTree(c, "ni")
			oldWorktree(c, ni)
			si := subTree(c, "si")
			oldWorktree(c, si, filepath.Join(si, "sub"))

			api := filepath.Join(c.Dir, "api")
			git(c, c.Dir, "init", "--quiet", "-b", "main", "--", api)
			commitIn(c, api, "a.txt", "one\n")
			fin := filepath.Join(api, ".worktrees", "fin")
			git(c, api, "worktree", "add", "--quiet", "-b", "fin", fin)
			oldWorktree(c, fin)

			here := plainTree(c, "here")
			r := cleanRun(c, bin, here, nil)
			c.CheckThat("from a linked worktree: exit 0", r.code == 0)
			c.CheckThat("from a linked worktree: the worktree of the shell stays", r.is(c, "worktree", here, "kept", "shell") && isDir(here))
			c.CheckThat("from a linked worktree: the repository is the main checkout",
				r.line(c, "worktree", ni) != nil && r.line(c, "worktree", ni)["repository"] == realPath(c, c.Consumer))
			c.CheckThat("a submodule commit only local: kept",
				r.is(c, "worktree", sl, "kept", "the branch subwork of the submodule sub has 1 commit(s)") && isDir(sl))
			c.CheckThat("a submodule not checked out: removed", r.is(c, "worktree", ni, "removed", "") && rc.NoFile(ni))
			c.CheckThat("a clean submodule: removed", r.is(c, "worktree", si, "removed", "") && rc.NoFile(si))
			c.CheckThat("a member: its finished worktree goes", r.is(c, "worktree", fin, "removed", "") && rc.NoFile(fin) &&
				r.line(c, "worktree", fin)["repository"] == realPath(c, api))

			writeConsumerAt(c, filepath.Join(api, ".config", "bootstrap", "repo.toml"), "x = [\n")
			r = cleanRun(c, bin, "", nil)
			c.CheckThat("a member with values that cannot be read: exit 1", r.code == 1)
			found := false
			for _, m := range r.lines {
				if m["kind"] == "repository" && m["repository"] == realPath(c, api) && m["result"] == "failed" {
					found = true
				}
			}
			c.CheckThat("a member with values that cannot be read: one failed line", found)
			c.CheckThat("a member with values that cannot be read: the others go on", r.line(c, "worktree", sl) != nil)
		}})
}

// writeConsumerAt writes <text> into the file <path>, with its folders.
func writeConsumerAt(c *rc.Case, path, text string) {
	mkdir(c, filepath.Dir(path))
	harness.WriteFile(c.T, path, text)
}
