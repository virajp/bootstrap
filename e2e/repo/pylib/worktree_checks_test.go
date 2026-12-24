package pylib

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
)

// gitEnv gives the environment of a probe with a git author, and with file
// submodules permitted.
func gitEnv(dir, root string, kv ...string) []string {
	e := env(dir, root, "GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@example.com", "GIT_COMMITTER_NAME=test",
		"GIT_COMMITTER_EMAIL=test@example.com", "GIT_CONFIG_COUNT=1", "GIT_CONFIG_KEY_0=protocol.file.allow",
		"GIT_CONFIG_VALUE_0=always", "GIT_CEILING_DIRECTORIES="+dir)
	return harness.SetEnv(e, kv...)
}

// realDir gives <dir> with each symlink resolved.
func realDir(t testing.TB, dir string) string {
	t.Helper()
	real, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	return real
}

// checkOut records a check that the probe exits 0 and prints <want>, with the
// folder of the case as @DIR@.
func checkOut(t *testing.T, name string, got result, dir, want string) {
	t.Helper()
	got = subst(got, dir, "@DIR@")
	harness.Check(t, name, got.code == 0 && got.out == want, "want:\n"+want+"got:\n"+got.String())
}

// TestForeignRepository: foreign_repository gives the two repositories only
// for a shell folder in a nested repository of the tree of the task (D25). A
// subfolder, a linked worktree inside the tree and a folder outside the tree
// are not foreign.
func TestForeignRepository(t *testing.T) {
	t.Parallel()
	dir, root := newCase(t)
	e := gitEnv(dir, root)
	git(t, e, dir, "init", "--quiet", "-b", "main", root)
	git(t, e, root, "commit", "--quiet", "--allow-empty", "-m", "one")
	sub := filepath.Join(root, "a", "b")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	nested := filepath.Join(root, "nested")
	git(t, e, dir, "init", "--quiet", "-b", "main", nested)
	linked := filepath.Join(root, ".wt", "l")
	git(t, e, root, "worktree", "add", "--quiet", "-b", "l", linked)
	outside := filepath.Join(dir, "outside")
	git(t, e, dir, "init", "--quiet", "-b", "main", outside)
	body := "import checks  # noqa: E402\n\nprint(json.dumps(checks.foreign_repository()))\n"
	for _, c := range []struct{ name, cwd, want string }{
		{"no MISE_ORIGINAL_CWD", "", "null"},
		{"a subfolder", sub, "null"},
		{"a nested repository", nested, `["@DIR@/root/nested", "@DIR@/root"]`},
		{"a linked worktree inside the tree", linked, "null"},
		{"another repository outside the tree", outside, "null"},
	} {
		kv := "MISE_ORIGINAL_CWD"
		if c.cwd != "" {
			kv += "=" + c.cwd
		}
		got := probe{dir: dir, env: harness.SetEnv(e, kv)}.py(t, dir, body)
		got = subst(got, realDir(t, dir), "@DIR@")
		checkOut(t, "foreign_repository, "+c.name, got, dir, c.want+"\n")
	}
}

// fakeForge is a fake gh: it prints the file answer of its folder, and exits
// with the code of the file code when it exists.
const fakeForge = `#!/bin/bash
bin=$(cd "$(dirname "$0")" && pwd)
if [ -f "$bin/code" ]; then exit "$(cat "$bin/code")"; fi
if [ -f "$bin/answer" ]; then cat "$bin/answer"; else echo '[]'; fi
`

// TestWorktreeChecksList: list_worktrees gives each worktree with its branch,
// its lock and its state, and worktree_git_dir finds the git folder of a
// worktree whose folder is gone.
func TestWorktreeChecksList(t *testing.T) {
	t.Parallel()
	dir, root := newCase(t)
	e := gitEnv(dir, root)
	repo := filepath.Join(dir, "repo")
	git(t, e, dir, "init", "--quiet", "-b", "main", repo)
	git(t, e, repo, "commit", "--quiet", "--allow-empty", "-m", "one")
	git(t, e, repo, "worktree", "add", "--quiet", "-b", "l", filepath.Join(dir, "l"))
	git(t, e, repo, "worktree", "lock", "--reason", "a run", filepath.Join(dir, "l"))
	git(t, e, repo, "worktree", "add", "--quiet", "--detach", filepath.Join(dir, "d"))
	git(t, e, repo, "worktree", "add", "--quiet", "-b", "g", filepath.Join(dir, "g"))
	if err := os.RemoveAll(filepath.Join(dir, "g")); err != nil {
		t.Fatal(err)
	}
	body := `import worktree_checks  # noqa: E402

items, reason = worktree_checks.list_worktrees(` + pyQuote(repo) + `)
print(reason)
for item in items:
  print(item["path"], item["branch"], item["detached"], item["locked"], repr(item["lock_reason"]), item["prunable"])
print(worktree_checks.worktree_git_dir(` + pyQuote(repo) + `, ` + pyQuote(filepath.Join(dir, "g")) + `))
print(repr(worktree_checks.worktree_git_dir(` + pyQuote(repo) + `, ` + pyQuote(filepath.Join(dir, "none")) + `)))
print(worktree_checks.list_worktrees(` + pyQuote(filepath.Join(dir, "missing")) + `)[1])
`
	got := probe{dir: dir, env: e}.py(t, dir, body)
	got = subst(got, realDir(t, dir), "@DIR@")
	checkOut(t, "list_worktrees and worktree_git_dir", got, dir, harness.Lines(
		"None",
		"@DIR@/repo main False False '' False",
		"@DIR@/d None True False '' False",
		"@DIR@/g g False False '' True",
		"@DIR@/l l False True 'a run' False",
		"@DIR@/repo/.git/worktrees/g",
		"''",
		"git worktree list failed in @DIR@/missing"))
}

// TestWorktreeChecksValues: repo_values without .config/bootstrap/ gives the
// fallback, with it the answers of the engine, and a failed engine gives a
// reason.
func TestWorktreeChecksValues(t *testing.T) {
	t.Parallel()
	dir, root := newCase(t)
	e := gitEnv(dir, root)
	plain := filepath.Join(dir, "plain")
	git(t, e, dir, "init", "--quiet", "-b", "main", plain)
	git(t, e, plain, "commit", "--quiet", "--allow-empty", "-m", "one")
	git(t, e, plain, "branch", "develop")
	vals := filepath.Join(dir, "vals")
	git(t, e, dir, "init", "--quiet", "-b", "main", vals)
	harness.WriteFile(t, filepath.Join(vals, ".config", "bootstrap", "repo.toml"), "format = 4\n")
	engine := filepath.Join(dir, "engine")
	writeExec(t, engine, `#!/bin/bash
[ -n "${ENGINE_FAIL:-}" ] && { echo "engine failed" >&2; exit 1; }
case "$3" in
  repo.core_branches) echo '{"value":["main","develop"]}' ;;
  'repo.branches."develop".landing') echo '{"value":"pr"}' ;;
  repo.worktree.files) echo '{"value":[".env"]}' ;;
  *) echo '{"value":null}' ;;
esac
`)
	body := "import worktree_checks  # noqa: E402\n\nprint(json.dumps(worktree_checks.repo_values(" + pyQuote(plain) +
		")))\nprint(json.dumps(worktree_checks.repo_values(" + pyQuote(vals) + ")))\n"
	got := probe{dir: dir, env: harness.SetEnv(e, "BOOTSTRAP_BIN="+engine)}.py(t, dir, body)
	checkOut(t, "repo_values, the fallback and the engine", got, dir, harness.Lines(
		`[{"core_branches": ["main", "develop"], "default_branch": "develop", "landing": "direct-merge", "files": []}, null]`,
		`[{"core_branches": ["main", "develop"], "default_branch": "develop", "landing": "pr", "files": [".env"]}, null]`))
	got = probe{dir: dir, env: harness.SetEnv(e, "BOOTSTRAP_BIN="+engine, "ENGINE_FAIL=1")}.py(t, dir,
		"import worktree_checks  # noqa: E402\n\nprint(json.dumps(worktree_checks.repo_values("+pyQuote(vals)+")))\n")
	checkOut(t, "repo_values, a failed engine", got, dir, `[null, "cannot read the values of @DIR@/vals"]`+"\n")
}

// TestWorktreeChecksProof: branch_proof takes origin first, a local core
// branch only when it counts or without origin, and else a merged request
// (D5) with each of its rules.
func TestWorktreeChecksProof(t *testing.T) {
	t.Parallel()
	dir, root := newCase(t)
	bin := filepath.Join(dir, "bin")
	writeExec(t, filepath.Join(bin, "gh"), fakeForge)
	e := gitEnv(dir, root)
	e = harness.SetEnv(e, "PATH="+bin+string(os.PathListSeparator)+harness.GetEnv(e, "PATH"))
	origin := filepath.Join(dir, "origin.git")
	repo := filepath.Join(dir, "repo")
	git(t, e, dir, "init", "--quiet", "--bare", "-b", "main", origin)
	git(t, e, dir, "init", "--quiet", "-b", "main", repo)
	git(t, e, repo, "commit", "--quiet", "--allow-empty", "-m", "one")
	git(t, e, repo, "remote", "add", "origin", origin)
	git(t, e, repo, "push", "--quiet", "-u", "origin", "main")
	// pushed: on origin/main. loc: only on the local main. work: on no core
	// branch, with more, a descendant of work.
	git(t, e, repo, "branch", "pushed")
	git(t, e, repo, "checkout", "--quiet", "-b", "loc")
	git(t, e, repo, "commit", "--quiet", "--allow-empty", "-m", "loc")
	git(t, e, repo, "checkout", "--quiet", "main")
	git(t, e, repo, "merge", "--quiet", "--ff-only", "loc")
	git(t, e, repo, "checkout", "--quiet", "-b", "work")
	git(t, e, repo, "commit", "--quiet", "--allow-empty", "-m", "work")
	git(t, e, repo, "checkout", "--quiet", "-b", "more")
	git(t, e, repo, "commit", "--quiet", "--allow-empty", "-m", "more")
	git(t, e, repo, "checkout", "--quiet", "main")
	tip := git(t, e, repo, "rev-parse", "work")
	more := git(t, e, repo, "rev-parse", "more")
	mainSha := git(t, e, repo, "rev-parse", "main")
	local := filepath.Join(dir, "local")
	git(t, e, dir, "clone", "--quiet", repo, local)
	git(t, e, local, "branch", "loc", "origin/loc")
	git(t, e, local, "remote", "remove", "origin")

	call := func(folder, branch string, counts bool) string {
		c := "False"
		if counts {
			c = "True"
		}
		return "print(json.dumps(worktree_checks.branch_proof(" + pyQuote(folder) + ", " + pyQuote(branch) + `, ["main"], ` + c + ")))\n"
	}
	run := func(name, answer, code, body, want string) {
		t.Helper()
		_ = os.Remove(filepath.Join(bin, "code"))
		harness.WriteFile(t, filepath.Join(bin, "answer"), answer+"\n")
		if code != "" {
			harness.WriteFile(t, filepath.Join(bin, "code"), code+"\n")
		}
		got := probe{dir: dir, env: e}.py(t, dir, "import worktree_checks  # noqa: E402\n\n"+body)
		checkOut(t, "branch_proof, "+name, got, dir, want)
	}
	request := func(head, base string) string {
		return `[{"headRefOid":"0000000000000000000000000000000000000000","baseRefName":"main","url":"https://f/0"},` +
			`{"headRefOid":"` + head + `","baseRefName":"` + base + `","url":"https://f/1"}]`
	}
	const no = `["", ["no core branch has each commit of work", `
	run("origin and local", "[]", "", call(repo, "pushed", false)+call(repo, "loc", true)+call(repo, "loc", false)+call(local, "loc", false),
		harness.Lines(`["origin/main", []]`, `["main", []]`,
			`["", ["no core branch has each commit of loc", "no merged request has the branch loc"]]`, `["main", []]`))
	run("a request with an equal head", request(tip, "main"), "", call(repo, "work", true), `["https://f/1", []]`+"\n")
	run("a request with a descendant head", request(more, "main"), "", call(repo, "work", true), `["https://f/1", []]`+"\n")
	run("a request that does not hold the tip", request(mainSha, "main"), "", call(repo, "work", true),
		no+`"the head commit of the merged request https://f/0 is not in the local clone", `+
			`"the merged request https://f/1 does not hold the tip of work"]]`+"\n")
	run("a request into a branch that is not core", request(tip, "release"), "", call(repo, "work", true),
		no+`"the head commit of the merged request https://f/0 is not in the local clone", `+
			`"the merged request https://f/1 goes into release, which is not a core branch"]]`+"\n")
	run("a failed gh", request(tip, "main"), "1", call(repo, "work", true),
		no+`"gh failed with exit code 1 in @DIR@/repo, so no merged request is a proof"]]`+"\n")
	run("an answer that is not JSON", "nope", "", call(repo, "work", true),
		no+`"gh gave an answer that is not JSON in @DIR@/repo"]]`+"\n")
	run("merged_request of a branch that does not exist", "[]", "",
		"print(json.dumps(worktree_checks.merged_request("+pyQuote(repo)+`, "nope", ["main"])))`+"\n",
		`["", ["nope is not a local branch of @DIR@/repo"]]`+"\n")
}

// TestWorktreeChecksState: worktree_state gives the changes, the untracked
// files and an operation in progress; submodule_problems gives a submodule
// with no origin, a commit that origin does not have and a stash;
// changed_copies gives a different and an extra copy, also in a folder.
func TestWorktreeChecksState(t *testing.T) {
	t.Parallel()
	dir, root := newCase(t)
	bin := filepath.Join(dir, "bin")
	writeExec(t, filepath.Join(bin, "gh"), fakeForge)
	e := gitEnv(dir, root)
	e = harness.SetEnv(e, "PATH="+bin+string(os.PathListSeparator)+harness.GetEnv(e, "PATH"))
	src := filepath.Join(dir, "src")
	git(t, e, dir, "init", "--quiet", "-b", "main", src)
	git(t, e, src, "commit", "--quiet", "--allow-empty", "-m", "src")
	repo := filepath.Join(dir, "repo")
	git(t, e, dir, "init", "--quiet", "-b", "main", repo)
	harness.WriteFile(t, filepath.Join(repo, "file"), "one\n")
	git(t, e, repo, "add", "file")
	git(t, e, repo, "commit", "--quiet", "-m", "one")
	git(t, e, repo, "submodule", "add", "--quiet", src, "sub")
	git(t, e, repo, "commit", "--quiet", "-m", "sub")
	sub := filepath.Join(repo, "sub")

	py := func(body string) result {
		return probe{dir: dir, env: e}.py(t, dir, "import worktree_checks  # noqa: E402\n\n"+body)
	}
	state := "print(json.dumps(worktree_checks.worktree_state(" + pyQuote(repo) + ")))\n"
	subs := "print(json.dumps(worktree_checks.submodule_problems(" + pyQuote(repo) + ")))\n"
	checkOut(t, "worktree_state and submodule_problems, clean", py(state+subs), dir, "[]\n[]\n")

	harness.WriteFile(t, filepath.Join(repo, "file"), "two\n")
	harness.WriteFile(t, filepath.Join(repo, "new"), "new\n")
	gitDir := git(t, e, repo, "rev-parse", "--absolute-git-dir")
	harness.WriteFile(t, filepath.Join(gitDir, "MERGE_HEAD"), git(t, e, repo, "rev-parse", "HEAD")+"\n")
	checkOut(t, "worktree_state, changes", py(state), dir,
		`["1 uncommitted change(s): file", "1 untracked file(s): new", "a merge is in progress"]`+"\n")

	git(t, e, sub, "commit", "--quiet", "--allow-empty", "-m", "local")
	harness.WriteFile(t, filepath.Join(sub, "s"), "s\n")
	git(t, e, sub, "stash", "push", "--quiet", "--include-untracked")
	checkOut(t, "submodule_problems, a commit and a stash", py(subs), dir,
		`["the branch main of the submodule sub has 1 commit(s) that origin does not have", "the submodule sub has a stash"]`+"\n")
	git(t, e, sub, "remote", "remove", "origin")
	checkOut(t, "submodule_problems, no origin", py(subs), dir,
		`["the submodule sub has no origin, so its commits cannot be examined"]`+"\n")

	main, wt := filepath.Join(dir, "main"), filepath.Join(dir, "wt")
	for _, f := range [][2]string{
		{filepath.Join(main, "same"), "x"}, {filepath.Join(wt, "same"), "x"},
		{filepath.Join(main, "diff"), "x"}, {filepath.Join(wt, "diff"), "y"},
		{filepath.Join(wt, "extra"), "x"},
		{filepath.Join(main, "only-main"), "x"},
		{filepath.Join(main, "dir", "a"), "x"}, {filepath.Join(wt, "dir", "a"), "x"},
		{filepath.Join(main, "dir2", "a"), "x"}, {filepath.Join(wt, "dir2", "a"), "x"}, {filepath.Join(wt, "dir2", "b"), "x"},
	} {
		harness.WriteFile(t, f[0], f[1])
	}
	got := py("print(json.dumps(worktree_checks.changed_copies(" + pyQuote(main) + ", " + pyQuote(wt) +
		`, ["same", "diff", "extra", "only-main", "dir", "dir2"])))` + "\n")
	checkOut(t, "changed_copies", got, dir, `["diff is different from the file in the main checkout", `+
		`"extra is in the worktree, and the main checkout does not have it", `+
		`"dir2 is different from the file in the main checkout"]`+"\n")
}
