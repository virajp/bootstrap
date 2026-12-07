# Plan — Fix 11 review findings in the synced task files (2026-12-06)

## Goal

After this plan lands and a consumer syncs, the task files that bootstrap
ships no longer have the defects of review findings 1–5 and 7–12. Each fix has
an e2e test of the case that failed, and the docs describe the new behaviour.

The request came from a code review of a consumer repository (PR #20, synced at
bootstrap `81a34e0`). The consumer cannot fix the files, because each has the
`Synced from bootstrap` header. Finding 6 (an engine version that a repository
can pin) is a design change of the engine, and gets its own change plan (D17).
No part of this plan reverses a standing decision.

## Facts the survey established

- **The sources and their synced copies.** `repo/tools/git/tasks/`
  `code-git-config.py` (→ `.config/mise/tasks/code/git-config.py`),
  `git-tag.py` (→ `git/tag.py`), `git-pull.py` (→ `git/pull.py`),
  `git-worktree-create.py` (→ `git/worktree/create.py`);
  `repo/tools/gitleaks/tasks/code-sec-gitleaks.py` (→
  `code/sec/10-gitleaks.py`);
  `repo/tools/mise/tasks/checks.py`, `gate_files.py` (→ `_scripts/`) and
  `code-worktrees.py` (→ `git/worktree/list.py`). The self-sync (A1) writes
  the copies.
- **Finding 1.** `code-git-config.py:46` runs `git config unset --local
  <key>`. This Mac has git 2.56.1. No e2e test runs `code:git-config` today.
- **Finding 2.** `git-tag.py:66-71`: `fetch --quiet origin` (no `--prune`),
  then `branch --remotes --contains HEAD`. The name check is
  `check-ref-format refs/tags/<name>` at `:43`, which accepts a leading `-`.
  `TestGitTag` (`e2e/repo/commands/release_test.go:91-109`, setup
  `releaseRepo` at `:38-58`) asserts only the exit code of the `--push`
  refusal. `TestReleaseTag` (`:112`) runs `git:tag --push` through
  `release.py:169`.
- **Finding 3.** `code-sec-gitleaks.py:70,91` pass `--redact=50`. M63 of
  `docs/sync/migrate.md` changed `--redact 50` (two arguments) to `--redact=50`
  for a bug, not as a choice of 50%. `TestGitleaksStaged`
  (`e2e/repo/tasks/failopen_test.go:49-91`) runs the source file directly and
  skips without gitleaks on PATH.
- **Findings 4 and 8.** `git-pull.py`: the `git()` helper (`:38-43`) sends
  stderr to `DEVNULL`; the branch create at `:84` has no `--`; the fetch
  failure at `:120-122` prints only `FAILED to fetch origin!`. `TestGitPull`
  (`e2e/repo/commands/tasks_test.go:986-1029`) asserts stdout lines only.
- **Finding 5.** `git-worktree-create.py:83-87` makes a tracking branch for a
  branch only on origin; `:121-139` warns, then runs `mise trust` and
  `git:worktree:setup`. No test covers a branch only on origin, and no test
  asserts the warning text. Every worktree case passes `--no-setup`; `mise
  trust` runs for real through the harness shim, which passes each call but
  `mise x` to the real mise (`e2e/internal/harness/harness.go:186-204`).
- **Finding 7.** `checks.py:42-44` runs `git status --porcelain
  --ignore-submodules=dirty`. The only caller is `merge.py:440`, after the
  untracked check at `:433`. `merge.py:201` has its own inline status call.
  The pylib cases (`e2e/repo/pylib/libs_test.go:27-89`) have no case with only
  untracked files; `shell.json` holds frozen shell results.
- **Finding 9.** `code-worktrees.py` builds each command with an f-string:
  `git_in` (`:172-174`), the attention commands at `:529-552` and `:611`, the
  fixes at `:643` and `:680`. The terminal table prints no command; the JSON
  `command` (`:886`) and `fix` (`:855`) fields and the HTML page
  (`worktrees_page.py:220,305-306`, through `html_escape`) do.
- **Finding 11.** `gate_files.py:96-105`: for `[]a]` the search finds the
  `]` at `i+1`, the body is empty, and `re.compile` (`:128`) raises
  `PatternError`; `[!]a]` and `x[]` do the same. The exit-2 path for a bad
  pattern is `Malformed` (`:48`), caught by `compile_list` (`:131-135`).
  `TestGateFiles` is in `e2e/repo/tasks/gate_test.go:280-411`.
- **Finding 12.** For each worktree, about 11 git calls (up to 14); for each
  branch with no worktree, about 10 (up to 12); `ref_facts` (`:262-290`) runs
  one `for-each-ref` for each row; the `for-each-ref refs/heads` at `:555`
  could carry those fields. `run` (`:66`) and `git_ok` (`:106`) have no
  timeout. No e2e case runs `code-worktrees.py`; `TestWorktreesPage`
  (`e2e/repo/pylib/libs_test.go:232`) feeds fixed rows to the page.
- **Test helpers.** `gitTask` (`e2e/repo/commands/tasks_test.go:694`) has no
  way to add a PATH folder; `prependPath` and `writeScript` are in
  `helpers_test.go`; `harness.RealMise` is the real mise.
- **Gates.** `mise tasks` lists `code`, `code:format`, `code:lint`,
  `code:precommit` and `test`. Commit types come from
  `.config/git-conventional-commits.yaml`, with no scopes. The last migrate
  item is M69.
- **Docs that describe the behaviour.** `docs/sync/tools/git.md` (the
  `git:worktree:create` row at `:106` and its section near `:172`;
  `git:pull`, `git:tag`, `code:git-config`), `docs/sync/tools/gitleaks.md`,
  `docs/sync/tools/mise.md` (`:30-33`, `:130`, `:205-266`, `:296`), and the
  test lists of `CLAUDE.md`.
- **Backlog and plans.** No backlog item covers this change (B33 is about the
  `zz-repo` pins of tools). The plan index has no active row.

## Unit contract

Every unit prompt carries, in order: its ruling quoted from this plan, its
owned paths plus "touch nothing outside this list", the facts section, the
plan's shared files, and the return block below. A unit never bumps a version,
never runs a generator, never edits a doc, never adds a dependency the plan
does not list, never commits. A unit deletes with plain `rm`, never `git rm` —
it stages nothing. A unit never writes a lock file — the file a package
manager or a toolchain manager writes to pin what it resolved — with Write,
Edit, `sed` or a script: a lock file changes only as the output of the CLI
that owns it, the command the stack's package-manager conventions name, and
the unit keeps what that CLI wrote. A unit whose manifest change moves a lock
file lists that lock file in its `owns` beside the manifest.

A unit returns exactly this block and nothing else — no file contents, no diff:

    CHANGED: <path> — <one line>            (one per file)
    DECIDED: <what> — <why>                 (choices made inside scope, or none)
    DOCS FALSIFIED: <path> — <passage>      (reported, never edited; or none)
    QUESTION Q<n>: <the question, readable alone>
    OPTIONS Q<n>: <option 1, the recommendation> — <consequence> | <option 2> — <consequence> [| <option 3> | <option 4>]
    WHY Q<n>: <path:line or plan section> — <why the plan does not decide it>

The three QUESTION lines repeat per question, `n` counting from 1 in the
block, with two to four options; a block with no question carries the one
line `QUESTION: none`. A question is a point the plan does not decide and the
unit cannot settle inside its scope; the unit never proceeds on an
assumption.

A unit completes every edit that does not depend on an answer, never builds on
a part an answer can change, then returns all its open questions in one block.
Its edits stay uncommitted in the worktree. The orchestrator asks the user,
records each answer in `decisions`, and resumes the unit with the question ids
and answers; the resumed unit applies them and returns the whole block again
(the execute skill's `references/questions.md`).

## Out of scope

- **Finding 6, the engine pin of `setup:configs`.** It needs a design decision
  and an engine change (the clone is fetched at `main` HEAD, and `cli/VERSION`
  refuses an older engine). It gets its own change plan (D17).
- **`merge.py:201`, the inline status call.** It stays as it is (D8).
- **Batching every git call of `git:worktree:list`.** Only the branch data is
  batched (D11).

## Parked

none

## Launch

This folder is already committed and pushed on the branch it was planned on, so
the run's worktree — cut from the integration branch — can see it.

Run in a fresh context — a fresh session, or a runner that `all` dispatches —
whichever kind the plan is:

/vwf:execute docs/plans/2026-12-06-synced-task-fixes

or let the queue pick it, by priority:

/vwf:execute next

or run every runnable plan, highest priority first:

/vwf:execute all
