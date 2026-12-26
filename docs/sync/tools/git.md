# The `git` tool

The shared `.gitignore` and `.gitattributes`, the commit convention, the
git-config check, the merge tasks, the worktree tasks, the `git:land` tasks
(the safe write to a core branch) and worktrunk. The `base`
pack adds it with `required = true`, so `bootstrap remove tool <tool…>` refuses
it.

| Property     | Value             |
| ------------ | ----------------- |
| Root only    | No                |
| Depends      | None              |
| Parent       | None              |
| Default envs | dev               |
| Seeds        | `.config/wt.toml` |

The `tools.toml` of the tool declares `core_branch_candidates = ["main",
"develop"]`: `bootstrap migrate` writes into a new `repo.toml` each of these
branches that exists, locally or on `origin`, in this order, else the current
branch. The engine names no branch. See
[`docs/design/tools.md`](../../design/tools.md#the-task-keys).

## When the tool is relevant

Always. The `base` pack adds this tool. Do not select it in the values file.
A `[tools.git]` table gives values.

## What the tool ships

| Path in the repository                           | Kind      | Use                                                                                                                                   |
| ------------------------------------------------ | --------- | ------------------------------------------------------------------------------------------------------------------------------------- |
| `.gitignore`                                     | Shared    | The shared ignore lines. See below.                                                                                                   |
| `.gitattributes`                                 | Synced    | LF line endings, the generated lockfiles, and the binary files of each stack.                                                         |
| `.config/git-conventional-commits.yaml`          | Template  | The commit types, and the scopes from `[commits].scopes`, else the names of the `[members.*]` tables.                                 |
| `.config/wt.toml`                                | Seed      | The worktrunk config: the `pre-start` steps and the commit convention (see "worktrunk").                                              |
| `.config/mise/tasks/_scripts/merge.py`           | Library   | `merge_to_destination_branch`, which the merge tasks use.                                                                             |
| `.config/mise/tasks/_scripts/release.py`         | Library   | The steps of the release tasks.                                                                                                       |
| `.config/mise/tasks/_scripts/worktree_checks.py` | Library   | The checks of a worktree before a removal: the list of the worktrees, the proof of a branch, the submodule work and the copied files. |
| `.config/mise/tasks/_scripts/land.py`            | Library   | The steps of the `git:land:*` tasks.                                                                                                  |
| `.config/mise/tasks/code/git-config.py`          | Synced    | The task `code:git-config`.                                                                                                           |
| `.config/mise/tasks/git/pull.py`                 | Synced    | The task `git:pull`.                                                                                                                  |
| `.config/mise/tasks/git/merge/develop.py`        | Synced    | The task `git:merge:develop`. Only with `when = "git.has_develop"`: `core_branches` has `develop`.                                    |
| `.config/mise/tasks/git/merge/main.py`           | Synced    | The task `git:merge:main`. Only with `when = "git.has_main"`: `core_branches` has `main`.                                             |
| `.config/mise/tasks/git/tag.py`                  | Synced    | The task `git:tag`.                                                                                                                   |
| `.config/mise/tasks/release/<p>/<k>.py`          | Template  | The task `release:<p>:<k>`, one for each `[release.<p>.<k>]` table of `repo.toml`.                                                    |
| `.config/mise/tasks/git/worktree/create.py`      | Synced    | The task `git:worktree:create`.                                                                                                       |
| `.config/mise/tasks/git/worktree/delete.py`      | Synced    | The task `git:worktree:delete`.                                                                                                       |
| `.config/mise/tasks/git/worktree/update.py`      | Synced    | The task `git:worktree:update`.                                                                                                       |
| `.config/mise/tasks/git/worktree/clean.py`       | Synced    | The task `git:worktree:clean`.                                                                                                        |
| `.config/mise/tasks/git/land/open.py`            | Synced    | The task `git:land:open`.                                                                                                             |
| `.config/mise/tasks/git/land/close.py`           | Synced    | The task `git:land:close`.                                                                                                            |
| `.config/mise/tasks/git/land/abandon.py`         | Synced    | The task `git:land:abandon`.                                                                                                          |
| `.config/mise/tasks/git/land/finish.py`          | Synced    | The task `git:land:finish`.                                                                                                           |
| `.config/mise/conf.d/git/mise.dev.toml`          | Generated | The mise config of this tool.                                                                                                         |

`.gitignore` is a shared file. The spec `files/gitignore.merge.toml` merges
into it line by line: the sync adds each missing line of `bootstrap` at the
end. The repository keeps its own lines directly in `.gitignore`, and the sync
keeps them. A later line wins, so an own line with `!` cancels a shared
pattern. Another selected tool can add lines in its
`[[contributes_items.git.".gitignore".item]]` tables, for example the vwf lines
of `virajp-plugins`: the sync adds them after the lines of the spec. The spec
no longer has the vwf lines (`docs/memory/handoff/`,
`docs/memory/doctor/`, `docs/memory/runs/`, `docs/scratchpad/` and
`!docs/plans/**/*.log`): `virajp-plugins` has them. To remove a line of
`bootstrap`, a contributed line too, write an override in the values file:

```toml
[tools.git.files.".gitignore"]
"*.log" = { "$mode" = "remove" }
```

`"$skip" = true` keeps the sync from adding a line. The merge rules are in
[`docs/design/tools.md`](../../design/tools.md).

### worktrunk

The seed `.config/wt.toml` is the project config of worktrunk. A new worktree
of `wt switch --create` runs its `pre-start` steps in sequence:

1. `mise trust`.
2. `wt step copy-ignored --require-include`. It copies the gitignored files
   of the main worktree that `.worktreeinclude` lists, for example build
   caches. Without `.worktreeinclude`, it copies nothing.
3. `mise run git:worktree:setup`.

A `.config/wt.toml` from before bootstrap 4.0.0 runs `mise run setup:worktree`,
and no task has that name now. The sync does not write a seed again, so
`bootstrap migrate` renames that command to `mise run git:worktree:setup`, and
the rest of the file stays. Until then, `sync` and `check` stop with code 2.

Its `template-append` tells the LLM commit messages of `wt` to use the
commit types of `.config/git-conventional-commits.yaml`. wt asks the user to
approve each project command the first time that it runs.

A branch of `wt switch --create` gets no push at its creation, also under the
`pr` landing: only `git:worktree:create` pushes a new branch.

Land a branch with the merge tasks, not with `wt merge`. By default,
`wt merge` squashes, rebases and fast-forwards, and the project config cannot
change that. The user config `~/.config/worktrunk/config.toml` and the shell
integration (`wt config shell install`) belong to the user, and the sync does
not write them.

## mise tools

| mise tool   | Version  | Environments | Note                           |
| ----------- | -------- | ------------ | ------------------------------ |
| `worktrunk` | `latest` | dev          | The git worktree manager `wt`. |

The tool is in `dev` only. Its files and hooks do not depend on an
environment, so a CI job still gets the merge tasks and the hooks.

## Tasks

| Task                                                                                           | Use                                                                                                                                                                              |
| ---------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `code:git-config`                                                                              | Find forbidden keys in the local git config. `--fix` removes them.                                                                                                               |
| `git:pull [--all]`                                                                             | Bring the core branches and the default branch up to date from `origin`, here and in each member. `--all`: each branch of `origin`. See below.                                   |
| `git:merge:develop [<branch>]`                                                                 | Land a branch on `develop`. The default is the current branch. Only when `core_branches` has `develop`.                                                                          |
| `git:merge:main [<branch>]`                                                                    | Land a branch on `main`. The default is `develop` when it is a core branch, else the current branch. Only when `core_branches` has `main`.                                       |
| `git:tag <name> [--message <text>] [--push]`                                                   | Tag `HEAD` with a signed tag. `--push` pushes only the tag. See below.                                                                                                           |
| `release:<project>:<kind> [--push] [--dry-run]`                                                | Release the project as its `[release.<project>.<kind>]` table says. See below.                                                                                                   |
| `git:worktree:create <branch> [--from <base> \| --current] [--no-setup] [--trust] [--no-push]` | Add a worktree for the branch, then run `mise trust` and `git:worktree:setup` in it. For a branch only on `origin`, only with consent. Under `pr`, push a new branch. See below. |
| `git:worktree:delete <branch>`                                                                 | Remove the worktree of the branch after its guards, and the branch when a core branch has each of its commits or a merged request holds its tip. See below.                      |
| `git:worktree:update [--no-setup]`                                                             | Merge the default branch into the work branch of this worktree, of its submodules and of its siblings. See below.                                                                |
| `git:worktree:clean [--dry-run]`                                                               | Remove the finished worktrees and local branches, here and in each member. See below.                                                                                            |
| `git:land:open <name> --into <branch>`                                                         | Open a change for a core branch in a locked worktree on a new local branch. See below.                                                                                           |
| `git:land:close <name> --into <branch> --message <text>`                                       | Commit, rebase and land the change with `git:merge:<branch>`. See below.                                                                                                         |
| `git:land:abandon <name>`                                                                      | Remove a change that does not land. See below.                                                                                                                                   |
| `git:land:finish <name> --into <branch>`                                                       | Remove the branch of a change after its request merged. See below.                                                                                                               |

The name of a merge task is its destination. The derive script gives
`has_main` and `has_develop`, and the `when` of each merge task selects the
task of each core branch. The sync removes the merge task of a branch that is
not a core branch. The `ports` of the tool are `git:land:abandon`,
`git:land:close`, `git:land:finish`, `git:land:open`, `git:merge:<branch>`,
`git:worktree:clean`, `git:worktree:create`, `git:worktree:delete` and
`git:worktree:update` (see
[`docs/design/tools.md`](../../design/tools.md#the-task-keys)). The `mise`
tool ships `git:worktree:setup` and
`git:worktree:list`.

The merge tasks read `[branches.<destination>]` of the
`.config/bootstrap/repo.toml` of the repository, with `bootstrap config get`.
They need `bootstrap` 4.0.0 or newer: without an engine that answers, a merge
stops with code 2. Its `landing` selects `direct-merge` (the default),
`direct-commit` (the same local merge) or `pr`. Its `merge_from` or
`merge_never`
limits the source branches. Without both lists, only `develop` merges into
`main` when `develop` exists, and nothing merges from `main`. A table with
both lists stops the merge. The `pr` model needs the CLI of the forge, from
the `github` or the `gitlab` tool. In a repository without an `origin`
remote, a direct landing merges locally without the pull and the push, and
`pr` stops before the hooks run. When `core_branches` has `main` and
`develop`, a direct landing of `develop` on `main` is a fast-forward, so `main`
is always an ancestor of `develop`. If `main` or `origin/main` has a commit that
`develop` does not have, the task stops before it changes a branch: merge `main`
into `develop`, push `develop`, then land again. Each other direct landing is a
`--no-ff` merge. Under `pr`, when an open request from the source to the
destination exists, the task pushes, prints the URL of the request and exits 0,
and opens no second request. Before a merge, the merge tasks run the hooks over
all files, with `SKIP=no-commit-to-branch`.

A merge task stops when `MISE_ORIGINAL_CWD`, the folder of the shell, is in
the tree of the repository of the task but in another git repository, for
example a submodule. A linked worktree and its main checkout are one
repository, so a run from the shell of a worktree with `--cd` to its main
checkout passes. A run with `mise run --cd <repo>` or `mise -C <repo>` from
a folder outside that tree passes: mise keeps the folder of the shell in
`MISE_ORIGINAL_CWD`, and no variable gives `<repo>`. In a submodule without that
merge task, mise finds the
task of the root repository and runs it in the root folder. Without the stop,
that task lands a branch of the root. Run `mise run setup:configs` in the
submodule to get its own merge tasks. `git:worktree:delete`,
`git:worktree:update`, `git:worktree:clean` and the `git:land:*` tasks stop by
the same rule (`checks.foreign_repository`), with code 2.

`git:pull` fetches `origin` in the repository and in each submodule and sibling
member on the machine. For each core branch and the default branch, it creates a
missing local branch from `origin`, and fast-forwards a local branch that
`origin` is ahead of. It keeps a branch that has local commits, and warns about
a branch that has diverged. `--all` does the same for each branch of `origin`. A
branch name that `git check-ref-format --branch` refuses, for example a name
that starts with `-`, gets a warning and is skipped; the skip does not change
the exit code. Under each `FAILED` line of a fetch, a branch create or a
fast-forward with `git update-ref`, the task prints the message of git, indented
by two spaces. A branch that a worktree has checked out fast-forwards with `git
merge --ff-only`, and the message of git comes before its `FAILED` line, with no
indent. When the fetch refuses to move a local tag (`would clobber existing
tag`), a tag on `origin` differs from the local tag of the same name. The task
then also prints two fixes for each rejected tag, with the tag name quoted for
the shell: `git fetch origin --force tag <name>` takes the tag of `origin`, and
`git tag -d <name>` deletes the local tag. Examine both tags first.

`git:worktree:create` adds the worktree in `.worktrees/<branch>` of the main
checkout, or in `worktrees/<branch>` when only `worktrees/` exists. For a
submodule, the main checkout is the folder of `core.worktree`, not the git
folder below `.git/modules/`. It checks out a local branch. A branch only on
`origin` becomes a local branch that tracks it. Another person can push that
branch, so the task runs `mise trust` and `git:worktree:setup` in it only with
consent: `--trust`, else a yes (`y` or `yes`) to the question `[y/N]` when stdin
and stdout are a terminal. The task has `# MISE interactive=true`, so mise gives
it the terminal, with or without the `raw` setting. With no terminal, or after
another answer, the task creates the worktree, runs neither step, prints the
commands `mise -C <worktree> trust` and `mise run --cd <worktree>
git:worktree:setup` (the path quoted for the shell), and exits 0. Review the
branch before you run a mise command in the worktree, then run the two commands.
mise already trusts the config paths that the main checkout trusts, so the skip
leaves untrusted only a config file that exists on that branch alone. In the
paranoid mode of mise, each config file and each task file needs its own trust.
When the worktree is outside `trusted_config_paths`, the task trusts each
tracked mise file, and the first printed command does the same. That trust ends
for a file when its content changes: run `mise trust <file>` again. Any other
branch is new, from `--from`, from the current branch with `--current`, else
from the default branch (`default_branch` of `repo.toml`, local or on `origin`).
A new branch gets `--no-track`, so it does not track its base: `git:merge:<b>`
reads the upstream of the branch to find unpushed commits, and a branch that
tracks `origin/<b>` shows each new commit as unpushed. `--no-setup` skips
`git:worktree:setup`; `mise trust` still runs, except for a branch only on
`origin` with no consent. With `--no-setup`, the question and the printed
commands are only about `mise trust`. A new branch and a local branch get `mise
trust` and `git:worktree:setup` with no question. The task stops with code 2 for
a core branch, for `--from` and `--current` together, and for either flag with a
branch that exists. It stops with code 1 when the path exists or git refuses the
add. When the trust or the setup fails, the worktree stays, and the task prints
the commands that set it up again or delete it. A new branch goes to `origin`
with an upstream directly after the add, only when the `landing` of the default
branch is `pr` and the repository has `origin`. Under `direct-merge` and
`direct-commit`, without `origin`, or with `--no-push`, it stays local with no
upstream. A failed push keeps the worktree, prints a warning with the push
command, and does not change the exit code. A branch that exists gets no push.

`git:worktree:delete` finds the worktree of the branch at any path. Before the
removal, it refuses with exit 1: a locked worktree (with the reason of the
lock), a submodule commit that no ref of `origin` has (a merged request of the
submodule branch is also a proof), a submodule stash, and a copy of a
`[worktree].files` file that differs from the main checkout or that the main
checkout does not have. It does no fetch: a ref of `origin` that it has is the
proof. It has no quiet time and no process check, because the caller names the
worktree. When the folder of the worktree is gone, it removes the entry, but
refuses when a git folder below `modules/` of that entry exists. git refuses a
worktree with changes. git refuses a worktree with a submodule without
`--force`, so for a worktree with a `.gitmodules` the task first runs the clean
check of git (`git status --porcelain --ignore-submodules=none`), prints each
change and exits 1, else it runs `git worktree remove --force`. It deletes the
branch with `git branch -D` only when a core branch, on `origin` or local, has
each of its commits, or when a merged request into a core branch holds its tip
(the request is merged, its base is a core branch, and its head commit equals
the tip or has the tip as an ancestor). Else the branch stays, and the task
prints the `-D` command and exits 1. It stops with code 2 for a core branch and
inside the worktree that it removes, and with code 1 when no worktree has the
branch.

`git:worktree:update` merges the default branch into the work branch, so a
long run gets the changes of the core branch. It never rebases. The scope, in
this order: each submodule with a work branch (a branch that is not a core
branch of the submodule), the deepest first, then this worktree, then each
sibling member worktree with the same branch name, with its own submodules
first. The merged ref is `origin/<default branch>`, else the local default
branch without `origin`. Before it changes something, each repository of the
scope has no uncommitted or untracked file, no merge in progress, no lock with a
reason that starts with `git:land: `, a fetch that passes, and no commit on the
origin branch that the local branch lacks; if one check fails, no repository
moves. A conflict aborts the merge of that repository and names the files, and
the repositories that hold it do not move; then merge by hand with the same
ref. A submodule with no work branch moves to the commit that the branch
records; a submodule with a work branch never moves. The task commits no
submodule pointer. Under `pr`, it pushes a branch that has an upstream. Then
`git:worktree:setup` runs in each moved worktree (not with `--no-setup`), with
`submodule.<name>.update=none` for each submodule with a work branch. Its JSON
output and exit codes are in "The git workflow" of `docs/sync/vwf.md`.

`git:worktree:clean` works on this repository and on each submodule and sibling
member on the machine, from the main checkout, also when the shell is in a
linked worktree. In each repository it first runs `git fetch --prune origin`; if
the fetch fails, each item of that repository stays. A worktree is finished, and
goes with its branch, when a core branch on `origin` has each commit of its
branch, or a merged request holds them (without `origin`, the local core branch
counts); it has no uncommitted or untracked file; `origin` has each commit of
each submodule, and no submodule has a stash; it has no lock; no process has its
working folder in it (`lsof`); the quiet time of 24 hours is over (no commit,
merge or checkout in it or in a submodule); and each file of `[worktree].files`
is the same as in the main checkout. If a check cannot run, the worktree stays.
Immediately before a removal, the task runs the lock, status and process checks
again, and makes sure that the branch has the same tip. A local branch with no
worktree goes with the same proof and quiet time. The task never deletes a core
branch, a branch with the key `landBase` (only `git:land:finish` deletes it) or
a branch on `origin`. It only reports a folder below `.worktrees/` (or
`worktrees/`) that git does not list, and a worktree with no branch. The
default run removes with no question; `--dry-run` removes nothing. No hook and
no setup task runs it.

The `git:land:*` tasks are the safe write to a core branch. A change never goes
on a core branch as a direct commit: `git:land:open` runs `git:worktree:create`
with `--no-setup` and `--no-push` for a new local branch from the tip of
`--into` (`origin/<into>`, else `<into>` without a remote), locks the worktree
with the reason `git:land: <name>`, sets it up and puts back each file that the
setup changed. It sets `branch.<name>.landBase`. `git:land:close` commits each
change with the trailer `Git-Land: close`, rebases the branch on the tip
(not when `origin` already has the branch), and runs `git:merge:<into>` from
the worktree; after a landing or a request, the worktree goes, and after a
conflict or a failure, the worktree, the branch and the lock stay.
`git:land:abandon` removes a scratch branch and its worktree after the
submodule guards, and runs `git:worktree:delete` for another branch.
`git:land:finish` removes a worktree that is left, the branch on `origin` and
the local branch, after the proof that its request merged, and fast-forwards
`--into` in the main checkout when it is on it. A lock with another reason
stops them. Each prints one JSON object on stdout: see "The git workflow" of
`docs/sync/vwf.md`.

`git:tag` stops, and changes nothing, when the name starts with `-`, when the
tree is not clean, when the tag exists here or on `origin`, and with `--push`
when no branch of `origin` has `HEAD`. The `--push` check fetches `origin` with
`--prune` first, and examines only the branches of `origin`, not the branches of
another remote. A `release:<project>:<kind>` task of a `task` kind runs its
`preflight` tasks, then its `task` with its `args`. A task of a `tag` kind reads
the level of `releases.<project>` of `.config/bootstrap/releases.toml`, bumps
the version, makes one commit `ops: release <tag>` with the version file and the
cleared level, lands it as `landing` of its branch says, and calls `git:tag`.
Its work branch `release/<tag>` gets `--no-track`, as a new worktree branch
does. A kind with `from` promotes the last version of the other kind. A release
commit without its tag gets the tag on the next run. The full rules are in
[`docs/design/repo.md`](../../design/repo.md#the-release-tasks).

## Scripts

The sync runs these scripts from the clone, and never copies them.

| Script           | Kind   | Use                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |
| ---------------- | ------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `scripts/derive` | derive | It gives `branch_pair` (`core_branches` has `main` and `develop`), `has_main` and `has_develop` (`core_branches` has `main`, or `develop`) and `protected_branches` (each core branch whose `landing` is not `direct-commit`). It reads them with `bootstrap config get`. An engine before 4.0.0, with the old values file, gets them from the branches that exist, locally or on `origin`.                                                                                                                                                                                                                                                                                     |
| `scripts/check`  | check  | Each of these stops the sync with code 2: a branch of `core_branches` that does not exist, locally or on `origin`, and is not the unborn branch that HEAD names; with `main` and `develop`, `landing = "direct-commit"` on `main` but not on `develop`; `default_branch = "main"` with `main` and `develop`, and no `merge_from` or `merge_never` in `[branches.main]`; a `version` of `[release.<project>.<kind>]` that is not `tag`, a `.json` file or a `Cargo.toml`. So does an engine that cannot answer `bootstrap config get`. It reads the keys with `bootstrap config get`. The schema of the values examines the rest of the `[branches.*]` and `[release.*]` tables. |

The `no-commit-to-branch` hook gets one `--branch` pair for each branch of
`protected_branches`. Without a protected branch, the sync removes the hook.

## Contributions

| Tool         | Shared file                      | Items                                                                                                                                                                     |
| ------------ | -------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `pre-commit` | `.config/pre-commit-config.yaml` | The hook blocks `git-config` (calls `code:git-config --fix`), `no-commit-to-branch` of `pre-commit/pre-commit-hooks`, and `conventional-commits` in the commit-msg stage. |

The tools that add lines to `.gitignore`, in
`[[contributes_items.git.".gitignore".item]]`, say so in their own tool file,
for example `virajp-plugins`.

## Values

The keys of `[tools.git]` in `.config/bootstrap/tools.toml`:

| Key                              | Use                                                            |
| -------------------------------- | -------------------------------------------------------------- |
| `env`                            | The environments of the tool.                                  |
| `[tools.git.files.".gitignore"]` | The overrides of the shared lines (see "What the tool ships"). |

The tool reads these keys of `.config/bootstrap/repo.toml`:

| Key                               | Use                                                                                                                                                                                           |
| --------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `core_branches`                   | The core branches, in order. Each one must exist.                                                                                                                                             |
| `default_branch`                  | The base of each change. `main` with `develop` needs `merge_from` or `merge_never` in `[branches.main]`.                                                                                      |
| `[branches.<name>]` `landing`     | `pr`, `direct-merge` (the default) or `direct-commit`, which allows a direct commit. Under `pr` of the default branch, `git:worktree:create` pushes a new branch. See "Step 2" of `index.md`. |
| `[branches.<name>]` `merge_from`  | The only branches that merge into the branch.                                                                                                                                                 |
| `[branches.<name>]` `merge_never` | The branches that never merge into the branch.                                                                                                                                                |
| `[worktree]` `files`              | The files that `git:worktree:delete`, `git:worktree:clean`, `git:land:close` and `git:land:finish` compare with the main checkout before a removal.                                           |
| `[members.<name>]`                | The submodule and sibling members of `git:pull`, `git:worktree:update` and `git:worktree:clean`.                                                                                              |
| `[commits]` `scopes`              | The scopes of the commit convention. The default is the names of the `[members.*]` tables, sorted.                                                                                            |
| `[release.<project>.<kind>]`      | One release task for each table. The keys are in `bootstrap-config.md`.                                                                                                                       |

No questions. The rules of the keys are in
[`docs/design/bootstrap-config.md`](../../design/bootstrap-config.md).

## Files the repository supplies

None.

## Adapt to the repository

1. Select the branch model ("Step 2: Select the branch model" of
   [`index.md`](../index.md)).
2. Set `[commits].scopes` with `bootstrap config set repo.commits.scopes`
   ("Step 6: Write the other values and sync again").
3. Keep the ignore lines of the repository in `.gitignore`. For each shared
   line that the repository must not ignore, write a `"$mode" = "remove"`
   override.
4. If the repository has its own lines in `.gitattributes`, tell the user. The
   sync replaces the file, and it has no overrides.

## Migration

`bootstrap migrate` runs the tool step
`repo/tools/git/migrations/8.py`, which brings an older form of this tool
to version 8. It moves the scopes of an old commit config to `[commits] scopes`,
and the lines of `.config/repo-sync/gitignore` to `.gitignore`. It asks about a
merge of `origin/main` into `develop`, an own script that commits after
`setup:configs`, an own release task, a work branch that tracks a core branch,
and an own script that runs `git:worktree:create` for a branch of `origin`. When
`bootstrap migrate` exits 6, paste its prompt into an AI app. See
[The migration scripts](../../design/cli.md#the-migration-scripts).

- The format step 2 of `bootstrap migrate` moves the top-level `commit_scopes`
  and `[branch.*]` into `[tools.git]`. It moves the `add` lines of
  `[overrides.gitignore]` into `.gitignore`, and its `remove` lines into
  `[tools.git.files.".gitignore"]`.
- The format step 3 of `bootstrap migrate` moves `commit_scopes` to
  `[commits].scopes`
  and `[tools.git.branch.*]` to `[branches.*]` of `repo.toml`, with `landing`
  in place of `merge_model` and `direct_commit`. The merge tasks and the
  scripts need `bootstrap` 4.0.0 or newer.
- The spec no longer has the vwf lines. Add the
  `virajp-plugins` tool to keep them.
- `release_env` and `[deploy.<env>]` are not keys of `repo.toml`: the format
  step 4 deletes them.
- An own release task moves to a `[release.<project>.<kind>]` table.
- The type `local` of a release table is now `task`: the format step 4
  changes it.
