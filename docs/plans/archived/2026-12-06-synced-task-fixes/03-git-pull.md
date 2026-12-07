# U3 — git:pull: -- before a branch name, a refused name is skipped, and the git message of a failure is shown

- **Read first:** every owned file, top to bottom, before editing.
- **Lazy-load:** `e2e/repo/commands/tasks_test.go:986-1029` (`TestGitPull`,
  the model of the scratch origin and the second clone);
  `e2e/repo/commands/helpers_test.go`.

## Ruling

D5: "Before the git branch call, run git check-ref-format --branch <branch>
(it refuses a name that starts with -). A refused name is skipped with the
warning <branch>: skipped, not a valid branch name, and the run goes on with the
next branch; a skipped name does not change the exit code. The git branch call
gets -- before the branch name: git branch --quiet --track -- <branch>
origin/<branch>."

D6: "The git() helper captures stderr (stderr=subprocess.PIPE) and returns it
with the code and stdout. Each FAILED error line of the task is followed by the
stderr of that git call, each line printed with helpers.print_error, indented
by two spaces. When the stderr of the fetch contains would clobber existing
tag, the task also prints: A tag on origin differs from the local tag of the
same name. Examine both tags. To take the tag of origin: git fetch origin
--force tag <name>. To delete the local tag: git tag -d <name>. <name> is the
tag that the git message names (the text after the last -> on the rejected
line, without the parenthesis); if the task cannot read it, it prints <name>
literally. The fetch drops --quiet (git fetch --prune --tags origin): with
--quiet, git 2.56 prints no rejected line on stderr. The stderr is captured,
so the progress lines of a good fetch do not show; it is printed only on a
failure."

D12: "U1 adds gitTaskPath(c, dir, args...) to
e2e/repo/commands/helpers_test.go: the same as gitTask, but with dir put first
on PATH (prependPath) for the mise run and the task. Each later unit of
e2e/repo/commands puts its cases in its own new test file (gitconfig_test.go,
pull_test.go, worktree_origin_test.go, worktrees_list_test.go), or in
release_test.go for U2, so the owned files are disjoint. A fake git or mise is
a script written with writeScript that logs or changes one call and execs the
real command (the real git found with exec.LookPath before the PATH change; the
real mise is harness.RealMise) for each other call."

D21 (U3): "When the fetch rejects more than one tag, the task prints the
explanation once and the two fix commands for each rejected tag, in the order
of the git lines."

## Edits

1. **`repo/tools/git/tasks/git-pull.py`, `git()`** (line 38) — capture stderr
   with `stderr=subprocess.PIPE` and return `(code, stdout, stderr)`, each
   without the last line break. Update every caller to unpack three values
   (or index `[0]`/`[1]` as today).
2. **A small function `print_git_error(stderr)`** — prints each non-empty line
   of `stderr` with `helpers.print_error("  " + line)`. Call it after each
   `FAILED` line: the create (line 85), the `update-ref` fast-forward (line 106)
   and the fetch (line 122). The fast-forward in a worktree (line 101)
   already lets git print to the terminal; leave it.
3. **The fetch** (line 120) — drop `--quiet`: `git(folder, "fetch",
   "--prune", "--tags", "origin")`. Its stderr is captured, so a good fetch
   still prints nothing.
4. **The tag clash** — after the fetch failure lines, when the stderr
   contains `would clobber existing tag`, print the lines of D6 with
   `helpers.print_error`, one sentence per line, the explanation once and the
   two commands for each rejected tag (D21), with the tag name
   read from the git line (for `! [rejected]  v1 -> v1  (would clobber
   existing tag)`, the name is `v1`).
5. **The branch name** (lines 83-86) — before the `git branch` call:
   `if git(folder, "check-ref-format", "--branch", branch)[0] != 0:
   helpers.print_warn(f"{branch}: skipped, not a valid branch name")` and
   `return True`. The call becomes `git(folder, "branch", "--quiet",
   "--track", "--", branch, f"origin/{branch}")`.
6. **`e2e/repo/commands/pull_test.go`** (new) — `TestGitPullFailures`, with the
   scratch origin and second clone of `TestGitPull` (copy the setup; do not
   edit `tasks_test.go`):
   - **a dash branch:** push a branch named `-f` to the bare origin (from the
     second clone, with `git push origin HEAD:refs/heads/-f`), then `git:pull
     --all`: exit 0, the log has `-f: skipped, not a valid branch name`, and
     the other branches are created. Before edit 5, git reads `-f` as a flag.
   - **a tag clash:** tag `v1` on one commit in the second clone and push it;
     tag `v1` on another commit in the consumer; `git:pull`: exit 1, the log
     has `FAILED to fetch origin!`, the git line with `would clobber existing
     tag`, and `git fetch origin --force tag v1`. Before edits 1 to 4, the log
     has only the FAILED line.

## Verification

- `mise x -- go test ./e2e/repo/commands/ -run 'TestGitPull'` passes (the old
  `TestGitPull` and the new `TestGitPullFailures`).
- `mise x -- go vet ./e2e/...` passes.
- The unit gate: `mise x -- mise run code:format --all`.

## Guardrails

- Do not touch `tasks_test.go`, `helpers_test.go` or another unit's test file.
- Do not touch a synced copy below `.config/mise/tasks/`.
- Do not edit a doc; report a falsified passage as `DOCS FALSIFIED:`.

## Commit

`fix: git:pull skips a bad branch name and shows why a git call failed`
