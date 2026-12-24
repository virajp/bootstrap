# U3 — The git:land tasks

- **Read first:** the source, in
  `$HOME/Projects/github.com/virajp/claude-plugins`:
  `git show vwf-v26.2.0:plugins/vwf/skills/git-workflow/scripts/lib/land.mjs`,
  its
  command line `scripts/land.mjs`, the rules in
  `references/protected-branch.md`,
  and the tests in `git show vwf-v26.2.0:scripts/src/git-land.test.ts`. Then the
  files of U1.

## Ruling

> D5: The request is merged, its base is a core branch, and its head commit
> equals the local tip or has the local tip as an ancestor. A head commit that
> is not in the local clone, no forge command line tool, or a failed call is
> no proof.

> D8: Four tasks, git:land:open, git:land:close, git:land:abandon and
> git:land:finish, with one library _scripts/land.py. Each takes the branch
> name, not a path. Each always prints one JSON object on stdout, and all
> other text goes to stderr. The exit codes are 0, 1 and 2 as in land.mjs.

> D9: The commit trailer is Git-Land: close, and the git config keys are
> branch.<name>.landBase and branch.<name>.landSetup. The new tasks do not
> recognize a scratch branch of the old land.mjs.

> D10: open locks its worktree with the reason 'git:land: <branch>'
> immediately after git:worktree:create. close, abandon and finish unlock it
> before they remove it. After a conflict or a failure of close, the lock
> stays.

> D19: The landing of default_branch in the repo.toml of each repository
> decides. Under pr, git:worktree:create pushes the new branch and sets its
> upstream. Under direct-merge and direct-commit, or without a repo.toml or an
> origin, the branch stays local with no upstream. If the push fails, the
> worktree stays and the task prints a warning with the push command, and
> exits 0. A branch of git:land:open stays local until close. Only a new
> branch gets the push, not a branch that exists.

> D25: In a submodule, mise can run the task of the root repository. Each new
> task and git:worktree:delete stop with exit 2 in that case, by the rule that
> the merge tasks use today. The predicate moves to checks.py, and merge.py
> keeps its messages and its exit code 1. A linked worktree and its main
> checkout are the same repository, so a run from the shell of a worktree with
> --cd to its main checkout passes, also in the merge tasks. (The last
> sentence: decided by the planner.)

> D32: close works only on a branch with the key landBase; another branch
> gives failed. A lock with a reason that does not start with 'git:land: '
> stops close with failed, and abandon with abandoned false; neither removes
> that lock. The removal obeys the guards of D24 for the submodule commits and
> stashes in each case, and for the copied files after a landing. --force is
> only for a scratch branch, after these guards. A refused removal after a
> landing gives a warning, and the lock does not come back. A refused abandon
> sets the lock again and gives exit 1. For a branch that is not a scratch
> branch, abandon runs git:worktree:delete: a removed worktree with a kept
> branch is abandoned true with a warning, and a worktree that stays is
> abandoned false. finish removes a worktree that is left, only for a scratch
> branch and by the same rules; when a worktree stays, finished is false, and
> command is git:worktree:delete. (Decided by the planner.)

> D36: A failed fetch in git:worktree:update is the result failed with exit 1.
> git:land:open has no JSON for a failure: exit 2, after it unlocks and
> removes the worktree and the branch that it made, as the source does. If
> that removal fails, stderr names what stays. In git:land:finish, a failed
> git branch -D gives finished false with that command. (Decided by the
> planner.)

> D37: The task takes the safe result: it removes nothing, moves nothing and
> forces nothing in that repository, gives the kept, failed or warning form of
> the contract with a reason, and goes on with the other repositories. The
> unit reports the case in DECIDED. It asks a question only when the contract
> has no form for the case. (Decided by the planner.)

> D38: close removes its worktree also when the shell is inside it, as the
> source does. When origin already has the scratch branch, a retry of close
> does no rebase: it commits, and runs git:merge:<into>, which pushes. The
> cleanup keeps each branch with the key landBase, and the reason names
> git:land:finish, because only finish deletes the branch on origin. (Decided
> by the planner.)

## The contract

**The common rules of the output**

- stdout has only the JSON. All other text goes to stderr, also the output of
  each called task, of git and of the print functions (`file=sys.stderr`).
- Exit 2 is a usage error, or a failure with no result in the list below:
  nothing
  on stdout. stderr has the reason, and names each item that stays.
- Each path is absolute, and each commit id is full. A key marked `?` is absent
  when it has no value. Only `url` can be `null`.
- Each task works with `mise run --cd <repo> <task>`, also when `<repo>` is a
  submodule. The shell can be in `<repo>`, in one of its worktrees or outside
  it,
  but not in a submodule of `<repo>`: that is exit 2.

**`git:land:*`: always one JSON object, also on a terminal**

```text
git:land:open <name> --into <branch>
  0  {"worktree": str, "branch": str, "into": str, "base": str, "warning"?: str}
git:land:close <name> --into <branch> --message <text>
  0  {"landed": true, "commit": str, "warning"?: str}
  1  {"landed": false, "kind": "pr", "url": str|null, "branch": str, "warning"?: str}
  1  {"landed": false, "kind": "conflict", "files": [str], "reason": str, "warning"?: str}
  1  {"landed": false, "kind": "failed", "reason": str, "unpushed"?: true, "warning"?: str}
git:land:abandon <name>
  0  {"abandoned": true, "branch": str, "warning"?: str}
  1  {"abandoned": false, "branch": str, "reason": str}
git:land:finish <name> --into <branch>
  0  {"finished": true, "warning"?: str}
  1  {"finished": false, "reason": str, "command": str}
```

`base` is the ref: `origin/<into>`, or `<into>` without a remote. The `warning`
of `open` is a setup that failed: the worktree is usable.

## Edits

1. **`repo/tools/git/tasks/land.py`** — the library `_scripts/land.py`: the
   behavior of `lib/land.mjs` in Python, with the functions `open_change`,
   `close`, `abandon` and `finish`. The differences from the source:
   - each function takes the repository and the branch name, and finds the
     worktree in `git worktree list`; no worktree for the name is exit 2 in
     `close` and `abandon`;
   - the marks of D9 and the lock of D10. `open` passes `--no-push` to
     `git:worktree:create`, and locks the worktree before the setup;
   - no workaround for the upstream of an old `git:worktree:create`;
   - `finish` uses the proof of D5 from `worktree_checks.py`; its other results
     stay, with
     the limits of D32;
   - no text names vwf, and a missing task gives the hint "run `bootstrap
     migrate`".
     What stays: the setup is a warning and never a stop; the files that the
     setup
     changed go back; a rebase only on its own branch; a retry goes on from its
     own
     commit; `unpushed` never merges again; no abort of a merge in the main
     checkout;
     only its own scratch branch is deleted when it is not merged, and on
     `origin`
     only by `finish`.
2. **`repo/tools/git/tasks/git-land-open.py`**, **`git-land-close.py`**,
   **`git-land-abandon.py`**, **`git-land-finish.py`** — the thin tasks: the
   flags,
   the check of D25, one library call, the JSON and the exit code.
3. **`repo/tools/git/tools.toml`** — the entries `git/land/<verb>.py` and
   `_scripts/land.py`, and the four ports. Change `description`.
4. **`repo/tools/github/tools.toml`**, **`repo/tools/gitlab/tools.toml`** — only
   the
   comments that name the git tasks which use `gh` or `glab`: the merge tasks,
   `git:worktree:delete`, `git:worktree:clean`, `git:land:close` and
   `git:land:finish`.
5. **`cli/internal/cli/contract_test.go`**, the comment of `catalog_test.go`,
   and
   **`e2e/repo/commands/json_test.go`** — the exact port lists and their count.
6. **Tests** — a new `e2e/repo/commands/land_test.go` with a case for each `it`
   of
   `git-land.test.ts`, except the upstream workaround, and these cases: the lock
   is
   there after `open` and after a failed `close`, and gone after a landing;
   stdout
   is one JSON object when the nested tasks print text; `--cd` from another
   repository and in a submodule; a message with quotes, `$HOME`, backticks, an
   em
   dash and a line break; a branch with the old marks is not a scratch branch;
   each
   limit of D32 and D38; a
   `pr` repository (`open` pushes nothing).

## Verification

- `mise x -- go test ./e2e/repo/commands/ ./e2e/repo/pylib/` is green.
- In `cli/`: `mise x -- go test ./internal/cli/` is green.
- `grep -niE 'vwf|--force-with-lease|reset --hard|"merge", "--abort"'
  repo/tools/git/tasks/land.py` finds nothing. A reason text can name `git merge
  --abort` for the user.
- The list of the ported cases is in `DECIDED:`, with a reason for each case
  that
  has no port.

## Guardrails

- Follow "Task scripts" and "Task output" of `CLAUDE.md`: the header block, mode
  755, the import preamble, only the standard library, indent 2, line width 120.
- Do not edit `.config/`: these files are synced copies.
- Do not edit a doc. Report each false passage as `DOCS FALSIFIED:`.
- A git call is an argument list, never a shell string. Put `--` or a full ref
  (`refs/heads/<name>`) where a name can start with `-`.
- The tests use a bare origin in the folder of the case, and fake `gh`, `glab`
  and `lsof` commands on PATH. No test needs the network.
- ASD-STE100 for each comment, message and help text.
- `git worktree remove --force` and `git branch -D` run only on the own scratch
  branch, after the test of its marks.

## Commit

`feat: the git:land tasks, the safe write to a core branch`
