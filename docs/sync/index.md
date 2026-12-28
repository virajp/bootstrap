# Adopt bootstrap in a repository, or bring it up to date

These instructions are for an AI agent that works in a consumer repository.
Do the steps in sequence to make the repository get its shared files from
`bootstrap` (`https://github.com/virajp/bootstrap.git`). The agent uses the
CLI `bootstrap`. The contract of the sync is in `docs/design/` of `bootstrap`
(see "Where the rules are").

This file is a prompt. A user or an agent of a consumer repository can use it
directly, for example: "Read `docs/sync/index.md` of bootstrap and do its
steps in this repository." The `bootstrap: init` instruction of
[`vwf.md`](vwf.md) also sends an agent here.

Use this file for the first adoption, and also later, to bring a repository
up to date with `bootstrap`. For a repository that already has
`.config/bootstrap/`, or the old `.config/bootstrap.toml`, start with
"A repository that already has its values".

A Mac uses [`docs/setup/index.md`](../setup/index.md), not this prompt.

## Two ways to use bootstrap

A repository uses `bootstrap` in two ways, in this sequence:

1. **Adoption and update, by an AI agent.** The agent reads this folder and
   applies the rules of `bootstrap` to the repository. It does this one time
   for the adoption, and again when the repository is not up to date. The
   agent makes sure that each rule is relevant to the repository: it selects
   only the tools that the repository needs, it keeps the repository-owned
   content, and it asks the user about each difference. The agent runs
   `bootstrap migrate` to write the values file and to do the first sync, and
   `bootstrap add tool <tool…>` to add the other tools.
2. **Sync, each time after that, by `setup:configs`.** The `mise` tool ships
   the task `setup:configs`. The task runs `bootstrap sync`, which copies the
   newest shared files of the selected tools into the repository, with the
   content of the current branch. On a core branch, it syncs on the branch
   `ops/bootstrap-sync`, commits the changes and lands them on that core
   branch. On another branch, it syncs in place and leaves the changes
   uncommitted.

The adoption makes sure that the repository is ready for the sync. The sync
then keeps the repository equal to `bootstrap`, without an agent.

After the adoption, `bootstrap add tool <tool…>`,
`bootstrap add pack <pack…> --project <name>`,
`bootstrap remove tool <tool…>` and `bootstrap replace tool <old> <new>` change
the tools. See [`vwf.md`](vwf.md).

## Files in this folder

| File                   | Use                                                                                                                                                                                         |
| ---------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `index.md`             | This file: the general steps of an adoption.                                                                                                                                                |
| `kotlin-dsl.md`        | A static prompt that migrates a Gradle build from the Groovy DSL to the Kotlin DSL.                                                                                                         |
| `./tools/<tool>.md`    | One file for each folder in `repo/tools/`: when the tool is relevant, and usage.                                                                                                            |
| `packs/base.md`        | The `base` pack: the tools that it adds, and its questions.                                                                                                                                 |
| `packs/stack-packs.md` | The stack packs, all the other packs of `repo/packs.toml`: their tools, values, labels and questions.                                                                                       |
| `vwf.md`               | The entry point for the vwf plugin: the `init`, `add`, `remove`, `add plugins` and `remove plugins` instructions.                                                                           |
| `stackgen.md`          | A prompt that a user runs one time in a repository that the stackgen plugin shaped (with `.claude/stackgen/lock.yaml`): it moves the repository to the skills and the packs of `bootstrap`. |

The tool files in `tools/` are `_security_base.md`, `android.md`, `apko.md`,
`aube.md`, `audit-store.md`, `claude-tool.md`, `cloudflare.md`,
`container-image.md`, `cosign.md`, `crane.md`, `docker.md`, `doppler.md`,
`dprint.md`, `firebase.md`, `flutter.md`, `fnox.md`, `gcloud.md`, `git.md`,
`github.md`, `gitlab.md`, `gitleaks.md`, `go.md`, `grype.md`, `java.md`,
`kotlin.md`, `linter.md`, `melange.md`, `mise.md`, `node.md`, `oidc.md`,
`osv-scanner.md`, `otel-lgtm.md`, `pnpm.md`, `postgres.md`, `pre-commit.md`,
`pulumi.md`, `python.md`, `rust.md`, `swift.md`, `temporal.md`,
`virajp-plugins.md` and `vscode.md`. The
file of the `claude`
tool is `claude-tool.md`, because a file system that ignores case reads
`claude.md` as `CLAUDE.md`, and AI agents load that name as instructions.

The pack files in `packs/` are `base.md` and `stack-packs.md`. The `base` pack
has its own file, and the stack packs share one.

## Where the rules are

This file holds the instructions. Each rule of the sync has one place in
`docs/design/` of the clone of step 1. Read the doc when a step needs the rule:

- Read [`docs/design/bootstrap-config.md`](../design/bootstrap-config.md) before
  you write a key of `.config/bootstrap/`.
- Read [`docs/design/packs.md`](../design/packs.md) before you add a pack.
- Read [`docs/design/tools.md`](../design/tools.md) before you read a
  `tools.toml`: its keys, the `[files]` and `[tasks]` tables, the shared
  files, the scripts, the seeds and the header.
- Read [`docs/design/mise.md`](../design/mise.md) before you select an
  environment or write `[overrides.install*]` or `[overrides.mise*]`.
- Read [`docs/design/repo.md`](../design/repo.md) before you select the
  branch model or the members.
- Read [`docs/design/cli.md`](../design/cli.md) for the
  commands of `bootstrap`, the clone, a parse failure, a stale file, an exit
  code or a migration step (see
  [The migration scripts](../design/cli.md#the-migration-scripts)).
- Read [`docs/design/fnox.md`](../design/fnox.md) before you select `fnox`.

## Rules

- Ask each question of this file. Do not skip a question: only the user can
  skip one. Before you ask, find each value that you can, and show it as the
  default. A value of a `bootstrap: init` instruction is a default too.
- Ask the user before each choice that this file does not decide. Do not
  use a tool, a value, or a path that the user did not see.
- Apply only what is relevant to the repository. Before you select a tool,
  read its tool file. Examine the repository for the signs in "When the tool
  is relevant", then show the user the result.
- The shared files are grouped by tool. Each tool is a folder
  `repo/tools/<tool>/` in `bootstrap`. Its `tools.toml` gives the path in the
  consumer repository of each file of its `files/` and `tasks/` folders.
- The values are in the folder `.config/bootstrap/`: `repo.toml` holds the
  facts of the repository (names, branches, commits, members, and the projects
  with their packs), and `tools.toml` has one `[tools.<name>]` table for each
  tool that the user selected and for each required member of the `base` pack.
  A dependency needs no table, and the file has no pack. An optional
  `packs.toml` holds the own packs of the repository,
  which a sync reads only when a project records a pack that `bootstrap` does
  not have. Read and write a value with `bootstrap config
  get|set|unset`.
  `bootstrap sync` always adds the
  required tools of the `base` pack, and it syncs all the files of these
  tools.
- A command of `bootstrap` that writes shows the change list first. An AI
  agent has no terminal, so it gives `--yes` after the user agrees to the
  list. Run the command with `--dry-run` first to get the list.
- `bootstrap migrate` never opens the TUI. Do not run `bootstrap tui`: it is
  for a person. `bootstrap sync` runs no migration step: when the values file
  has an older format, or a tool step is pending, `bootstrap sync` and
  `bootstrap check` stop with code 2 and write nothing. The hint is
  `run bootstrap migrate, then bootstrap sync`. `bootstrap sync` still does
  the other changes of `migrate` first, with no consent: a values folder
  without `repo.toml` or `tools.toml`, and, in a terminal only, a question of
  a selected tool without an answer.
- When `bootstrap migrate` exits 6, a migration step needs a decision. The
  command prints a prompt in one block. Paste the prompt into an AI app, or do
  its steps: ask the user each question, write each answer with
  `bootstrap toml`, then run `bootstrap migrate` again.
- `bootstrap` writes no file that has changes that are not committed. It
  stops with code 2 and names the file. Thus commit or discard the changes of
  each target before a command that writes. Ask the user before each commit.
- Do not edit a synced file in the consumer repository. The next sync replaces
  it. Put repository-owned content in the places that the sync never writes:
  - a different default of a mise tool of a selected tool, for example its
    version: `[overrides.install."<key>"]`, or
    `[overrides.install_env.<env>."<key>"]` for an entry of one environment, of
    `tools.toml` (see step 6). A different mise setting or env value:
    `[overrides.mise*]` of `tools.toml`. This includes the settings of
    `.config/mise.toml`, which the `mise` tool also ships in
    `[mise.settings]`. A mise tool of a catalog tool that is not selected:
    `bootstrap add tool <tool>`.
  - a mise tool that no selected tool ships: an own `[install."<key>"]` entry
    with `via = "mise"` of `tools.toml`, or an own
    `[install_env.<env>."<key>"]` entry for one environment. The sync writes
    the own entries into `.config/mise/conf.d/zz-install/`. An own entry, in
    `[install]` or `[install_env.<env>]`, with the key and the via of an entry
    of a selected tool in an environment of that entry stops the sync with
    code 2: write the override that the message names. An own entry in other
    environments stays and installs.
  - environment variables and mise settings that no tool has: the seeds
    `.config/mise/conf.d/zz-repo/mise.<env>.toml`, one for each environment.
    They hold only `[env]` and `[settings]`. mise loads the folders of
    `conf.d/` in name order, and `zz-repo` sorts last, so its keys win over the
    config of each tool. Thus the check script of the `mise` tool stops the
    sync on each `[tools]` key there, and on an `[env]` or `[settings]` key
    there that bootstrap ships and that the repository can set in
    `.config/bootstrap/`. Each line names the fix. The format step 4 of
    `bootstrap migrate` moves the own `[tools]` entries of `zz-repo` to the own
    `[install]` and `[install_env.<env>]` tables of `tools.toml`, and each
    `[env]` or `[settings]` key there that a selected tool ships for that
    environment to `[overrides.mise_env.<env>.env]` or
    `[overrides.mise_env.<env>.settings]` of `tools.toml`. The value stays.
  - functions of the own tasks: the Python module
    `.config/mise/tasks/_scripts/local.py`.
  - tasks: any task name that no tool ships. Each task is a Python uv script
    `<name>.py` that imports `helpers`, as the shared tasks are.
  - formatters, linters and type checks: a task `code:format:NN-<name>`,
    `code:lint:NN-<name>` or `code:check:NN-<name>`
    (`.config/mise/tasks/code/format/NN-<name>.py`). `code:format`, `code:lint`
    and `code:check` run each of them in number order with the same `--fix` (not
    `code:check`), `--debug` and files, and `--all` when the task declares it.
    They skip a task without the `NN-` prefix. Without files and without
    `--all`, a gate examines only the uncommitted files of the repository. A
    gate gets its files from `helpers.gate_files` and names its file types in a
    `# FILES` header (see
    [`tools/mise.md`](tools/mise.md#the-file-sets-of-the-gates)). A pre-commit
    hook only calls a task, so do not call a formatter, a linter or a type check
    from a hook.
  - the files that no gate examines: `code_files.excludes` of `[tools.mise]`
    in `tools.toml` (`code_files.includes` limits every gate to the files that
    it names). For the gates of one group only, use `code_files.format`,
    `code_files.lint` or `code_files.check`, each with `excludes` and
    `includes`. The sync also writes the global excludes and the excludes of
    `format` into `dprint.jsonc`.
- A shared file is different. The sync merges the items of the selected tools
  into it, and it keeps the other items. Thus put the repository-owned items
  directly in the file: ignore lines in `.gitignore`, hooks in
  `.config/pre-commit-config.yaml`, extensions in `.vscode/extensions.json`,
  and keys and plugins in `dprint.jsonc`. The excludes of the gates go in
  `code_files` of `[tools.mise]`, not in `dprint.jsonc`. To change or remove an
  item of `bootstrap`, write an override in
  `[tools.<tool>.files."<path>"]` of `tools.toml` (see step 6).
- A seed file is different too. The sync writes it only if it is missing.
  After that, the repository owns it.
- To change a shared file of `bootstrap`, change it in `bootstrap`, push it to
  `main`, then sync again.
- Prefix each tool call with `mise x --`, also in the task files and the hook
  entries of `.config/pre-commit-config.yaml`.

## Requirements

- The repository is a git repository. `bootstrap` stops outside of one.
- mise is installed.
- The CLI `bootstrap` is installed. Install it with
  `mise use -g github:virajp/bootstrap`. This install
  needs the network.
  After the adoption, the `mise` tool also installs it in `dev`.
- The machine can reach `https://github.com/virajp/bootstrap.git`.
  `bootstrap` clones this URL into `~/.cache/bootstrap/`, and needs no SSH
  key. `BOOTSTRAP_CACHE`, or the key `cache_dir` of the user config file
  `~/.config/bootstrap/config.toml`, changes the folder. `bootstrap settings`
  shows each setting of the CLI and its source. See
  [The config file](../design/cli.md#the-config-file).
- When `bootstrap` is older than the version that the clone needs, it stops.
  Upgrade it with `mise use -g github:virajp/bootstrap`. `setup:configs`
  upgrades it before each sync, so this stop comes only from a direct
  `bootstrap` command or from a failed upgrade.

## An empty repository

If the repository has no commit, do these steps first:

1. Write `.gitignore` with these two lines:

   ```text
   .worktrees/
   .claude/worktrees/
   ```

2. Ask the user whether to commit it on `main`. This is the first commit.
   Without a commit, no branch exists, and the sync stops (step 2).

Then do the other steps. A worktree in `.worktrees/` is now ignored, and the
branch `main` exists. The first sync adds the shared lines to `.gitignore`,
and it keeps these two lines.

## A product with more than one repository

A product can have more than one repository. Each repository has its own
values file and its own copy of the shared files. Do the steps in each
repository of the product, not only in the base repository. Run the commands
from the root of each repository: `MISE_PROJECT_ROOT` and all the paths in
this file are relative to it.

The tools and the values of each repository can be different. For each
repository, show the answers of the repositories before it as the defaults.
Each repository of a product has the same `product_name`.

`repo/examples/` of `bootstrap` has one folder for each shape. Use the folder of
the shape of the product as the model of each values file:

| Shape                                                  | Example                           |
| ------------------------------------------------------ | --------------------------------- |
| One repository, with `main` and `develop`              | `repo/examples/polyrepo/`         |
| One repository, with `main` only                       | `repo/examples/polyrepo-main/`    |
| One repository, with `develop` only                    | `repo/examples/polyrepo-develop/` |
| One repository, with member folders                    | `repo/examples/monorepo/`         |
| A base repository with git submodules                  | `repo/examples/repo-submodules/`  |
| A base repository with sibling repositories next to it | `repo/examples/repo-siblings/`    |

### Git submodules

The base repository has the members as git submodules, for example
`backend/` and `frontend/`.

1. Get the list of submodules, nested submodules included.

   ```bash
   git submodule foreach --quiet --recursive 'echo $displaypath'
   ```

2. Show the list to the user. Ask which submodules to include. If a
   submodule is not initialized, ask whether to run
   `git submodule update --init <path>`, or to skip it.
3. Do the steps in each included submodule. Start with the deepest
   submodules. Do the base repository last.
4. In the base repository, write a `[members.<name>]` table for each
   submodule, with `type = "submodule"`, its `url` and its `label`. Then
   `mise run setup:configs --all` syncs each submodule, and the sync of each
   one writes its `[home]`.

A tool with `root_only = true` is for the base repository only. The sync refuses
it in a submodule member. `bootstrap migrate` and
`bootstrap add pack <pack…> --project <name>` skip
a
`root_only` member of a pack in a submodule, for example `vscode` of `base`.
When a submodule is in its root checkout, mise also loads the tools of the root.
Thus a nested submodule also finds the tools of the root.

### Siblings

The members are separate checkouts next to the base repository, for example
`../acme-api` and `../acme-app`. They are not submodules.

1. Get the paths of the members from the `sibling` members of
   `bootstrap config get repo.members` in the base repository, or ask the user
   for them. Show the list to the user. Ask which members to include.
2. If a member checkout is missing, ask whether to clone it to its path, or
   to skip it.
3. Do the steps in each included member, then in the base repository.
4. In the base repository, write a `[members.<name>]` table for each sibling,
   with `type = "sibling"`, its `folder` relative to the base repository (for
   example `../acme-api`), its `url` and its `label`. Then
   `mise run setup:configs --all` syncs each sibling, and the sync of each one
   writes its `[home]`.

## A repository that already has its values

Do not stop. Find whether the repository is up to date, then do only the
steps that are not. Show the result of each check to the user before you
change a file. `bootstrap migrate` on existing values is the update: it
examines the version, runs the migration steps, asks each new question, then
syncs. The migration steps are scripts in the clone (see
[The migration scripts](../design/cli.md#the-migration-scripts)):

- The format steps of bootstrap, `repo/migrations/<N>.py`, bring the values
  file and the layout of the repository to the newest format, `format = 4`,
  one format at a time. The old values file `.config/bootstrap.toml`, a values
  file without `format`, with `format = 2` or with a `[packs.*]` table, the
  own `[tools]` entries of `conf.d/zz-repo/` and the old
  `[overrides.mise.tools.*]` entries are old forms.
- The tool steps, `repo/tools/<tool>/migrations/<N>.py`, bring the files of
  each selected tool to its newest version.

`bootstrap migrate` runs the steps in a scratch copy, and shows the change
list first. When a step needs a decision of the user, `bootstrap migrate`
writes nothing (the stop discards the work of all steps), exits 6 and prints a
prompt in one block. Paste the prompt into an AI app, or do its steps: ask the
user
each question, write each answer with `bootstrap toml`, then run
`bootstrap migrate` again. When the user keeps a file as it is, the prompt
writes the id of the question into `keep` of `[migrations]` in `repo.toml`, so
the step does not ask it again.

A task of the repository at the place of `test`, `test:e2e` or `test:golden`
is an old form too: the format step 4 moves it to the part `50-local` of its
group. An old stackgen copy of a test part of the `android` or `swift` tool,
with the hash of that copy, is not moved when the repository selects that
tool: the step removes it. An edited copy, or a copy of a tool that the
repository does not select, is a task of the repository: the step moves it to
the part `50-local` of its group.

When a sync stops with code 2 on a key of a `tools.toml` of the clone that it
does not know, for example `install`, `installers` or `version`, the engine is
older than the clone. Run `mise upgrade github:virajp/bootstrap`, then run the
command again.

1. Make the clone of step 1, and get the newest commit of `bootstrap`:
   `git -C "$tmp" rev-parse HEAD`.
2. Read `bootstrap_commit`: `bootstrap config get repo.bootstrap_commit`, or
   the top-level key of the old `.config/bootstrap.toml`. `bootstrap sync`
   writes it after each sync without a failure that changed a file.
3. Use `bootstrap_commit` to select the checks of step 4:

   | `bootstrap_commit` | The checks of the kind `bootstrap`                                                                                               | The checks of the kind `repository` |
   | ------------------ | -------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------- |
   | The same as `main` | Skip them. The shared files are current.                                                                                         | Do them.                            |
   | Older than `main`  | Do them only for the tools and the migration steps that changed: `git -C "$tmp" log --oneline <commit>..HEAD -- repo docs/sync`. | Do them.                            |
   | Missing or empty   | Do them all.                                                                                                                     | Do them.                            |

   The checks of the kind `repository` are always necessary: the repository
   can change also when `bootstrap` does not, for example with a new
   `pyproject.toml` or a new submodule.
4. Do the selected checks of this table. Each check that fails sends you to
   a step:

   | Check                                                                                                                      | Kind       | If it fails, do     |
   | -------------------------------------------------------------------------------------------------------------------------- | ---------- | ------------------- |
   | No own task has the name of a shipped task: see "Own tasks with the name of a shipped task" of step 4.                     | repository | Step 4              |
   | No path of "Files that bootstrap no longer ships" exists.                                                                  | bootstrap  | Step 4              |
   | `bootstrap migrate --dry-run` shows no change. It shows the migration steps, a new question and each file to sync.         | bootstrap  | Step 3, then step 5 |
   | `bootstrap check` shows no error in the values.                                                                            | repository | Step 6              |
   | `bootstrap detect` exits 0: each tool that a detect script finds is selected.                                              | repository | Step 1              |
   | The selected tools agree with the signs of their tool files: no tool is missing, and no tool is selected without a reason. | repository | Step 1              |
   | Each value that you can find agrees with the file, for example `repo_url` and `origin`, or the members and `.gitmodules`.  | repository | Step 6              |
   | Each file of "Files the repository supplies" of a selected tool exists.                                                    | repository | Step 7              |

5. If all the checks pass, tell the user that the repository is up to date,
   and stop.

For an update, step 5 runs `bootstrap migrate`. Add a new tool with
`bootstrap add tool <tool…>`.

### Files that bootstrap no longer ships

An earlier sync wrote these paths, and the sync of today does not write them.
`bootstrap migrate` removes most of them in a migration step: the format step
4 (`repo/migrations/4.py`) or the tool step of the tool that shipped the file.
A step deletes a file only when it starts with the bootstrap header or has a
row in the manifest. For each other file, the step asks the user in the
prompt of exit 6: a file without the header can belong to the repository.

| Path                                                                                                                                                                             | Do                                                                                                                                                                    |
| -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `.graphifyignore`                                                                                                                                                                | The format step 4 deletes it.                                                                                                                                         |
| `.config/mise/tasks/code/graph`                                                                                                                                                  | The format step 4 deletes it.                                                                                                                                         |
| The `post-commit` and `post-merge` git hooks                                                                                                                                     | Uninstall them with pre-commit.                                                                                                                                       |
| `.config/mise/conf.d/_repo/`                                                                                                                                                     | The format step 4 renames it to `conf.d/zz-repo/`.                                                                                                                    |
| A `.config/mise/conf.d/*/mise*.toml` that the manifest does not list and the sync did not write, for example in `conf.d/_base/`, `conf.d/_env/` and `conf.d/claude/`             | The format step 4 deletes it.                                                                                                                                         |
| `.config/mise/tasks/setup/configs/sync`                                                                                                                                          | The tool step of `mise` and the format step 4 delete it.                                                                                                              |
| `.config/mise/tasks/code/format/20-gofmt`                                                                                                                                        | The tool step of `go` deletes it.                                                                                                                                     |
| `.config/bootstrap.toml`, `.config/bootstrap.overrides.toml` and `.config/repo-generated.tsv`                                                                                    | The format step 3 moves them to `.config/bootstrap/`.                                                                                                                 |
| `.config/mise/tasks/code/merge/_default`, `code/merge/develop`, `code/merge/main`, `code/worktrees` and `setup/worktree`                                                         | The sync removes them. The format step 4 asks about each file of the repository that names an old task.                                                               |
| `.config/mise/tasks/code/format/40-ruff`                                                                                                                                         | The sync removes it. The tool step of `python` asks about the ruff format settings of `pyproject.toml`.                                                               |
| `.config/mise/tasks/code/lint/50-pyrefly.py`: `code/check/50-pyrefly.py` replaces it                                                                                             | The sync removes it. Change each caller of the old task.                                                                                                              |
| `.config/mise/tasks/_scripts/helpers`: `_scripts/helpers.py` replaces it                                                                                                         | The sync removes it. The tool step of `mise` asks about each task of the repository that sources it: move the task to Python.                                         |
| `.config/mise/tasks/_scripts/checks`: `_scripts/checks.py` replaces it                                                                                                           | The sync removes it. The tool step of `mise` asks about each task of the repository that sources it: move the task to Python.                                         |
| `.config/mise/tasks/_scripts/placeholder`: `_scripts/placeholder.py` replaces it                                                                                                 | The sync removes it. The tool step of `mise` asks about each task of the repository that sources it: move the task to Python.                                         |
| `.config/mise/tasks/_scripts/worktrees-page`: `_scripts/worktrees_page.py` replaces it                                                                                           | The sync removes it. The tool step of `mise` asks about each task of the repository that sources it: move the task to Python.                                         |
| `.config/mise/tasks/_scripts/merge`: `_scripts/merge.py` replaces it                                                                                                             | The sync removes it. The tool step of `mise` asks about each task of the repository that sources it: move the task to Python.                                         |
| `.config/mise/tasks/_scripts/xcode`: `_scripts/xcode.py` replaces it                                                                                                             | The sync removes it. The tool step of `mise` asks about each task of the repository that sources it: move the task to Python.                                         |
| Each synced task file without an extension, for example `.config/mise/tasks/setup/mise`: the task file now has a `.py` name, for example `setup/mise.py`, and the same task name | The sync removes the old copy that the manifest lists (the stale rule). The format step 4 removes an old dispatcher `<dir>/_default` that the manifest does not list. |

The sync removes these old paths itself, so they need no step:

- A file with the bootstrap header that `.config/bootstrap/repo-generated.tsv`
  lists and the sync does not write. The first sync has no manifest, so it
  removes
  nothing.
- A synced file at a path where the sync now needs a folder, for example the
  old `code/format`, `code/lint`, `code/sec` and `setup/configs` files.
- An item of a shared file that `bootstrap` added and that no selected tool
  has now.

A structural change needs a migration step: a format step for the structure
of bootstrap, a tool step for one tool. When a change removes a shipped file
from `repo/tools/`, add its path to this table, and give the step that removes
it.

## Step 1: Select the tools

Clone `bootstrap` into a temporary directory to read its docs. Keep it until
all repositories are complete. `--filter=blob:none` gets all the commits, for
the `git log` of an update, but only the files of the newest commit.

```bash
tmp=$(mktemp -d)
git clone --quiet --filter=blob:none https://github.com/virajp/bootstrap.git "$tmp"
```

Read `"$tmp"/repo/tools/*/tools.toml`, `"$tmp"/repo/packs.toml`,
`"$tmp"/docs/sync/tools/<tool>.md` and the two files of
`"$tmp"/docs/sync/packs/`.
Examine the repository for the signs in "When the tool is relevant" of each
tool file. Show the user each tool with its description and the result. Then
ask which tools the repository needs. In a repository with a values file,
`bootstrap detect` also lists each tool that a detect script finds and that is
not selected.

The `base` pack is the pack of each repository. `bootstrap migrate` writes a
table for each of its members in a new values file. Its tools are `mise`,
`git`, `pre-commit`, `dprint`, `linter`, `gitleaks`, `grype`, `osv-scanner`
and `vscode`. Each of them except `vscode` is required: the repository cannot
remove it, and its table gives values. An `env` in that table can only add
environments, and the sync examines it. Ask whether the repository needs
`vscode`. See [`packs/base.md`](packs/base.md).

The other packs of `repo/packs.toml` are the stack packs, for example
`typescript-library-effect`. Each one adds the tools and the values of one
stack. When one is relevant, ask the user whether to add it, and to which
projects of the repository. Step 5 adds it with
`bootstrap add pack <pack> --project <name>`. See
[`packs/stack-packs.md`](packs/stack-packs.md).

`bootstrap add pack --project` needs `bootstrap` 8.0.0 or newer
(`bootstrap --version`). With an older one, stop, and tell the user to update
it.

A repository with a `package.json` must select one package manager: `pnpm` or
`aube`. If it selects none, or both, `setup:deps:40-node` stops the setup. See
[`tools/node.md`](tools/node.md).

For each selected tool, and each tool of the `base` pack, do the items in
"Adapt to the repository" of its tool file.

The form of a pack is in [`docs/design/packs.md`](../design/packs.md). The keys
of a `tools.toml` are in [`docs/design/tools.md`](../design/tools.md). The
`[install]`, `[install_env.<env>]` and `[mise.*]` tables and the environments
of each tool are in
[`docs/design/mise.md`](../design/mise.md).

A file with `requires` or `requires_found` in its `[files]` or `[tasks]` table
needs a file in the repository. For example, the `python` tool writes
`code:lint:70-ruff` and `code:check:50-pyrefly` only in a repository with a
`pyproject.toml`. If the repository adds its first `pyproject.toml` later, run
`mise run setup:configs` again.

In a tool file, the "Environments" column of "mise tools" shows the environments
that each mise tool allows. If a tool gets an environment that one of its mise
tools does not allow, the sync stops with code 2.

A tool that only a dependency adds goes only to the environments of the tools
that need it. Thus list the core language of the repository in `[tools.*]`. A
TypeScript repository lists `[tools.node]`, which then goes to each
environment of its `default_envs`.

Ask which mise environments the repository needs. A CI config, for example
`.github/workflows/` or `.gitlab-ci.yml`, is a sign of `ci`. Offer only
these:

| Environment | Use                                                          |
| ----------- | ------------------------------------------------------------ |
| `dev`       | Local development. It usually has everything. Necessary.     |
| `ci`        | The CI environment, to build and examine the code. Optional. |

Find the forge from the host of `origin`, `github.com` or `gitlab.com`. Show
it, and ask whether the repository is on GitHub or on GitLab. Select `github`
or `gitlab` for its forge. The `pr` merge model needs the CLI of the forge: `gh`
or `glab`.

## Step 2: Select the branch model

The merge tasks follow the branches `main` and `develop`. A branch counts if it
exists locally or on `origin`.

| Branches             | Merge tasks                           | Rule                                                                      |
| -------------------- | ------------------------------------- | ------------------------------------------------------------------------- |
| `main` and `develop` | `git:merge:develop`, `git:merge:main` | Feature branches merge into `develop`. Only `develop` merges into `main`. |
| only one of them     | `git:merge:<that branch>`             | Any feature branch merges into that branch.                               |

The name of a merge task is its destination: the sync writes
`git:merge:<branch>` for each core branch.

The branches are `core_branches` of `.config/bootstrap/repo.toml`. A new
`repo.toml` gets the `main` and `develop` that exist, in that order: the
`core_branch_candidates` of the `git` tool. With neither, a fresh
`bootstrap migrate` writes the current branch, born or unborn, of any name,
and it stops with code 2 only when HEAD is not on a branch. A migration of
older copies stops with code 2 when it finds neither. The check script of the
`git` tool stops the sync with code 2 when a core branch does not exist
locally or on `origin`, and is not the unborn branch that HEAD names, and when
`main` is `direct-commit` but `develop` is not (see item 4 below). In a
repository whose only core branch is neither `main` nor `develop`, the
sync writes no merge task until `main` or `develop` is a core branch.

1. Find the branches:

   ```bash
   for b in main develop; do
     git show-ref --verify --quiet "refs/heads/$b" ||
       git show-ref --verify --quiet "refs/remotes/origin/$b" && echo "$b"
   done
   ```

2. Show the result to the user.
3. If a branch is missing, ask the user whether to create it. If the user
   agrees, create it from the existing branch, and ask before you push it.
4. Ask the user how a branch lands on each core branch: `direct-merge` (the
   default: a local merge, and no direct commit), `direct-commit` (the same
   merge, and a direct commit to the branch is allowed) or `pr` (a pull
   request). Step 6 writes it as `landing` of `[branches.<branch>]`. With both
   branches, `main` can be `direct-commit` only when `develop` is too. Without
   a sign, do not write the key.

`bootstrap sync` does not ask. It writes the merge task of each core branch,
and removes the merge task of a branch that is not a core branch. If
`core_branches` changes later, run `setup:configs` again.

The `no-commit-to-branch` hook of the `git` tool protects only the core
branches that are not `direct-commit`. The rules of `landing` and of the
merge keys are in
[`docs/design/repo.md`](../design/repo.md) and
[`tools/git.md`](tools/git.md).

## Step 3: Answer the questions

A tool can have questions. Their answers are keys of its `[tools.<tool>]`
table. Get the questions of the tools that the values select (without
values, the tools of the `base` pack), then of the tools of step 1:

```text
bootstrap questions --json
bootstrap questions <tool…> --json
```

Each command prints one JSON envelope. Its `data` is the list of the
questions. Each item has `tool`, `key`, `question`, `proposal`, `source`,
`answer`, `group`, `note` and `optional`. `proposal` is the value that
`bootstrap` finds in the repository, and `source` tells where it comes from.
`answer` is the value of `tools.toml`, or `null`. An `answer` of `""` means no
answer, and the question is answered. `note` is a line to show under the
question.

1. For each item with a `null` answer, ask the user the question. Show the
   proposal as the default.
2. Keep each answer for step 5, as `--answer <tool>.<key>=<value>`.
3. The user can leave an item with `optional` = `true` empty. Keep it as
   `--answer <tool>.<key>=`, so a later `bootstrap migrate` does not ask it.
4. The items with the same `tool` and a `group` that is not empty need at
   least one answer that is not empty. Keep each empty answer of the group as
   `--answer <tool>.<key>=`. Another item needs an answer that is not empty.

Without questions, the command prints `[]`.

## Step 4: Migrate the existing files

The migration steps of `bootstrap migrate` (step 5) do the migration of the
old copies: see "A repository that already has its values". Before the first
sync, do the "Migration" sections of each selected tool file, and of each
tool of the `base` pack, and find each conflict of "Own tasks with the name of
a shipped task". If the repository has no mise config and no task files, skip
this step.

1. Find the items that apply. For an update, find only the items of the
   checks of "A repository that already has its values".
2. Show the user the list, with the files that each item changes.
3. Ask one question: do all the items? The user can name the items to leave
   out.
4. Do the items, without a question for each step. Move the
   repository-owned content before you delete a file.
5. `bootstrap` writes no target that has changes that are not committed.
   Thus ask the user to commit the changes of this step before step 5.

### Own tasks with the name of a shipped task

A task of the repository can have the name of a task that `bootstrap` ships, for
example `code:check`. Then only one of the two runs, and mise gives no error. Do
these steps before each sync that can bring a new shipped task: the adoption, an
update, and the add of a tool.

1. Compare the name of each own task with the names of the shipped tasks:

   - An own task is a file below `.config/mise/tasks/` without the bootstrap
     header, or a `[tasks]` entry of a mise TOML file, for example in
     `.config/mise/conf.d/zz-repo/`.
   - The shipped tasks are the keys of the `[tasks."<path>"]` tables in
     `repo/tools/<tool>/tools.toml` of the clone, for each selected tool and
     each tool of its `depends`. The task name is the path without `.py` and
     without `/_default`, with `:` in place of `/`.

   What happens without these steps:

   | The own task                                                                    | The effect                                                                                                                                                                         |
   | ------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
   | A file `<name>.py` beside the shipped `<name>/_default.py`                      | mise runs the shipped task, and lists the own task as `<name>.py`, with no error.                                                                                                  |
   | A `[tasks]` entry of a TOML file                                                | mise runs the own task in place of the shipped file, so the shipped group never runs.                                                                                              |
   | A file `<name>` without an extension, where the sync needs the folder `<name>/` | The sync stops for that file, and tells you to move it.                                                                                                                            |
   | A file at the path of the shipped task                                          | The sync replaces it. Exception: for a project in `deploy` of `cloudflare` or in `icons` of `node`, an own `p:<project>:deploy` or `p:<project>:icons` stops the sync with code 2. |

2. For each conflict, do the first of these actions that applies. Ask the user
   when the choice is not clear:

   1. Delete the own task, when a shipped gate or task does its work.
   2. Move it to a numbered part of the group, for example
      `.config/mise/tasks/code/check/50-<name>.py`, when the shipped task is a
      group. The task of the group then runs it.
   3. Rename it.

3. Change each caller of the old task: the aliases, the other tasks, the CI
   jobs, the docs and the gate lines of plans. A gate line that runs on a clean
   tree needs `--all`, for example `mise run code:check --all`, because a group
   without `--all` examines only the uncommitted files.

The format step 4 of `bootstrap migrate` does this itself only for `test`,
`test:e2e` and `test:golden`.

## Step 5: Run `bootstrap migrate`, `bootstrap add tool` and `bootstrap add pack`

1. If mise says that the config files are not trusted, ask the user to run
   `mise trust`.
2. Run `bootstrap migrate` with the answers of step 3 for the tools of the
   `base`
   pack:

   ```text
   bootstrap migrate --answer <tool>.<key>=<value> --dry-run
   ```

   `bootstrap migrate` takes no tool names. For an update, this is the only
   command
   of this step. When it exits 6, do the steps of its prompt (see "A
   repository that already has its values"), then do this item again.
3. Examine the change list, and the diff of each file that already exists in
   the repository.
4. If the dry run replaces repository-owned content, stop. Move that content
   to a repository-owned place (see "Rules"), then do the dry run again.
5. Ask the user whether to apply the change list. In the same question, ask
   whether to commit the result of each step (step 9), or to leave the
   changes for review.
6. If the user agrees, run the same command with `--yes` in place of
   `--dry-run`.
7. Commit the result of item 6 first. Each `bootstrap add` and
   `bootstrap remove` stops with code 2 when a file that it writes has a change
   that is not committed, also a value that `bootstrap config set` wrote. Thus
   commit each result and each written value before the next of these commands.
   Commit only when the user agreed to commits in item 5. Else ask the user to
   commit, and wait.

   Then do items 3 to 6 again with `bootstrap add tool <tool…>`, the other
   selected
   tools of step 1, and their answers of step 3:

   ```text
   bootstrap add tool <tool…> --answer <tool>.<key>=<value> --dry-run
   ```

   If the repository does not need `vscode`, commit the result, then also run
   `bootstrap remove tool vscode`.
8. If step 1 selected a stack pack, record the projects first, then add the
   packs. Do not use `bootstrap detect --add --yes` for this, because it also
   selects tools.

   1. Read the projects from `data.projects` of `bootstrap detect --json`, and
      the listed projects from `bootstrap config get repo.projects`. Ask the
      user for each other project of a pack. A pack of the whole repository goes
      on the project of the root (see below).
   2. Write all the missing project tables before the first pack:
      `bootstrap config set repo.projects.<name>.folder <folder>` for each one.
   3. Commit the result of item 7 and the project tables, as item 7 tells you:
      `bootstrap add pack` writes `repo.toml` and `tools.toml`.
   4. Do items 3 to 6 again with this command, for the packs with the same
      projects in one command:

      ```text
      bootstrap add pack <pack…> --project <name> --answer <tool>.<key>=<value> --dry-run
      ```

      Repeat `--project` for each project. Commit the result of each command
      before the next one, as in item 3 of this list.

   An adopted repository records the packs of its projects with the same
   commands.

Without values, `bootstrap migrate` writes `.config/bootstrap/repo.toml` with
`format = 4`, `core_branches`, `environments` and `repo_name`, the name of the
folder, and `.config/bootstrap/tools.toml` with `format = 4` and a
`[tools.<name>]` table for each member of the `base` pack and each answer, then
syncs. `bootstrap add tool <tool…>` adds a table for each named tool, and each
answer, then syncs. A new dependency gets no table. A sync without a failure
removes
the stale files, writes `.config/bootstrap/repo-generated.tsv` and sets
`bootstrap_commit` in `repo.toml`. The manifest also gets a version row for
each selected tool. A new tool gets its current version, and no tool step runs
for it.

### The project of the root

A pack of the whole repository, for example `ci-github-actions` or
`workspace-pnpm`, goes on the `[projects.<name>]` table with `folder = "."`. A
repository that has such a table keeps its name. When the repository has none,
add it with `bootstrap config set repo.projects.<name>.folder .`. Find `<name>`
in this order:

1. The name that `bootstrap detect --json` proposes for the folder `.`.
2. The last part of the path of `origin` without `.git`, else the folder name of
   the main checkout. Write it in lower case, change each other character than
   `a` to `z` and `0` to `9` to a hyphen, and remove each double, first and last
   hyphen.
3. When a project with another folder has that name, or no character stays, ask
   the user for the name.

A root project that no tool lists in its `projects` changes no task.

## Step 6: Write the other values and sync again

1. Find each value of the table below that you can. These are the usual
   places:

   | Value                            | Where to find it                                                                                                    |
   | -------------------------------- | ------------------------------------------------------------------------------------------------------------------- |
   | `repo.repo_name`                 | The last part of the path of `origin`, without `.git`. Else the folder name, but not the name of a worktree folder. |
   | `repo.repo_url`                  | `origin`, as an `https://` URL.                                                                                     |
   | `repo.product_name`              | `product.name` of `.config/vwf.yaml`, or the value of the other repositories of the product.                        |
   | `repo.environments`              | Step 1.                                                                                                             |
   | `tools.<tool>.env`               | Step 1.                                                                                                             |
   | `repo.branches.<branch>.landing` | Step 2. Without a sign, no key: the default is `direct-merge`.                                                      |
   | `repo.members.<name>`            | `.gitmodules`, the member folders of a monorepo, and the siblings (see "A product with more than one repository").  |
   | `repo.projects.<name>`           | Step 5 for the packs, else `bootstrap detect --add` in step 8.                                                      |
   | `repo.commits.scopes`            | The scopes of the existing commits, `git log --format=%s`. Else the names of the members.                           |
   | `repo.worktree.files`            | Gitignored files that a new worktree needs, for example `.config/mise.local.toml`.                                  |
   | `tools.claude.plugins.<scope>`   | The plugins of `.claude/settings.json` (project scope).                                                             |

2. Use the example of `repo/examples/` with the shape of the repository as the
   model (see "A product with more than one repository").
3. Show the user the full draft of `.config/bootstrap/repo.toml` and
   `.config/bootstrap/tools.toml`. Ask whether the user wants to change a
   value.
4. If the result of step 5 is not committed, ask the user to commit it now.
   The sync writes no target that has changes that are not committed. The
   values folder is not a target.
5. Write each value of the user with `bootstrap config set <key> <value>`, for
   example `bootstrap config set repo.repo_url https://github.com/me/my-repo`.
   A list or a table is JSON:
   `bootstrap config set repo.commits.scopes '["api","web"]'`. The command
   refuses a key or a value that the schema does not allow.
6. Run `bootstrap check`. It must show no error.
7. Run `bootstrap sync --dry-run`, and examine the diff. Then run
   `mise run setup:configs`.

The keys are in
[`docs/design/bootstrap-config.md`](../design/bootstrap-config.md).
Read it, and write the values with these instructions:

- Do not write `bootstrap_commit`, and do not copy it from an example: each
  example has an empty value. `bootstrap sync` writes the `bootstrap` commit
  of each sync without a failure.
- Do not write a `[packs.<name>]` table: it is an old form. Keep the
  `[tools.<name>]` tables and `format = 4` of step 5.
- A tool value goes into the `[tools.<name>]` table of that tool in
  `tools.toml`, next to `env`: `tools.<tool>.<key>`. A fact of the repository
  goes into `repo.toml`: `repo.<key>`.
- Set `product_name` in each repository of a product with members, the root
  included. See `tools/fnox.md`.
- Write one `[members.<name>]` table for each member, with its `type`
  (`submodule`, `folder` or `sibling`). A sibling also needs its `url`.
- Do not set `merge_from` with `merge_never`. For `landing`, see step 2.
- For the format of `[tools.claude.plugins.*]`, see `tools/claude-tool.md`.

### Overrides of a mise default

`[overrides]` replaces a default of a mise tool, a mise setting or an env
value. `[overrides.install."<key>"]` changes the properties of the
`[install."<key>"]` entry of a selected tool, and
`[overrides.install_env.<env>."<key>"]` changes an entry of
`[install_env.<env>]`. The `via` of an entry is fixed: an override that sets
`via`, or that names a key that no selected tool has, stops with code 2. For
`[overrides.mise.*]`, the path after `overrides.` is the path in
`repo/tools/<tool>/tools.toml`, without the tool name. The sync applies the
override to each selected tool that has a value at that path.

```toml
# Java 21, not lts, in all environments.
[overrides.install.java]
version = "21"

# The language server of TypeScript at a pinned version, in dev only.
[overrides.install_env.dev."npm:typescript-language-server"]
version = "4.3.3"

# A mise setting and an env value of the python tool.
[overrides.mise.settings]
python.compile = true

[overrides.mise.env]
UV_PYTHON_DOWNLOADS = "automatic"
```

An override cannot add a key. Put a mise tool that no tool ships in the own
`[install."<key>"]` or `[install_env.<env>."<key>"]` of `tools.toml`, with
`via = "mise"`. An own key that a selected tool ships stops the sync with code
2: write it as an override. Put a new env value or mise setting, which no tool
ships, in `conf.d/zz-repo/mise.<env>.toml`. A key there that a selected tool
ships stops the sync: write it as an override. An override has an effect only
in an environment of the tool: when the `env` of `[tools.<tool>]` leaves out
the environment, add it. The only keys of `[overrides]` are `tools` (the local
values of a tool, `[overrides.tools.<tool>]`), `install`, `install_env`, `mise`
and `mise_env`. The other rules are in
[`docs/design/mise.md`](../design/mise.md).

### Overrides of an item of a shared file

Put a repository-owned item directly in the shared file. To change or remove
an item of `bootstrap`, write an override in `[tools.<tool>.files."<path>"]`,
with the `<tool>` that owns the file:

```toml
# Remove a line of the shared .gitignore.
[tools.git.files.".gitignore"]
"*.log" = { "$mode" = "remove" }

# Remove the conventional-commits hook block.
[tools.pre-commit.files.".config/pre-commit-config.yaml".repos]
"conventional-commits" = { "$mode" = "remove" }
```

`"$mode" = "remove"` removes the item. `"$skip" = true` tells the sync not to
add a missing item. The rules of the merge are in
[`docs/design/tools.md`](../design/tools.md).

## The exit codes

If a command of `bootstrap` fails, read its messages and its exit code. A
failure does not change an existing file. The full list is in
[`docs/design/cli.md`](../design/cli.md).

| Code | Cause                                                                                                                                               | Action                                                                                |
| ---- | --------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------- |
| 2    | An old form of the values, also the old file `.config/bootstrap.toml`, or no `.config/bootstrap/`. The message ends with `run bootstrap migrate`    | Run `bootstrap migrate` (step 5)                                                      |
| 2    | An older format of the values, or a tool step that did not run. The hint is `run bootstrap migrate, then bootstrap sync`                            | Run `bootstrap migrate`, then `bootstrap sync`                                        |
| 2    | A key of a `tools.toml` of the clone that the engine does not know, for example `install`, `installers` or `version`                                | Run `mise upgrade github:virajp/bootstrap`                                            |
| 2    | A migration step failed. The real files do not change                                                                                               | Read the message of the step, and tell the `bootstrap` owner                          |
| 2    | A target has changes that are not committed                                                                                                         | Commit or discard the changes of the target                                           |
| 2    | A question without an answer, or a group without an answer that is not empty, with `--yes` or without a terminal                                    | Give the answer with `--answer <tool>.<key>=<value>` (step 3)                         |
| 2    | `changes need --yes`                                                                                                                                | Ask the user, then run the command with `--yes`                                       |
| 2    | An unknown key, or a bad key or value of the values, a root-only tool in a submodule, or a check script that failed. The message names the cause    | Correct the value with `bootstrap config set`, or the repository                      |
| 2    | A bad `tools.toml`, packs file or merge spec of `bootstrap`                                                                                         | Tell the `bootstrap` owner                                                            |
| 2    | `bootstrap` is older than the version that the clone needs                                                                                          | Run `mise use -g github:virajp/bootstrap`                                             |
| 2    | Not a git repository, or mise is not available                                                                                                      | Run `git init`, or install mise                                                       |
| 2    | A project records a pack that is not a pack of `bootstrap` or of the repository                                                                     | Correct `repo.projects.<name>.packs` with `bootstrap config set`, or add the own pack |
| 3    | A tool or a pack that is not in `bootstrap`                                                                                                         | Correct the `[tools.*]` entries, or the names of the command                          |
| 5    | The clone or the fetch failed, or `cli/VERSION` of the clone is not `MAJOR.MINOR.PATCH`                                                             | Examine the network and the access                                                    |
| 6    | A migration step of `bootstrap migrate` needs a decision. The prompt is on stdout; with `--json`, in `.data.prompt`, and the items in `.data.items` | Paste the prompt into an AI app, or do its steps, then run `bootstrap migrate` again  |
| 1    | A local file system error. `bootstrap detect` also exits 1 for a detected tool that is not selected                                                 | Read the `bootstrap:` lines on stderr                                                 |

## Step 7: Supply the files that `bootstrap` does not have

The shared files refer to files that each repository must supply. Make sure
that the repository has each file for the tools that it uses. If a file is
missing, ask the user for its content. Do not write a placeholder that hides
the problem.

Each tool file lists these files in "Files the repository supplies". Do this
for each selected tool.

## Step 8: Make sure that the result is correct

1. Run `mise run init`. This makes all the task scripts executable.
2. For each selected environment, run `MISE_ENV=<env> mise config ls`. Make
   sure that mise loads the `conf.d/*/mise.<env>.toml` files of that
   environment.
3. Run `mise tasks`. Make sure that the synced tasks are in the list.
4. Run `bootstrap detect --add`, so the tasks of each language tool run in
   the declared projects. Then run `mise run setup`. Make sure that it
   completes: its last step is `code:sec`, so fix each finding, or add an
   exception with a reason to the seed of the scanner.
5. Run `mise run setup:configs --verbose`. Each file must show `unchanged`,
   `kept seed`, `skip seed`, `skip merge` or `skip env`.

mise always loads `.config/mise.toml`. It loads a `conf.d/*/mise.<env>.toml`
file only when `MISE_ENV` includes that environment. Without `MISE_ENV`, no
file in `conf.d` loads.

## Step 9: Commit

If the user chose to leave the changes for review in step 5, show
`git status --short` in each repository, and stop. Else commit these files:

- The synced files, the shared files and the seed files.
- `.config/bootstrap/`, with `repo-generated.tsv`.
- The repository-owned files from step 4 and step 7.

Commit in each submodule before you commit in the repository that contains
it. Then the commit in the containing repository includes the new submodule
commit. Ask the user before you push. Push each submodule before the
repository that contains it. If not, the containing repository points to a
commit that the remote does not have.
