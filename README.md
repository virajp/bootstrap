# bootstrap

Shared configuration files, mise task scripts and templates for my
repositories, and the CLI `bootstrap` that syncs them. Each repository selects
its tools, and `bootstrap sync` copies the files of those tools.

## Install the CLI

mise installs the CLI from the GitHub releases of this repository:

```bash
mise use -g github:virajp/bootstrap
```

| Command                                                       | Job                                                                                                                                                                                                                                                        |
| ------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `bootstrap migrate`                                           | Migrate or create the values, ask, sync. It never opens the TUI.                                                                                                                                                                                           |
| `bootstrap tui`                                               | Open the TUI: select tools, packs and projects, edit the values, the release levels and the own packs, review the changes, then sync. It also runs a sync, a check and a pending migration. A first adoption needs `migrate`.                              |
| `bootstrap sync`                                              | Sync the repository of the current folder. Stop with code 2 when a migration step is pending. `setup:configs` runs it.                                                                                                                                     |
| `bootstrap check`                                             | Examine the values against their schema, run the check scripts, and test the projects of each tool.                                                                                                                                                        |
| `bootstrap questions [tool…]`                                 | List the questions, their proposals and their answers.                                                                                                                                                                                                     |
| `bootstrap detect [--add]`                                    | Run the detect scripts, and list each tool that matches and the projects. `--add` adds them.                                                                                                                                                               |
| `bootstrap add tool <tool…>`                                  | Add the tools and their dependencies, then sync.                                                                                                                                                                                                           |
| `bootstrap add pack <pack…> --project <name> [--exclude <m>]` | Add each member of the packs that is not selected, or only as a dependency, and the values of the packs, record the packs on the project, then sync.                                                                                                       |
| `bootstrap remove tool <tool…>`                               | Remove the tools and the dependencies with no table that no tool needs, name the other tools that no tool needs, then sync.                                                                                                                                |
| `bootstrap replace tool <old> <new>`                          | Move from one tool to another with the same parent, then sync.                                                                                                                                                                                             |
| `bootstrap list`, `bootstrap ls`                              | List the selected tools as a tree of tools and dependencies.                                                                                                                                                                                               |
| `bootstrap config get\|set\|unset\|show`                      | Read and write a value or an own pack of `.config/bootstrap/`. `--format json\|yaml\|toml`.                                                                                                                                                                |
| `bootstrap settings`                                          | Print the config file and each setting, with its value and its source.                                                                                                                                                                                     |
| `bootstrap contract`                                          | Print the versions of the JSON contract, its commands and the task ports.                                                                                                                                                                                  |
| `bootstrap catalog`                                           | Print the tools of the clone by category, with the categories and the packs.                                                                                                                                                                               |
| `bootstrap describe`                                          | Print the values, the selected tools, the members and the task ports; `--json` also gives the language servers (`lsp`) and the own packs (`packs`).                                                                                                        |
| `bootstrap lsp`                                               | Print the language servers of the selected tools; `--json` gives Claude's `lspServers` entries.                                                                                                                                                            |
| `bootstrap --version`                                         | Print the version.                                                                                                                                                                                                                                         |
| `bootstrap mac <command>`                                     | The same commands for the Mac, with `macos.toml`. `mac add pack` has no `--project`. `mac config` reads and writes `config_repo`, the own packages and the keys of the tools. No `mac settings`, `mac contract`, `mac catalog`, `mac describe`, `mac lsp`. |

Each writing command shows its change list first. `--dry-run` writes nothing,
and `--yes` writes without a prompt. For an agent, `--json` prints one JSON
envelope on stdout, on each command that `bootstrap contract` names. It never
prompts, so a writing command with `--json` needs `--yes` or `--dry-run`;
`sync` needs neither.
[`docs/design/cli.md`](docs/design/cli.md#the-command-line) has
the rules.

## Adopt in a repository

A repository uses this repository in two ways, in this sequence:

1. **Adoption and update, by an AI agent.** [`docs/sync/`](docs/sync/index.md)
   tells the agent how to apply the rules of this repository to a consumer
   repository, the first time and each time that the repository is not up to
   date. The agent selects the tools, gets the answers of their questions, and
   runs `bootstrap migrate`, `bootstrap add tool <tool…>` and, for each stack
   pack, `bootstrap add pack <pack…> --project <name>`.
   `docs/sync/index.md`
   has the general steps, one file for each tool in `docs/sync/tools/` tells
   when the tool is
   relevant and how to use it, and the files of the packs are in
   `docs/sync/packs/`: `base.md`, and `stack-packs.md` for all the stack packs.
   `docs/sync/vwf.md` is the entry point for the vwf plugin: vwf gives it the
   `init`, `add`, `remove`, `add plugins` and `remove plugins` instructions.
   `docs/sync/stackgen.md` moves a repository that the stackgen plugin shaped
   to the skills and the packs of `bootstrap`, one time.
2. **Sync, each time after that, by `bootstrap sync`.** The adoption installs
   the `setup:configs` task, which runs `bootstrap sync` and keeps the shared
   files equal to this repository.

Copy this prompt into an AI session in the consumer repository. It does the
first adoption, and it also brings an adopted repository up to date:

```text
Make this repository, each of its git submodules and each of its sibling
repositories get their shared files from bootstrap. Clone
git@github.com:virajp/bootstrap.git with --filter=blob:none into a temporary
directory. Read docs/sync/index.md in the clone, and do its steps in sequence. Read the other
files of docs/sync/ when index.md tells you to. Apply only what is relevant to
this repository. Ask me before each choice that docs/sync/ does not decide.
```

The owner of a Mac uses [`docs/setup/index.md`](docs/setup/index.md), not this
prompt.

## Layout

The shared files are in `repo/tools/`, one folder for each tool. The
`tools.toml` of a tool gives the path that each file of its `files/` and
`tasks/` folders gets in a repository. For example,
`repo/tools/git/tasks/git-merge-develop.py` here is
`.config/mise/tasks/git/merge/develop.py` in every repository whose core
branches have `develop`, because the `base` pack adds the `git` tool. The
`scripts/` folder of a tool holds its scripts, which the CLI runs from its
clone and never copies. This repository also syncs its own `base` pack.

The Mac tools are in `macos/tools/`, one folder for each tool, and their packs
are in `macos/packs.toml`. `macos/examples/macos.toml` is the sample values
file of the Mac side. The task `updateall:configs` of the Mac tool `mise` is
the entry of the Mac sync.

The sample values files are in `repo/examples/`.

The code of the CLI is in `cli/`: the Go module (`cmd/` and
`internal/`) and `VERSION`, the minimum version of the CLI that a clone needs.
This folder is not a tool, so the sync does not copy it to a repository.

A pack is a named group of tools in `repo/packs.toml`, or an own pack of a
repository in its `.config/bootstrap/packs.toml`. It has no files of its own,
and it is a shortcut of `bootstrap add pack <pack…> --project <name>`. The
command also records the pack in `packs` of the `[projects.<name>]` table of
`repo.toml`, and `macos.toml` keeps no record of a pack. A stack pack, for
example `typescript-library-effect`, adds the tools
and the values of one stack. `bootstrap migrate` adds the `base` pack to a new
values file:

<!-- dprint-ignore -->
```toml
[pack.base]
description = "The tools of each repository: ..."
mise = { required = true }
git = { required = true }
pre-commit = { required = true }
dprint = { required = true }
linter = { required = true }
gitleaks = { required = true }
grype = { required = true }
osv-scanner = { required = true }
python = { required = true }
vscode = {}
```

Each member is a default: `bootstrap add pack <pack…> --project <name>` writes a
`[tools.<name>]` table for each one. A member can also give values to its tool,
which the command
writes too. A key with the prefix `pack:` is a nested pack. In `base`
only, `required = true` marks a tool that `bootstrap remove tool <tool…>`
refuses, and that the sync always adds.
[`docs/design/packs.md`](docs/design/packs.md) has the rules.

Each tool folder has a `tools.toml` manifest:

```toml
# The Android SDK command-line tools.
default_envs = [
  "dev",
  "ci",
] # the environments when the values file gives no env
depends = [ "java", "kotlin" ] # tools added with this one
root_only = false # true: refused in a submodule; add pack skips it there

# The install entries of the tool. The sync writes each via = "mise" entry
# into [tools] of .config/mise/conf.d/android/mise.<env>.toml.
[install.android-sdk]
envs = [ "dev", "ci" ] # the allowed environments; the default is [ "dev" ]
version = "23"
via = "mise"
```

A tool with a structural change in its history also has the top-level key
`version = N` and the step `migrations/<N>.py`, which `bootstrap migrate` runs
(see [`docs/design/cli.md`](docs/design/cli.md#the-migration-scripts)). The
sync removes the prefix `mise.` from each other `[mise.*]` table:
`[mise.settings]` becomes `[settings]` of the generated file. The section
decides the environments that
get it. The sync computes the mise `depends` of each mise tool from `depends`
and `parent`. [`docs/design/mise.md`](docs/design/mise.md) has the full list and
an example.

A tool can also have the optional tables `[defaults]` (its values),
`[questions.<key>]` (the question for one value) and `[contributes.<tool>]`
(values for another selected tool). For example, a tool adds a hook to
`.config/pre-commit-config.yaml` with a contribution to `pre-commit`:

```toml
[[contributes.pre-commit.repos]]
id = "format"
repo = "local"

[[contributes.pre-commit.repos.hooks]]
entry = "mise x -- mise run code:format --fix"
id = "format"
language = "system"
name = "Format (mise run code:format)"
```

Each file of `files/` and `tasks/` has a `[files."<target>"]` or a
`[tasks."<path>"]` table:

```toml
[files."pnpm-workspace.yaml"]
mode = "seed" # copy, template, seed or merge
requires = [ "package.json" ] # exact paths; each must exist
source = "pnpm-workspace.yaml"
```

[`docs/design/tools.md`](docs/design/tools.md) has each key of a `tools.toml`,
of the `[files]` and `[tasks]` tables, and the scripts.

## How a repository syncs

1. `setup:configs` runs `bootstrap sync`. It fetches the branch `main` of
   `https://github.com/virajp/bootstrap.git` into a shared clone in the cache
   `${XDG_CACHE_HOME:-~/.cache}/bootstrap/`, copies that clone, and stops when
   the CLI is older than `cli/VERSION` of the clone.
2. It reads the values folder `.config/bootstrap/` of the repository: the
   facts of `repo.toml` and the `[tools.*]` tables of `tools.toml`,
   and adds the required members of the `base` pack and the `depends` of each
   tool. It writes an empty table for each required member that has none.
3. It merges the values of each tool, runs the derive and check scripts, and
   generates the mise config of each tool.
4. It writes each file of each tool. An owned file changes on each sync, a seed
   is written only when it is missing, and a shared file gets the bootstrap
   items and keeps the changes of the user.
5. After a sync without a failure, it removes each stale file, it writes
   `.config/bootstrap/repo-generated.tsv`, and it sets `bootstrap_commit` of
   `repo.toml` to the commit of its clone.

Between two syncs, the gate `code:lint:60-bootstrap` runs `bootstrap check` at
each commit that changes a values file of `.config/bootstrap/` (a `*.toml` file
other than the rendered `config-files.toml`), and with `code:lint --all`.
`bootstrap config get <key>` reads one value, and
`bootstrap config set <key> <value>` writes one, checked against the schema.

The sync needs `mise` and a git repository. It lists only the files that
changed, and it ends with one line of counts. Use `--dry-run` to see the changes
without writing them. Use `--verbose` of `setup:configs` to list each file,
also an unchanged one. The user config file `~/.config/bootstrap/config.toml`
sets the defaults of the CLI: the jobs, the cache, the URL and the clone.
`bootstrap settings` shows each setting and its source. The rules are in
`docs/design/`:

- [`cli.md`](docs/design/cli.md): the command line, the clone,
  the scripts, the write of one file, shared files, the header, the manifest and
  the stale rule, the values, `bootstrap_commit` and the exit codes.
- [`repo.md`](docs/design/repo.md): the entry tasks, members, the branch model,
  the protected branches, the pre-commit config, `bootstrap check` and its gate.
- [`mise.md`](docs/design/mise.md): the generated mise config, the environments
  `[install]`, `[install_env.<env>]`, `[overrides.install*]` and
  `[overrides.mise*]`.
- [`bootstrap-config.md`](docs/design/bootstrap-config.md): the files and keys
  of `.config/bootstrap/`, their schema, and the old forms.

A repository with an older form of the values, also the old file
`.config/bootstrap.toml`, runs `bootstrap migrate`: it runs the format steps
of `repo/migrations/` and the tool steps of the selected tools. When it exits
6, paste the prompt that it prints into an AI app. Until then, `sync` stops
with code 2 and the hint `run bootstrap migrate, then bootstrap sync`.

## Templates

A file with `mode = "template"` is a template. `bootstrap sync` renders it with
Go `text/template` and its own copy of the [gomplate](https://docs.gomplate.ca)
functions. The delimiters are `<% %>`. mise uses `{{ }}` and bash uses `[[ ]]`,
so both reach the output unchanged. The values come from the tools and from the
repository's `.config/bootstrap/`.
[`docs/design/cli.md`](docs/design/cli.md#templates) has the
rules, and
[`docs/design/repo.md`](docs/design/repo.md#the-template-context) has each value
of the context.

Example values, `.config/bootstrap/repo.toml`:

```toml
core_branches = [ "main", "develop" ]
environments = [ "dev", "ci" ]
format = 4
product_name = "my-product"
repo_name = "my-repo"
repo_url = "https://github.com/me/my-repo"

# The merge config of this repository.
[branches.main]
landing = "pr"
merge_from = [ "develop" ]

[branches.develop]
# direct-commit allows a direct commit to develop. main can allow it only when
# develop does.
landing = "direct-merge"

[commits]
scopes = [ "backend", "web" ]

[worktree]
files = [ ".config/mise.local.toml" ]

[members.backend]
folder = "projects/backend" # optional; the default is the name
label = "Backend"
type = "folder"
```

and `.config/bootstrap/tools.toml`:

```toml
format = 4

[tools.claude]
# The Claude Code plugins that setup:ai of the claude tool installs.
[tools.claude.plugins.user]
"taste-skill@taste-skill" = "Leonxlnx/taste-skill"

[tools.fnox]

[tools.git]

[tools.github]

[tools.mise]

[tools.node]
env = [ "dev", "ci" ] # optional; without it, the default_envs of the tool
```

## Shared files

`.gitignore`, `.config/pre-commit-config.yaml`, `dprint.jsonc` and
`.vscode/extensions.json` are shared files. The sync adds the items of the
selected tools, and keeps each item that you add to the file: own lines, own
hook blocks, own excludes, own extensions. A removed bootstrap item comes back
at the next sync, unless `tools.toml` has an override for it:

```toml
[tools.git.files.".gitignore"]
"*.log" = { "$mode" = "remove" }

[tools.pre-commit.files.".config/pre-commit-config.yaml".repos]
"conventional-commits" = { "$mode" = "remove" }
```

[`docs/design/cli.md`](docs/design/cli.md#shared-files) has the
rules.

## Tests

The tests are Go tests. The unit tests of the engine are in `cli/`, and the
end-to-end tests are in `e2e/`, a Go module at the root of the repository. The
end-to-end tests run `bootstrap`, built from the working tree's `cli/`, with
the working tree's `repo/` and `macos/`, against scratch consumers and
scratch homes, in parallel. They need no network when gomplate, jq, yq, uv and
the latest Python are installed, except `test:60-python`: it asks
`mise latest python` for the newest Python minor, and its first run installs
Python 3.11 or that minor when one is missing.

`mise run test` runs `go vet`, a `gofmt` check and all the tests, with
gotestsum. `go test` runs a package again only when its code or one of the
files that it reads changed, so a run after a small change takes seconds.
`mise run test --all` runs each test again. Each run writes its JSON log to
`~/.local/state/bootstrap/test-runs/` and prints the slowest tests. Then
`test:60-python` runs the end-to-end packages that run a Python task on Python
3.11 and on the newest minor, each with its own Go build cache. It skips the
minor of the `python3` of PATH, which the run before it used. It writes no log
and prints no slowest tests. No hook
runs a test: run `mise run test` by hand before you commit.

## Change a shared file

1. Change the file in `repo/tools/<tool>/`, and push to `main`.
2. In each repository, run `mise run setup:configs` on a core branch. It
   commits the sync and lands it on that branch. On another branch, it syncs
   in place and leaves the changes uncommitted.
