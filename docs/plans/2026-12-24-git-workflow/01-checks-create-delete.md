# U1 — The checks library, create, delete and the merge correction

- **Read first:** `repo/tools/git/tools.toml`,
  `repo/tools/git/tasks/git-worktree-create.py`,
  `repo/tools/git/tasks/git-worktree-delete.py`,
  `repo/tools/git/tasks/merge.py`,
  `repo/tools/mise/tasks/checks.py`, and the facts of `index.md`.
- **Lazy-load:** `repo/tools/mise/tasks/code-worktrees.py` (the timeout, the
  stash count and the parse of `git worktree list`),
  `repo/tools/git/tasks/git-pull.py` (the core branches of a member without
  `.config/bootstrap/`).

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

> D19: The landing of default_branch in the repo.toml of each repository
> decides. Under pr, git:worktree:create pushes the new branch and sets its
> upstream. Under direct-merge and direct-commit, or without a repo.toml or an
> origin, the branch stays local with no upstream. If the push fails, the
> worktree stays and the task prints a warning with the push command, and
> exits 0. A branch of git:land:open stays local until close. Only a new
> branch gets the push, not a branch that exists.

> D23: Under pr, when an open request from the source to the destination
> exists, git:merge:<branch> pushes, prints the URL of the request, and exits 0.
> Today gh pr create stops with an error there.

> D24: Before the removal, it refuses with exit 1: a locked worktree, a
> submodule commit that is not on origin, a submodule stash, and a changed or
> extra copy of a [worktree].files file. It deletes the branch when a core
> branch, local or on origin, has each of its commits, or when D5 proves a
> merged request. It has no quiet time and no process check, because the
> caller names the worktree. The other exit codes stay.

> D25: In a submodule, mise can run the task of the root repository. Each new
> task and git:worktree:delete stop with exit 2 in that case, by the rule that
> the merge tasks use today. The predicate moves to checks.py, and merge.py
> keeps its messages and its exit code 1. A linked worktree and its main
> checkout are the same repository, so a run from the shell of a worktree with
> --cd to its main checkout passes, also in the merge tasks. (The last
> sentence: decided by the planner.)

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

> D37: The task takes the safe result: it removes nothing, moves nothing and
> forces nothing in that repository, gives the kept, failed or warning form of
> the contract with a reason, and goes on with the other repositories. The
> unit reports the case in DECIDED. It asks a question only when the contract
> has no form for the case. (Decided by the planner.)

> D40: A failed fetch in a submodule gives the line kept with its reason, and
> exit 1. Values of a member that cannot be read give one line with the kind
> repository and the result failed in the cleanup, exit 1, and the other
> repositories go on. In the update, they are a failed check of D15, so no
> repository moves. After a failed fetch of a repository, its one line is the
> only line for that repository. A parent folder of a listed worktree is not
> reported, and the cleanup removes the parent folders below .worktrees/ that
> a removal leaves empty. (Decided by the planner.)

## Edits

1. **`repo/tools/mise/tasks/checks.py`** — add `foreign_repository()`: the test
   of
   `require_own_repository` of `merge.py`, which returns the tuple
   `(repository of the shell, repository of the task)` when they differ by that
   rule, else `None`. Two worktrees of one repository do not differ (compare the
   common git folder). It prints nothing.
2. **`repo/tools/git/tasks/merge.py`** — `require_own_repository` uses the new
   predicate, with the same messages and exit code 1. In `open_pull_request`,
   after the push and before the create, look for an open request from the
   source
   to the destination: `gh pr list --head <source> --base <destination> --state
   open --json url`. For GitLab, find the equal `glab mr list` flags in the
   documentation (Context7). When one exists, print its URL and return with
   success. When the list call fails, go on to the create, as today.
3. **`repo/tools/git/tasks/worktree_checks.py`** — a new library,
   `_scripts/worktree_checks.py`. It prints nothing, and each function returns a
   reason text or a value, so a caller decides. It gives:
   - the worktrees of a repository from `git worktree list --porcelain -z`, with
     path, branch, detached, locked and lock reason;
   - the proof that a branch is held: by a core branch on `origin`, by a local
     core branch, or by a merged request (D5). The caller says if a local core
     branch counts when the repository has a remote. The request comes from `gh
     pr list --head <branch> --state merged --json headRefOid,baseRefName,url`,
     else from `glab`. A branch can have more than one request: one that proves
     it is enough;
   - the state of a worktree: changes, untracked files (with
     `--ignore-submodules=none`), and a merge, rebase, cherry-pick or bisect in
     progress;
   - for each submodule, also nested: the commits of HEAD and of each local
     branch
     that no `refs/remotes/origin/*` ref has, and the stash;
   - the `[worktree].files` copies that are different from the main checkout, or
     that the main checkout does not have. A repository without
     `.config/bootstrap/` has none;
   - the core branches, the default branch and the landing of a repository
     folder,
     through `helpers.bootstrap_get(key, repo)`; without `.config/bootstrap/`,
     the
     core branches are `main` and `develop` when they exist, the default branch
     follows the rule of `helpers.default_branch`, and the landing is
     `direct-merge`.
     `bootstrap_get` ends the task when it fails, and its message goes to
     stderr. So
     this library, and only this one, catches its `SystemExit` and gives the
     caller a
     reason.
     A check that cannot run returns a reason that says so, never "no problem".
4. **`repo/tools/git/tasks/git-worktree-delete.py`** — the guards and the proof
   of
   D24, all before the removal, except the deletion of the branch. The branch
   proof counts a local core branch. Keep each other message and exit code.
5. **`repo/tools/git/tasks/git-worktree-create.py`** — the push of D19, directly
   after `git worktree add` and before the trust, only for a new branch: `git
   push
   -u origin refs/heads/<branch>:refs/heads/<branch>`. A new flag `--no-push`,
   with the help "keep a new branch local, also under the pr landing", skips it.
   Change the header comment.
6. **`repo/tools/git/tools.toml`** — the entry of the library, with
   `library = true`. Do not change `version`.
7. **Tests** — in `e2e/repo/commands/` and `e2e/repo/pylib/`:
   - delete: a submodule commit that only the outer branch records (the commit
     must survive), a submodule branch and a stash, a nested submodule, a
     submodule that is not initialized, a submodule branch with a merged
     request, a
     worktree whose folder is gone, a locked
     worktree, a changed and an extra copied file, an old local core branch with
     a
     current `origin`, a merged request (equal head, descendant head, a head
     that
     does not hold the tip, a base that is no core branch), a failed `gh`;
   - create: `pr` pushes and sets the upstream, `direct-merge` does not, no
     `origin`, a failed push (exit 0 and the push command), `--no-push`, an
     existing branch;
   - merge under `pr`: no open request, an open request, and a second landing
     after a new commit;
   - a run from a linked worktree with `--cd` to the main checkout, for the
     merge and
     the delete;
   - `foreign_repository`, and each function of the library.

## Verification

- `mise x -- go test ./e2e/repo/commands/ ./e2e/repo/pylib/ ./e2e/repo/tasks/`
  is
  green.
- `mise x -- mise run code:lint --all` is green.
- `git ls-files -s repo/tools/git/tasks` shows mode 100755 for each new file
  after
  the commit.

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

## Commit

`feat: guard the worktree removal and push a new branch under pr`
