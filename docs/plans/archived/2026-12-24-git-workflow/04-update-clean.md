# U4 — The update and the cleanup of worktrees

- **Read first:** `repo/tools/git/tasks/worktree_checks.py`,
  `repo/tools/git/tasks/land.py`, `repo/tools/git/tasks/git-pull.py` (the
  members
  and the fetch), and the facts of `index.md`.

## Ruling

> D4: All of these must be true. (1) A core branch on origin has each of its
> commits, or a merged pull request holds them; without a remote, the local
> core branch counts. (2) It has no uncommitted or untracked file. (3) origin
> has all the commits of each submodule, and the submodule has no stash. (4)
> It is not locked with git worktree lock. (5) No process has its working
> folder in it. (6) The quiet time of 24 hours is over: no commit, merge or
> checkout in the worktree or in one of its submodules. (7) Each file of
> [worktree].files is the same as the file in the main checkout: a copy that
> is different, or that the main checkout does not have, keeps the worktree,
> and the report names the file. If a check cannot run, the worktree stays.
> The other ignored files are not examined.

> D5: The request is merged, its base is a core branch, and its head commit
> equals the local tip or has the local tip as an ancestor. A head commit that
> is not in the local clone, no forge command line tool, or a failed call is
> no proof.

> D6: The git worktree lock is the only sign. The cleanup keeps a locked
> worktree and shows its reason. bootstrap needs no knowledge of a plan of a
> plugin.

> D7: A folder in .worktrees/ (or worktrees/) that git does not list, and a
> worktree with no branch.

> D10: open locks its worktree with the reason 'git:land: <branch>'
> immediately after git:worktree:create. close, abandon and finish unlock it
> before they remove it. After a conflict or a failure of close, the lock
> stays.

> D11: git:worktree:clean works on this repository and on each submodule and
> sibling member on this machine, in each run. The default run removes with no
> question, and --dry-run removes nothing. It first runs git fetch --prune
> origin in each repository; if the fetch fails, each item of that repository
> stays. It also deletes a finished local branch that has no worktree, with
> the same proof and quiet time. It never deletes a core branch or a branch on
> origin. The quiet time has no option. The exit code is 0 also when items
> stay, and 1 when a fetch or a removal failed. No hook and no setup task runs
> it. It works from the main checkout, also when it starts in a linked
> worktree, so each folder of [members.*] is relative to the main checkout.

> D12: Immediately before it removes a worktree, the cleanup runs the lock,
> status and process checks again for that worktree, and makes sure that the
> branch still has the same tip.

> D13: git:worktree:update merges the core branch into the work branch, in
> each landing mode. All commit ids stay, each conflict comes one time, a
> normal push is enough, and the records of submodule commits stay correct.
> The rebase of git:land:close stays, because its branch is short and local.

> D14: It runs in the worktree. The order is: each submodule with a work
> branch, the deepest first, then this worktree, then each sibling worktree
> with the same branch name. In each repository, the merged ref is
> origin/<default branch>, by the values of that repository, else the local
> default branch when there is no remote. A submodule with no work branch
> moves to the commit that the updated branch records.

> D15: Each repository in scope has no uncommitted or untracked file, no merge
> in progress, no lock with a reason that starts with 'git:land: ', a
> successful fetch, and no commit on the origin branch that the local branch
> lacks. A submodule without a work branch has no commit that is not on
> origin. If one check fails, no repository moves: the cause is failed and the
> others are skipped. Another lock does not stop the update.

> D16: The task aborts the merge of that repository, names the files, and
> exits 1. If a submodule stops, its outer worktree does not move and is
> skipped. A sibling still moves. The agent then does the merge by hand with
> the same ref. It can resolve the conflict without a question when the intent
> of both sides is clear, and then runs the tests. If the intent is not clear,
> it stops and asks.

> D17: git:worktree:update commits no submodule pointer. The pointer commit is
> a step of the landing, after the submodule lands, because origin has the
> submodule commits only then.

> D20: Under pr, the skill pushes the work branch after each commit without a
> question, because the pr landing is the consent, and git:worktree:update
> pushes after its merge. Each other push needs the request of the user. No
> task and no rule uses a force push. When the branch is gone from origin
> although it has an upstream, git:worktree:update does not push, and a
> warning says so. (The last sentence: decided by the planner.)

> D25: In a submodule, mise can run the task of the root repository. Each new
> task and git:worktree:delete stop with exit 2 in that case, by the rule that
> the merge tasks use today. The predicate moves to checks.py, and merge.py
> keeps its messages and its exit code 1. A linked worktree and its main
> checkout are the same repository, so a run from the shell of a worktree with
> --cd to its main checkout passes, also in the merge tasks. (The last
> sentence: decided by the planner.)

> D30: A submodule has a work branch when its HEAD is on a branch that is not
> a core branch of the submodule. A detached HEAD or a core branch is no work
> branch. In D15, the changed pointer of a submodule with a work branch is not
> an uncommitted change. The changed pointer of another submodule is one. A
> failed check of a submodule with no work branch gives failed to the
> repository that holds it, and the reason names the submodule. (Decided by
> the planner.)

> D31: It moves the submodules level by level, without --recursive, and never
> moves one with a work branch, also when that one is nested in a submodule
> that moves. It runs git:worktree:setup with an environment config
> submodule.<name>.update=none for each submodule with a work branch, because
> the setup runs git submodule update --init --recursive, which detaches a
> work branch. A scratch test showed both effects. When the move of a
> submodule fails after the outer merge, the outer result stays moved with a
> warning, and the merge stays. (Decided by the planner.)

> D33: A merged request (D5) of a submodule branch also proves the commits of
> that branch. A submodule with no origin is a check that cannot run. A
> submodule that is not initialized, with no git folder below modules/ of the
> worktree, has nothing to lose and passes each check; with such a git folder,
> the check cannot run. The cleanup runs git fetch --prune origin in the
> submodules of a worktree when each other check passed, and a failed fetch
> keeps the worktree. git:worktree:delete does no fetch: a ref of origin that
> it has is the proof. (Decided by the planner.)

> D34: The cleanup keeps its entry and its branch, with a reason that names
> git worktree prune. git:worktree:delete removes the entry as today, but
> refuses when a git folder below modules/ of that worktree exists, because it
> can hold submodule commits. (Decided by the planner.)

> D35: They stay, and the warning names them, because the worktree belongs to
> the user or the agent. Only git:land:open puts such files back. (Decided by
> the planner.)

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

> D39: A repository with an origin but no origin/<default branch> gives
> failed, as a check of D15, so no repository moves. A stopped submodule stops
> only the repositories that hold it: another submodule and a sibling still
> move. A sibling worktree has the same order: its submodules with a work
> branch first, then the sibling. (Decided by the planner.)

> D40: A failed fetch in a submodule gives the line kept with its reason, and
> exit 1. Values of a member that cannot be read give one line with the kind
> repository and the result failed in the cleanup, exit 1, and the other
> repositories go on. In the update, they are a failed check of D15, so no
> repository moves. After a failed fetch of a repository, its one line is the
> only line for that repository. A parent folder of a listed worktree is not
> reported, and the cleanup removes the parent folders below .worktrees/ that
> a removal leaves empty. (Decided by the planner.)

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

**`git:worktree:update [--no-setup]`: one JSON object when stdout is not a
terminal, text on a terminal**

```text
{"repositories": [{
  "path": str, "type": "root"|"submodule"|"sibling", "branch": str, "ref"?: str,
  "result": "moved"|"current"|"conflict"|"skipped"|"failed",
  "before": str, "after": str, "files"?: [str], "reason"?: str,
  "pushed": bool, "setup": "ran"|"failed"|"skipped", "warning"?: str}]}
```

- `ref` is the merged ref, absent only when the values cannot be read. `before`
  and `after` are the ids of HEAD, equal
  unless the result is `moved`.
- `files` is present only for `conflict`. `reason` is present for `conflict`,
  `skipped` and `failed`.
- A submodule with no work branch is not listed.
- `pushed` is true only under the `pr` landing. A failed push gives `false` and
  a `warning`, and the result stays `moved`.
- Exit 0 when each result is `moved` or `current`, also with `setup` `failed`.
  Exit 1 for each `conflict`, `skipped` or `failed`.

**`git:worktree:clean [--dry-run]`: JSON Lines when stdout is not a terminal,
text on a terminal**

```text
{"repository": str, "kind": "worktree"|"branch"|"folder"|"repository",
 "path"?: str, "branch"?: str,
 "result": "removed"|"would-remove"|"kept"|"reported"|"failed",
 "reason"?: str, "lock"?: str}
```

- `repository` is the path of the main checkout of the repository.
- `would-remove` comes only with `--dry-run`. `reported` is a folder that git
  does not list, or a worktree with no branch. The kind `repository` is only for
  a failed fetch,
  or for values that cannot be read.
- `lock` is the reason text of a locked worktree. `reason` is present for each
  result except `removed` and `would-remove`.
- A removed worktree and its branch give two lines.
- Exit 0 also when items stay. Exit 1 when a fetch or a removal
  failed, or when values cannot be read.

## Edits

1. **`repo/tools/git/tasks/git-worktree-update.py`** — the task of D13 to D17.
   - It stops with exit 2 when HEAD is detached or on a core branch.
   - The siblings come from `[members.*]` with the type `sibling`, with `folder`
     relative to the main checkout. A sibling that is not on this machine, or
     has
     no worktree with the branch name, is not in scope. A run in a member never
     goes up to its home.
   - The merge is `mise x -- git merge --no-edit <ref>`, so the hooks have their
     tools. A merge that fails with no unmerged file (for example a hook) is
     aborted and is `failed`.
   - After the outer merge, each submodule with no work branch gets `git
     submodule
     update --init -- <path>`, then the same for the submodules inside it (D31).
   - `git:worktree:setup` runs one time in the outer worktree when it or one of
     its
     submodules moved, and in each sibling that moved; `MISE_ENV=dev`, and
     the environment config of D31 through `GIT_CONFIG_COUNT`, after the entries
     that
     the environment has. A submodule gives `setup` `skipped`. A repository
     without the task gives `skipped`.
   - The push of D20 is `git push origin refs/heads/<branch>`, only for a branch
     with an upstream, in a repository with the `pr` landing.
2. **`repo/tools/git/tasks/git-worktree-clean.py`** — the task of D4, D6, D7,
   D11
   and D12.
   - The main checkout, the worktree of the shell (`MISE_ORIGINAL_CWD`) and each
     core branch always stay. A branch that the main checkout has checked out
     stays.
   - With a remote, only a core branch on `origin` or a merged request counts.
   - The quiet time comes from the modification time of `logs/HEAD` in the git
     folder of the worktree and of each of its submodules, and for a branch with
     no
     worktree from its own reflog file. A missing file is a check that cannot
     run.
   - The process check is one call of `lsof -w -a -u <uid> -d cwd -Fpcn` for the
     run, and one more before each removal. Compare real paths. No `lsof`, or an
     output with no process, is a check that cannot run. The reason names the
     command and the process id.
   - `git worktree remove` runs with `--force` only for a worktree with
     submodules,
     after each check. Never use `--force` two times.
   - The order of the checks puts the call of `gh` or `glab` last.
3. **`repo/tools/git/tools.toml`** — the two entries and the two ports. Change
   the
   comment of the worktree tasks.
4. **The port lists** — as in U3.
5. **Tests** — `worktree_update_test.go` and `worktree_clean_test.go` in
   `e2e/repo/commands/`:
   - update: `moved`, `current`, a fast-forward, a conflict (clean after it), a
     failed hook, each check of D15 (nothing moves), a lock with another reason
     (moves), a submodule with a work branch, one without, a second update in a
     row,
     a submodule that stays on its work branch after the setup, a nested
     submodule with
     a work branch in one without, a submodule conflict
     (outer `skipped`, sibling `moved`), a second submodule that still moves,
     a sibling with its own submodule, no `origin/<default branch>`, `pr` with a
     push and with a
     failed push and with a branch
     that is gone from origin, `--no-setup`, a failed setup, a setup that
     changes a file, a failed fetch, no remote;
   - clean: one case for each condition of D4 that keeps the worktree, with its
     reason; a finished worktree goes with its branch; a finished branch without
     a
     worktree; a new branch with no commits inside and after the quiet time; a
     squash merge with a merged request; a failed fetch; `--dry-run` changes
     nothing;
     no `lsof`; a process in a subfolder; an unlisted folder; a detached
     worktree; a
     member; a submodule commit that is only local; a submodule that is not
     initialized; a worktree
     whose folder is gone; a run from a linked worktree with members; a branch
     with `landBase`; a member with
     values that cannot be read; a branch name with `/`; a change between the
     first and the
     second check (a fake `lsof` that makes it).
     Set the quiet time with `os.Chtimes`.

## Verification

- `mise x -- go test ./e2e/repo/commands/ ./e2e/repo/pylib/` is green.
- In `cli/`: `mise x -- go test ./internal/cli/` is green.
- `grep -nE 'rebase|push.*force|push.*--delete'
  repo/tools/git/tasks/git-worktree-update.py
  repo/tools/git/tasks/git-worktree-clean.py` finds no command.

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
- Never run `git:worktree:clean` outside a scratch folder, not even with
  `--dry-run`: this repository has worktrees of other sessions.

## Commit

`feat: update a long worktree and clean the finished ones`
