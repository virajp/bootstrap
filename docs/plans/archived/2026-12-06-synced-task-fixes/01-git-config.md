# U1 — code:git-config works on each git version, and the test helper for an extra PATH folder

- **Read first:** every owned file, top to bottom, before editing; `CLAUDE.md`,
  sections "Task scripts" and "Tests".
- **Lazy-load:** `e2e/repo/commands/tasks_test.go:405-417` (`TestSetupUpgrade`,
  the model of a fake command on PATH), `:663` (`TestGitTasksSynced`) and
  `:694-705` (`gitTask`, `gitTaskIn`); `e2e/internal/harness/harness.go:37`
  (`RealMise`).

## Ruling

D1: "Always use the old form git config --local --unset-all <key>. Every git
version accepts it. git config --local --list shows a key once for each value,
so the task removes each key once only: it skips a key that an earlier line of
the list already removed (the order of the list stays). Then each key that the
task removes is set, and the exit code 5 of a missing key cannot occur."

D12: "U1 adds gitTaskPath(c, dir, args...) to
e2e/repo/commands/helpers_test.go: the same as gitTask, but with dir put first
on PATH (prependPath) for the mise run and the task. Each later unit of
e2e/repo/commands puts its cases in its own new test file (gitconfig_test.go,
pull_test.go, worktree_origin_test.go, worktrees_list_test.go), or in
release_test.go for U2, so the owned files are disjoint. A fake git or mise is
a script written with writeScript that logs or changes one call and execs the
real command (the real git found with exec.LookPath before the PATH change;
the real mise is harness.RealMise) for each other call."

## Edits

1. **`repo/tools/git/tasks/code-git-config.py`** (line 46) — replace
   `["git", "config", "unset", "--local", key]` with
   `["git", "config", "--local", "--unset-all", key]`, and skip a key that
   the loop already removed (a set of removed keys; the list order stays).
   Change nothing else.
2. **`e2e/repo/commands/helpers_test.go`** — add `gitTaskPath(c, dir string,
   args ...string) int` (take the receiver and parameter types from `gitTask`
   at `tasks_test.go:694`): it builds the same environment as `gitTask`, then
   applies `prependPath(env, dir)`, and runs `mise run <args>` in
   `c.Consumer` with it. Put it next to `prependPath` with a one-line comment.
   Do not change `gitTask` (it is in `tasks_test.go`, which no unit owns).
3. **`e2e/repo/commands/gitconfig_test.go`** (new) — `TestGitConfig`, in the
   form of the other cases (`rc.Run(t, rc.Spec{Values: devValues, Call:
   synced(...), Check: ...})`):
   - **old git:** a fake `git` in a scratch folder (written with
     `writeScript`): when its arguments start with `config unset`, it prints
     `error: unknown subcommand: 'unset'` on stderr and exits 129, as git 2.45
     does; each other call execs the real git (its path from `exec.LookPath`
     before the PATH change). Set `user.name` in the local config of the
     consumer, run `gitTaskPath(c, fakeDir, "code:git-config", "--fix")`,
     expect exit 0 and no `user.name` in `git config --local --list`.
     Before the fix of edit 1, this case fails.
   - **two values:** `user.name` set twice (`git config --local --add
     user.name …`), then `code:git-config --fix` with the real git: exit 0 and
     no `user.name` in `git config --local --list`. Before the skip of edit 1,
     the second `--unset-all` exits 5.
   - **check only:** with `user.name` set and no `--fix`, `code:git-config`
     exits 1 (read the task for its real exit code and assert that).

## Verification

- `mise x -- go test ./e2e/repo/commands/ -run 'TestGitConfig'` passes.
- With edit 1 reverted by hand (`git stash` is not allowed: copy the line back,
  run, restore), the old-git case fails. Report the result in `DECIDED:`.
- `mise x -- go vet ./e2e/...` passes.
- The unit gate: `mise x -- mise run code:format --all`.

## Guardrails

- Do not touch `e2e/repo/commands/tasks_test.go` or another unit's test file.
- Do not touch a synced copy below `.config/mise/tasks/`.
- Do not edit a doc; report a falsified passage as `DOCS FALSIFIED:`.

## Commit

`fix: code:git-config removes a key on each git version`
