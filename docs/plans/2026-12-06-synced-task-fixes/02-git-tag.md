# U2 — git:tag --push checks only origin, after a prune, and refuses a name with a leading dash

- **Read first:** every owned file, top to bottom, before editing.
- **Lazy-load:** `e2e/repo/commands/helpers_test.go` (`gitTaskPath`, `git`,
  `writeScript`); `repo/tools/git/tasks/release.py:169` (it runs `git:tag
  --push`).

## Ruling

D2: "Fetch with git fetch --quiet --prune origin. Then the check passes only
when git for-each-ref --contains HEAD --count=1 --format=%(refname)
refs/remotes/origin/ prints a ref. The error text of the refusal stays: No
branch of origin contains HEAD. Push or land the commit first."

D3: "Before the check-ref-format check, a name that starts with - stops the
task with exit 1 and the error: The tag name <name> starts with -. git reads it
as an option."

D12: "U1 adds gitTaskPath(c, dir, args...) to
e2e/repo/commands/helpers_test.go: the same as gitTask, but with dir put first
on PATH (prependPath) for the mise run and the task. Each later unit of
e2e/repo/commands puts its cases in its own new test file (gitconfig_test.go,
pull_test.go, worktree_origin_test.go, worktrees_list_test.go), or in
release_test.go for U2, so the owned files are disjoint. A fake git or mise is
a script written with writeScript that logs or changes one call and execs the
real command (the real git found with exec.LookPath before the PATH change; the
real mise is harness.RealMise) for each other call."

D18 (U2): "The another-remote and stale-origin cases first make a local
commit, so HEAD is on no branch of origin; only the other remote, or the stale
origin/stale ref, contains it."

## Edits

1. **`repo/tools/git/tasks/git-tag.py`** — in `main()`, right after the header:
   if `name.startswith("-")`, `helpers.print_error(f"The tag name {name}
   starts with -. git reads it as an option.")` and `return 1`.
2. **`repo/tools/git/tasks/git-tag.py`** (lines 66-71) — the fetch becomes
   `git("fetch", "--quiet", "--prune", "origin")`; the check becomes
   `git("for-each-ref", "--contains", "HEAD", "--count=1",
   "--format=%(refname)", "refs/remotes/origin/")[1]`. The two error texts do
   not change.
3. **`e2e/repo/commands/release_test.go`** — new cases in `TestGitTag` (a new
   `rc.Run` that reuses `releaseRepo`):
   Each of the first two cases starts with a new local commit (D18): after
   `releaseRepo`, HEAD is already on `origin/main`.
   - **another remote:** add a second bare remote `other`, push HEAD there as
     `refs/heads/x`, fetch it, and run `git:tag v9.9.9 --push`: exit 1, the log
     has `No branch of origin contains HEAD`, and no tag `v9.9.9` exists.
   - **stale origin branch:** push HEAD to origin as `stale`, fetch, then
     delete `stale` on the bare origin directly (`git -C <origin>
     update-ref -d refs/heads/stale`), so only the local
     `refs/remotes/origin/stale` contains HEAD. `git:tag v9.9.8 --push`: exit
     1, the same message, no tag.
   - **leading dash:** `git:tag -- -v1` (pass the name so usage reads it as the
     argument; if mise refuses it, use `--name=-v1` or the form the `# USAGE`
     line allows, and report it as `DECIDED:`): exit 1, the log has `starts
     with -`, and `git tag -l` prints nothing new.
     Each case fails before edits 1 and 2.

## Verification

- `mise x -- go test ./e2e/repo/commands/ -run 'TestGitTag|TestReleaseTag'`
  passes (`TestReleaseTag` runs `git:tag --push` through `release.py` and must
  stay green).
- `mise x -- go vet ./e2e/...` passes.
- The unit gate: `mise x -- mise run code:format --all`.

## Guardrails

- Do not touch `helpers_test.go` (U1 owns it) or another unit's test file.
- Do not touch `release.py` or a synced copy below `.config/mise/tasks/`.
- Do not edit a doc; report a falsified passage as `DOCS FALSIFIED:`.

## Commit

`fix: git:tag --push checks only the branches of origin`
