# mise design

This document describes the way mise will be used across all projects. It is the
base tool which is required in all repos and is expected to be already installed
in the machine before setting up with `bootstrap`. It holds the mise generator
of
both sides, the `[install]` table, the environments, `[overrides.mise*]` and
`[overrides.install*]`, `zz-install`, `zz-repo` and `zz-macos`, and the tasks.

See also: [tools.md](tools.md), [packs.md](packs.md),
[cli.md](cli.md) for the stale rule,
[repo.md](repo.md), [mac.md](mac.md) and
[bootstrap-config.md](bootstrap-config.md). The exit code of each rule that
stops the sync is in
[cli.md](cli.md#the-exit-codes).

## Rules

- In a repository, `mise` is ONLY used in the environments of `env_names`
  (see [tools.md](tools.md#the-mise-keys)). The Mac
  side
  has no environments
- `mise` configuration is always stored in `.config/` folder

## Usage

Mise will be used to manage tools, environments, and tasks consistently across
all projects

## Repository Types

### Polyrepo

Mise setup is straight forward in polyrepos, where each repository is
independent and contains its own tools and configuration

### Monorepo

A monorepo setup will be very similar to that of polyrepo, with the main
difference being that all tools and configurations are common for all projects
in the monorepo

### Repos with Submodules

In repositories with submodules, mise setup requires careful handling to ensure
that each submodule's tools and configurations are correctly integrated.

- Each repository (root as well as submodules) will have it's own `mise`
  configuration
- Root repo will have tasks that can call tasks in submodules as needed
- The root repo or submodule can be either a polyrepo or a monorepo

## Design Overview

Mise configuration are generated from templates and each tool will have its own
configuration section in the `tools.toml` file. The sync process reads these
sections and generates the necessary mise configuration files accordingly.

## The parts of the design

mise has three jobs in a consumer repository:

| Job          | Files                                                  |
| ------------ | ------------------------------------------------------ |
| Tools        | `[install."<key>"]` entries with `via = "mise"`        |
| Environments | `.config/mise.toml` and `.config/mise/conf.d/`         |
| Tasks        | The task scripts in `.config/mise/tasks/` of each tool |

A tool never ships a mise config file, except the two `mise` tools (see
[The `[mise.*]` sections](#the-mise-sections)). It writes its mise config in the
`[mise.*]` tables of its `tools.toml`, in mise syntax. The sync generates the
mise files from these tables.

## The files in a consumer repository

```text
.config/
├── bootstrap/                      # the values folder; the sync reads it
│   ├── repo.toml                   # the facts of the repository
│   ├── tools.toml                  # the tools and their values
│   └── repo-generated.tsv          # the manifest
├── mise.toml                       # synced; the only file for every environment
└── mise/
    ├── conf.d/
    │   ├── <tool>/mise.<env>.toml  # generated from repo/tools/<tool>/tools.toml
    │   ├── zz-install/mise*.toml   # generated from the own [install] of tools.toml
    │   └── zz-repo/mise.<env>.toml # seeds; the repository owns them; loads last
    └── tasks/
        ├── _scripts/               # libraries, not tasks
        ├── code/                   # code:* tasks
        └── setup/                  # setup:* tasks
```

| File                                             | Kind      | Owner          | Loads when                  |
| ------------------------------------------------ | --------- | -------------- | --------------------------- |
| `.config/mise.toml`                              | Template  | `mise`         | Always                      |
| `.config/mise/conf.d/<tool>/mise.<env>.toml`     | Generated | `<tool>`       | `MISE_ENV` includes `<env>` |
| `.config/mise/conf.d/zz-install/mise.toml`       | Generated | `mise`         | Always                      |
| `.config/mise/conf.d/zz-install/mise.<env>.toml` | Generated | `mise`         | `MISE_ENV` includes `<env>` |
| `.config/mise/conf.d/zz-repo/mise.<env>.toml`    | Seed      | The repository | `MISE_ENV` includes `<env>` |

Each file in `.config/mise/conf.d/` is for one environment: `mise.<env>.toml`.
mise
loads it only when `MISE_ENV` includes that environment. Without `MISE_ENV`, no
file
in `conf.d/` loads, except `conf.d/zz-install/mise.toml`. In a repository, no
tool ships or generates a
`conf.d/<tool>/mise.toml`. The one exception is
`conf.d/zz-install/mise.toml`, which holds the own `[install]` entries with no
`envs` (see [The own entries](#the-own-install-entries)). Only the `macos` side
of the generator writes that name for a tool.
See
[The two sides](#the-two-sides-of-the-generator).

The folder that the owner customizes is in
[`zz-repo` and `zz-macos`](#zz-repo-and-zz-macos).

## Environments

The consumer selects its environments with `environments` in the values file.
The names are `env_names`, and the main environment is `main_env`, of the
`mise` tool of `repo/tools/` (see [tools.md](tools.md#the-mise-keys)), which
declares the names `dev` and `ci` and the main environment `dev` of this table.
A catalog where no tool declares them has no environments: the sync writes no
`mise.<env>.toml`.

| Environment | Rule      | Use                                      |
| ----------- | --------- | ---------------------------------------- |
| `dev`       | Necessary | Local development. Each tool is in `dev` |
| `ci`        | Optional  | The CI build and the examination of code |

Any other name stops the sync. `bootstrap` is only for the names of
`env_names`: a
`tools.toml` names only these in `default_envs` and `envs`, and any other
name
stops the sync. The main environment is necessary. The sync ignores each
environment that
`environments`
does not select. Without `environments`, the sync uses the main environment
only and logs a
warning. Without `main_env` in the catalog, it uses no environment and logs no
warning.

The sync and `check` read the names from the catalog, so they open it before
they read `environments`. See [cli.md](cli.md#the-json-contract) ("The stages
of `check`").

## `.config/mise.toml`

`min_version`: The minimum version of the mise cli required by the
consumer repository. It is not set now. When it is set, it must be continously
upgraded as new versions of the mise configuration are released.

The template is `repo/tools/mise/files/.config/mise.toml.tmpl`. It is the only
file
for every environment.
It holds the shared `[settings]` and the `[env]` values `REPO_NAME` and
`MEMBERS` (the
folders of the members, see [repo.md](repo.md#the-template-context)). No task
reads `MEMBERS`: the tasks read the members with `bootstrap config get`.

| `[settings]` key               | Value                         |
| ------------------------------ | ----------------------------- |
| `activate_aggressive`          | `true`                        |
| `all_compile`                  | `false`                       |
| `env_shell_expand`             | `true`                        |
| `gpg_verify`                   | `true`                        |
| `lockfile`                     | `false`                       |
| `minimum_release_age`          | `"10h"`                       |
| `minimum_release_age_excludes` | `["github:virajp/bootstrap"]` |

The `mise` tool also ships each of these keys except
`minimum_release_age_excludes` in `[mise.settings]` of its `tools.toml`, with
the same values. A comment at each of the two places names the other, because
the values must agree. The sync writes them in each
`conf.d/mise/mise.<env>.toml`, which wins over `.config/mise.toml`. Thus a
repository changes them in `[overrides.mise.settings]`, or for one environment
in `[overrides.mise_env.<env>.settings]`. Without `MISE_ENV`, no
`mise.<env>.toml` of `conf.d/` loads, and only the values of
`.config/mise.toml` apply.
`minimum_release_age_excludes` is not in `[mise.settings]`, because mise adds
the items of each file together.

> As of now, we will NOT be supporting `monorepo_root` and `[monorepo]`
> The repository puts its own `[env]` values, which no tool ships, in the
> `zz-repo` seeds. `REPO_NAME` and `MEMBERS` come from `repo.toml`: see
> [`zz-repo` and `zz-macos`](#zz-repo-and-zz-macos).

> `.config/mise.toml` does not set `os`. The `mise` tool sets `os = "macos"` in
> `dev`
> and `os = "linux"` in `ci`, with `[mise_env.<env>.settings]` tables.

## The mise config of a tool

### The `[mise.*]` sections

A tool does not ship mise files. The exceptions are the `mise` tool of
`repo/tools/`, with `.config/mise.toml.tmpl` and the `zz-repo` seeds, and the
`mise` tool of `macos/tools/`, with the user-level
`~/.config/mise/config.toml` and `~/.config/mise/miserc.toml`. `config.toml` has
the top-level key `min_version`, which no `[mise.*]` section holds.

A tool writes its mise config in `[mise.*]`
tables of its `tools.toml`, in mise syntax, and its mise tools in
`[install."<key>"]` entries with `via = "mise"` (see
[The `[install]` table](#the-install-table)). The sync removes the prefix
`mise.` and writes each table into `.config/mise/conf.d/<tool>/mise.<env>.toml`
as a normal mise section: `[mise.settings]` becomes `[settings]`, `[mise.env]`
becomes `[env]`, and `[mise.shell_alias]` becomes `[shell_alias]`. The
generator is the package `internal/misegen` of the engine. It finds the
environments of each tool, examines `[overrides.mise*]`, builds the output and
writes it. The template reads the `BOOTSTRAP_MISE_*` environment variables.

The generator writes the TOML in the style of the dprint config of bootstrap,
with the template function `data.ToTOMLFlat`: no indent, sorted keys, and arrays
as `[ "a", "b" ]`. The Mac sync does not format its files with dprint. Thus a
repository that commits the generated files, for example through a link into
`macos-setup`, needs no dprint exclude for them.

These parts stay in the repo front-end (`internal/repo`):

- The records of the generated files, for the file loop and the manifest.
- The read of `environments`, and the check of the `env` of each entry of the
  values file.
- The read of each `tools.toml` of the clone, and the search for the tool that
  defines a mise tool.
- The call of the generator with the side `repo`.

The sync sorts each `[mise.<section>]` table into one of three classes:

| Class    | Sections                                                                                                                                                                     | Goes to                                      |
| -------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------- |
| Entry    | `tools`, `tool_alias`, `plugins`                                                                                                                                             | The environments of each entry               |
| Folder   | `settings`, `env`, `tool_config`, `task_config`, `task_templates`, `doctor`, `deps`, `oci`                                                                                   | Each environment where the folder has a tool |
| Dev only | `vars`, `secrets`, `redactions`, `shell_alias`, `hooks`, `watch_files`, `daemons`, `daemon_groups`, `daemons_settings`, `daemon_providers`, `tasks`, `bootstrap`, `dotfiles` | The main environment (`main_env`) only       |

`[mise.bootstrap.*]` and `[mise.dotfiles]` are dev only, like `[tasks]`, because
CI is not a machine to provision. "Dev only" is the main environment:
`main_env`.

The `[install."<key>"]` entries with `via = "mise"` are the `tools` section of
the Entry class: the sync writes each into `[tools]` of
`conf.d/<tool>/mise.<env>.toml`. A tool has no `[mise.tools]` table: the sync
stops on it with `[mise.tools] is the old table - write each mise tool as
[install."<key>"] with via = "mise"`.

A `[mise_env.<env>.<section>]` table adds content to one environment only. Its
section must be in one of the three classes, except `tools`. The sync writes it
only when the tool is in that environment. If `[mise.<section>]` has the same
section, the sync merges the two, and `[mise_env.<env>.<section>]` wins on a key
that is in both. It can add a dev-only section. An
`[install_env.<env>."<key>"]` entry holds a mise tool that is only in that
environment, and its tool gets no `envs` check for it. For example,
`kotlin-lsp` of `kotlin` is in `[install_env.dev]`, so `kotlin` can be in `ci`.
An `[install_env.<env>]` entry can have `requires_found`: the sync writes the
entry only when the list is met, and does not write the key. For example, the
dev pin of the TypeScript server of `node` needs a `package.json` or a
`tsconfig.json`. A `[mise_env.<env>.tools]` table stops the sync with
`[mise_env.<env>.tools] is the old table - write each mise tool as
[install_env.<env>."<key>"] with via = "mise"`.

Any other section stops the mise config of that tool. The sync keeps
the
existing `conf.d` files of that tool, and it still syncs the other files of the
tool.

A derive script of a tool can return a `mise` and a `mise_env` table. They merge
into the mise config of that tool before `[overrides.mise*]`. For example, the
derive script of `mise` returns `mise.shell_alias` with the aliases
`setup-all` and `setup-<member>` of a repository with submodule or sibling
members that have a `[members.<name>]` table. See
[cli.md](cli.md#the-scripts-of-a-tool).

#### An example

The `node` tool is in `dev` and `ci`. Its `tools.toml` has:

```toml
[mise.settings] # folder class: dev and ci
node.compile = false
npm.package_manager = "aube"

[mise.env] # folder class: dev and ci
_.path = { path = "node_modules/.bin", tools = true }
```

The `pnpm` tool is also in `dev` and `ci`. Its `tools.toml` has:

```toml
[mise.shell_alias] # dev only: an alias is for a person at a terminal
npx = "pnpm exec"
```

So `conf.d/node/mise.dev.toml` and `conf.d/node/mise.ci.toml` each get
`[settings]` and `[env]`. `conf.d/pnpm/mise.dev.toml` gets `[shell_alias]`, and
`conf.d/pnpm/mise.ci.toml` does not get it.

The `mise` tool selects the binaries of the host with one table for each
environment:

```toml
[mise_env.dev.settings]
os = "macos" # a developer works on macOS

[mise_env.ci.settings]
# bootstrap is for a developer machine only
disable_tools = [ "github:virajp/bootstrap" ]
os = "linux" # CI runs on Linux
```

So `conf.d/mise/mise.dev.toml` gets `os = "macos"`, and
`conf.d/mise/mise.ci.toml` gets `os = "linux"` and `disable_tools`. A CI that
also loads `dev` (`MISE_ENV=dev,ci`) gets the dev pin of `bootstrap`, and
`disable_tools` of the `ci` layer, which mise merges last, keeps the CLI out
of CI. A task that runs in CI reads a value of a tool with `tool_value` of
`helpers.py`, which reads `tools.toml` directly, not with `bootstrap_get`.

mise loads a `conf.d/*/mise.<env>.toml` only when `MISE_ENV` includes that
environment. It loads the folders in name order, and `conf.d/zz-repo/` loads
last. Thus mise lets a value in the repository's own `zz-repo/mise.<env>.toml`
win over the value of each tool. But the check script of the `mise` tool
refuses such a value when the repository can set it in `.config/bootstrap/`:
see [The rule of `zz-repo`](#the-rule-of-zz-repo).

### `<% %>` in a `[mise.*]` string

A `[mise.*]` string can hold `<% %>`. When the `tools.toml` of a tool contains
`<%`, the engine renders that file as a template into a temp copy. The
generator reads the copy, so the generated file holds the rendered value. The
overrides of the values file are not rendered.

The render context is the same on both sides:

| Key        | Value                                                                                                              |
| ---------- | ------------------------------------------------------------------------------------------------------------------ |
| `.config`  | The values of the tool                                                                                             |
| `.all`     | The values of each selected tool                                                                                   |
| `.env`     | `HOME` and `USER`                                                                                                  |
| `.install` | The entries of the selected tools and the own entries, by via (see [The `.install` context](#the-install-context)) |

`.install` is also in the context of a `[contributes.<tool>]` template and of a
file template, so that template renders the same here and in the merge of the
values (see
[tools.md](tools.md#the-defaults-questions-and-contributes-tables)). An
`[install]` key or value that cannot render stops the sync with code 2.

An expression sits inside a TOML basic string (`"..."`), and each string literal
inside the expression is a Go raw string in backticks:

```toml
[mise.env]
GIT_NAME = "<% required `git needs a name` .config.name %>"
```

A key that is missing reaches `required` as a nil, and `required` fails the
render. A plain `.config.x` writes the text `<no value>`, and the engine rejects
a copy that holds this text. A function that does not accept a nil, for example
`len`, also fails the render. Each other use of the key renders without an
error:
``.config.x | default `d` `` gives `d`, `if .config.x` takes the false branch,
and `print .config.x` writes `<nil>` in the value.

Each of these failures stops the mise config of that tool. The
existing `conf.d` files of the tool stay, and the other tools continue.
`<shown>` is `<tools root>/<tool>/tools.toml`, for example
`repo/tools/node/tools.toml`.

| Failure                                  | Message                                                                 |
| ---------------------------------------- | ----------------------------------------------------------------------- |
| A `required` or `test.Fail` check        | `<shown>: cannot render: <message>`                                     |
| An expression uses a key that is missing | `<shown>: cannot render: an expression has no value - a key is missing` |
| The rendered copy is not valid TOML      | `<shown>: not valid TOML after render: <message>`                       |
| The copy has other key paths             | `<shown>: a rendered value changes the keys of the file`                |

A raw file that is not valid TOML does not follow this rule. On the `repo` side,
the front-end reads each `tools.toml` of the clone before any render, so the
whole sync stops with `cannot read repo/tools/<tool>/tools.toml`. The
message `<shown>: not valid TOML before render: <message>` comes only from a
direct call of the generator, as in the tests of `internal/misegen`.

The rendered copy must have the same key paths as the raw file, so a rendered
value cannot add a key or a table. The one exception is a key of `[install]`:
it can hold `<% %>`, and its rendered name can differ from the raw key, for
example the cask of a channel
(`[install."firefox<% with .config.channel %>@<% . %><% end %>"]` with
`via = "cask"`). The `via` of an entry can also hold `<% %>`. The table must
keep the same number of keys and the same paths below each key, so a render
cannot add or remove an entry. Two keys with one via that render to one name
stop the render with the same message. See
[tools.md](tools.md#the-defaults-questions-and-contributes-tables) for
`[choices]`, which limits the values of such a key.

The values file is trusted. Its writer can already add mise config directly, so
the key-path check is the whole check. A rendered value that replaces a fixed
value and keeps the key paths equal is not a defect. A key that yq and gomplate
read differently is not a defect either.

### The two sides of the generator

The generator takes a side: `repo` or `macos`. Any other value is a usage
error. The `repo` side writes one
file for each environment. The `macos` side writes one file for each tool and
refuses environments.

| Rule                            | `repo`                                                                 | `macos`                                                                   |
| ------------------------------- | ---------------------------------------------------------------------- | ------------------------------------------------------------------------- |
| Output                          | `conf.d/<tool>/mise.<env>.toml`, one for each environment              | `conf.d/<tool>/mise.toml`, one for each tool with content                 |
| Dev-only sections               | Only in the main environment (`main_env`)                              | Written, because the Mac uses no environments                             |
| `[mise_env.*]`                  | Valid                                                                  | A manifest error                                                          |
| `[install_env.*]`               | Valid                                                                  | A manifest error                                                          |
| `via` other than `"mise"`       | A manifest error                                                       | Valid when a selected tool declares `[installers.<via>]`                  |
| `envs` of a mise tool           | Valid                                                                  | A tool error                                                              |
| `requires_found` of a mise tool | Valid                                                                  | A tool error                                                              |
| `[overrides.mise.*]`            | Valid                                                                  | Valid. An override cannot add a key (see [The overrides](#the-overrides)) |
| `[overrides.mise_env.*]`        | Valid                                                                  | A values-file error                                                       |
| `[overrides.install.*]`         | Valid                                                                  | Valid                                                                     |
| `[overrides.install_env.*]`     | Valid                                                                  | A values-file error                                                       |
| Own `[install]`                 | `conf.d/zz-install/` (see [The own entries](#the-own-install-entries)) | The own config of `zz-macos`, and the Brewfile                            |
| Own `[install_env.*]`           | `conf.d/zz-install/mise.<env>.toml`                                    | A values-file error                                                       |
| Override comment                | `# override: .config/bootstrap/tools.toml`                             | `# override: macos.toml` (the file name only)                             |

After a tool error, the files of that tool stay, the other tools continue, and
the run fails. A values-file error stops the whole run before any write. A
manifest error also stops the whole run before any write, for each tool of the
clone, selected or not. See [tools.md](tools.md#the-toolstoml-file).

### The own config of a values file

The own config, only on the `macos` side, writes the `[mise.*]` tables
and the own `[install]` entries with `via = "mise"` (as `[tools]`)
of the values file into `conf.d/<own folder>/mise.toml`: `own_folder` of
`[runner]` of the Mac `mise` tool. Without `own_folder`, `[mise.*]` tables in
the values file stop the sync with an error that names `[runner]`
`own_folder`. It
uses the same section
list. The header is:

```text
# Synced from bootstrap: macos.toml [mise]. Do not edit this file.
# The next sync replaces it, and a manual change is lost.
```

A `<% %>` string renders with `.all` and `.env`, and has no `.config`.
`[overrides.mise.*]` does not apply to this file. A values file without a
`[mise]` table and without an own `[install]` entry with `via = "mise"` gets no
file. An own entry of another via goes only into `.install` (see
[The `.install` context](#the-install-context)), and so into the Brewfile of
the `homebrew` tool.

### The `[install]` table

Each thing that a tool installs is one `[install."<key>"]` entry of its
`tools.toml`, on both sides. The key is the native name: a mise tool key (for
example `npm:typescript-language-server`), a Homebrew formula or cask (for
example `google-chrome@beta`), or an App Store id. `via` names the installer
and is necessary:

| `via`                 | Installer                                                                                   | Side       |
| --------------------- | ------------------------------------------------------------------------------------------- | ---------- |
| `"mise"`              | mise: the sync writes the entry into `[tools]` of the mise config                           | Both sides |
| The via of a Mac tool | The tool that declares `[installers.<via>]` (see [tools.md](tools.md#the-installers-table)) | Mac only   |

`via = "mise"` is the one via that the engine knows. The `homebrew` tool of
`macos/tools/` declares `formula` and `cask`, and the `mas` tool declares
`mas`. A repo tool installs only through `"mise"`. An entry with a via that no
selected tool declares stops the sync with code 2.

An entry is identified by its key and its via together: `node` with
`via = "formula"` and `node` with `via = "mise"` are two entries. Two selected
tools with the same key and the same via on one side stop the catalog check
with code 2 and name both tools.

Each other key of an entry passes through: to `[tools]` of the mise config for
`via = "mise"`, and to `.install` (see
[The `.install` context](#the-install-context)) for each via. An entry with
`via = "mise"` has the mise keys of the tool, for example `version`, and two
keys for the sync:

| Key              | Meaning                                                                                                                                         |
| ---------------- | ----------------------------------------------------------------------------------------------------------------------------------------------- |
| `envs`           | The environments that the mise tool allows. The default is the main environment, `["dev"]`. Not written. Repo side only.                        |
| `requires_found` | A list of file names. The sync writes the entry only when it finds any one of the names at the root or down to 4 folders below it. Not written. |

`[install_env.<env>."<key>"]` holds an entry for the environment `<env>` only,
with `via = "mise"`, on the repo side only. Its keys are the keys of an
`[install]` entry without `envs`.

An entry has no `depends`: the sync computes it, and a
written `depends` stops the sync. Each mise tool depends on the mise tools of
the selected tools in `depends` and `parent` of its tool, and on the mise tools
above it in the same `tools.toml`. The sync writes the computed `depends`, so
mise installs the tools in that order.

A file that follows the same condition, for example the task of that mise tool,
states it in its own `[files]` table. See [tools.md](tools.md#the-files-table).
`envs` is only for `[install]`. `requires_found` is also valid in an
`[install_env.<env>]` entry, with the same meaning, but `requires` or
`files` there stops the sync. An install entry has no
list of
files. For example, `python` installs `ruff` only with a `pyproject.toml`, and
it writes
`code:lint:70-ruff` only with a `pyproject.toml`, because the table of that task
has
`requires_found = ["pyproject.toml"]`. The search is in
[repo.md](repo.md#requires_found).

### The `.install` context

A template of a tool gets `.install`: a map from each via to a map from the
rendered key to the properties of the entry, without `via`. It holds each
`[install]` entry of the selected tools, with the overrides of the values file
(see [The overrides](#the-overrides)), and each own `[install]` entry of the
values file. It does not hold an `[install_env]` entry. For example, the
`homebrew` tool renders its Brewfile from `.install.formula`, `.install.cask`
and `.install.mas`, and a `chromium` contribution reads the `appdir` of its
cask with `index .install.cask "google-chrome"`.

### The own install entries

A repository writes a mise tool that no selected tool ships in the own
`[install."<key>"]` or `[install_env.<env>."<key>"]` of
`.config/bootstrap/tools.toml`, with `via = "mise"`. The sync renders these
entries into the folder that `own_install_folder` of `[runner]` of the `mise`
tool names, `zz-install`:

- An own `[install]` entry with no `envs` goes into
  `conf.d/zz-install/mise.toml`, which mise loads in each environment.
- An own `[install]` entry with `envs` goes into
  `conf.d/zz-install/mise.<env>.toml` of each of its environments that the
  values file selects.
- An own `[install_env.<env>]` entry goes into
  `conf.d/zz-install/mise.<env>.toml`.

Each file has only `[tools]`, and the manifest rows of its files name the
`mise` tool. `zz-install` sorts before `zz-repo`, so the seeds of `zz-repo`
still load last. Own entries with no selected tool that declares
`own_install_folder` stop the sync with code 2.

The key and the via identify an entry across the scopes `[install]` and
`[install_env.<env>]`. An own entry with the key and the via of an entry of a
selected tool stops the sync and `bootstrap check` with code 2 when the
environments of the two entries overlap. The environments of an entry are the
environments of the entry itself, where the sync writes it, not the
environments of its tool or of the repository:

- An `[install_env.<env>."<key>"]` entry has the one environment `<env>`.
- An `[install."<key>"]` entry with no `envs` has each environment.
- An `[install."<key>"]` entry with `envs = [...]` has exactly those
  environments. `envs = []` has no environment and overlaps nothing.

Two entries overlap when they share an environment, or when one has each
environment and the other has at least one environment. An own entry that
does not overlap stays, and installs as an own entry. When both are
`[install]` entries with `envs` that do not overlap, the `.install` context
keeps the entry of the tool, and the sync writes both into the mise config,
each in its environments.

The fix names the override of the scope of the overlapping tool entry: the
same scope, else `[install]`, else the first environment:

```text
.config/bootstrap/tools.toml: [install."node"]: the selected tool repo/tools/node ships it - use [overrides.install."node"]
.config/bootstrap/tools.toml: [install_env.dev."node"]: the selected tool repo/tools/node ships it in [install."node"] - use [overrides.install."node"]
.config/bootstrap/tools.toml: [install."node"]: the selected tool repo/tools/node ships it in [install_env.dev."node"] - use [overrides.install_env.dev."node"]
```

The first form is for the same scope; for an own `[install_env.<env>]` entry
and a tool entry of the same environment, its fix is
`[overrides.install_env.<env>."<key>"]`.

On the Mac side an own `[install]` entry of `macos.toml` replaces the entry of
a selected tool with the same key, the same via and the same scope.

### The environments of a mise tool

The sync calculates the environments of each tool in this sequence. Each
mise tool gets the environments of its tool.

1. A tool of a `[tools.<folder>]` entry gets its `env`, else the
   `default_envs` of its `tools.toml`. A required member of the `base` pack
   without a table gets its own `default_envs`. An `env` name that is not in
   `environments`, an empty `env`, or an `env` item with a space stops the sync.
2. Each dependency gets the environments of the tool that needs it: a tool of
   the `depends` key. The sync repeats this step until nothing changes. A
   dependency without a table does not get its own `default_envs`. For example,
   `add tool kotlin` gives `java` only `dev`, the environment of `kotlin`. For a
   JDK in CI, set `env` of `kotlin`, or run `bootstrap add tool java`.
3. The sync keeps only the environments that the values file selects.
4. Each tool must be in the main environment (`main_env`). An
   `env` without it stops the sync. A
   `default_envs` without it also
   stops the sync.
   The sync examines the `default_envs` of each tool of the clone, also of a
   tool that the values file does not select, so the tests of `bootstrap`
   find it first.
5. The `envs` of each mise tool must include each environment of its tool. If
   not, the sync stops. The message names the cause: the
   `default_envs`, the `env` of the values file, or the tool that needs the
   dependency. For example, if `node` has
   `envs = ["dev", "ci"]` and needs `pnpm` with `envs = ["dev"]`, a consumer
   with `ci` gets this error. The error shows a wrong `envs` in a `tools.toml`
   of `bootstrap`, so the tests of `bootstrap` must find it first.

### The dependencies between tools

A tool gets other tools with the `depends` key of its `tools.toml`. For example,
`kotlin` has `depends = ["java"]`, so the sync adds the tool `java`. The sync
resolves the tools depth first. A dependency comes before the tool that needs
it. The mise `depends` of each mise tool come from `depends` and `parent`: see
[The `[install]` table](#the-install-table).

Two tools must not define the same `[install]` entry: the same key with the
same via. The sync reads all the `tools.toml` files of `bootstrap`, also the
files of the tools that are not selected, and stops for a duplicate, on each
side.

### The generated files

The sync writes one file for each selected environment that has content:
`.config/mise/conf.d/<tool>/mise.<env>.toml`. The folder is the name of the
tool. Each file starts with the bootstrap header. There is no `_base` folder,
because `base` is a pack, not a tool. See [packs.md](packs.md#the-base-pack).

- If a tool ships a `conf.d/*/mise.<env>.toml` file and also generates it, the
  sync stops for that tool.
- The sync skips a shipped `conf.d/*/mise.<env>.toml` of an environment that
  the consumer does not select.
- The stale rule removes a `conf.d/*/mise*.toml` with the bootstrap header that
  the manifest lists and this run does not write. Thus a removed tool,
  environment
  or folder disappears from consumers. See
  [cli.md](cli.md#the-manifest-and-the-stale-rule).

The header of a generated file names `<tools root>/<tool>/tools.toml`, for
example
`repo/tools/node/tools.toml`. Each mise tool comes from a bootstrap tool. A tool
that a
repository needs gets added to a tool in `repo/tools/`, or becomes a new tool,
for
example `doppler`.

### The overrides

`[overrides]` of the values file replaces the defaults of the tools.

- `[overrides.mise.<path>]` applies to each environment, and
  `[overrides.mise_env.<env>.<path>]` to one environment, where it wins.
  `<path>` is the
  path below `[mise]` or `[mise_env.<env>]` of a `tools.toml`, without the tool
  name.
- The sync applies it to each selected tool with a value at that path. A table
  merges
  key by key; any other value replaces the default. An override replaces only a
  key that a
  selected tool has: it cannot add a key.
- `[overrides.install."<key>"]` changes the properties of the `[install]`
  entry `<key>` of a selected tool, on each side, and
  `[overrides.install_env.<env>."<key>"]` the `[install_env.<env>]` entry
  `<key>`, on the repo side only. A string is the version: the sync changes it
  to `{ version = <string> }`. A table merges over the properties of the entry.
  For example, `[overrides.install."slack"]` with `appdir = "/Applications"`
  over the cask entry `slack` gives the entry an `appdir`. An override changes
  only the entry of a selected tool, never an own entry: the owner edits an own
  entry directly.
- These stop the sync: a path that no selected tool has, a key of
  `[overrides]` other than `mise`, `mise_env`, `install` and `install_env`, an
  environment outside `environments`, and the `envs`, the `depends`, the
  `requires`, the `requires_found` or the `files` of a mise tool. An install
  override that sets `via`, or that names a key that no selected tool has,
  also stops the sync with code 2: the via of an entry is fixed. The old paths
  `[overrides.mise.tools]`, `[overrides.mise_env.<env>.tools]` and the
  packages path of `[overrides.mise.bootstrap]` stop the sync, and the
  message names the new path.
- Each overridden line gets an `# override: <values file>` comment.
- The sync examines the overrides before any write. `bootstrap check`
  examines
  their
  structure, without the check of each path. The Mac side examines each path
  against the rendered copy of each `tools.toml`, so an override at a rendered
  template key is found. The repo side examines the raw file.
- The overrides are not rendered.

The Mac side has only `[overrides.mise.*]` and `[overrides.install.*]`. See
[The two sides](#the-two-sides-of-the-generator). An override of a shared file
is different: see [cli.md](cli.md#overrides-of-a-shared-file).

### `zz-repo` and `zz-macos`

mise loads the folders of `conf.d/` in name order, and a later folder wins.
The name of the own folder of a side is `own_folder` of `[runner]` of its `mise`
tool (see [tools.md](tools.md#the-mise-keys)): `zz-repo` and `zz-macos`, the
names of this table. A side where no tool declares it has no own folder.

| Folder     | Side    | Owner          | Files                                                                                                                   |
| ---------- | ------- | -------------- | ----------------------------------------------------------------------------------------------------------------------- |
| `zz-repo`  | `repo`  | The repository | The `mise` tool ships the seeds `zz-repo/mise.<env>.toml`, for example for the own `[env]` values of the repository.    |
| `zz-macos` | `macos` | The user       | The sync generates `zz-macos/mise.toml` from `[mise.*]` of `macos.toml`. See [below](#the-own-config-of-a-values-file). |

Each name sorts after each tool folder, so the config of the owner wins over the
config of
each tool. A tool folder that has that name, or whose name sorts after it in
byte order,
stops the sync. The sync writes a seed only when it is missing.

#### The rule of `zz-repo`

mise loads `conf.d/zz-repo/` last, so a key there also wins over an override of
`tools.toml`, with no message. Thus the check script of the `mise` tool,
`repo/tools/mise/scripts/check`, refuses a key of `zz-repo` that the repository
can set in `.config/bootstrap/`. The engine does not change: the sync runs the
script from the clone before it writes a file, and `bootstrap check` runs it in
its stage `scripts`. The rule is for the repo side only: `zz-macos` and the
other mise files of a repository do not change.

The script examines `[tools]`, `[env]` and `[settings]` of each
`zz-repo/mise.<env>.toml`. It does not examine `zz-repo/mise.toml`, because the
`mise.<env>.toml` files of bootstrap and `.config/mise.toml` win over it. It
does not examine `mise.local.toml` and `mise.<env>.local.toml`, because
`.gitignore` ignores them, so they are personal.

`zz-repo` keeps only `[env]` and `[settings]`. The own mise tools of a
repository go in the own `[install]` and `[install_env.<env>]` of
`.config/bootstrap/tools.toml` (see
[The own install entries](#the-own-install-entries)). The repo format step 4
moves each own `[tools]` entry of `zz-repo` there (see
[cli.md](cli.md#the-migration-scripts)). The step also moves each `[env]` or
`[settings]` key of `zz-repo/mise.<env>.toml` that a selected tool ships for
`<env>`, as this script compares it, to `[overrides.mise_env.<env>.env]` or
`[overrides.mise_env.<env>.settings]` of `.config/bootstrap/tools.toml`, with no
item. An `[env]` string goes as `K = v`; when the tool ships the variable as a
table, it goes as `K.value = v`. The effective value stays, and the check
script then passes. `REPO_NAME` and `MEMBERS` are an item.

| Key of `zz-repo/mise.<env>.toml`                                                                                                                            | Refused when                                                                                                    | Fix of the line                                                                                 |
| ----------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------- |
| A `[tools]` entry                                                                                                                                           | Always                                                                                                          | Move it to `[install_env.<env>."<key>"]` of `.config/bootstrap/tools.toml`, with `via = "mise"` |
| A leaf of `[env]`: a string, a table with only `value`, or an item of `[[env]]`                                                                             | A selected tool ships the same variable for `<env>`                                                             | Remove it, and set the value in `[overrides.mise_env.<env>.env]`, or `.env.<name>` with `value` |
| A leaf of `[settings]`, also `disable_tools`                                                                                                                | A selected tool ships the same path for `<env>`                                                                 | Remove it, and set the value in `[overrides.mise_env.<env>.settings]`                           |
| `activate_aggressive`, `all_compile`, `env_shell_expand`, `gpg_verify`, `lockfile`, `minimum_release_age` of `[settings]` (the keys of `.config/mise.toml`) | In each environment, because the `mise` tool is a required member of `base` and ships them in `[mise.settings]` | As for each other setting                                                                       |
| `REPO_NAME` and `MEMBERS` of `[env]`                                                                                                                        | Always                                                                                                          | Remove it, and change `repo_name` or `[members.*]` of `.config/bootstrap/repo.toml`             |

How the script compares:

- A setting below `pypi` is compared as the one below `pipx`, because mise
  reads both names. Another second name that mise can have for a setting is not
  compared: this is a limit.
- An `[env]` variable is compared by its name, as a string, as a table or in
  `[[env]]`, because mise sets the variable for each form.
- The `[env]` and `[settings]` tables of `[mise]` cover each environment that
  an `[install]` entry with `via = "mise"` of that `tools.toml` covers (its
  `envs`, else `main_env`), or the `default_envs` when the tool has no such
  entry. Those of `[mise_env.<env>]` cover `<env>`. Only an environment of
  `environments` of `repo.toml` counts; without that key, only `main_env`.
- The script reads the catalog from its clone first, and stops with code 0 when
  the files have no `[tools]` key and no `[env]` or `[settings]` key matches.
  Only for an `[env]` or `[settings]` match does it run `bootstrap describe
  --json` and
  `bootstrap config show tools --format json` (`BOOTSTRAP_BIN`, else
  `mise x -- bootstrap`, with `BOOTSTRAP_CLONE` set to the clone of the script)
  for the selected tools, their dependencies and the required members, and for
  the environments of the repository. A code 1 of the engine stays code 1.
  Another code, or an answer that is not JSON, gives one line and code 2.

These keys stay permitted, with no message, because the repository cannot set
the same value in `.config/bootstrap/`:

- An `[env]` or `[settings]` key of a tool or an environment that the catalog
  does not cover, for example a key of a tool that is not selected.
- An `[env]` table with a key other than `value` that the shipped value does not
  have, for example `tools = true` over a string. A table with only `value` is
  the same as a string, so it is refused.
- The keys below `env._`, for example `_.path`, and the setting
  `minimum_release_age_excludes`, because mise adds the items of all files
  together, so the key replaces nothing.
- `[shell_alias]`, `[tasks]` and each other table.

One value stays blocked on purpose: a Python below 3.11, by the check script of
`python`.

The lines: the script prints one line on stdout for each refused key, sorted by
file and key, and exits 2. Each line ends with ` - bootstrap migrate moves it`.
The sync shows each line as `check script of mise: <line>`. No line shows a
value of the file, because a value can be a secret, and the script drops the
stderr of each reader of the files. For a `[tools]` entry:

```text
[tools] node in .config/mise/conf.d/zz-repo/mise.dev.toml: move it to [install_env.dev.node] of .config/bootstrap/tools.toml, with via = "mise" - bootstrap migrate moves it
```

For an `[env]` or `[settings]` key that a selected tool ships, the line names
the override. An `[env]` value that bootstrap ships as a table, for example
`CLOUDSDK_PYTHON`, gets `env.<name>` with the key `value`. When two selected
tools ship the key, the line names each, with `, ` between them. When the `env`
list of each of these tools leaves out the environment of the file, the
override alone has no effect, so the line also names `env` of the first tool:

```text
[env] GOTOOLCHAIN in .config/mise/conf.d/zz-repo/mise.ci.toml: the bootstrap tool go ships it - remove it, set the value in [overrides.mise_env.ci.env], and add "ci" to env of [tools.go] (env = [ "dev", "ci" ]) of .config/bootstrap/tools.toml - bootstrap migrate moves it
```

For `REPO_NAME` and `MEMBERS`:

```text
[env] REPO_NAME in .config/mise/conf.d/zz-repo/mise.ci.toml: bootstrap sets it from repo_name of .config/bootstrap/repo.toml - remove it, and change repo_name - bootstrap migrate moves it
```

The script reads each file with yq, after it removes a leading byte order mark.
A file that yq cannot parse stops the sync with code 2, also a valid TOML file
that mise reads. yq refuses a binary number (`0b11`), `inf`, `nan`, a date or a
time that is not as `2026-01-31T07:32:00Z`, and a comment in an inline table.
This limit is accepted. The line is:

```text
cannot read .config/mise/conf.d/zz-repo/mise.ci.toml: yq cannot parse it - correct the TOML; yq also refuses a binary number (0b11), inf, nan, a date or a time that is not as 2026-01-31T07:32:00Z, and a comment in an inline table
```

For a file of the active environment, mise fails before the script starts, and
its own error stops the sync. A file name with a control character or a
bidirectional character shows as a JSON string with escapes, so a name never
starts a new line or changes the terminal. When jq fails on a file, the line is
`cannot read .config/mise/conf.d/zz-repo/: jq failed`.

A `[tools]` entry of `zz-repo` stops each sync, so a new mise tool of the
catalog needs no migration step for a repository that pins it there: the
format step 4 already moved each pin to the own `[install_env.<env>]`. When a
selected tool later ships the same key and via, in `[install]` or in
`[install_env.<env>]`, and the tool entry covers the environment of the pin,
the own entry stops the sync with code 2 and the fix names the override of the
scope of the tool entry (see
[The own install entries](#the-own-install-entries)).

## The mise tools

This table has the `[install]` and `[install_env]` entries of `repo/tools/` now.
Each has `via = "mise"`.

| Tool          | mise tool                        | Version               | `envs`  | Computed `depends`                       | Other `[mise.*]` sections                                                                               |
| ------------- | -------------------------------- | --------------------- | ------- | ---------------------------------------- | ------------------------------------------------------------------------------------------------------- |
| `android`     | `android-sdk`                    | `23`                  | dev, ci | `java`, `ktlint`, `github:detekt/detekt` |                                                                                                         |
| `dprint`      | `dprint`                         | `latest`              | dev, ci |                                          |                                                                                                         |
| `git`         | `worktrunk`                      | `latest`              | dev     |                                          |                                                                                                         |
| `gitleaks`    | `gitleaks`                       | `latest`              | dev, ci |                                          |                                                                                                         |
| `grype`       | `grype`                          | `latest`              | dev, ci |                                          |                                                                                                         |
| `linter`      | `npm:@virajp.dev/linter`         | `latest`              | dev, ci | `node`                                   |                                                                                                         |
| `linter`      | `shellcheck`                     | `latest`              | dev, ci |                                          |                                                                                                         |
| `mise`        | `jq`                             | `latest`              | dev, ci |                                          | `settings` (the six of `.config/mise.toml`), `tasks` (`init`), `shell_alias`; `mise_env` (`os`)         |
| `mise`        | `yq`                             | `latest`              | dev, ci |                                          |                                                                                                         |
| `osv-scanner` | `osv-scanner`                    | `latest`              | dev, ci |                                          |                                                                                                         |
| `pre-commit`  | `pre-commit`                     | `latest`              | dev     | `python`, `uv`                           | `env` (`PRE_COMMIT_HOME`), `shell_alias`                                                                |
| `mise`        | `github:virajp/bootstrap`        | `latest`              | dev     |                                          | In `[install_env.dev]`                                                                                  |
| `apko`        | `apko`                           | `latest`              | dev, ci |                                          |                                                                                                         |
| `aube`        | `aube`                           | `latest`              | dev, ci | `node`                                   | `shell_alias` (`npx`)                                                                                   |
| `cloudflare`  | `npm:cf`                         | `latest`              | dev, ci | `node`                                   |                                                                                                         |
| `cosign`      | `cosign`                         | `latest`              | dev, ci |                                          |                                                                                                         |
| `crane`       | `crane`                          | `latest`              | dev, ci |                                          |                                                                                                         |
| `doppler`     | `doppler`                        | `latest`              | dev     |                                          |                                                                                                         |
| `firebase`    | `npm:firebase-tools`             | `latest`              | dev, ci | `node`                                   |                                                                                                         |
| `flutter`     | `flutter`                        | `3`                   | dev, ci | `android-sdk`                            |                                                                                                         |
| `fnox`        | `fnox`                           | `latest`              | dev     |                                          | `env` (`FNOX_CONFIG_DIR`)                                                                               |
| `gcloud`      | `gcloud`                         | `latest`              | dev, ci | `python`, `uv`                           | `env` (`CLOUDSDK_PYTHON`)                                                                               |
| `github`      | `gh`                             | `latest`              | dev, ci |                                          |                                                                                                         |
| `github`      | `actionlint`                     | `latest`              | dev, ci |                                          |                                                                                                         |
| `gitlab`      | `glab`                           | `latest`              | dev, ci |                                          |                                                                                                         |
| `go`          | `go`                             | `latest`              | dev, ci |                                          | `env` (`GOTOOLCHAIN`)                                                                                   |
| `go`          | `golangci-lint`                  | `latest`              | dev, ci | `go`                                     | `requires_found` (`go.mod`)                                                                             |
| `go`          | `go:golang.org/x/tools/gopls`    | `latest`              | dev     |                                          | In `[install_env.dev]`. The server `gopls`                                                              |
| `java`        | `java`                           | `lts`                 | dev, ci |                                          | `settings`                                                                                              |
| `java`        | `http:jdtls`                     | `1.63.0-202610191322` | dev     |                                          | In `[install_env.dev]`. The server `jdtls`, one milestone, bumped by hand                               |
| `kotlin`      | `ktlint`                         | `latest`              | dev, ci |                                          |                                                                                                         |
| `kotlin`      | `github:detekt/detekt`           | `latest`              | dev, ci |                                          |                                                                                                         |
| `kotlin`      | `http:kotlin-lsp`                | `latest`              | dev     |                                          | In `[install_env.dev]`. Platform URLs for macOS. The server `kotlin-lsp`                                |
| `melange`     | `melange`                        | `latest`              | dev, ci |                                          |                                                                                                         |
| `node`        | `node`                           | `lts`                 | dev, ci |                                          | `settings`, `env` (`_.path`)                                                                            |
| `node`        | `npm:typescript`                 | `latest`              | dev, ci |                                          | `requires_found` (`package.json`, `tsconfig.json`). For `code:check:80-tsc` and the server              |
| `node`        | `npm:typescript-language-server` | `latest`              | dev     |                                          | In `[install_env.dev]`. `requires_found` (`package.json`, `tsconfig.json`). The server `typescript-lsp` |
| `pnpm`        | `pnpm`                           | `latest`              | dev, ci | `node`                                   | `shell_alias` (`npx`)                                                                                   |
| `pulumi`      | `pulumi`                         | `latest`              | dev     |                                          |                                                                                                         |
| `python`      | `python`                         | `latest`              | dev, ci |                                          | `settings`, `env` (`UV_*`)                                                                              |
| `python`      | `uv`                             | `latest`              | dev, ci | `python`                                 |                                                                                                         |
| `python`      | `ruff`                           | `latest`              | dev, ci |                                          | `requires_found` (`pyproject.toml`)                                                                     |
| `python`      | `pipx:pyrefly`                   | `latest`              | dev, ci | `python`, `uv`                           | `requires_found` (`pyproject.toml`). The server `pyrefly`                                               |
| `rust`        | `core:rust`                      | `latest`              | dev, ci |                                          | `profile = "default"`                                                                                   |
| `rust`        | `zola`                           | `latest`              | dev, ci |                                          |                                                                                                         |
| `rust`        | `cargo:cargo-edit`               | `latest`              | dev, ci | `core:rust`, `zola`                      | `requires_found` (`Cargo.toml`)                                                                         |
| `rust`        | `aqua:rust-lang/rust-analyzer`   | `latest`              | dev     |                                          | In `[install_env.dev]`. The server `rust-analyzer`                                                      |
| `swift`       | `swiftlint`                      | `latest`              | dev, ci |                                          | `mise_env` (`os` in `ci`)                                                                               |

These tools have no mise tools: `_security_base`, `claude`, `docker`, `vscode`
and the six tools of the category `skills` (`audit-store`, `container-image`,
`oidc`, `otel-lgtm`, `postgres` and `temporal`).
`kotlin` gets `java` through its `depends` key. `vscode` has a `code` alias.

Because the `base` pack needs `node`, `python` and `uv`, each consumer gets the
`node` and `python` tools. They get the environments of the tools that need
them: `dev` and `ci` for `node` (the `linter` tool), and `dev` for `python` and
`uv` (the `pre-commit` tool). The `node` tool brings no package manager: a
repository with a `package.json` selects the `pnpm` or the `aube` tool.

## Tasks

### Names and files

mise uses the path below `.config/mise/tasks/` as the task name. For example,
`git/merge/develop.py` is `git:merge:develop`: mise removes `.py` from the
task name. Each task is a Python uv script with the `.py` extension. A
`_default.py` file is the task of its folder. A `.py.tmpl` task is rendered by
the sync, and the output keeps the git mode of the template.

Only the `init` task is in mise config, in `[mise.tasks.init]` of
`repo/tools/mise/tools.toml`. It makes the task scripts executable. The task
files load in each environment.

### Orchestrators and groups

An orchestrator runs each task of a group with `helpers.own_tasks(<group>)`
of `helpers.py`. A tool adds a step to an orchestrator when it ships a task in
that group. The orchestrator finds only the task files of the repository
itself, not the tasks of a parent repository. A task of a group is an
executable file named `NN-<name>` or `NN-<name>.py`, for example
`code/lint/70-ruff.py`. `own_tasks` skips each other file, `_default`,
`_default.py` and each folder. As mise does, it takes a Python part
`NN-<name>.py` as the task `NN-<name>` when no `NN-<name>` exists.
`has_own_task` reads `<file>` when it exists, else `<file>.py`.

| Orchestrator         | Groups that it runs                                                       | Other steps                                                                                                                                                                                                         |
| -------------------- | ------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `setup`              | None                                                                      | `setup:mise`, `setup:secrets`, then `setup:deps` (with `--upgrade`), `setup:precommit`; with `--upgrade`: `setup:external:update`, `setup:dprint`; `setup:ai` (with `--upgrade`); `code:sec` last; then each member |
| `git:worktree:setup` | None                                                                      | `setup:mise`, `setup:secrets`, then `setup:deps`, `setup:precommit`; then each member; `code:sec` last                                                                                                              |
| `setup:secrets`      | `setup:secrets:*` (with each argument, unchanged)                         | None                                                                                                                                                                                                                |
| `setup:deps`         | `setup:deps:*` (with each argument, unchanged: `setup` gives `--upgrade`) | None                                                                                                                                                                                                                |
| `code`               | None                                                                      | `code:format`, `code:check` and `code:lint` (with `--all`), then `code:sec`. The first failure stops it                                                                                                             |
| `code:format`        | `code:format:*` (with `--all`, `--fix`, `--debug` and the files)          | Each selected member                                                                                                                                                                                                |
| `code:check`         | `code:check:*` (with `--all`, `--debug` and the files)                    | None                                                                                                                                                                                                                |
| `code:lint`          | `code:lint:*` (with `--all`, `--fix`, `--debug` and the files)            | Each selected member                                                                                                                                                                                                |
| `code:sec`           | `code:sec:*` (with `--staged` and `--debug`)                              | First, it stops if `code:sec:10-gitleaks`, `code:sec:20-grype` or `code:sec:30-osv-scanner` is missing or not executable                                                                                            |
| `test`               | `test:*` (with each argument, unchanged)                                  | None. It does not run `test:e2e` or `test:golden`                                                                                                                                                                   |
| `test:e2e`           | `test:e2e:*` (with each argument, unchanged)                              | None                                                                                                                                                                                                                |
| `test:golden`        | `test:golden:*` (with each argument, unchanged)                           | None                                                                                                                                                                                                                |

`setup` runs `setup:ai` in each run, with `--upgrade` only when it has it:
`setup:ai` writes the LSP plugin of the repository (see
[repo.md](repo.md#the-lsp-plugin)) and installs the listed plugins in each run,
and updates the plugins only with `--upgrade`. `git:worktree:setup` does not run
`setup:ai`: git tracks the LSP plugin, so a new worktree has it. `setup` and
`git:worktree:setup` run `code:sec` in each run,
also without `--upgrade`, so a vulnerable package or a secret shows right
after the install. A failure of `code:sec` or of a member does not stop the
next step: at the end, the task prints one `print_error` line that names each
failed step and exits with the largest code. It prints its done line only
when each step passed.

The engine names no group. The task entry of each orchestrator in
`repo/tools/mise/tools.toml` declares its groups with `dispatches`, for
example `dispatches = ["code/lint"]` on `code/lint/_default.py`, and
`dispatches = ["setup/deps"]` on `setup/deps/_default.py`. `setup` and
`git:worktree:setup` run no part of a group: they run the dispatchers
`setup:secrets` and `setup:deps`. The `mise` tool also declares `tasks_root =
".config/mise/tasks"` and the rule of a part, `part_pattern =
"^[0-9][0-9]-."`, the rule of `own_tasks`. `bootstrap check` warns about a
file of a group folder that does not match the rule and whose name does not
start with `_`. See [tools.md](tools.md#the-task-keys).

`has_own_task` finds an optional task, for example `setup:ai` or
`setup:external:update`.

`code:format`, `code:lint` and `code:check` pass `--all` only to a gate whose
file has a `# USAGE flag "--all"` line (or `#USAGE`), so an older gate of a
repository gets `--fix`, `--debug` and the files as before. `code:check` has no
`--fix`, because a type check fixes nothing. The gate file is the file that mise
runs for the name: `<path>` when it exists, else `<path>.py`. `--all` with files
stops the orchestrator with a usage error, exit 2. `code:sec` keeps its own file
lists and gets no `--all`.

When no gate of the group examined a file, `code:format`, `code:lint` and
`code:check` print one warning, `<group>: no gate had a file to examine.`, and
exit 0 with no success line. Without `--all` and without files, the line ends
with ` Use --all to examine every file.` To know this, the dispatcher gives its
gates the path of a file that does not exist in `BOOTSTRAP_GATE_RAN`, and
`print_header` of `helpers.py` creates the file: a gate prints its header only
when it has work. A gate of a repository that does not use `print_header` does
not count. A single gate that a user runs stays silent.

### The file sets of the gates

Each `code:format:*`, `code:lint:*` and `code:check:*` gate gets its files from
`helpers.gate_files` of `helpers.py`, which runs `_scripts/gate_files.py` with
the Python of the task (`sys.executable`). The script is a uv script: an
inline `# /// script` block names its Python and its dependencies (none), and
`# MISE hide=true` keeps it out of `mise tasks`. The gate calls it with its
own file (`__file__`), its flags and its files, and gets the path of a
temporary list file, one path for each line. The gate deletes the file in a
`finally` block. An empty file means that the gate does not apply: it prints
nothing and exits 0.

The base set has paths relative to the repository root:

- Given files: those files. A given path is relative to the repository root,
  as the pre-commit hook passes it. The helper removes `./`, resolves `..`,
  and makes an absolute path inside the repository relative.
- `--all`: every file that `git ls-files --cached --others --exclude-standard`
  lists.
- Neither: the uncommitted files: the staged files
  (`git diff --cached --name-only --diff-filter=d`), the changed files that are
  not staged (`git ls-files --modified`) and the new files
  (`git ls-files --others --exclude-standard`).

`--all` with files stops the helper with exit 2. `--fix` is accepted and
ignored. Four filters then remove files, in this order. The first match drops
the file, and with `--debug` it prints `drop <path>: <layer> <kind>` on stderr,
with `"<pattern>"` after it for a pattern match:

| Layer    | Kind          | Drops                                                                                  |
| -------- | ------------- | -------------------------------------------------------------------------------------- |
| `repo`   | `unsafe-name` | A path with a line break or a leading `-`, which would split the list or be a flag     |
| `repo`   | `unlisted`    | A path that git does not list: an ignored path, a path in a submodule or outside       |
| `repo`   | `gitlink`     | A submodule (mode `160000`); the helper never recurses into one                        |
| `repo`   | `nested-repo` | A nested repository, which `--others` lists as a path that ends with `/`               |
| `repo`   | `symlink`     | A symlink, whatever its target                                                         |
| `repo`   | `deleted`     | A path that is not a regular file                                                      |
| `global` | `include`     | A path that no pattern of a non-empty `includes` of `config-files.toml` matches        |
| `global` | `exclude`     | A path that a pattern of `excludes` of `config-files.toml` matches, with the pattern   |
| `group`  | `include`     | A path that no pattern of a non-empty `includes` of the group of the gate matches      |
| `group`  | `exclude`     | A path that a pattern of `excludes` of the group of the gate matches, with the pattern |
| `gate`   | `include`     | A path that no `include` pattern of the `# FILES` header matches (and no shebang key)  |
| `gate`   | `exclude`     | A path that an `exclude` pattern of the `# FILES` header matches, with the pattern     |
| `gate`   | `shebang`     | A path of the include names whose `#!` names a known shell not in the `shebang` list   |

The global lists are the key `code_files` of the `mise` tool, `includes` and
`excludes`: its `[defaults.code_files]`, the `[contributes.mise]` of the other
tools and `[tools.mise]` of `.config/bootstrap/tools.toml`. The sync renders
them to `.config/bootstrap/config-files.toml`, a template file of the `mise`
tool.

The lists of a group are `code_files.format`, `code_files.lint` and
`code_files.check`, each with `includes` and `excludes` (the default is `[]`).
The sync renders them to the tables `[format]`, `[lint]` and `[check]` of the
same file. The group of a gate is the name of the folder of its file,
`code/<group>/`: a gate in another folder, for example `code/sec/`, has no
group lists.

A missing file or a missing table gives empty lists, and an empty `includes`
means every file. The dprint merge spec renders the global excludes and the
excludes of the group `format` into `dprint.jsonc` (see
`docs/sync/tools/dprint.md`). The `# FILES` header of a gate is in
`docs/design/tools.md` ("The `#FILES` header of a gate").

In a gate run, `gate_files` is the only place that removes a file. A gate has no
own filter and no `--force-exclude`, and the tool of a file-list gate gets only
that list: dprint with `--stdin-files`, detekt through its argument file, and
each other tool through `xargs -0` with the list on stdin (its line breaks
changed to NUL), which makes batches below the argument limit. A gate of a
language takes the run folders of its tool from `helpers.project_folders` (the
declared projects of the tool, else each folder with a manifest of the tool; see
[bootstrap-config.md](bootstrap-config.md)). `code:check:80-tsc` is different:
its run folders are the folders with a `tsconfig.json` in the git file list. A
gate of a module (`code:check:10-android`, `code:check:30-kotlin`,
`code:check:40-go`, `code:check:60-swift`, `code:check:70-cargo`,
`code:check:80-tsc`, `code:lint:10-android`, `code:lint:40-go`,
`code:lint:45-gomod`, `code:lint:75-clippy`, `code:lint:90-uv`,
`code:lint:91-node`, `code:lint:92-cargo`, `code:lint:93-pub`) maps each file of
the list with `helpers.project_of` to the nearest run folder that holds it, so
the default examines the run folders of the uncommitted files and `--all` each
run folder. Such a gate gives its tool no file list: the lists decide only
whether the gate runs for a changed file, so a pattern cannot hide a file from a
compiler. A file-list gate (dart, ruff, pyrefly, detekt, ktlint, swiftlint,
swift-format) runs once in the run folder of each group of files, and gives its
tool each path relative to that folder with a `./` prefix. Each gate skips a
file outside each run folder of its tool; with `--debug`, it prints
`drop <file>: outside each run folder` on stderr for each such file. A change
that only deletes files gives an empty list, so such a gate does not run;
`--all` covers it.

A pattern has the gitignore glob form, without negation: a pattern without `/`
(except a trailing `/`) matches a file or a folder with that name at any depth,
and each path below such a folder; a pattern with a leading or an inner `/`
matches from the root (a leading `/` is removed); a trailing `/` matches a
folder and every path below it; `**` matches any number of folders. A class
`[...]`, `[!...]` or `[^...]` matches one character, as in gitignore: a `]`
right after `[`, `[!` or `[^` is a literal `]` of the class, and a `[` with no
closing `]` is a literal `[`. A pattern that starts with `!` stops the helper
with exit 2. A pattern that does not compile to a regular expression also stops
it with exit 2, with the line
`gate_files: <where>: pattern "<p>": invalid pattern: <message>`.

The test dispatchers `test`, `test:e2e` and `test:golden` declare no flag. Each
part gets the arguments of the dispatcher unchanged, with their quoting, so a
flag of a part (`mise run test:golden --update`) needs no `--`. With no part, a
dispatcher prints one line and exits 0. To test a member, run
`mise run --cd <member> test`.

The setup dispatchers `setup:secrets` and `setup:deps` work in the same way:
each part gets the arguments unchanged, in the order of its number, and the
first failed part stops the dispatcher with its exit code. They print nothing,
because each part prints its own header: with no part, a setup dispatcher
prints nothing and exits 0.

### The tasks of each tool

| Tool          | Tasks                                                                                                                                                                                                                                                        |
| ------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `mise`        | `setup`, `setup:configs`, `setup:mise`, `git:worktree:setup`, `git:worktree:list`, `code`, `code:format`, `code:check`, `code:lint`, `code:lint:60-bootstrap`, `code:lsp:check`, `code:sec`, `test`, `test:e2e`, `test:golden`                               |
| `git`         | `code:git-config`, `git:merge:main` and `git:merge:develop` (each with its core branch), `git:worktree:create`, `git:worktree:delete`, `git:worktree:update`, `git:worktree:clean`, `git:land:open`, `git:land:close`, `git:land:abandon`, `git:land:finish` |
| `pre-commit`  | `setup:precommit`, `code:precommit`                                                                                                                                                                                                                          |
| `dprint`      | `code:format:05-dprint`, `setup:dprint`                                                                                                                                                                                                                      |
| `linter`      | `code:lint:05-linter`, `code:lint:06-shellcheck`, `setup:linter`                                                                                                                                                                                             |
| `gitleaks`    | `code:sec:10-gitleaks`                                                                                                                                                                                                                                       |
| `grype`       | `code:sec:20-grype`                                                                                                                                                                                                                                          |
| `osv-scanner` | `code:sec:30-osv-scanner`                                                                                                                                                                                                                                    |
| `android`     | `setup:deps:10-android`, `code:check:10-android`, `code:lint:10-android`, `test:e2e:40-android`, `test:golden:40-android`                                                                                                                                    |
| `claude`      | `setup:ai`                                                                                                                                                                                                                                                   |
| `cloudflare`  | `p:<project>:deploy`, one for each project of `deploy`                                                                                                                                                                                                       |
| `docker`      | `setup:external:check`, `setup:external:pull`, `setup:external:start`, `setup:external:stop`, `setup:external:update`                                                                                                                                        |
| `doppler`     | `setup:secrets:10-doppler`                                                                                                                                                                                                                                   |
| `flutter`     | `setup:deps:20-flutter`, `code:format:10-dart`, `code:check:20-dart`, `code:lint:20-dart`, `code:lint:93-pub`                                                                                                                                                |
| `fnox`        | `setup:secrets:20-fnox`                                                                                                                                                                                                                                      |
| `go`          | `setup:deps:25-go`, `code:check:40-go`, `code:lint:40-go`, `code:lint:45-gomod`                                                                                                                                                                              |
| `kotlin`      | `setup:deps:30-kotlin`, `code:format:30-ktlint`, `code:check:30-kotlin`, `code:lint:30-detekt`                                                                                                                                                               |
| `node`        | `setup:deps:40-node`, `code:check:80-tsc`, `code:lint:91-node`, and `p:<project>:icons`, one for each project of `icons`                                                                                                                                     |
| `python`      | `setup:deps:50-python`, `code:check:50-pyrefly`, `code:lint:70-ruff`, `code:lint:90-uv`                                                                                                                                                                      |
| `rust`        | `setup:deps:55-rust`, `code:check:70-cargo`, `code:lint:75-clippy`, `code:lint:92-cargo`                                                                                                                                                                     |
| `swift`       | `setup:deps:60-swift`, `code:format:50-swift-format`, `code:check:60-swift`, `code:lint:80-swiftlint`, `test:golden:40-swift`                                                                                                                                |
| `vscode`      | `setup:vscode`                                                                                                                                                                                                                                               |

The `ports` of a tool name the task ports of its tasks (see
[tools.md](tools.md#the-task-keys)). `mise` declares `code:check`,
`code:format`, `code:lint`, `code:lsp:check`, `code:sec`, `git:worktree:setup`,
`setup`, `test`, `test:e2e`, `test:golden` and `p:<id>:deploy`. The `cloudflare`
tool ships the tasks of `p:<id>:deploy`, with a `{project}` in the name, so
`mise` declares the port. `git` declares `git:land:abandon`,
`git:land:close`, `git:land:finish`, `git:land:open`, `git:merge:<branch>`,
`git:worktree:clean`, `git:worktree:create`, `git:worktree:delete` and
`git:worktree:update`, and `pre-commit` declares `code:precommit`.

### `code:lsp:check`

The `mise` tool ships `code:lsp:check`. It reads `data.checks` of
`bootstrap lsp --json`, with `BOOTSTRAP_BIN`, else `mise x -- bootstrap`, and
tests that the command of each server resolves. It starts no server.

- A pinned server must resolve with `MISE_ENV=dev mise which <command>`, so
  only a binary that mise manages in dev passes. A missing one prints
  `<server>: <command> not found - run MISE_ENV=dev mise install`.
- A `host` server must resolve with `xcrun --find <command>`. A missing one
  prints the fix "install the Xcode Command Line Tools (xcode-select --install)
  or Xcode".
- A repository with no server prints nothing and exits 0. A missing server
  exits 1. Code 2 of `bootstrap lsp`, and no engine, exit 2; any other failure
  of `bootstrap lsp` exits 1.

No hook and no orchestrator runs it, and CI does not run it: the servers are
for an editor, on a macOS dev host.

### The libraries in `_scripts/`

Each library is a Python module.

| Library                | Contents                                                                                                                                                                                                              |
| ---------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `helpers.py`           | The print functions, `has_own_task`, `own_tasks`, `bootstrap_get`, `members`, `gate_files`, `usage_files`, `tool`, `has_tool`, `gate_tool`, `tool_projects`, `tracked_folders` and `glob_members`, of the `mise` tool |
| `gate_files.py`        | The file list of one `code:format`, `code:lint` or `code:check` gate, of the `mise` tool                                                                                                                              |
| `checks.py`            | git predicates. They return a bool only, except `get_main_worktree_path` (a path) and `foreign_repository` (a tuple of two paths or `None`). Of the `mise` tool                                                       |
| `merge.py`             | `merge_to_destination_branch`, for the `git:merge:<branch>` tasks, of the `git` tool                                                                                                                                  |
| `worktree_checks.py`   | The checks before a removal: `list_worktrees`, `worktree_git_dir`, `repo_values`, `branch_proof`, `merged_request`, `worktree_state`, `submodule_problems` and `changed_copies`, of the `git` tool                    |
| `land.py`              | `open_change`, `close`, `abandon` and `finish`, the steps of the `git:land:*` tasks, of the `git` tool                                                                                                                |
| `release.py`           | `main(project, kind)`, the steps of each `release:<project>:<kind>` task, of the `git` tool                                                                                                                           |
| `cloudflare.py`        | `main(project, folder)`, the steps of each `p:<project>:deploy` task, of the `cloudflare` tool                                                                                                                        |
| `icons.py`             | `main(project, folder)`, the steps of each `p:<project>:icons` task, of the `node` tool                                                                                                                               |
| `placeholder.py`       | For a task that no tool fills yet. It always exits 0. Of the `mise` tool                                                                                                                                              |
| `xcode.py`             | `require_xcode`, `find_xcodeproj` and the simulator functions, of the `swift` tool                                                                                                                                    |
| `worktrees_page.py`    | `write_worktrees_page`, the HTML page of `git:worktree:list`, of the `mise` tool                                                                                                                                      |
| `workspace_pnpm.py`    | The workspace reader of the `pnpm` tool: `workspaces(root, folders)`. See [tools.md](tools.md#workspace-readers)                                                                                                      |
| `workspace_aube.py`    | The workspace reader of the `aube` tool: `workspaces(root, folders)`. See [tools.md](tools.md#workspace-readers)                                                                                                      |
| `workspace_python.py`  | The workspace reader of the `python` tool: `workspaces(root, folders)`. See [tools.md](tools.md#workspace-readers)                                                                                                    |
| `workspace_rust.py`    | The workspace reader of the `rust` tool: `workspaces(root, folders)`. See [tools.md](tools.md#workspace-readers)                                                                                                      |
| `workspace_flutter.py` | The workspace reader of the `flutter` tool: `workspaces(root, folders)`. See [tools.md](tools.md#workspace-readers)                                                                                                   |
| `workspace_go.py`      | The workspace reader of the `go` tool: `workspaces(root, folders)`. See [tools.md](tools.md#workspace-readers)                                                                                                        |

### The rules for task scripts

- Each tool call has the prefix `mise x --`. System commands and `mise` itself
  do not.
- `mise x -- which <tool>` finds a tool, not `command -v`.
- A gate finds its tool with `helpers.gate_tool(<command>, <key>)`. It skips
  only when the mise config does not declare the tool key (`mise ls --current`).
  The compile gates of Kotlin, Android and Swift have no such call: they use the
  `gradlew` of the repository and the `swift` of the host. `code:check:80-tsc`
  has it only when no `node_modules` has `tsc`. A declared tool that mise cannot
  find, for example after a failed install, fails the gate: a gate that skips it
  passes with no check.
- Each task is a Python uv script (`.py`) with the standard library only,
  and imports the libraries of `_scripts/`. Its rules are in "Task scripts"
  of `CLAUDE.md`.
- `# MISE` and `# USAGE` header comments give the metadata and the flags
  (mise also reads `#MISE` and `#USAGE`).
- A task that does not apply prints nothing and exits 0. A test dispatcher with
  no part prints one line and exits 0, and a setup dispatcher with no part
  prints nothing. `code:format`, `code:lint` and
  `code:check` print one warning and exit 0 when no gate had a file.
- The output rules are in "Task output: headers and subheaders" of
  `CLAUDE.md`.

## Shell aliases

| Alias            | Command                      | Source                                                                                                   |
| ---------------- | ---------------------------- | -------------------------------------------------------------------------------------------------------- |
| `setup`          | `mise run setup`             | `repo/tools/mise/tools.toml`                                                                             |
| `precommit`      | `mise run code:precommit`    | `repo/tools/mise/tools.toml` and `pre-commit`                                                            |
| `worktrees`      | `mise run git:worktree:list` | `repo/tools/mise/tools.toml`                                                                             |
| `setup-all`      | `mise run setup --all`       | The derive script of `mise`, only with a submodule or sibling member that has a `[members.<name>]` table |
| `setup-<member>` | `mise run setup --<member>`  | The derive script of `mise`, one for each such member                                                    |
| `npx`            | `pnpm exec`                  | `repo/tools/pnpm/tools.toml`                                                                             |
| `npx`            | `aubx`                       | `repo/tools/aube/tools.toml`                                                                             |
| `code`           | `command code --profile ...` | `repo/tools/vscode/tools.toml`                                                                           |

All aliases are in `dev` only, because `shell_alias` is a dev-only section. The
sync writes the aliases of `mise` and the member aliases in the generated
`mise/mise.dev.toml`.

## Observations

These facts came from the examination. They are not decisions.

- Only `android` and `swift` ship a task that tests the application:
  `test:e2e:40-android`, `test:golden:40-android` and `test:golden:40-swift`.
  Only `cloudflare` ships a task that deploys the application:
  `p:<project>:deploy` runs `cf deploy`, and `cf` builds the project. No tool
  ships a task that only builds or only starts the application. A `code:check`
  gate can run a build command, for example `swift build`, but only to check
  the types.
- The tool `flutter` has `depends = ["android"]`, and `android` has
  `depends = ["java", "kotlin"]`. Thus each Flutter consumer gets `android`,
  `java` and `kotlin`. See [tools.md](tools.md).
- Gradle does not come from mise. The Gradle tasks use the `gradlew` wrapper
  of the project.
- `fnox` and `doppler` install their CLI in `dev` only. See
  [fnox.md](fnox.md) for the new fnox design.
- Each task script of `repo/tools/` has the shebang
  `#!/usr/bin/env -S uv run --script`.
- No file of `repo/tools/` sets `MISE_ENV`. The session of this examination had
  `MISE_ENV=dev`, but its source is not known. It is not in
  `~/.config/mise/` or in `~/.config/fish/`.
