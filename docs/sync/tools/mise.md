# The `mise` tool

The shared mise config, the task library, the `setup`, `code` and `test`
orchestrators, and the entry of the sync: `setup:configs` and the gate
`code:lint:60-bootstrap`. The `base` pack adds it with `required = true`, so
`bootstrap remove tool <tool…>` refuses it.

| Property     | Value                                         |
| ------------ | --------------------------------------------- |
| Root only    | No                                            |
| Depends      | None                                          |
| Parent       | None                                          |
| Default envs | dev, ci                                       |
| Seeds        | `.config/mise/conf.d/zz-repo/mise.<env>.toml` |

## When the tool is relevant

Always. The `base` pack adds this tool. Do not select it in the values file.
A `[tools.mise]` table gives values.

## What the tool ships

| Path in the repository                          | Kind      | Use                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               |
| ----------------------------------------------- | --------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `.config/bootstrap/config-files.toml`           | Template  | The file lists of the `code:format`, `code:lint` and `code:check` gates, global and for each group, from the key `code_files`. `gate_files` reads it.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |
| `.config/mise.toml`                             | Template  | The shared `[settings]`, and the `[env]` values `MEMBERS` and `REPO_NAME` from `.config/bootstrap/repo.toml`.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
| `.config/mise/conf.d/mise/mise.<env>.toml`      | Generated | The mise config of this tool, one file for each environment.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
| `.config/mise/conf.d/zz-repo/mise.<env>.toml`   | Seed      | The mise config and the `[env]` values of the repository that no tool ships, one file for `dev` and one for `ci`. The folder name sorts last. The check script refuses a key that bootstrap ships (see "Scripts").                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |
| `.config/mise/tasks/_scripts/helpers.py`        | Library   | The print functions, `members`, `own_tasks` (the `NN-<name>` tasks of a group), `has_own_task`, `gate_files` (the file list of a gate), `usage_files`, `tool`, `has_tool`, `gate_tool`, `bootstrap_get`, the reader of `.config/bootstrap/`, `tool_projects` (the declared projects of a tool), `tracked_folders` (the folders of a list that hold a file of the git file list), `glob_members` (the members of a workspace from its globs), `project_folders` (the run folders of a language task), `project_of` (the run folder of a file), `run_tool` (a tool call with the error line and the exit code), `build_root` (the Gradle build root of a folder) and `in_flutter_project`. A task and a workspace reader import it. |
| `.config/mise/tasks/_scripts/gate_files.py`     | Library   | The Python code of `gate_files`.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| `.config/mise/tasks/_scripts/checks.py`         | Library   | The git predicates of the merge tasks.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| `.config/mise/tasks/_scripts/placeholder.py`    | Library   | The prompt of a task that no stack fills yet.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
| `.config/mise/tasks/_scripts/worktrees_page.py` | Library   | The HTML page of `git:worktree:list`.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |
| `.config/mise/tasks/setup/_default.py`          | Template  | The task `setup`.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| `.config/mise/tasks/setup/configs/_default.py`  | Template  | The task `setup:configs`.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         |
| `.config/mise/tasks/setup/mise.py`              | Synced    | The task `setup:mise`.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| `.config/mise/tasks/setup/deps/_default.py`     | Synced    | The task `setup:deps`: it runs each `setup:deps` part with its arguments, for example `--upgrade`.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |
| `.config/mise/tasks/setup/secrets/_default.py`  | Synced    | The task `setup:secrets`: it runs each `setup:secrets` part with its arguments.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   |
| `.config/mise/tasks/git/worktree/setup.py`      | Template  | The task `git:worktree:setup`.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    |
| `.config/mise/tasks/code/_default.py`           | Synced    | The task `code`.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| `.config/mise/tasks/code/check/_default.py`     | Template  | The task `code:check`.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| `.config/mise/tasks/code/format/_default.py`    | Template  | The task `code:format`.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           |
| `.config/mise/tasks/code/lint/_default.py`      | Template  | The task `code:lint`.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |
| `.config/mise/tasks/code/lint/60-bootstrap.py`  | Synced    | The gate `code:lint:60-bootstrap`.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |
| `.config/mise/tasks/code/lsp/check.py`          | Synced    | The task `code:lsp:check`.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| `.config/mise/tasks/code/sec/_default.py`       | Synced    | The task `code:sec`.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              |
| `.config/mise/tasks/git/worktree/list.py`       | Synced    | The task `git:worktree:list`.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
| `.config/mise/tasks/test/_default.py`           | Synced    | The task `test`.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| `.config/mise/tasks/test/e2e/_default.py`       | Synced    | The task `test:e2e`.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              |
| `.config/mise/tasks/test/golden/_default.py`    | Synced    | The task `test:golden`.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           |

Each task file is a Python uv script with the `.py` extension; mise removes
`.py` from the task name. The `mise` tool ships each orchestrator
`_default.py`. The tool of a task group ships its leaf tasks. A leaf task that
an orchestrator runs with `own_tasks` must have a number prefix, for example
`code:lint:70-ruff`. The prefix gives the run order. `own_tasks` takes only an
executable file named `NN-<name>`, and skips each other file, `_default`,
`_default.py` and each folder. As mise does, it takes a Python part
`NN-<name>.py` as the task `NN-<name>` when no `NN-<name>` exists.
`has_own_task` reads `<file>` when it exists, else `<file>.py`.
`bootstrap check` warns
about a file without the prefix in the folder of an orchestrator. A helper
file in a group folder, which only another task runs, starts with `_`, for
example `code/lint/_helper.py`: it gets no warning. A `# MISE depends` line
does not stop the warning.

The `tools.toml` of the tool declares the task keys that the engine reads
(see [`docs/design/tools.md`](../../design/tools.md#the-task-keys)):

- `tasks_root = ".config/mise/tasks"`: the folder of the task files.
- `part_pattern = "^[0-9][0-9]-."`: the rule of a part, the rule of
  `own_tasks`.
- `dispatches` on each orchestrator entry: `code/check`, `code/format`,
  `code/lint`, `code/sec`, `setup/deps`, `setup/secrets`, `test`, `test/e2e`
  and `test/golden`. `setup` and `git:worktree:setup` run the dispatchers
  `setup:secrets` and `setup:deps`, not their parts.
- `ports`: `code:check`, `code:format`, `code:lint`, `code:lsp:check`,
  `code:sec`, `git:worktree:setup`, `p:<id>:deploy` (the `cloudflare` tool ships
  its tasks), `setup`, `test`, `test:e2e` and `test:golden`.
- `[hints]` `next = "MISE_ENV=dev mise run setup"`: the `Next:` line of the
  TUI after a sync.

It also declares the mise keys that the engine reads (see
[`docs/design/tools.md`](../../design/tools.md#the-mise-keys)):

- `env_names = ["dev", "ci"]`: the names of the environments, in the order of
  the files `mise.<env>.toml`.
- `main_env = "dev"`: the environment that each `environments` and `env` must
  include, the default of `environments`, the default `envs` of a mise tool,
  the one environment of the dev-only sections, and the environment of the
  servers of `bootstrap lsp`.
- `[runner]` `exec = ["mise", "x", "--"]`: the prefix of each tool call of the
  engine.
- `[runner]` `tasks = ["mise", "tasks", "ls", "--json", "--no-global",
  "--hidden"]`: the task list of `bootstrap describe`.
- `[runner]` `own_folder = "zz-repo"`: the folder of the repository in
  `conf.d/`. No tool folder can have this name or sort after it.

## mise tools

| mise tool                 | Version  | Environments | Note                                                                                                                                                                              |
| ------------------------- | -------- | ------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `jq`                      | `latest` | dev, ci      | JSON queries                                                                                                                                                                      |
| `yq`                      | `latest` | dev, ci      | YAML queries                                                                                                                                                                      |
| `github:virajp/bootstrap` | `latest` | dev          | The CLI `bootstrap`, from `[install_env.dev]`. `setup:configs` and the gate run it. `minimum_release_age_excludes` of `.config/mise.toml` names it, so a new release has no wait. |

The tool also sets:

- The shell aliases `precommit`, `setup` and `worktrees`. With submodule or
  sibling members that have a `[members.<name>]` table, the derive script adds
  `setup-all` and `setup-<member>` (see "Scripts").
- The hidden task `init`, which makes the task scripts executable.
- `os = "macos"` in `dev` and `os = "linux"` in `ci`, from
  `[mise_env.dev.settings]` and `[mise_env.ci.settings]`.
- `disable_tools = [ "github:virajp/bootstrap" ]` in `ci`, so a CI with
  `MISE_ENV=dev,ci` does not install the CLI. A task that runs in CI reads a
  value of a tool with `helpers.tool_value`, not with `bootstrap_get`.
- The `[mise.settings]` table: `activate_aggressive`, `all_compile`,
  `env_shell_expand`, `gpg_verify`, `lockfile` and `minimum_release_age`, with
  the values of `.config/mise.toml`. The sync writes them in each
  `conf.d/mise/mise.<env>.toml` too, which wins over `.config/mise.toml`. Thus
  the repository changes one of them in `[overrides.mise.settings]`, or for one
  environment in `[overrides.mise_env.<env>.settings]`, not in
  `.config/mise.toml` or in `zz-repo`.

## Tasks

| Task                     | Use                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   |
| ------------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `setup`                  | Install the tools, the dependencies and the hooks, and run `setup:vscode` when the repository has it. It runs `setup:ai` when the repository has it, and passes `--upgrade` to it only with `--upgrade`. `--upgrade` also upgrades the tools and the dependencies within their ranges. Its last own step is `code:sec`, in each run: a failure of `code:sec` or of a member does not stop the next step, and at the end `setup` prints one error line that names each failed step and exits with the largest code. With members, `--all` and `--<member>` also set up those members.                                                                                                                                                                                                                                                                  |
| `setup:configs`          | Sync the shared files with the content of the current branch: on a core branch, on `ops/bootstrap-sync`, committed and landed on that core branch; on another branch, in place and uncommitted. `--dry-run` shows the changes. `--no-git` syncs in place, also on a core branch, and keeps the changes uncommitted. `--verbose` lists each file. With members, `--all` and `--<member>` also sync those members.                                                                                                                                                                                                                                                                                                                                                                                                                                      |
| `setup:mise`             | Reshim, doctor and install. `--upgrade` also upgrades.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |
| `git:worktree:setup`     | Prepare a new git worktree. `git:worktree:create`, `git:land:open` and worktrunk run it, and `git:worktree:update` runs it again after a merge. It copies the `[worktree].files` of `repo.toml` from the main worktree, runs the `worktree_install` of each member as `mise x --cd <folder> -- bash -c <command>`, and it does less than `setup`. Its last step is `code:sec`: on a failure, it prints one error line and exits with the code of `code:sec`, and it prints `Worktree ready!` only when the code is 0.                                                                                                                                                                                                                                                                                                                                 |
| `code`                   | Run `code:format`, `code:check`, `code:lint` and `code:sec`, in this order, and stop at the first failure. `--debug` goes to each of them, and `--all` to the first three.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| `code:format`            | Run each `code:format:<name>` task in number order, on the given files, else with `--all` on every file of the repository, else on the uncommitted files. `--fix` applies the fixes.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| `code:check`             | Run each `code:check:<name>` task, the type checks, in number order, on the given files, else with `--all` on every file of the repository, else on the uncommitted files. It has no `--fix`.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         |
| `code:lint`              | Run each `code:lint:<name>` task in number order, on the given files, else with `--all` on every file of the repository, else on the uncommitted files. `--fix` applies the fixes.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    |
| `code:lint:60-bootstrap` | Validate the files of `.config/bootstrap/` with `bootstrap check`, when the file list has a values file. Hidden. See below.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           |
| `code:lsp:check`         | Check that the LSP server of each selected tool resolves in the dev env. See below.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   |
| `code:sec`               | Run each `code:sec:<scanner>` task. `--staged` scans only the staged changes for secrets. See [_security_base.md](_security_base.md).                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| `git:worktree:list`      | List the worktrees and the branches of the product: the home repository (`[home]`), its submodules and its submodule and sibling members of `[members.*]`. Each repo lists `main` first, then `develop`, then the other rows with the newest first. `★` marks the branch of `origin/HEAD`, when the clone has it. Its MERGED column names the local `main`, `develop` or `both` that has each commit of the row: it reads only the local core branches, not `origin` or a merged request, so it can differ from the proof of `git:worktree:clean`. A terminal gets a table and an HTML page. Another reader gets JSON Lines. Each command that it suggests quotes its paths, branches, refs and URLs for the shell. A git call that takes more than 30 s stops, with a warning on stderr, and counts as a failed call. The alias `worktrees` runs it. |
| `test`                   | Run each `test:NN-<name>` task in number order. Each argument goes to each task unchanged, so a flag of a task needs no `--`. It does not run `test:e2e` or `test:golden`. With no task, it prints one line and exits 0.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              |
| `test:e2e`               | Run each `test:e2e:NN-<name>` task, as `test` does.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   |
| `test:golden`            | Run each `test:golden:NN-<name>` task, as `test` does, for example `mise run test:golden --update`.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   |

`setup:configs` gets the same member flags as `setup`. Only a submodule or a
sibling member with a `[members.<name>]` table gets a flag. A folder member of a
monorepo is part of the root tree, so it gets no flag. `code:format`,
`code:check` and `code:lint` have no member flags: each repository and each
submodule runs its own, and a task runs in a member only through
`mise run --cd`. The same holds for `test`, `test:e2e` and `test:golden`, for
example `mise run --cd <member> test`.

`setup`, `setup:configs` and `git:worktree:list` read the members with
`bootstrap config get repo.members` through `helpers.members()`. They need
`bootstrap` 4.0.0 or newer: without an engine that answers, they stop with
code 2. A member that is not on the machine is skipped with a warning.

Before the first sync, `setup:configs` upgrades the engine with
`mise upgrade --yes --inactive github:virajp/bootstrap`, also with
`--dry-run`. With `BOOTSTRAP_BIN`, a local build, it upgrades nothing. A failed
upgrade prints a warning, and the sync runs with the installed engine.

`setup:configs` always syncs the content of the current branch. It stops with
exit 1 when the repository, or a selected member, has uncommitted or untracked
files, before it changes a repository. Then each repository syncs by its
current branch:

- On a branch that is not in `core_branches`, or on a detached HEAD, it syncs
  in place: no fetch, no branch and no commit. The changes stay uncommitted
  for the user or the AI.
- On a core branch, it fetches `origin`, and stops when the branch
  `ops/bootstrap-sync` exists, locally or on `origin`. Then it creates
  `ops/bootstrap-sync` from the current branch (or `origin/<branch>` when
  origin is ahead), runs `bootstrap sync` on it and commits the changes as
  `ops: sync bootstrap <commit>`. It lands the branch on the current branch
  with `git:merge:<current branch>`: a merge and a push, or a pull request
  under `landing = "pr"`, where the branch stays on `origin` for the request.
  Then it goes back to the current branch and deletes the local branch. A
  sync with no change makes no commit. Without the task
  `git:merge:<current branch>`, for example at the first sync, it commits the
  sync directly on the current branch.

`--dry-run` only shows the changes: no branch and no commit. When a hook changes
a file at the commit, the task adds
the files and commits one more time. The task shows the output of the hooks
only after a commit that fails. With `--all`, it also commits and lands
the new pointers of the submodule members in the root, as
`ops: update the member pointers`.

`--no-git` syncs in place, also on a core branch, in the root and in each
selected member: after the clean check, no fetch, no branch, no commit, no
landing and no pointer commit. The changes stay uncommitted. The engine
still stops with code 2 when a file that it writes has uncommitted changes (the
clean-target rule of [`docs/design/cli.md`](../../design/cli.md)).

`setup:configs` runs this in the root, then in each selected
member, with `BOOTSTRAP_HOME` and `BOOTSTRAP_MEMBER`, so the sync of the member
writes its `[home]`. It skips a member without `.config/bootstrap/` with the
warning `member <name>: run bootstrap migrate there`. `BOOTSTRAP_BIN`, a local
build, replaces the `bootstrap` of mise.
The exit code of `bootstrap` is the exit code of the task. The clone, the
cache `~/.cache/bootstrap/` and the output of a sync are in
[`docs/design/cli.md`](../../design/cli.md).

`code:lint:60-bootstrap` runs `bootstrap check` against the cache clone
`~/.cache/bootstrap/repo`. It never fetches. Its `# FILES` header has
`include=".config/bootstrap/*.toml"` and
`exclude=".config/bootstrap/config-files.toml"`: without such a file in its
list (the given files, the uncommitted files, or every file with `--all`), it
prints nothing and exits 0. Without that clone, without `bootstrap` in the mise
config, or with
another `origin` in the clone, it also prints nothing and exits 0. Thus no
output does not show that the values are correct. When `bootstrap` is declared
but mise cannot find it, the gate fails.

### The file sets of the gates

`code:format` and `code:lint` take `--all`, `--fix`, `--debug` and files, and
pass them to each gate. `code:check` does the same without `--fix`, because a
type check fixes nothing. `--all` goes only to a gate whose file has a
`# USAGE flag "--all"` line (or `#USAGE`). `--all` with files stops with a usage
error, exit 2. `code:sec` keeps its own file lists.

When no gate of the group examined a file, `code:format`, `code:lint` and
`code:check` print the warning `<group>: no gate had a file to examine.` and
exit 0. Without `--all` and without files, ` Use --all to examine every file.`
follows it. Thus a run on a clean tree checks nothing: a script or a CI job
needs `--all`. The dispatcher finds this through `print_header` of `helpers`,
which creates the file that `BOOTSTRAP_GATE_RAN` names. So a gate of the
repository must print its header with `helpers.print_header`, and only when it
has work. A gate that does not use it does not count. A single gate that a
user runs stays silent.

Each gate gets its files from `helpers.gate_files`, which runs
`_scripts/gate_files.py` with the Python of the task (`sys.executable`):

```python
args = [f"--{flag}" for flag in ("all", "debug", "fix") if os.environ.get(f"usage_{flag}") == "true"]
listing = helpers.gate_files(__file__, *args, *helpers.usage_files())
try:
  if os.path.getsize(listing) == 0:
    sys.exit(0)
  ...
finally:
  os.remove(listing)
```

The list is a temporary file, one path for each line. The base set is the
given files, else with `--all` every file of the repository, else the
uncommitted files (staged, changed and new). Four filters then remove files:

1. The repository filter. It drops, in this order: a path with a line break or
   a leading `-` (`repo unsafe-name`), a path that git does not list, for
   example an ignored path, a path in a submodule or outside the repository
   (`repo unlisted`), a submodule (`repo gitlink`), a nested repository
   (`repo nested-repo`), a symlink (`repo symlink`) and a path that is not a
   regular file (`repo deleted`). It never examines a file of a submodule.
2. The global filter: `code_files` of `[tools.mise]`, rendered to
   `.config/bootstrap/config-files.toml` (`global include`,
   `global exclude "<pattern>"`).
3. The filter of the group: `code_files.format`, `code_files.lint` or
   `code_files.check` of `[tools.mise]`, rendered to the tables `[format]`,
   `[lint]` and `[check]` of the same file (`group include`,
   `group exclude "<pattern>"`). The group is the name of the folder of the
   gate file, `code/<group>/`.
4. The `# FILES` header of the gate (`gate include`, `gate exclude "<pattern>"`,
   `gate shebang`), for example `# FILES include="*.py *.pyi"`. `gate_files`
   also accepts `#FILES`. A gate without a header gets every file.

In a gate run, `gate_files` is the only filter of the file names: a gate has
no own filter and no `--force-exclude`. `--debug` prints each removed file on
stderr as `drop <path>: <layer> <kind> ["<pattern>"]`, and these lines can come
before the header of the gate. A gate of a language then maps each file of the
list to a run folder of its tool (`helpers.project_of`), and skips a file
outside each run folder; with `--debug`, it prints
`drop <path>: outside each run folder` on stderr for each such file. The pattern
form and the `# FILES` keys are in
[`docs/design/mise.md`](../../design/mise.md#the-file-sets-of-the-gates) and
[`docs/design/tools.md`](../../design/tools.md#the-files-header-of-a-gate).

A gate of the repository uses the same call and header. Without
`# USAGE flag "--all"`, it gets no `--all`.

`code:lsp:check` reads `bootstrap lsp --json` (`BOOTSTRAP_BIN`, else
`mise x -- bootstrap`) and tests that each listed server resolves: a pinned
server with `MISE_ENV=dev mise which <command>`, a `host` server with
`xcrun --find <command>`. It starts no server. A missing pinned server prints
the fix `run MISE_ENV=dev mise install`; a missing `host` server prints
"install the Xcode Command Line Tools (xcode-select --install) or Xcode". A
repository with no server prints nothing and exits 0; a missing server exits 1;
code 2 of `bootstrap lsp`, or no engine, exits 2. A server is listed only when
its tool is in `dev` and its source pin's `requires_found` is met (see
[`docs/design/cli.md`](../../design/cli.md), "`lsp`"). No hook, orchestrator
or CI job runs it.

## Scripts

The sync runs these scripts from the clone, and never copies them.

| Script           | Kind   | Use                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |
| ---------------- | ------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `scripts/derive` | derive | In a repository with submodule or sibling members that have a `[members.<name>]` table, it gives the dev aliases `setup-all` and `setup-<member>` as `mise.shell_alias`. It reads the tables with `bootstrap config get repo.members`.                                                                                                                                                                                                                                                                                                                                             |
| `scripts/check`  | check  | It examines `[tools]`, `[env]` and `[settings]` of each `.config/mise/conf.d/zz-repo/mise.<env>.toml`. It stops the sync with code 2 on each `[tools]` key, with the fix `move it to [install_env.<env>."<key>"] of .config/bootstrap/tools.toml, with via = "mise"`, and on an `[env]` or `[settings]` key that bootstrap ships for `<env>` and that the repository can set in `.config/bootstrap/`: one line for each key, with the override that replaces it. A file that yq cannot parse also stops it. See [`docs/design/mise.md`](../../design/mise.md#the-rule-of-zz-repo). |

## Contributions

| Tool         | Shared file                      | Items                                                                               |
| ------------ | -------------------------------- | ----------------------------------------------------------------------------------- |
| `pre-commit` | `.config/pre-commit-config.yaml` | The hook block `check`, which calls `code:check` with the files of the commit.      |
| `vscode`     | `.vscode/extensions.json`        | `hverlin.mise-vscode`, `redhat.vscode-yaml`, `tamasfe.even-better-toml`.            |
| `claude`     | `CLAUDE.md`                      | The gate line of `code:lint:60-bootstrap` (`[contributes.claude.claude_md.gates]`). |

The hook `check` has `exclude = "^-"`: mise reads a file name such as `--help`
as a flag, prints the help and exits 0, so pre-commit does not give such a name
to the hook. `git:merge:<branch>` runs the hook on all files, as it does each
hook. The place of a hook follows the order of the tools, so `check` can run
before `format`.

The `claude` tool writes each line into the bootstrap section of
`CLAUDE.md`, only when the repository selects `claude`. See
[`claude-tool.md`](claude-tool.md).

## Values

The keys of `[tools.mise]` in `.config/bootstrap/tools.toml`:

| Key                           | Use                                                                                                                                                            |
| ----------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `env`                         | The environments of the tool.                                                                                                                                  |
| `code_files.excludes`         | The patterns of the files that no `code:format`, `code:lint` or `code:check` gate examines. The default: `**/*-lock.yaml`, `**/*.svg`, `**/package-lock.json`. |
| `code_files.includes`         | The patterns of the only files that the gates examine. The default `[]` means every file.                                                                      |
| `code_files.<group>.excludes` | More excludes for the gates of one group: `format`, `lint` or `check`. The default: `[]`.                                                                      |
| `code_files.<group>.includes` | The patterns of the only files that the gates of that group examine. The default `[]` means every file.                                                        |

A pattern has the gitignore glob form, without negation. A `]` right after `[`,
`[!` or `[^` is a literal `]` of the class. A pattern that does not compile
stops `gate_files` with exit 2. Another tool adds patterns in
`[contributes.mise]`. The sync renders the lists to
`.config/bootstrap/config-files.toml`, and the `dprint` tool renders the global
excludes and the excludes of `format` into `dprint.jsonc`. For example, to keep
a folder out of the type checks only:

```toml
[tools.mise.code_files.check]
excludes = [ "legacy/" ]
```

A gate that compiles a project uses the lists only to decide whether it runs
for a changed file: a pattern cannot hide a file from a compiler.

The tool reads these keys of `.config/bootstrap/repo.toml`:

| Key                | Use                                                                                                                                                                                                                                                                                                             |
| ------------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `[worktree].files` | The gitignored files that `git:worktree:setup` copies into a new worktree, for example `[".config/mise.local.toml"]`. Its template reads `.worktree.files` directly. `git:worktree:delete`, `git:worktree:clean` and the `git:land:*` tasks of `git` keep a worktree whose copy differs from the main checkout. |
| `[members.<name>]` | The members of `setup`, `setup:configs`, `git:worktree:setup` and `git:worktree:list`.                                                                                                                                                                                                                          |

No questions. The rules of the keys are in
[`docs/design/bootstrap-config.md`](../../design/bootstrap-config.md).

## Files the repository supplies

None.

## Adapt to the repository

1. Write the values of the repository ("Step 6: Write the other values and
   sync again" of [`index.md`](../index.md)).
2. Move each shell function of the repository to
   `.config/mise/tasks/_scripts/local`.
3. Move each mise tool of the repository that a selected tool ships to
   `[overrides.install."<key>"]`, and each mise setting and `[env]` value that
   a tool ships to `[overrides.mise*]`, of `.config/bootstrap/tools.toml` (see
   "Overrides of a mise default" of [`index.md`](../index.md)). Select the
   tool of each other mise tool of the catalog. Move each other mise tool to
   the own `[install."<key>"]` or `[install_env.<env>."<key>"]` of
   `tools.toml`, with `via = "mise"`. Move only the other `[env]` and
   `[settings]` keys to the seeds `.config/mise/conf.d/zz-repo/mise.<env>.toml`.
   The check script refuses each `[tools]` key there, and a key there that
   bootstrap ships.

## Migration

`bootstrap migrate` runs the tool step
`repo/tools/mise/migrations/11.py`, which brings an older form of this tool
to version 11. It deletes the old tasks of this tool with the bootstrap header
or a manifest row, moves the values of an own `.config/mise.toml`, changes each
old task name of an own file, and asks about each other old file, for example an
own task that sources an old shell library. When `bootstrap migrate` exits 6,
paste its prompt into an AI app. See
[The migration scripts](../../design/cli.md#the-migration-scripts).

- Remove `jq` and `yq` from the mise files of the repository.
- The format step 2 moves `worktree_files` into
  `[tools.mise]`. This tool now ships `setup:configs` and the gate
  `code:lint:60-bootstrap`, which replace the tasks of an old tool.
- The format step 3 moves `worktree_files` to
  `[worktree].files` of `repo.toml`. `code:format` and `code:lint` lose their
  member flags, and `git:worktree:list` no longer reads `.config/vwf.yaml` or
  `.config/vwf-membership.yaml`.
- `code:format` and `code:lint` examine only the
  uncommitted files without `--all`, and the excludes of the gates move into
  `code_files.excludes`. `shell_files_in_scope` of `helpers` is gone.
- Each task of this tool is a `.py` file, and the shell
  libraries `helpers`, `checks`, `placeholder` and `worktrees-page` are gone.
  A task of the repository that sources one of them moves to Python.
- Each own task of the repository is a Python uv script
  too, also a task that sources no shell library.
- The new group `code:check`, its hook, the lists of each
  group and the warning of a group with no file. An own `code:check` task of the
  repository moves before the sync.
- The check script refuses each `[tools]` key of `zz-repo`, and an `[env]` or
  `[settings]` key there that bootstrap ships. The six settings of
  `.config/mise.toml` are also in `[mise.settings]`. The format step 4 moves
  the own `[tools]` entries of `zz-repo` to the own `[install]` and
  `[install_env.<env>]` tables of `tools.toml`. It moves each `[env]` or
  `[settings]` key there that a selected tool ships for that environment to
  `[overrides.mise_env.<env>.env]` or `[overrides.mise_env.<env>.settings]` of
  `tools.toml`, with no question, so the value stays. It asks about
  `REPO_NAME` and `MEMBERS`.
