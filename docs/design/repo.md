# The repo side

This document describes the repo side of the sync: `bootstrap sync` and the
front-end `internal/repo` of the engine. The front-end writes the files of the
selected tools of `repo/tools/` into a consumer repository. This document holds
the rules that only a repository has: the entry tasks, members and submodules,
the template context, the branch model, the pre-commit config, `check` and its
gate.

See also: [cli.md](cli.md) for the command line, the shared
rules and the exit codes, [bootstrap-config.md](bootstrap-config.md) for the
keys of the values folder `.config/bootstrap/`, [packs.md](packs.md),
[tools.md](tools.md),
[mise.md](mise.md) and [fnox.md](fnox.md).

## The entry tasks

The `mise` tool of `repo/tools/` ships the entry of the sync, so each
repository has it. The tool also has the mise tool `github:virajp/bootstrap`
in `[install_env.dev]`.

| Task                     | Job                                                                             |
| ------------------------ | ------------------------------------------------------------------------------- |
| `setup:configs`          | Syncs and lands the sync in the repository, and in each selected member.        |
| `code:lint:60-bootstrap` | Hidden. The gate of the values. See [The gate](#the-gate-codelint60-bootstrap). |

`setup:configs` (`setup/configs/_default.py`) has
`github:virajp/bootstrap` in its one `# MISE tools={...}` line, so it runs
also before the first sync. With `BOOTSTRAP_BIN` set, it runs that file in place
of the `bootstrap` of mise.

Without `BOOTSTRAP_BIN`, the task upgrades the engine once, before the first
sync and after the clean check of step 1. It prints the header
`Upgrading the bootstrap engine ...` and runs
`mise upgrade --yes --inactive github:virajp/bootstrap`, also with
`--dry-run`, and one time for the root and its members. `--inactive` upgrades
the engine also where no mise config requests it, for example before the first
sync. The upgrade removes the old version, which can be on the PATH of the
task, so the task finds the engine again with `mise which bootstrap`. A failed
upgrade, for example offline, prints a warning, and the sync runs with the
installed engine: the [version check](cli.md#the-version-check) still stops a
sync that needs a newer one.

Its order is:

The sync always has the content of the current branch of each repository. It
never switches to another branch to get its content.

1. Without `--dry-run`, it stops with exit 1 when the root, or a selected
   member with `.config/bootstrap/`, has uncommitted or untracked files. It
   examines each repository before it changes one. `--no-git` keeps this
   check.
2. It prints the header `Syncing the shared files from bootstrap ...`. When
   the current branch is not a core branch (`helpers.core_branches()`, else
   the default branch), or the HEAD is detached, or with `--no-git`, it syncs
   in place: it prints `Syncing in place on <branch>: the changes stay
   uncommitted` and runs `bootstrap sync` on the current branch, with no
   fetch, no branch and no commit. Steps 3 and 4 then do not apply.
3. On a core branch, it fetches `origin` and stops when the current branch
   has diverged from `origin`. When the repository has the task
   `git:merge:<current branch>`, it stops if the branch `ops/bootstrap-sync`
   exists, locally or on `origin`. Else it creates `ops/bootstrap-sync` from
   the current branch, or from `origin/<current branch>` when origin is
   ahead, and runs `bootstrap sync` there, with `MISE_PROJECT_ROOT` set to
   the root. When the sync changed files, it commits them as
   `ops: sync bootstrap <commit>` and runs
   `mise run --cd <folder> git:merge:<current branch> ops/bootstrap-sync`:
   a merge and a push, or a pull request under `landing = "pr"`. Then it goes
   back to the current branch and deletes the local `ops/bootstrap-sync`:
   under `pr`, origin keeps the branch for the request, and else the current
   branch must have it. A sync with no change makes no commit and deletes the
   branch.
4. Without that task, for example at the first sync, it runs `bootstrap sync`
   on the current branch, fast-forwarded to `origin`, and commits the changes
   there.
5. With `--dry-run`, it only runs `bootstrap sync --dry-run`: no branch and no
   commit.
6. With a member flag, it reads the members with `helpers.members()`
   (`bootstrap config get repo.members`). For each selected member, it prints
   the header `Syncing <label> ...`. Then it does steps 2 to 5 in the folder of
   the member, with `MISE_PROJECT_ROOT` set to that folder, `BOOTSTRAP_HOME` set
   to
   the root and `BOOTSTRAP_MEMBER` set to the name of the member, so the sync
   of the member writes its `[home]`.
7. After the members, it looks for submodule members whose landing moved
   their checkout, so the root has a new pointer for them. It commits only
   those pointers as `ops: update the member pointers`, with the flow of steps
   2 to 4 in the root, and lands them. A root that syncs in place keeps the
   pointers uncommitted. A sibling member is outside the root, so it has no
   pointer.

A commit of the task runs the hooks of the repository. When a hook changes a
file, for example a formatter, git makes no commit: the task adds the files
and commits one more time, and stops only when that commit also fails. The
task keeps the output of the hooks, and shows it only after a commit that
fails, so a commit that passes is one status line.

The first failure stops the task, and the exit code of the engine is the exit
code of the task. `bootstrap sync` takes the clone, examines its version and
syncs: see [cli.md](cli.md#the-cache-and-the-clone).

| Flag                | Effect                                                                                                                                             |
| ------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------- |
| `--dry-run`         | Shows the changes. Writes nothing, and makes no branch and no commit.                                                                              |
| `--no-git`          | Syncs in place, also on a core branch and in each member: after the clean check, no fetch, no branch and no commit.                                |
| `--verbose`         | Sets `BOOTSTRAP_VERBOSE=1`. The task does not pass the flag to the engine.                                                                         |
| `--all`, `--<name>` | Also syncs each submodule and sibling member, or the named one. Only a repository with such a member that has a `[members.<name>]` table has them. |

A submodule or sibling member is a separate repository with its own
`.config/bootstrap/`. The task skips, with a warning, a member that is not on
the machine (`member <name>: <folder> is not on this machine`) and a member
without `.config/bootstrap/`, or with only the old form
(`member <name>: run bootstrap migrate there`), and goes on.

By default, the sync starts with one line:
`↻ bootstrap <short commit> · <n> tools · env <environments>`.

`bootstrap sync` makes its own private copy of the clone, because it writes
the generated mise config into the copy. On macOS, the copy is `cp -cR`, which
makes copy-on-write clones on APFS. When `cp -cR` fails, the sync empties the
copy and uses `cp -R`, as on Linux.

## The values folder and the selection

`bootstrap sync` reads the values folder `.config/bootstrap/` of the consumer:
`repo.toml` and `tools.toml`, with the overrides in `[overrides.tools.*]` of
`tools.toml`. The keys and their schema are in
[bootstrap-config.md](bootstrap-config.md).

- It adds the required members of the pack `base`. The name `base` is fixed in
  the engine. See [packs.md](packs.md). It writes an empty table for each
  required member that has none. See
  [cli.md](cli.md#the-tables-of-the-required-members).
- It adds the tool of each `[tools.<name>]` table, adds the `depends` of each
  tool and the tool of each mise `depends`, depth first, and copies each file of
  each tool. A dependency comes before the tool that needs it.
- The command `bootstrap sync` runs `migrate` first when it has a change to
  make (see [cli.md](cli.md#migrate-before-sync)), so the stops of an old form
  below show only when the front-end runs alone, for example under `check`.
- The values folder is necessary. A missing folder, `repo.toml` or
  `tools.toml` stops the sync with code 2 and "run bootstrap migrate". An
  unknown
  key stops it with code 2.
- It examines the `tools.toml` of each tool of the clone, selected or not. See
  [tools.md](tools.md). It opens the clone this way before it reads
  `environments`, because the environment names and the main environment are
  `env_names` and `main_env` of the catalog (see
  [tools.md](tools.md#the-mise-keys)).
- An old form of the values stops the sync with "run bootstrap migrate". See
  [bootstrap-config.md](bootstrap-config.md#old-forms).
- A task of the repository at the place of a test port (for example its own
  `.config/mise/tasks/test/_default`) stops the sync with code 2 and "run
  bootstrap migrate", before it writes a file. `migrate` moves it to a
  `50-local`
  part. See [cli.md](cli.md#migrate).
- A known old copy of a part of a selected tool at `<group>/50-local` (for
  example the old `test/golden` task of a stackgen pack) stops the sync with
  code 2 and "run bootstrap migrate". `migrate` removes such a copy, there and
  at
  the old path of the group, and does not move it. See
  [cli.md](cli.md#migrate).

## Members and submodules

A member is a git submodule, a folder below the root, or a sibling repository
next to it. The keys are in
[`[members.<name>]`](bootstrap-config.md#membersname). No bootstrap file reads
a vwf file for the members.

The git submodules of the root are the gitlinks of its index. Thus a submodule
that is not initialized, for example in a new git worktree, is also a
submodule. A nested submodule is found only when its parent is initialized.

Before it reads the members, the engine examines the git submodules of the
root. `check`, `sync` and each other command that reads the members stop with
code 2, and give one message for each problem, when one of these rules is
broken:

1. Each gitlink of the index has an entry in `.gitmodules`.
2. Each entry of `.gitmodules` has a path, and the index has a gitlink at that
   path.
3. Each entry of `.gitmodules` has a url, and its name is its path.
4. The url of an initialized submodule in `.git/config` is the url of
   `.gitmodules`. `git submodule sync` makes them the same. The engine does not
   compare a relative url (`./` or `../`) of `.gitmodules`, because
   `git submodule init` makes it absolute.

A submodule that is not initialized is valid. The engine does not examine the
nested submodules: each submodule has its own check.

- The member flags (`--all`, `--<name>`) of `setup` and `setup:configs` are
  only for the submodule and sibling members that have a `[members.<name>]`
  table. A folder member is part of the root tree. `code:format`, `code:lint`
  and `code:check` have no member flags: their `--all` means every file of the
  current repository, not the members. Each repository and each submodule runs
  its own, and a task runs in a member only through `mise run --cd`.
- A task that runs in a member uses its folder.
- A submodule or sibling member is a separate repository, with its own values
  folder and its own manifest. The sync never writes a file of a member, except
  the `[home]` of its own `repo.toml` when `setup:configs` of the home runs its
  sync. See [`[home]`](bootstrap-config.md#home).
- A sibling member whose folder is not there is left out, with an info line.
- The members are in the input of each script: `repo.members`. See
  [cli.md](cli.md#the-scripts-of-a-tool). The derive script of
  `mise` makes the aliases `setup-all` and `setup-<member>` for the submodule
  and sibling members that have a `[members.<name>]` table: it reads the
  tables with `bootstrap config get repo.members`.

### `root_only`

A `root_only` tool is not for a submodule member: a repository whose `[home]`
has `type = "submodule"`, or, without `[home].type`, a git submodule. In such a
member, `migrate`, `add pack` and the migration of an old form skip it, and the
sync stops when a `[tools.*]` entry names it. A sibling member is its own root,
so it keeps them. A `root_only` tool has no `projects` list, and `detect` gives
it no link to a project.

## The template context

The context of a template is the values: the keys of `repo.toml`, then the
`[tools.*]` and `[overrides.*]` tables of `tools.toml` without
`[overrides.tools.*]`, and `member`, the old name of `[members.*]`. These
values are merged over it. A key of the same name in the values does not
replace them. The reserved
names are in [bootstrap-config.md](bootstrap-config.md#reserved-names).

| Value             | Content                                                                                                                                                                                                                                                                                                                     |
| ----------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `.members`        | The list of member names: the git submodules (the key of the `[members.<name>]` table whose `folder` is the submodule path, else the `repo_name` of the `repo.toml` of the submodule, else the path with each `/` changed to `_`), then each other `[members.<name>]` key. A sibling whose folder is not there is left out. |
| `.member_folders` | A map from each name to its folder (`folder`, default the name).                                                                                                                                                                                                                                                            |
| `.member_types`   | A map from each name to `submodule`, `folder` or `sibling`.                                                                                                                                                                                                                                                                 |
| `.member_tables`  | The list of the members that have a `[members.<name>]` table. A git submodule without one is a member, but gets no flag of a task.                                                                                                                                                                                          |
| `.submodules`     | The list of the git submodules only: each gitlink of the index, then the nested submodules of each initialized one. It is empty in a repository without submodules.                                                                                                                                                         |
| `.tools`          | The list of the selected tools, with the required members of `base` and the dependencies added.                                                                                                                                                                                                                             |
| `.cli_dir`        | The absolute path of the `cli/` folder of the clone copy of the run.                                                                                                                                                                                                                                                        |
| `.config`, `.all` | The values of the tools. See [cli.md](cli.md#templates).                                                                                                                                                                                                                                                                    |

A name has only letters, digits, `-` and `_`, and two members never have the
same name. If not, the sync stops.

A task entry with `each` (see [tools.md](tools.md#the-tasks-table)) also gets
`.each`: one value for each `{name}` of its path, and `.each.value`, the table
of that file. For `each = "release.{project}.{kind}"`, `.each.project` is the
project, `.each.kind` the kind and `.each.value` the
`[release.<project>.<kind>]` table.

The sync examines `when` and `each` of an entry in this order:

1. The conditions of `when` without a `{name}`. When one is false, the entry
   gives no file.
2. `each`: one file for each table of `repo.toml` at its path.
3. The conditions with a `{name}`, for each file, with the names of its table.
   When one is false, that file is not written, and the stale rule removes a
   synced copy.

The conditions are in [tools.md](tools.md#the-when-conditions).

## The branch model and the merge tasks

The `git` tool holds the branch model. The engine has no branch rule and
names no branch: it examines only that each `[branches.<b>]`, the
`default_branch` and the `branch` of a release are core branches. The core
branches of a new `repo.toml` come from `core_branch_candidates` of `git`
(see [tools.md](tools.md#the-task-keys)).

- The derive script of `git` gives `branch_pair` (true when `core_branches` of
  `repo.toml` has both `main` and `develop`), `has_main` and `has_develop`
  (true when `core_branches` has `main`, or `develop`) and `protected_branches`
  (each core branch whose `landing` is not `direct-commit`). It reads
  `core_branches` and `[branches.*]` with `bootstrap config get`
  (`BOOTSTRAP_BIN`, else the `bootstrap` of mise). `repo.toml` has no
  overrides.
- The task `git:merge:<branch>` lands a branch on `<branch>`: the name is
  always the destination. `git` ships `git:merge:main` with
  `when = "git.has_main"` and `git:merge:develop` with
  `when = "git.has_develop"`. Thus the sync writes the merge task of each core
  branch, and the stale rule removes the others. The old names have no alias.
  No other task lands a branch on a core branch: `git:land:close` runs
  `git:merge:<branch>`. `git:worktree:update` merges the other way, the default
  branch into a work branch (see [The worktree tasks](#the-worktree-tasks)).
- The check script of `git` stops the sync when a branch of `core_branches`
  does not exist, locally or on `origin`, and is not the unborn branch that
  HEAD names. A detached HEAD names no branch. It also holds the two rules of
  `main` and `develop` (see below), and the form of each version file of
  `[release.<project>.<kind>]`: `tag`, a `.json` file or a `Cargo.toml`, not
  a file whose name is only `.json` (see
  [bootstrap-config.md](bootstrap-config.md)). It reads `core_branches`,
  `default_branch`, `[branches.*]` and `[release.*]` with
  `bootstrap config get`. Without an engine that answers
  `bootstrap config get`, for example one older than 4.0.0, it stops the sync
  with code 2.

| Branches             | Tasks                                                                                                                                                                                                           |
| -------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `main` and `develop` | Work starts on feature branches. `git:merge:develop [<branch>]` lands a branch on `develop`; the default is the current branch. `git:merge:main [<branch>]` lands a branch on `main`; the default is `develop`. |
| Only one of them     | `git:merge:<that branch> [<branch>]` lands any feature branch on that branch; the default is the current branch.                                                                                                |

- When `core_branches` has `main` and `develop`, a direct landing of
  `develop` on `main` is a fast-forward
  (`git merge --ff-only`), so `main` is always an ancestor of `develop`. Before
  the hook pass and before a branch changes, the task fetches `main` from
  `origin` and makes sure that `main` and `origin/main` are ancestors of
  `develop`. If not, it stops with exit 1, lists the commits that `develop`
  does not have, and gives the fix: merge `main` into `develop`, push
  `develop`, then land again. It never falls back to `--no-ff`. Each other
  direct landing uses `--no-ff`, so the merge commit records which commits
  of a branch landed. `pr` does not change: the forge merges.
- A hook pass over all files runs first as a safety net,
  with `SKIP=no-commit-to-branch`: that hook guards a commit, and the safety net
  makes none. Thus `git:merge:main` also runs from a protected `develop`.
- The merge tasks read `[branches.<destination>]` of the repository's own
  `.config/bootstrap/repo.toml` when they run, with `helpers.bootstrap_get`
  (`bootstrap config get`): the root and each member read their own
  values. A read failure stops the merge with code 1. Without an engine that
  answers, for example one older than 4.0.0, the merge stops with code 2.
- A merge task stops before it touches a branch when `MISE_ORIGINAL_CWD` is
  inside the tree of the git top level of `MISE_PROJECT_ROOT`, but has another
  git top level and another common git folder (`checks.foreign_repository`). A
  linked worktree and its main checkout share the common git folder, so a run
  from the shell of a worktree with `--cd` to its main checkout passes. In a
  submodule without that task, mise runs the root's task in
  the root folder, and the task would land a branch of the root.
  `MISE_ORIGINAL_CWD` is the folder of the shell, also with
  `mise run --cd <folder>` and `mise -C <folder>`, and no variable gives
  `<folder>`. Thus a run from a folder outside the tree passes, for example
  the merge of a member that `setup:configs --all` runs from the root, and the
  stop cannot find a `--cd` into a submodule without the task.
- `landing` selects `direct-merge` (local merge and push, the default),
  `direct-commit` (the same merge) or `pr` (push and open a pull request with
  `gh` or `glab`; when an open request from the source to the destination
  exists, the task pushes, prints its URL and exits 0). The schema allows no
  other value. The header names the
  landing: `Landing <source> on <destination> (<landing>) ...`. Without an
  `origin` remote, a direct landing merges locally and skips the pull and the
  push, and `pr` stops before the hook pass, with the fix
  `bootstrap config set 'repo.branches."<branch>".landing' direct-merge`. The
  `github` and `gitlab` tools install these CLIs.
- `merge_from` lists the only source branches, and `merge_never` the forbidden
  ones. A table with both stops the merge. Without both, the defaults are: into
  `main` with `develop`, only from `develop`; into another branch, never from
  `main`.

### The protected branches

`landing = "direct-commit"` in `[branches.main]` or `[branches.develop]` lets a
direct commit to that branch. The sync reads it through the scripts of `git`.
The merge tasks merge the same way for `direct-merge` and `direct-commit`.

The `no-commit-to-branch` hook of the `git` tool protects only the core branches
in `protected_branches`. The pre-commit spec gives the hook one
`"--branch", "<branch>"` pair for each of them, and removes the hook when no
branch is left, because without `--branch` the hook protects `main` and
`master`.

| `core_branches`      | `landing = "direct-commit"` in | Hook args                         |
| -------------------- | ------------------------------ | --------------------------------- |
| `main` only          | `[branches.main]`              | No hook                           |
| `develop` only       | `[branches.develop]`           | No hook                           |
| `main` and `develop` | `[branches.develop]` only      | `--branch main`                   |
| `main` and `develop` | Both tables                    | No hook                           |
| `main` and `develop` | `[branches.main]` only         | The command stops                 |
| `main` and `develop` | No table                       | `--branch main --branch develop`  |
| One branch           | No table                       | `--branch <branch>` of the branch |

The schema of `repo.toml` examines the tables before the sync writes a file,
and each command that reads the values stops with code 2 on these:

- A `[branches.<b>]` table for a branch that is not in `core_branches`.
- A `landing` that is not `pr`, `direct-merge` or `direct-commit`.

The check script of `git` stops the sync with code 2 on these:

- A branch of `core_branches` that does not exist, locally or on `origin`, and
  is not the unborn branch that HEAD names: create the branch, or remove it
  from `core_branches`.
- With `main` and `develop`, `landing = "direct-commit"` for `main` but not for
  `develop`. A repository with both branches never lets a direct commit to
  `main` and refuses it on `develop`.
- `default_branch = "main"` with `main` and `develop`, and no `merge_from` or
  `merge_never` in `[branches.main]`: only `develop` merges into `main`, so a
  branch from `main` cannot land.
- A version file of `[release.<project>.<kind>]` that is not a `.json` file
  or a `Cargo.toml`.

### The task `git:pull`

The `git` tool ships `git:pull`. It fetches `origin` (with `--prune` and
`--tags`) in the repository and in each submodule and sibling member of
`helpers.members()` that is on the machine. Then, for each branch of the set,
it creates a local branch that tracks `origin/<branch>` when none exists, and
fast-forwards the local branch when origin is ahead. A branch that a worktree
has checked out moves with `git merge --ff-only` in that worktree, so its files
move too; each other branch moves with `git update-ref`. A local branch that is
ahead of origin, or that has diverged, stays as it is: a diverged branch gets a
warning. The task never merges, rebases or deletes a branch.

The set is `core_branches` and the default branch of the repository, or
`main` and `develop` in a member without `.config/bootstrap/`. With `--all`,
it is each branch of origin. A failure of a fetch or a fast-forward gives exit
1 after the task has done each other repository.

Before it creates a local branch, the task runs `git check-ref-format --branch
<branch>`. A name that git refuses, for example a name that starts with `-`,
gets the warning `<branch>: skipped, not a valid branch name`, and the run goes
on with the next branch; the skip does not change the exit code. The create is
`git branch --quiet --track -- <branch> origin/<branch>`. The fetch has no
`--quiet`. The task captures the stderr of the fetch, of the create and of `git
update-ref`: under the `FAILED` line of such a call, it prints that stderr, each
line indented by two spaces. The `git merge --ff-only` of a branch that a
worktree has checked out is not captured: the message of git comes before its
`FAILED` line, with no indent. When the stderr of the fetch contains `would
clobber existing tag`, the task also prints, once, that a tag on origin differs
from the local tag of the same name, and then, for each rejected tag in the
order of the git lines, the fixes `git fetch origin --force tag <name>` and `git
tag -d <name>`. `<name>` is the text after the last `->` of the git line, quoted
with `shlex.quote`, or `<name>` when the task cannot read it.

### The worktree tasks

The `git` tool ships `git:worktree:create`, `git:worktree:delete`,
`git:worktree:update` and `git:worktree:clean`, and the `mise` tool ships
`git:worktree:setup` and `git:worktree:list`. They use raw git, not worktrunk.
`create` and `delete` read `core_branches` with `helpers.bootstrap_get`, as the
merge tasks do. The library `_scripts/worktree_checks.py` of `git` holds the
checks before a removal.

- `git:worktree:create <branch> [--from <base> | --current] [--no-setup]
  [--trust] [--no-push]` adds the worktree in `.worktrees/<branch>` of the main
  checkout. It uses `worktrees/` only when `.worktrees/` is absent and
  `worktrees/` exists. A local branch is checked out. A branch only on `origin`
  becomes a local branch that tracks it. Any other branch is new, cut from
  `--from`, from the current branch with `--current`, else from the default
  branch (`helpers.default_branch()`, see
  [`default_branch`](bootstrap-config.md#default_branch)): the local branch when
  it exists, else `origin/<branch>`. Each new branch gets `--no-track`, so it
  does not track its base: `git:merge:<b>` reads the upstream of the branch to
  find unpushed commits, and a branch that tracks `origin/<b>` shows each new
  commit as unpushed. Under the `landing` `pr` of the default branch, and with
  `origin`, a new branch goes to `origin` with an upstream directly after the
  add (`git push -u origin refs/heads/<b>:refs/heads/<b>`); under
  `direct-merge` and `direct-commit`, without `origin`, or with `--no-push`, it
  stays local with no upstream. A failed push keeps the worktree, prints a
  warning with the push command, and does not change the exit code. A branch
  that exists gets no push. Then it runs `mise trust` and `git:worktree:setup`
  in the new worktree. `--no-setup` skips only the setup.
- In the paranoid mode of mise, `mise trust` trusts one config file, and each
  other config file and each task file needs its own trust. When
  `mise settings get paranoid` prints `true` and `mise tasks ls` fails in the
  worktree, `create` runs `mise trust <file>` for each tracked mise file of the
  worktree. `mise tasks ls` passes when `trusted_config_paths` holds the path,
  so the task then trusts no more files. It does not use `mise trust --all`,
  which also trusts the parent folders and does not trust the task files. The
  trust belongs to the content of a file: after a commit or a merge changes a
  mise file, that file needs a new `mise trust <file>`.
- For a branch only on `origin`, another person can push the mise config and the
  setup task, so the trust and the setup run only with consent. With `--trust`,
  the task warns that the config comes from `origin/<branch>`, and goes on with
  no question. Without `--trust`, when stdin and stdout are both a terminal, it
  prints the same warning and asks `Trust the mise config of origin/<branch> and
  run git:worktree:setup? [y/N]`; `y` or `yes` (any case) is consent, and each
  other answer, an empty answer or EOF is a no. The task has `# MISE
  interactive=true`, so mise gives it the terminal with or without the `raw`
  setting. With no terminal, or after a no, the task creates the worktree, runs
  neither step, prints the skip lines with the commands `mise -C <worktree>
  trust` and `mise run --cd <worktree> git:worktree:setup` (the path quoted with
  `shlex.quote`), and exits 0. The skip lines tell the person to review the
  branch before a mise command in the worktree: mise already trusts the config
  paths that the main checkout trusts, so the skip leaves untrusted only a
  config file that exists on that branch alone. In the paranoid mode, the first
  command is `git -C <worktree> ls-files … | xargs … mise -C <worktree> trust`,
  which trusts each mise file. With `--no-setup`, the question
  asks only about the trust, and the skip lines print only the trust command. A
  new branch and a local branch get the trust and the setup with no question.
- `create` stops with code 2 for a core branch, for `--from` and `--current`
  together, and for `--from` or `--current` with a branch that exists. It stops
  with code 1 when the path exists, or when git refuses
  the add, for example for a branch that another worktree has checked out.
  When the trust or the setup fails, the worktree stays: the task prints the
  command that runs the setup again and the `delete` command, and exits 1.
- `git:worktree:delete <branch>` finds the worktree of the branch in
  `git worktree list`, at any path. Before the removal, it refuses with code 1
  a locked worktree, a submodule commit (of HEAD or of a local branch, also in
  a nested submodule) that no ref of `origin` has and that no merged request
  of the submodule branch holds, a submodule stash, a submodule with no
  `origin`, and a copy of a `[worktree].files` file that differs from the main
  checkout or that the main checkout does not have. It does no fetch, and has
  no quiet time and no process check, because the caller names the worktree.
  When the folder is gone, it removes the entry, but refuses when a git folder
  below `modules/` of that entry exists. git refuses a worktree with changes
  (code 1). git refuses a worktree with a submodule without `--force`: for a
  worktree with a `.gitmodules`, the task runs
  `git status --porcelain --ignore-submodules=none` in it first, exits 1 with
  each change, else runs `git worktree remove --force`. The proof comes before
  the removal: the task deletes the branch with `git branch -D` only when a
  core branch has each of its commits (for each core branch, `origin/<core>`,
  then the local ref), or when a merged request holds its tip: the request is
  merged, its base is a core branch, and its head commit is in the local clone
  and equals the tip or has the tip as an ancestor (`gh`, else `glab`; no forge
  command line tool or a failed call is no proof). With no proof, the branch
  stays, and the task prints the `-D` command and exits 1.
- `delete` stops with code 2 for a core branch, when it runs inside the
  worktree that it would remove, and when mise found the task of the root
  repository from a submodule (`checks.foreign_repository`). It stops with
  code 1 when no worktree has the branch.
- `git:worktree:update [--no-setup]` merges the default branch into the work
  branch, in each landing mode, and never rebases, so each commit id stays and
  a normal push is enough. The scope, in this order: each submodule with a
  work branch (a branch that is not a core branch of the submodule), the
  deepest first, then the worktree, then each sibling worktree with the same
  branch name, with its own submodules first. The merged ref of a repository is
  `origin/<default branch>` by its own values, else the local default branch
  without `origin`. Before it changes something, each repository has no
  uncommitted or untracked file (the changed pointer of a submodule with a
  work branch does not count), no merge in progress, no lock with a reason
  that starts with `git:land: `, a fetch that passes, and no commit on the
  origin branch that the local branch lacks; a submodule with no work branch
  has no commit that `origin` lacks; a repository with `origin` but no
  `origin/<default branch>` fails. If one check fails, no repository moves. A
  conflict aborts the merge of that repository and names the files; the
  repositories that hold it do not move, and the others still move. After the
  merge, each submodule with no work branch moves level by level to the
  recorded commit; a submodule with a work branch never moves. The task
  commits no submodule pointer. Under `pr`, it pushes a branch with an
  upstream; when the branch is gone from `origin`, it does not push, and a
  warning says so. Then `git:worktree:setup` runs in each moved worktree with
  `submodule.<name>.update=none` for each submodule with a work branch; the
  files that the setup changes stay, and the warning names them. One JSON
  object when stdout is not a terminal (see "The git workflow" of
  `docs/sync/vwf.md`).
- `git:worktree:clean [--dry-run]` removes the finished worktrees and local
  branches of the repository and of each submodule and sibling member on the
  machine, from the main checkout. It first runs `git fetch --prune origin` in
  each repository; a failed fetch keeps each item of that repository. A
  worktree is finished when a core branch on `origin` has each of its commits,
  or a merged request holds them (without `origin`, the local core branch
  counts); it has no uncommitted or untracked file; `origin` has each commit of
  each submodule (after a fetch in the submodules), and no submodule has a
  stash; it has no lock; no process has its working folder in it (`lsof`,
  found with `shutil.which`); the quiet time of 24 hours is over (no commit,
  merge or checkout in it or in a submodule); and each copy of
  `[worktree].files` is the same as in the main checkout. A check that cannot
  run keeps the worktree. Immediately before a removal, it runs the lock,
  status and process checks again and compares the tip. A local branch with
  no worktree goes with the same proof and quiet time. It never deletes a core
  branch, a branch with `landBase` or a branch on `origin`. It only reports a
  folder below `.worktrees/` that git does not list and a worktree with no
  branch, and keeps a worktree whose folder is gone, with a reason that names
  `git worktree prune`. JSON Lines when stdout is not a terminal; exit 0 also
  when items stay, and 1 when a fetch or a removal failed, or when values
  cannot be read.

### The `git:land` tasks

The `git` tool ships `git:land:open`, `git:land:close`, `git:land:abandon` and
`git:land:finish`, with the library `_scripts/land.py`: the safe write to a
core branch. A change never goes on a core branch as a direct commit. Each
task takes the branch name, prints one JSON object on stdout and all other
text on stderr, and exits 0, 1 or 2 (see "The git workflow" of
`docs/sync/vwf.md`).

- `open <name> --into <branch>` runs `git:worktree:create` with `--from
  origin/<into>` (or `<into>` without `origin`), `--no-setup` and `--no-push`,
  locks the worktree with the reason `git:land: <name>`, runs
  `git:worktree:setup` and puts back each file that the setup changed. It sets
  `branch.<name>.landBase` to the base commit, and `branch.<name>.landSetup` to
  the warning of a failed setup. A failure is exit 2, after it removes the
  worktree and the branch that it made.
- `close <name> --into <branch> --message <text>` commits each change with the
  trailer `Git-Land: close`, rebases the branch on the tip of `<into>` (not
  when `origin` already has the branch), and runs `git:merge:<into>` from the
  worktree. After a landing or a request, it removes the lock and the
  worktree, and after a landing the scratch branch too; a worktree that must
  stay gives a `warning`. After a conflict or a failure, the worktree, the
  branch and the lock stay.
- `abandon <name>` removes a scratch branch and its worktree with `--force`,
  after the submodule guards. Another branch goes through
  `git:worktree:delete`. A refused abandon sets the lock again.
- `finish <name> --into <branch>` deletes the branch after the proof of
  `git:worktree:delete` (a local core branch counts only without `origin`), and
  removes a worktree that is left. It deletes the branch on `origin`, but keeps
  it with a warning after a failed fetch or when `origin/<name>` has a commit
  that the local branch lacks, and fast-forwards `<into>` in the main checkout
  when it is on it.
- Only a branch with `landBase` and the trailer is a scratch branch, and only a
  scratch branch gets `git worktree remove --force` and `git branch -D`. A lock
  with a reason that does not start with `git:land: ` stops `close`, `abandon`
  and `finish`.

### The release tasks

The `git` tool ships `git:tag`, the library `_scripts/release.py`, and one
task `release:<project>:<kind>` for each `[release.<project>.<kind>]` table of
`repo.toml` (see
[bootstrap-config.md](bootstrap-config.md#releaseprojectkind)). The tables
are in the repository that owns the project. A base repository runs the
release of a member with `mise --cd <member> run release:<project>:<kind>`.

`git:tag <name> [--message <text>] [--push]` tags `HEAD` with an annotated,
signed tag (`git tag --sign`). The default message is the name. It stops with
code 1, and changes nothing, when the name starts with `-` (git reads it as an
option), when the tree has uncommitted or untracked files, when the tag exists
here or on `origin`, and with `--push` when no branch of `origin` contains
`HEAD`. That check runs `git fetch --quiet --prune origin`, then `git
for-each-ref --contains HEAD` on `refs/remotes/origin/`, so a branch of another
remote and a stale branch of `origin` do not count. With `--push`, it pushes
only the tag. It does not examine the branch.

A task of a `task` kind runs the tasks of `preflight`, then
`mise run <task> <args…>`. It reads no level, and makes no commit and no tag.
With `--dry-run`, it prints each command and runs nothing. It never passes
`--dry-run` to the task. It stops with code 2 when `task` does not exist.

A task of a `tag` kind runs on its `branch`, with a clean tree, else it stops
with code 1. It takes the first step that applies:

1. **Resume.** The newest commit `ops: release <tag>` of its `tag` on
   `branch` has no tag: the task tags the first commit of the first-parent
   line of `branch` that contains it. That is the merge commit, or the release
   commit itself after a direct commit. It does not bump.
2. **Promotion.** The table has `from`: the task finds the last tag of the
   `from` kind, makes sure that `branch` contains its commit, and tags `HEAD`
   with the same version and its own `tag`. It reads no level and makes no
   commit.
3. **Release.** The task reads the level of `releases.<project>`. With `NONE`,
   it prints one line and exits 0. Else it runs the tasks of `preflight`,
   bumps the version of `version`, and makes one commit `ops: release <tag>`
   with the version file and the cleared level (`bootstrap config unset`). A
   `Cargo.toml` also updates its package in `Cargo.lock`. The commit lands as
   `[branches.<branch>].landing` says:
   - `direct-merge`: the commit is on the local branch `release/<tag>`,
     `git:merge:<branch>` lands it, and the task deletes the branch and tags
     the merge commit. The task cuts the branch with `--no-track`, so it does
     not track `branch`: `git:merge:<branch>` reads the upstream to find
     unpushed commits.
   - `direct-commit`: the commit is on `branch`, and the task tags it. With
     `--push`, it pushes `branch` first.
   - `pr`: `git:merge:<branch>` opens the request and the task stops. A run
     after the merge tags it (step 1).

Each `tag` task takes `--push`, which goes to `git:tag`, and `--dry-run`,
which prints the level, the versions and the tag and changes nothing. Without
`--push`, the task prints the push command. With `--push` and `workflow`, it
watches the run of the workflow with `gh run watch`.

## The pre-commit config

`.config/pre-commit-config.yaml` is a shared file of the `pre-commit` tool. Its
spec is `repo/tools/pre-commit/files/.config/pre-commit-config.yaml.merge.toml`.
See [cli.md](cli.md#shared-files).

- The hook repositories come from `[[defaults.repos]]` of `pre-commit` and from
  `[[contributes.pre-commit.repos]]` of each selected tool. Each repository has
  an `id`, and the spec writes it as one block, found by `repo` and `hooks.id`.
- The `rev` of a found block stays (`ignore = ["rev"]`). `setup:precommit` runs
  `pre-commit autoupdate`, so each `rev` becomes the newest tag. The sync never
  calls `pre-commit`.
- The top-level `exclude` comes from `.config.exclude`, the list of the values
  of the tool: `[defaults]`, then `[contributes.pre-commit]` of each selected
  tool, then `[tools.pre-commit]` of `tools.toml`. pre-commit reads one
  regular expression, so the spec joins the items with `|`.
- The own hooks of a repository are blocks that the user writes directly in
  the file. The sync never touches them.
- An override removes or skips a bootstrap block by its `id`, for example
  `[tools.pre-commit.files.".config/pre-commit-config.yaml".repos]` with
  `"conventional-commits" = { "$mode" = "remove" }`.

## Contributed items

A tool can add items to a merge-mode file of another tool, the owner, with
`[[contributes_items.<owner>."<target>".item]]` in its `tools.toml`. The owner
stays the one owner of the file. For example, `virajp-plugins` adds the vwf
lines to `.gitignore` of `git`. The rules of the key are in
[tools.md](tools.md#the-defaults-questions-and-contributes-tables).

- The sync adds the contributed items of the selected tools after the items of
  the spec of the owner, in the order of the names of the contributing tools,
  each tool's items in the order of its file. An item whose identity is
  already there is not added again.
- The override table of the owner's file applies to the contributed items too,
  for example `[tools.git.files.".gitignore"]` with
  `"docs/scratchpad/" = { "$mode" = "remove" }`. An override of an item that a
  tool of the catalog contributes is known, also when that tool is not
  selected: it is not an unused override.
- A contribution to an owner that is not selected adds nothing.

## fnox profiles

A repository does not use the fnox `default` profile, which is only for the
user-level fnox settings. The check script of the `fnox` tool examines
`.config/fnox.toml` when `fnox` is selected. It stops the sync on a top-level
`[secrets]` table (the `default` profile, also when empty), a
`[profiles.default]` table, or no `[profiles.<name>]` table. A repository with
one profile uses its `repo_name`. Each `fnox` call passes `-P <name>`. The rest
of the design is in [fnox.md](fnox.md).

## The keys of `zz-repo`

The check script of the `mise` tool examines the `[tools]`, `[env]` and
`[settings]` keys of each `.config/mise/conf.d/zz-repo/mise.<env>.toml`. It
stops the sync with code 2 on a key that bootstrap ships for `<env>` and that
the repository can set in `.config/bootstrap/`, and names the override or the
`bootstrap add tool` that replaces it. The rule is in
[mise.md](mise.md#the-rule-of-zz-repo).

## `requires_found`

The `[files]` and `[tasks]` key `requires_found` and the same key of a
`[install]` or an `[install_env.<env>]` entry hold a list of file names.
The list is met when the sync finds any one of the names at the root or down to
4 folders below it, in a file that git tracks or does not ignore. The sync does
not look in git submodules, because a submodule has its own sync. A name has no
`/`. A target with `requires` and `requires_found` needs each `requires` path
and one name of `requires_found`. The line of a skipped target names the first
missing `requires` path, else each name of `requires_found`: `(no a)`,
`(no a or b)`, `(no a, b or c)`.

## `bootstrap check`

`bootstrap check` examines the values folder. It writes no file and does not set
`bootstrap_commit`. It runs each check and prints each message, so each error
shows at once.

1. The local rules: the old forms (also a task of the repository at the place
   of a test port), the schema of `repo.toml`, `tools.toml` and
   `releases.toml` (an unknown key is code 2), `environments`, `env` (with the
   environment names of the catalog when `BOOTSTRAP_CLONE` is a clone, also of
   a catalog that opens with a problem when one tool declares both `env_names`
   and `main_env`; else only that `environments` is a list of strings and that
   each `env` names one of them), the
   structure of `[overrides]`, the members, the
   own packs (see [packs.md](packs.md#the-own-packs-of-a-repository)) and the
   folder of each `[projects.<name>]`. A task without a part name in the folder
   of a group
   is a warning. When `BOOTSTRAP_CLONE` is a clone, the groups and the part
   rule are the `dispatches` and the `part_pattern` of the catalog (see
   [tools.md](tools.md#the-task-keys)). This warning needs the catalog: with
   no clone, `check` skips it.
2. With a clone, the rules of the clone: the selection, the packs that each
   project records (see
   [bootstrap-config.md](bootstrap-config.md#the-packs-of-a-project)), the
   values of the tools
   (with the derive scripts), the questions without an answer, the check
   script of each selected tool, and the `projects` list of each tool: its
   detect script runs one time, in the root, and a link that no longer matches
   and a reported project folder that no project of the list covers are
   warnings. See
   [cli.md](cli.md#the-json-contract) ("The stages of `check`").

The command takes a clone as each command does, so it examines both parts. The
front-end skips part 2 when it has no clone, with the line `no clone of
bootstrap - the check scripts of the tools and the NN- check of the task
groups were skipped`.

### The gate `code:lint:60-bootstrap`

The gate runs `bootstrap check`. The `lint` hook runs `code:lint`, which runs
the gate with the staged files, so the tool adds no hook. The gate is hidden,
and it ignores `--fix`.

It prints nothing and exits 0 in these cases:

- Without `bootstrap` (`mise x -- which bootstrap`), and without
  `BOOTSTRAP_BIN`.
- The list of `gate_files` is empty. Its `# FILES` header has
  `include=".config/bootstrap/*.toml"` and
  `exclude=".config/bootstrap/config-files.toml"`, so the gate runs when the
  given files, the uncommitted files or, with `--all`, the files of the
  repository have a values file. The rendered `config-files.toml` does not
  count.
- The cache has no clone with `cli/VERSION`.
- The raw `origin` of `<cache>/repo` is not one of five literal forms of the
  default URL. Thus the gate never uses code of another repository at commit
  time.

Else it runs `bootstrap check` with `BOOTSTRAP_CLONE` set to the cache clone.
Thus the gate takes no lock and never fetches. A binary that is older than
`VERSION` of the cache clone stops the gate with code 2.

## The manifest

The manifest is `.config/bootstrap/repo-generated.tsv`, in the values folder
(`$BOOTSTRAP_VALUES/repo-generated.tsv`). It is committed, and each git
submodule has its own. The plan of a migration copies the old
`.config/repo-generated.tsv` into its temporary values folder, so a dry run of
`migrate` lists the same removals as `migrate`. Its shape and the stale rule are
in
[cli.md](cli.md#the-manifest-and-the-stale-rule).

After a clean run, the order is the stale rule, the write of the manifest, then
`bootstrap_commit`. A run with a failure runs no stale rule and writes no
manifest. A manifest that the sync cannot read fails the run: it logs
`FAILED: .config/bootstrap/repo-generated.tsv`, and it skips the stale rule, the
write of
the manifest and `bootstrap_commit`.

Handled paths are the files of the selected tools and their dependencies, also
through a mise `depends`, that this run wrote or kept (owned, seed or shared).
A seed or a shared file of such a tool that the run left in place counts as
kept, also one that `requires` or its environment skips. An owned file that
`requires`, its environment or a false `when` skips is not handled. A folder
member without its own `.git` is part of the root tree.

### What the sync deletes

The sync never deletes a file, except these:

- A synced file at a path where the sync needs a folder.
- The stale rule: a file with the bootstrap header that the manifest lists and
  this run does not handle, for example a merge task of the other branch model.
- An item that bootstrap added to a shared file, when no spec and no
  contributed item of a selected tool has it now.

The stale rule skips a seed and a shared file of a tool of this run. At a folder
path, the sync refuses to remove such a path and fails that file.
The migration steps delete the old copies of a consumer: see
[cli.md](cli.md#the-migration-scripts).

## The Claude plugins

### The LSP plugin

`setup:ai` of the `claude` tool writes the language servers of the repository
into the Claude Code plugin `bootstrap-lsp`, the file
`.claude/skills/bootstrap-lsp/.claude-plugin/plugin.json`. Claude Code loads it
as `bootstrap-lsp@skills-dir`, with no install step. The `lspServers` of the
file are the `data.servers` of `bootstrap lsp --json` (see
[cli.md](cli.md#lsp)). The sync does not write the file, and the manifest has no
row for it. Git tracks it: the user commits a changed file after `setup:ai`.

The step runs in each run of `setup:ai`, after its header and before the search
for `claude`, so it also runs when `claude` is not on PATH:

- With a server, `setup:ai` writes the file only when its content differs. It
  owns the whole file, and replaces each other content. It writes a new
  temporary file in the folder of the plugin and moves it to the path, so a
  failed write keeps the old file. A link at the path becomes a real file.
- With no server, it deletes the file, then `.claude-plugin/` and
  `bootstrap-lsp/` when they are empty. Without a file, it prints no line.
- With no `bootstrap` (no `BOOTSTRAP_BIN`, and mise does not find it), for
  example in CI, it prints one warning and skips the plugin. The old file stays,
  and the skip is not a failure.
- When `bootstrap lsp` fails, its answer has no object `data.servers`, or the
  write or the deletion fails, it prints the error. The other steps of
  `setup:ai` run, and the task exits 1 at its end. When `bootstrap lsp` or the
  write fails, the old file stays. A later stop with its own code, for example
  code 2 of a failed config read, keeps that code.

In a git submodule, `setup:ai` does nothing, so a submodule gets no plugin. The
removal script of the `claude` tool deletes the file: see
[the `claude` tool](../sync/tools/claude-tool.md#scripts).

### The listed plugins

The sync does not read `[tools.claude.plugins.user]`,
`[tools.claude.plugins.project]` and `tools.claude.plugins.installed` of
`tools.toml`. `setup:ai` of the `claude` tool reads them with
`bootstrap config get` when it runs, as the merge tasks read `[branches.*]`, so
it gets the entries that other selected tools contribute in
`[contributes.claude]` too, for example `vwf@virajp-plugins` of
`virajp-plugins`. A failed read, for example with no catalog (code 2), stops
it. The three are `[defaults]` of the tool, empty by default. Each key of a
plugin table is `"<plugin>@<marketplace>" = "<source>"`. `setup:ai` names no
listed plugin.

Without `claude` on PATH, `setup:ai` skips these steps. Else it reads the
installed plugins once, then:

1. It drops from the record `plugins.installed` each plugin that is no longer
   installed at project scope.
2. It adds a missing marketplace from the source, installs each listed plugin
   that is missing at its scope, and records each listed project plugin that is
   installed, only after its install succeeds.
3. It uninstalls each recorded plugin that left `[tools.claude.plugins.project]`
   with `claude plugin uninstall --scope project --prune -y`. A failed
   uninstall keeps it in the record. It never uninstalls a plugin at user
   scope, or a plugin that is not in the record.
4. With `--upgrade` only, it updates the marketplaces and each listed plugin
   that is installed.
5. It writes the record with `bootstrap config set` when it changed. A failed
   write is a failed step (exit 1).

A plain run with nothing to change changes nothing.
