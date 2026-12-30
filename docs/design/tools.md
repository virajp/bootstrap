# Tools design

A tool is the building block of `bootstrap`. A tool folder holds a
`tools.toml`, the config files of the tool in `files/`, its task files in
`tasks/` and its scripts in `scripts/`. The `tools.toml` gives the target path
of each file. This document holds the `tools.toml` schema of both sides, the
`[files]`, `[tasks]`, `[formatter]` and `[lsp.<server>]` keys, the scripts, the
folder rules and
the rule for the header of a source file.

See also: [packs.md](packs.md), [mise.md](mise.md) for `[mise.*]`,
[cli.md](cli.md) for shared files, the scripts and the values,
[repo.md](repo.md) and [mac.md](mac.md). The exit code of each rule that stops
the sync is in [cli.md](cli.md#the-exit-codes).

## The two sides

| Side    | Tools root     | A file goes to                                                               | Reads the tools of   |
| ------- | -------------- | ---------------------------------------------------------------------------- | -------------------- |
| `repo`  | `repo/tools/`  | The path in the repository                                                   | `bootstrap sync`     |
| `macos` | `macos/tools/` | The path below `$HOME`, or below the config repo with `root = "config-repo"` | `bootstrap mac sync` |

A tool folder has five parts:

```text
repo/tools/<tool>/
├── tools.toml   necessary
├── files/       optional: the config files and merge specs, one entry each in [files]
├── tasks/       optional: the task files, one entry each in [tasks]
├── scripts/     optional: derive, check, after, detect, before and inventory (Mac only), migrate-<tool>, default-<feature>, question-<name>
└── migrations/  optional: <N>.py, the step to the version <N> of the tool, remove.py, and _*.py library files
```

Each file below `files/` and `tasks/` has an entry. The entry gives its target.
For example, the entry `[tasks."git/merge/develop.py"]` with
`source = "git-merge-develop.py"` copies
`repo/tools/git/tasks/git-merge-develop.py` to
`.config/mise/tasks/git/merge/develop.py` in a consumer. A script is not
copied: the engine runs it from the clone. See
[cli.md](cli.md#the-scripts-of-a-tool). A migration step is not copied either:
see [The `migrations/` folder](#the-migrations-folder).

## The `tools.toml` file

Each tool folder has a `tools.toml`. A Mac tool folder without it stops the
sync.

| Key                                             | `repo`    | `macos`   | Meaning                                                                                                                                                                                                                                                                                                                     |
| ----------------------------------------------- | --------- | --------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `version`                                       | Optional  | Optional  | An integer of 1 or more: the version of the tool. No key is version 1. A tool with a step in `migrations/` has the number of its highest step. See [The `migrations/` folder](#the-migrations-folder).                                                                                                                      |
| `default_envs`                                  | Necessary | Refused   | A list: the environments of the tool when the values file gives it no `env`, for example `["dev"]`. It must include the main environment (`main_env`, see [The mise keys](#the-mise-keys)).                                                                                                                                 |
| `depends`                                       | Optional  | Optional  | The tools that the sync adds with this one, transitively. On the repo side, each gets the environments of this tool.                                                                                                                                                                                                        |
| `root_only`                                     | Optional  | Refused   | `true`: the tool is not for a submodule member. See [repo.md](repo.md#root_only).                                                                                                                                                                                                                                           |
| `description`                                   | Optional  | Optional  | A string: the text that tells the adopting AI, and later the TUI, what the tool is. A value that is not a string stops the sync.                                                                                                                                                                                            |
| `summary`                                       | Necessary | Necessary | A string of 47 characters or fewer: one short line about the tool, for the TUI.                                                                                                                                                                                                                                             |
| `category`                                      | Necessary | Necessary | A string: the id of a category of the categories file of the side. See [The categories file](#the-categories-file).                                                                                                                                                                                                         |
| `selectable`                                    | Optional  | Optional  | A boolean, `true` when the key is missing. `false`: a command does not select the tool by its name, only as a dependency.                                                                                                                                                                                                   |
| `hosts`                                         | Optional  | Refused   | A list of the mise OS names `macos`, `linux` and `windows`: the hosts where a command can select the tool. No key: each host.                                                                                                                                                                                               |
| `parent`                                        | Optional  | Optional  | The name of another tool, for example `parent = "node"` in `pnpm` and `aube`. Tools with the same parent can replace each other.                                                                                                                                                                                            |
| `stage`                                         | Not read  | Optional  | `"init"` puts the tool in the first setup of a Mac. See [mac.md](mac.md#the-first-setup-and-exit-4).                                                                                                                                                                                                                        |
| `runtime`                                       | Not read  | Optional  | A list of paths relative to `$HOME`: the files that the program of the tool writes. See [mac.md](mac.md#the-config-repo).                                                                                                                                                                                                   |
| `[files."<target>"]`                            | Optional  | Optional  | The source, the mode and the condition of one config file. See [The `[files]` table](#the-files-table).                                                                                                                                                                                                                     |
| `[tasks."<path>"]`                              | Optional  | Optional  | The source, the mode and the condition of one task file. See [The `[tasks]` table](#the-tasks-table).                                                                                                                                                                                                                       |
| `workspace_reader`                              | Optional  | Refused   | A string: the `[tasks]` key of the workspace reader of the tool, a library in `_scripts/`, for example `"_scripts/workspace_pnpm.py"`. `detect` and `check` run it from the clone; a key that names no such entry stops the run with code 2, and the Mac side refuses the key. See [Workspace readers](#workspace-readers). |
| `[defaults]`                                    | Optional  | Optional  | The values of the tool. See [below](#the-defaults-questions-and-contributes-tables).                                                                                                                                                                                                                                        |
| `[choices]`                                     | Optional  | Optional  | The permitted values of each value key. See [below](#the-defaults-questions-and-contributes-tables).                                                                                                                                                                                                                        |
| `[questions.<key>]`                             | Optional  | Optional  | The question for one value.                                                                                                                                                                                                                                                                                                 |
| `[contributes.<tool>]`                          | Optional  | Optional  | Values for another selected tool, for example the hooks of `pre-commit` or the extensions of `vscode`.                                                                                                                                                                                                                      |
| `[[contributes_items.<owner>."<target>".item]]` | Optional  | Unknown   | Items for a merge-mode file of another tool. See [below](#the-defaults-questions-and-contributes-tables).                                                                                                                                                                                                                   |
| `[formatter]`                                   | Optional  | Refused   | The formatter of the sync. See [The `[formatter]` table](#the-formatter-table).                                                                                                                                                                                                                                             |
| `[lsp.<server>]`                                | Optional  | Unknown   | One language server of the tool. See [The `[lsp]` table](#the-lsp-table).                                                                                                                                                                                                                                                   |
| `[mise.*]`                                      | Optional  | Optional  | The mise config of the tool. See [mise.md](mise.md#the-mise-sections).                                                                                                                                                                                                                                                      |
| `[mise_env.<env>.*]`                            | Optional  | Refused   | More mise config for one environment. See [mise.md](mise.md#the-mise-sections).                                                                                                                                                                                                                                             |
| `[install."<key>"]`                             | Optional  | Optional  | One thing that the tool installs, with its `via`. See [mise.md](mise.md#the-install-table).                                                                                                                                                                                                                                 |
| `[install_env.<env>."<key>"]`                   | Optional  | Refused   | One mise tool of one environment, with `via = "mise"`. See [mise.md](mise.md#the-install-table).                                                                                                                                                                                                                            |
| `ports`                                         | Optional  | Refused   | A list: the task ports of the tasks of the tool. See [The task keys](#the-task-keys).                                                                                                                                                                                                                                       |
| `tasks_root`                                    | Optional  | Optional  | The folder of the task files in the target. See [The task keys](#the-task-keys).                                                                                                                                                                                                                                            |
| `part_pattern`                                  | Optional  | Refused   | The name rule of a part of a group. See [The task keys](#the-task-keys).                                                                                                                                                                                                                                                    |
| `core_branch_candidates`                        | Optional  | Refused   | The core branches of a new `repo.toml`, when they exist. See [The task keys](#the-task-keys).                                                                                                                                                                                                                               |
| `[hints]`                                       | Optional  | Optional  | The commands of the messages of the engine. See [The task keys](#the-task-keys).                                                                                                                                                                                                                                            |
| `env_names`                                     | Optional  | Refused   | The names of the mise environments. See [The mise keys](#the-mise-keys).                                                                                                                                                                                                                                                    |
| `main_env`                                      | Optional  | Refused   | The main mise environment. See [The mise keys](#the-mise-keys).                                                                                                                                                                                                                                                             |
| `[runner]`                                      | Optional  | Optional  | The mise commands of the engine and its own folder. See [The mise keys](#the-mise-keys).                                                                                                                                                                                                                                    |
| `[installers.<via>]`                            | Refused   | Optional  | An installer of the `[install]` entries with that `via`. See [The `[installers]` table](#the-installers-table).                                                                                                                                                                                                             |

The sync examines the `tools.toml` of each tool of the clone, selected or not.

On the Mac side, "refused" means that the key stops the sync, with the message
`is for
repo tools only`. On the repo side, `[installers]` stops the sync with the
message `installers is for Mac tools only`. "Unknown" means that the Mac side
does not know
the key: it
stops the sync with the message `is not a key of tools.toml`, as any other
top-level key does. Any other top-level key also stops the sync, for example a
typo such
as `depend`. `depends` must be a list of tool names. The only value of `stage`
is
`"init"`.

`version` that is not an integer, or that is below 1, stops the sync with
`version = <value> - the version of a tool is an integer of 1 or more`.

The old install tables `[mise.tools]`, `[mise_env.<env>.tools]`, the packages
and the taps of `[mise.bootstrap]`, and the old table of the kinds stop the
sync. The message names the new table, for example `[mise.tools] is the old
table - write each mise tool as [install."<key>"] with via = "mise"`.

`default_envs` and the `envs` of a mise tool can name only the environment
names of `env_names`, the scope of
`bootstrap`. Any other name stops the sync. A name of `default_envs`
that
the values file selects, and that a mise tool of the tool does not allow in its
`envs`,
stops the sync. See
[mise.md](mise.md#the-environments-of-a-mise-tool). A
`default_envs` without the main environment (`main_env`) stops the sync, also
for a tool that
the values
file does not select.

### The task keys

`ports`, `tasks_root`, `part_pattern`, `core_branch_candidates` and `[hints]`
at the top level, and `dispatches` on a `[tasks]` entry, are the task keys.
They tell the engine the task groups, the task ports, the task root, the name
rule of a part, the core branches of a new `repo.toml` and the commands of its
messages. The engine names no task and no branch: it reads these keys.

- `ports`: a non-empty list of the task ports of the tasks that the tool
  ships, for example `["code:lint", "git:merge:<branch>"]`. A port is
  segments joined by `:`, and a segment is `[a-z0-9][a-z0-9-]*` or
  `<[a-z][a-z-]*>`, which stands for one segment without a colon. A tool can
  declare a port that it does not ship. For example, `mise` declares
  `p:<id>:deploy`, and the `cloudflare` tool ships its tasks with
  `p/{project}/deploy.py`. The engine
  collects the ports of each tool of the side, selected or not, sorted by
  name, each one time. `bootstrap contract` and `bootstrap describe` give them
  (see [cli.md](cli.md#the-json-contract)).
- `tasks_root`: the folder of the task files in the target, a clean relative
  path with no `.` or `..` part, for example `".config/mise/tasks"`. The
  `mise` tool of each side declares it. Each `[tasks]` target is below it.
- `part_pattern`: a Go regular expression, the name rule of a part of a group,
  for example `"^[0-9][0-9]-."` (two digits, a dash and at least one more
  character, the rule of `own_tasks`). `bootstrap check` warns about a part
  that does not match it (see [The task files](#the-tasks-table)).
- `core_branch_candidates` (repo side): a non-empty list of branch names, for
  example `["main", "develop"]` in the `git` tool. `migrate` writes into a new
  `repo.toml` each of them that exists locally or on `origin`, in the order of
  the list, else the current branch (see [cli.md](cli.md#migrate)). With no
  tool that declares the key, a new `repo.toml` gets the current branch.
- `[hints]`: one key, `next`, the command after a sync. On the repo side, the
  TUI shows it in its `Next:` line. On the Mac side, a sync that needs a new
  terminal ends with `open a new terminal, then run: <next>`. With no `next`,
  the engine names no command: the TUI shows no `Next:` line, and the Mac
  line is `open a new terminal`.
- `dispatches`, on a `[tasks]` entry: the groups whose parts the task runs,
  for example `dispatches = ["code/lint"]` on `code/lint/_default.py`, and
  `dispatches = ["setup/deps"]` on `setup/deps/_default.py`. A
  group is a folder relative to the task root, of segments
  `[a-z0-9][a-z0-9-]*` joined by `/`. Two entries can name the same group.

These stop the sync with code 2:

- An empty `ports` or `dispatches` list (omit the key instead), a port or a
  group that does not agree with its syntax, and a port or a group two times
  in one list.
- A `tasks_root` that is not clean, and an empty `part_pattern` or one that
  does not compile.
- A `core_branch_candidates` that is not a non-empty list of strings, that
  has an empty name, or that has a name two times.
- A key of `[hints]` other than `next`, and an empty `next`. An empty
  `[hints]` table is the same as no table.
- Two tools of a side that declare one port, `tasks_root`, `part_pattern`,
  `core_branch_candidates` or the hint `next`, with the message
  `<what> is declared in <tool folder> and in <tool folder> - keep one`.
- On the Mac side, `ports`, `part_pattern`, `core_branch_candidates` and
  `dispatches`, with the message `is for repo tools only`: the Mac side has no
  group, no port and no branch.
- A `[tasks]` entry on a side where no tool declares `tasks_root`, with the
  message `[tasks."<path>"] has no task root, because no tool declares
  tasks_root - the clone is older than the engine, or the mise tool lacks
  tasks_root`.

The engine has no fixed value for a key. A side where no tool declares
`ports` has no port, and a side where no tool declares `dispatches` or
`part_pattern` has no group to examine. For the mise keys, see
[The mise keys](#the-mise-keys).

### The mise keys

`env_names`, `main_env` and `[runner]` at the top level are the mise keys. mise
stays the one config format and task runner of the engine (see
[cli.md](cli.md#the-tool-calls)), but the engine reads these values from the
catalog: the names of the environments, the main environment, the mise commands
of the engine and the own folder of `conf.d/`. The `mise` tool of each side
declares them.

- `env_names` (repo side): a non-empty list of distinct environment names, each
  `[a-z][a-z0-9-]*`, in the order of the files, for example `["dev", "ci"]`.
  `environments`, `env`, `default_envs`, the `envs` of a mise tool,
  `[mise_env.<env>]` and `[install_env.<env>]` can name only these names.
- `main_env` (repo side): a name of `env_names`, for example `"dev"`. It is the
  environment that `environments` and each `env` must include, the default of
  `environments`, the default `envs` of a mise tool, the one environment that
  gets the dev-only sections (see [mise.md](mise.md#the-mise-sections)), and
  the environment of the servers of `bootstrap lsp`.
- `env_names` and `main_env` come together, in one tool. One without the other
  stops the sync with `env_names needs main_env in the same tool - declare
  both` (or the reverse), and two tools with one key each stop it with
  `env_names and main_env must be in the same tool: <tool a> declares
  env_names, <tool b> declares main_env`. The Mac side has no environments: it
  refuses both keys with `is for repo tools only`.
- `[runner]`: a table of the mise commands of the engine. Each command is a
  list of arguments.

| Key                  | `repo`   | `macos`  | Value                                                                                                                                                                                                    | Result when no tool declares it                                                                    |
| -------------------- | -------- | -------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------- |
| `exec`               | Optional | Optional | A command: the prefix of each tool call of the engine. See [cli.md](cli.md#the-tool-calls).                                                                                                              | The engine runs each tool directly.                                                                |
| `tasks`              | Optional | Refused  | A command: the task list of `describe`, as JSON.                                                                                                                                                         | `describe` lists no task, and no port is present.                                                  |
| `path`               | Refused  | Optional | A string that starts with `~/`: the path of mise for the mise check of the Mac sync. See [mac.md](mac.md).                                                                                               | The Mac sync has no mise check.                                                                    |
| `install_hint`       | Refused  | Optional | A string: the install command of the message of the mise check.                                                                                                                                          | It comes with `path`.                                                                              |
| `bootstrap`          | Refused  | Optional | A command: the step after a Mac sync. `--no-bootstrap` skips it.                                                                                                                                         | No step after a Mac sync, as with `--no-bootstrap`.                                                |
| `own_folder`         | Optional | Optional | One folder name `[a-z0-9][a-z0-9-]*`: the folder of the owner in `conf.d/`, which loads last.                                                                                                            | No folder rule. On the Mac side, no own file: own `[mise.*]` tables in `macos.toml` stop the sync. |
| `own_install_folder` | Optional | Refused  | One folder name `[a-z0-9][a-z0-9-]*`: the generated folder of the own `[install]` entries of `tools.toml` in `conf.d/`, `zz-install` in the `mise` tool. See [mise.md](mise.md#the-own-install-entries). | Own `[install]` entries with `via = "mise"` stop the sync.                                         |

These stop the sync with code 2:

- A second tool of a side that declares `env_names`, `main_env` or one key of
  `[runner]`: `<key> is declared in <tool a> and in <tool b> - keep one`.
- A `[runner]` key of the other side (`is for repo tools only`, `is for Mac
  tools only`), and a key that is not a key of `[runner]`.
- A command that is not a non-empty list of strings that are not empty, an
  `install_hint` that is not a non-empty string, and an `own_folder` or an
  `own_install_folder` that is not one folder name.
- A `path` that does not start with `~/`, that names no file below it, or that
  is not clean: a `.` or `..` part, an empty part or a slash at the end, which
  the mise check can never find.
- A `path` without `install_hint`, or an `install_hint` without `path`.

The engine has no fixed value for a mise key: it reads only the declared
values, and a key that no tool declares has the result of the last column. A
side where no tool declares `env_names` and `main_env` has no environments, as
the Mac side: the sync writes no `mise.<env>.toml`, and a name in
`environments` or `env` stops the sync, because it is not one of the empty
list. The `mise` tool of each side declares the keys with the values that the
engine used before.

### The catalog keys

`summary`, `category`, `selectable`, `description` and `hosts` are the catalog
keys: they tell a person or an AI what a tool is, and where a command can
select it. These stop the sync with code 2, on both sides:

- A missing `summary`, or a `summary` of `""`, with the message
  `<tools.toml>: summary is missing`.
- A missing `category`, or a `category` of `""`, with the message
  `<tools.toml>: category is missing`.
- A `summary` that is not a string, or that has more than 47 characters.
- A `category` that is not a string, or that is not an id of the categories
  file of the side. See [The categories file](#the-categories-file).
- A `selectable` that is not `true` or `false`.
- A `description` that is not a string.
- On the repo side, a `hosts` that is not a list of `macos`, `linux` and
  `windows`, and `hosts = []` ("hosts must name at least one host"). On the Mac
  side, each `hosts` stops the sync with `is for repo tools only`.

Each tool must have a `summary` and a `category`. `<tools.toml>` in the
messages is the `tools.toml` path that the sync shows.

`selectable = false` is for a tool that other tools need, for example
`_security_base`. `add tool` refuses a tool with `selectable = false` that the
command names, with code 2. `replace tool` refuses it as its new tool only. The
message names the tools of the side whose `depends` name it, for example
`_security_base is not selectable. Select gitleaks, grype or osv-scanner.`
Without such a tool, the message is only `<tool> is not selectable.` `detect`
does not propose the tool. `sync` accepts a values file that names it, and
`check` shows a warning only. See [cli.md](cli.md#the-command-line).

`hosts` names the hosts where a command can select the tool, with the OS names
of mise, for example `hosts = ["macos"]`. The engine gives the host the name
`macos` for the Go name `darwin`. Another Go name stays as it is, so on such a
host each tool with `hosts` is refused. `add tool` and the new tool of
`replace tool` refuse a tool that the command names when its `hosts` do not
name the host, with code 2 and the message
`<tool> needs the host <hosts> - this host is <host>`. `detect` does not
propose the tool. `sync` and `check` do not examine `hosts`, so a CI job on
Linux still syncs a repository that has a macOS-only tool. These commands
examine `selectable` and `hosts` only for the names that the command gives,
not for their dependencies.

### The `[installers]` table

A Mac tool declares each via other than `"mise"` that its `[install]` entries
use, one `[installers.<via>]` table for each via (see
[mise.md](mise.md#the-install-table)). The TUI and `bootstrap mac detect` show
the kind of each Mac tool, and the TUI shows the uninstall lines of a change
that removes Mac tools (see [cli.md](cli.md#the-tui)). The engine names no via
other than `"mise"`: it reads these tables.

```toml
[installers.cask]
kind = "Homebrew cask"
note = "the next upgrade:brew uninstalls it."
rank = 2
```

- The via: `[a-z0-9][a-z0-9-]*`, other than `mise`, which is the frame
  installer of the engine (kind `mise tool`, rank 1).
- `kind`: a string that is not empty, the label of the kind.
- `rank`: an integer. When the entries of a tool have two vias, the kind with
  the higher rank wins; a tie takes the first entry in the order of the tools
  of the side, then of the file.
- `note`: an optional string, the line of the TUI for a removed tool of the
  kind. A kind with no note gives no line.
- A tool with no `[install]` entry is `config only`.
- Today `homebrew` (`formula` and `cask`) and `mas` (`mas`) of `macos/tools/`
  declare installers.

These stop the sync with code 2:

- An `[installers]` that is not a table of tables, a key of an entry other
  than `kind`, `rank` and `note`, an empty or missing `kind`, a `rank` that is
  not an integer, a `note` that is not a string, and `[installers.mise]`.
- Two tools of the side that declare one via, with the message
  `[installers.<via>] is declared in <tool folder> and in <tool folder> - keep
  one`.
- `[installers]` on the repo side, with the message
  `installers is for Mac tools only`.
- An `[install]` entry whose via no tool in the closure of the `depends` of its
  tool declares (the tool itself and the required members of the pack `base`
  included), so a selection always holds the declaring tool. The catalog check
  examines only a literal via and a literal key; the sync examines a templated
  via or key after the render.

### The categories file

Each side has one categories file: `repo/categories.toml` and
`macos/categories.toml`. Each entry is a `[category.<id>]` table with the key
`title`, a string. The order of the entries in the file is the order in the
TUI. A tool names one id with `category = "<id>"`.

```toml
[category.languages]
title = "Languages"
```

These stop the sync with code 2:

- A tool names an id that is not in the file of its side.
- The file of the side is missing. Each tool must name a category, so the
  sync always needs the file.
- A top-level key or table other than `[category]`.
- A `[category.<id>]` that is not a table, that has another key, that has no
  `title`, or whose `title` is not a string.

The sync never copies the categories file.

The last category of the repo side is `skills`: the tools that are only a Claude
Code skill. They are `audit-store`, `container-image`, `oidc`, `otel-lgtm`,
`postgres` and `temporal`. Each one has a `tools.toml` and the files of its
skill, with no install, no task and no detect script.

### The folder rules

- A repo tool folder must not have the name of the own folder of the side
  (`own_folder` of `[runner]`, `zz-repo` in the `mise` tool), and its
  name must not sort after it in byte order. A Mac tool folder has the same
  rule for the own folder of the Mac side (`zz-macos` in the `mise` tool). If
  not, the
  sync
  stops, because the folder of the owner in `conf.d/` must load
  last. A side where no tool declares `own_folder` has no such rule. See
  [mise.md](mise.md#zz-repo-and-zz-macos). The engine examines this rule after
  it loads the `tools.toml` of each tool, because `own_folder` is in one of
  them: the error of a `tools.toml` that does not load comes first. See
  [cli.md](cli.md#the-exit-codes) for the order of the errors.
- A Mac tool folder name has no whitespace and does not start with a dot.
- A folder whose name starts with `_` is a common tool, for example
  `_security_base`. It
  is not a member of a pack. See [packs.md](packs.md#common-tools).
- Two tools must not ship the same path. The repo side does not examine this
  rule, so
  examine it yourself when you add a file. On the Mac side, two selected tools
  that ship
  one target stop the sync.
- Each regular file of the tool folder, other than `tools.toml`, is below
  `files/`, `tasks/`, `scripts/` or `migrations/`. A file outside these folders
  is the old
  form of a tool folder, and it stops the sync.
- A file of `scripts/` must be `derive`, `check`, `after`, `detect`,
  `migrate-<tool>`, `default-<feature>` or `question-<name>`, where
  `<feature>` and `<name>` match `[a-z0-9][a-z0-9-]*`, or on the Mac side
  `before` and `inventory`. Any other file there stops the sync, and on the
  repo side `scripts/before` and `scripts/inventory` stop it with
  `is for Mac tools only`. The first setup of a Mac runs a `before` script
  (see [mac.md](mac.md#the-first-setup-and-exit-4)); today the `homebrew` tool
  ships one. The Mac side runs
  no `detect` script, and only the Mac side runs a `default-<feature>` and an
  `inventory` script (see [The `from` choices](#the-from-choices) and
  [cli.md](cli.md#the-package-scan-of-mac-detect)). Today the `homebrew` and
  `mas` tools of `macos/tools/` ship an `inventory` script. An `inventory`
  script prints one JSON object: `{"installed": [{"key": "<key>", "via":
  "<via>"}], "present": [...], "notes": [...]}`. The engine matches each entry
  by its key and its via against the `[install]` entries of the catalog.
  The sync never runs a `question-<name>` script: the `detect` of a question
  runs it as `"$BOOTSTRAP_TOOL_DIR/scripts/question-<name>"`, on both sides.
- A file of `migrations/` must be `<N>.py`, with an integer `<N>` of 2 or
  more and no leading zero, or `remove.py`. A name that starts with `_` or `.`
  is not a step, for example a library file `_common.py` or `__pycache__/`.
  Any other file there stops the sync. See
  [The `migrations/` folder](#the-migrations-folder).
- Each file below `files/` and `tasks/` has an entry: the entry names it in
  `source`, or a folder entry names a folder above it. A file without an entry
  stops the sync.
- A tool does not ship mise files, and a tool that ships a file that the sync
  also
  generates stops the sync. See [mise.md](mise.md#the-mise-sections)
  for the
  exceptions. A Mac tool that ships a file below `.config/mise/conf.d/` also
  stops the
  sync.

A tool name is the name of its folder. A pack name must not be a tool folder.

### The old keys

These keys are gone. Each stops the sync with a message that names the new
key: the top-level `seed` key, the old table of seed conditions
`[seed_requires]`, the `requires` and the `files` of an install entry, the
`extensions` key (now `[contributes.vscode] extensions`) and `[[precommit]]`
(now `[[contributes.pre-commit.repos]]` with an `id`). On the Mac side,
`stage = "shell"` also stops the sync and names `stage = "init"`.

### The `migrations/` folder

A tool with a structural change has a version and one migration step: a
change that a sync cannot do alone, for example a renamed or removed value
key, a renamed or removed shipped file or task, or a moved file. A tool with no
such change is version 1, with no `version` key and no step. Each structural
change adds 1 to `version`, and the tool has one step for its newest version,
`migrations/<version>.py`, which brings each older form of the tool to the
newest form in one run. For example, `repo/tools/python/` has `version = 4`
and `migrations/4.py`. When the folder has a step, its highest step must be
the version, else the sync stops with `the highest migration is
migrations/<N>.py, but the version of the tool is <version> - write version =
<N>`.

`migrations/remove.py` is the optional removal step of a tool: the engine runs
it when a removal drops the tool. The `claude` tool ships one: it deletes the
LSP plugin that `setup:ai` wrote.

The engine runs each step from the clone and never copies it. A step is a
Python uv script with the standard library only, the `Synced from bootstrap`
header and mode 755, and it imports the library
`repo/migrations/_migrate.py`. The protocol, the order of the steps and the
version record are in [cli.md](cli.md#the-migration-scripts).

## The `[files]` table

A `[files."<target>"]` table of a `tools.toml` is the entry of one config file
of the tool. The key is the target: the path in the repository, or the path
below `$HOME` on the Mac side, with no `~/`. A target has no `..` part and does
not start with `/`. The first segment of a target is not `@config-repo` or its
old name `@backup`, on both sides: that segment starts the manifest row of a
target in the config repo. On the Mac side, `root = "config-repo"` puts the
target below the config repo.

| Key              | Side | Meaning                                                                                                                                                                                                                                                                   |
| ---------------- | ---- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `source`         | Both | Necessary. The path below `files/`, with no `..` part. A folder copies each regular file below it, to the same path below the target. For `merge`, a spec `<name>.merge.toml`.                                                                                            |
| `mode`           | Both | `copy` (the default): copied on each run. `template`: rendered on each run. `seed`: written only when it is missing. `merge`: a shared file, merged item by item from its spec.                                                                                           |
| `render`         | Both | Only with `seed`. `true` renders the seed at its first write.                                                                                                                                                                                                             |
| `requires`       | Both | A list of exact paths. Each path must exist. It is relative to the root of the repository, or to `$HOME` on the Mac side (to the config repo with `root = "config-repo"`). It has no `..` part.                                                                           |
| `requires_found` | Repo | A list of file names, met when any one of them is found. See [repo.md](repo.md#requires_found). On the Mac side, it stops the sync.                                                                                                                                       |
| `format`         | Both | `text`, `json`, `jsonc`, `yaml` or `toml`: the type of the file, not the extension. It selects the parse check and the merge. The default comes from the extension.                                                                                                       |
| `when`           | Both | A condition, or a list of conditions. The entry applies only when each condition is true. See [The `when` conditions](#the-when-conditions).                                                                                                                              |
| `perm`           | Both | The mode of the file, an octal string, for example `"600"`. The default is the mode of the source.                                                                                                                                                                        |
| `dir_perm`       | Both | The mode of the folder of the target, an octal string, for example `"700"` for each file below `~/.ssh`.                                                                                                                                                                  |
| `root`           | Mac  | `home` (the default): the target is below `$HOME`. `config-repo`: the target is a real file below the config repo, the key `config_repo` of `macos.toml`. See [mac.md](mac.md#the-config-repo). Any other value stops the sync. On the repo side, the key stops the sync. |

The `.tmpl` suffix of a source is a name convention for a template. The `mode`
key, not the suffix, makes a file a template. A `copy` or `template` file is an
owned file: the sync writes it on each run, and it gets a row in the manifest.

An entry with a `when` condition that is false is not shipped, and the stale
rule removes a synced copy. For example, the task `git:merge:develop` of `git`
has
`when = "git.has_develop"`, a value of the derive script of `git`. See
[repo.md](repo.md#the-branch-model-and-the-merge-tasks).

Any other key stops the sync. `requires` and `requires_found` must
be
non-empty lists.

A `root = "config-repo"` entry has mode `copy`, `template` or `seed`. Mode
`merge` stops the sync. Its target must be a clean path, with no empty or `.`
part and no `/` at the end. Its first segment is not `dotfiles` (the links of
the `$HOME` targets are there), and no segment is `.git` (the git folder of the
clone). These two checks ignore case. Each error stops the sync.

When a `requires` path is not there, or no name of `requires_found` is found,
the sync does not write the
target. It counts a seed that exists as kept, so that seed is in `Kept seeds`.
It counts each other target as skipped. A generated target gets no row in
the manifest, so
after
a run, the stale rule removes a listed copy with the bootstrap header. A copy
without
the header, a seed and a merge target stay.

- A file that the consumer owns after the first write is a seed. A config file
  that a
  project tunes, for example the rules of a linter (`.config/swiftlint.yml`,
  `.config/detekt.yml`), is a seed.
- A seed that applies only when the consumer has a specific file also gets
  `requires`,
  for example `requires = ["package.json"]`.
- A shared file is in [cli.md](cli.md#shared-files). The
  `pre-commit`, `dprint`, `git`, `vscode` and `claude` (`CLAUDE.md`) tools of
  `repo/tools/` and the
  `claude`, `gem`, `gh` and `superfile` tools of `macos/tools/` have one. The
  Mac `claude` tool also ships the copy file `.claude/hooks/npm-normalize.sh`
  (`perm = "755"`), the `PreToolUse` hook that its `settings.json` spec adds.
- A skill is a group of `[files]` entries, each with the condition
  `claude.skills`. See [Skills](#skills).
- The test `e2e/macostools` fails when a `[files]` table gives `mode = "seed"`
  to a
  JSON, YAML
  or TOML target of a Mac tool.

### The `when` conditions

`when` of a `[files]` or a `[tasks]` entry is a string or a list of strings. A
string is one condition. In a list, each condition must be true. A list is not
empty, and it has no condition two times.

| Condition            | True when                                      |
| -------------------- | ---------------------------------------------- |
| `<path>`             | The value at the path is `true`.               |
| `<path>:<item>`      | The value at the path is a list with the item. |
| `!` and one of these | The condition after the `!` is not true.       |

`<path>` is a value path `<tool>.<path>` in the values of all tools. A missing
value is not `true`, and a value that is not a list holds no item. For example:

```toml
[files.".claude/skills/x/references/web.md"]
source = "web.md"
when = [ "claude.skills", "x.parts:web" ]
```

- The item test is only for the list form. A string with a `:` stops the sync:
  write a list with one condition.
- `<item>` matches `[a-z0-9][a-z0-9-]*`, or it is one `{name}` of the `each`
  path of the same `[tasks]` entry, for example
  `when = [ "x.deploys:{project}" ]` with `each = "projects.{project}"`. Then
  the sync examines the condition for each file of the entry, with the name of
  its table. See [repo.md](repo.md#the-template-context) for the order. A
  `{name}` that `each` does not have stops the sync, and so does each `{name}`
  on the Mac side.

## The `[tasks]` table

A `[tasks."<path>"]` table is the entry of one task file of the tool. The key is
the path below the task root in the target (`tasks_root`; see
[The task keys](#the-task-keys)), for example
`code/lint/70-ruff.py`. The header comments `# MISE` and `# USAGE` stay in
the task file, a Python task of the repo side or of the Mac side.

| Key              | Side | Meaning                                                                                                                                                                                                                                                                                           |
| ---------------- | ---- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `source`         | Both | Necessary. The path below `tasks/`, with no `..` part. The tools use a flat name: `code-lint-ruff.py`.                                                                                                                                                                                            |
| `mode`           | Both | `copy` (the default) or `template`.                                                                                                                                                                                                                                                               |
| `requires`       | Both | As in `[files]`.                                                                                                                                                                                                                                                                                  |
| `requires_found` | Repo | As in `[files]`.                                                                                                                                                                                                                                                                                  |
| `when`           | Both | As in `[files]`. With `each`, an item can be a `{name}` of its path. See [The `when` conditions](#the-when-conditions).                                                                                                                                                                           |
| `library`        | Both | `true` for a library, on any path, for example a module of `_scripts/`. It is the one marker of a library. A library is not a task.                                                                                                                                                               |
| `each`           | Repo | A value path of `repo.toml` with `{name}` parts, for example `"release.{project}.{kind}"`. The sync renders the entry one time for each table at that path; the key of the entry has the same `{name}` parts, for example `release/{project}/{kind}.py`. It needs `mode = "template"`. See below. |
| `replaces`       | Both | A non-empty list of `sha256:<64 hex>` items, in lower case: the hashes of the known old copies of a part, for example the copy of a stackgen pack. Only a part in the folder of its group has it, for example `test/golden/40-swift.py`. The repo side acts on it; see below.                     |
| `dispatches`     | Repo | A non-empty list of the groups whose parts the task runs, for example `["code/lint"]`. See [The task keys](#the-task-keys).                                                                                                                                                                       |

The rules of the task files:

- The `mise` tool ships each orchestrator `_default.py`, for example
  `code/format/_default.py`. Each other tool ships its own task files below it.
- An orchestrator runs the leaf tasks of its group with `own_tasks`, which
  returns the names sorted. The groups are the `dispatches` of the task entries,
  and the name rule of a part is `part_pattern` (see [The task
  keys](#the-task-keys)). The `mise` tool declares the groups `code/check`,
  `code/format`, `code/lint`, `code/sec`, `setup/deps`, `setup/secrets`, `test`,
  `test/e2e` and `test/golden`, and the rule `^[0-9][0-9]-.`. Thus a leaf task
  of a group has a number prefix for its run order: an order number; tens by
  convention, for example `code/lint/70-ruff.py`. `own_tasks` skips a task of
  the repository without a prefix, and `bootstrap check` warns about an
  executable file of a group folder whose file name and task name do not match
  the rule, and whose name does not start with `_`. As mise does, `own_tasks`
  takes a Python part `NN-<name>.py` as the task `NN-<name>` when no `NN-<name>`
  exists.
- A task that a user or another task calls by its name has no prefix, for
  example `git:merge:develop` and `setup:dprint`.
- Each task file is a Python uv script with the `.py` extension, and a
  template is `<name>.py.tmpl`. mise removes `.py` from the task name. dprint
  is the one formatter of each `.py` file: on the repo side the block `ruff`
  of the `python` tool, and on the Mac side the block `ruff` of the global
  config of `macos/tools/dprint/`. No tool ships a `ruff format` gate, and
  `code:format:40-ruff` is gone. The gates `code:lint:70-ruff` and
  `code:check:50-pyrefly` run only with a `pyproject.toml` (`requires_found`),
  and their `# FILES` header excludes `.config/mise/tasks/**`.
- An entry with `each` gives one file for each table at its path, in key
  order, and none when the path has no table. A table whose `{name}` condition
  of
  `when` is false gives no file. Each `{name}` of the key becomes
  the key of the table at that part of the path, which must be letters,
  digits, `-` and `_`. The template gets `.each`: each `{name}` and `value`,
  the table (see [repo.md](repo.md#the-template-context)). When a table goes, or
  its condition becomes false, the stale rule removes its file. A `{name}` part
  of a key needs `each`, and
  `each` is not for the Mac side.
- A known old copy of a part is a regular file at the old path of its group
  (`test/golden`) or at `<group>/50-local`, whose sha256 is in `replaces` of
  that part, and the tool of the part is selected. `bootstrap migrate` removes
  it, as one change for each tool, before it moves the own test tasks to
  `50-local`. Until then, `bootstrap sync` and `bootstrap check` stop with
  code 2. A file with another hash is the repository's own task, and it
  stays. A copy of a tool that is not selected stays too. See
  [cli.md](cli.md#migrate).

### The `#FILES` header of a gate

A `code:format:*`, `code:lint:*` or `code:check:*` gate gets its files from
`helpers.gate_files` of `helpers.py` (see
[mise.md](mise.md#the-file-sets-of-the-gates)). Its `# FILES` header names the
files of its language, right after its `# USAGE` lines:

```python
# FILES include="*.swift" exclude="*.generated.swift .build/** .swiftpm/**"
```

- The helper reads the top block of the gate file: each line from line 1 to the
  first line that is neither a comment nor blank. A `# FILES` line is a line
  of that block that starts with `# FILES ` or `#FILES ` (dprint writes the
  space).
- The keys are `include`, `exclude` and `shebang`. Each value is in double
  quotes, a list of patterns separated by blanks. An empty value is an empty
  list.
- No `# FILES` line, no `include` key or `include=""`: every file of the set.
- `shebang="sh bash"`: a file whose `#!` line names one of these interpreters
  is included too. A file that the `include` patterns match is dropped when
  its `#!` names a known shell (`sh bash dash ksh mksh zsh fish csh tcsh`)
  that is not in the list. Another interpreter, or no `#!` line, keeps it.
- Two `# FILES` lines, a key other than these three, a key twice or a value
  without double quotes is malformed: the gate stops with exit 2.

A gate of a repository can have the header too. A gate with
`# USAGE flag "--all"` gets `--all` from its orchestrator.

## The detect script

`scripts/detect` of a repo tool tells whether the repository uses the tool,
and which folders are projects of the tool. `bootstrap detect` and
`bootstrap check` run it from the clone, one time, in the root of the
repository. The engine walks no folder: the script reads only the folders of
its input. See [cli.md](cli.md#the-projects-of-detect).

Its stdin is one JSON object, the input of the scripts of the engine (see
[cli.md](cli.md#the-scripts-of-a-tool)) with two more keys:

- `folders`: the candidate folders of the repository, POSIX paths relative to
  the root, `.` first. They are `.` and each folder of
  `git ls-files -z --cached --others --exclude-standard`, without `.git`,
  `.config`, `node_modules` and `vendor`, sorted. When git fails, `folders` is
  `["."]`.
- `declared`: the folders of the declared projects of the tool
  (`[tools.<tool>].projects`, each name mapped to the `folder` of its
  `[projects.<name>]` in `repo.toml`), `[]` when none.

It prints one JSON object on stdout:

- `result`: `match`, `none` or `mismatch`, the decision for the tool itself.
- `evidence`: the config files, never lock files, each path relative to the
  root.
- `projects`: the folders that are projects of the tool, each a POSIX path
  relative to the root, `.` for the root. A script with no project concept
  omits it or gives `[]`. Each folder must be one of `folders`. A script that
  reports a project gives `match` or `mismatch`, never `none`, and a
  `root_only` tool reports no project. The engine refuses any other list with
  code 2.
- `message`: the reason.

The rules of the catalog scripts:

- A script that reports projects filters the candidates with the rules of the
  task fallback (`helpers.project_folders`), so `detect` and the tasks agree:
  a folder at most 4 levels below the root, no path part `testdata`,
  `fixtures` or `__fixtures__`, and no folder inside a `.xcodeproj` or
  `.xcworkspace` bundle. The engine applies no filter of its own and no
  nesting rule across tools: a `package.json` in `api/web/` is a project of
  `node` also when `api/` is a Go project.
- The scripts are bash. The 14 scripts that read folders (`node`, `python`,
  `rust`, `go`, `flutter`, `swift`, `pnpm`, `aube`, `kotlin`, `android`,
  `java`, `apko`, `melange` and `docker`) read `folders` with the `jq` of
  `PATH`, else with `mise x jq@latest -- jq`, as a NUL-separated list, so a
  folder name with a line break stays one folder. Only `kotlin`, `android` and
  `java` also read `declared`, in the same way. These scripts write their
  output with `jq --args`, so a `"` or a `\` in a folder name is escaped. The 9
  scripts that read the root only (`claude`, `cloudflare`, `doppler`,
  `firebase`, `fnox`, `gcloud`, `github`, `gitlab` and `pulumi`) discard stdin.
- `node`, `python`, `rust`, `go`, `flutter` and `swift` report each candidate
  with their manifest (with the content check of the script, for example a
  `Cargo.toml` with `[package]`). `pnpm` and `aube` report each candidate with
  their workspace file; `pnpm` gives `mismatch` when a candidate has
  `aube-workspace.yaml`. Gradle files with the plugin text but with no settings
  file give `match` with no projects. The Gradle tools (`kotlin`, `android`,
  `java`) report
  each Gradle build root (a folder with `settings.gradle.kts` or
  `settings.gradle`) whose build files use the plugin of the tool, outside each
  Flutter project. They also report a folder of `declared` whose build root,
  or, for a Flutter project, whose `android/` folder, is such a build root, and
  then leave out that build root, as `helpers.project_folders` maps the
  folder. A Gradle module is not a project of its own. `apko`, `melange` and
  `docker` search the candidates at depth 0 and 1, and report no projects. The
  other scripts read the root only, and report no projects.
- An older engine gives no `folders` and no `declared`, and runs the script in
  the root and in each candidate folder. The script then reads `["."]`, its
  working folder, and `[]`, so it does what it did before, folder by folder.
  The scripts that searched below their folder (`apko`, `melange`, `docker`
  and the Gradle tools) keep `find -maxdepth 2` from the working folder.

## Workspace readers

A language tool with a native workspace ships one workspace reader: a library
`_scripts/workspace_<tool>.py` with a `[tasks]` entry with `library = true`,
which the top-level key `workspace_reader` names. The reader gives the
workspace roots of the repository and their members, from the native
manifest. bootstrap never writes a manifest, and `repo.toml` lists only the
projects. The tasks of the tool import it from `_scripts/` through
`helpers.project_folders`, which puts each member in the run of its workspace
root. `bootstrap detect` and `bootstrap check` run the same file from the
clone, for the members and the links of the projects (see
[cli.md](cli.md#the-projects-of-detect)). The engine names no manifest. The
go tasks do not use the reader: each `go.mod` folder is its own run folder,
and the `go` reader serves only `detect` and `check`.

| Tool      | Manifest                                              | Members                                                        | Marker           |
| --------- | ----------------------------------------------------- | -------------------------------------------------------------- | ---------------- |
| `pnpm`    | `pnpm-workspace.yaml`                                 | The globs of `packages`; a glob with `!` excludes              | `package.json`   |
| `aube`    | `aube-workspace.yaml`                                 | The globs of `packages`; a glob with `!` excludes              | `package.json`   |
| `python`  | `[tool.uv.workspace]` of `pyproject.toml`             | The globs of `members`, without the globs of `exclude`         | `pyproject.toml` |
| `rust`    | `[workspace]` of `Cargo.toml`                         | The globs of `members`, without the paths of `exclude` (below) | `Cargo.toml`     |
| `flutter` | The `workspace:` list of `pubspec.yaml`               | The paths of the list                                          | `pubspec.yaml`   |
| `go`      | `go.work`, only when git tracks or does not ignore it | The folders of the `use` directives                            | `go.mod`         |

Gradle and swift have no reader. npm and yarn workspaces (the `workspaces`
field of `package.json`) are not supported, because bootstrap selects pnpm or
aube.

The contract of a reader:

- `workspaces(root, folders)` returns a list of
  `{"root": <folder>, "members": [<folder>, ...]}`. `root` is the absolute path
  of the repository. `folders` are the candidate folders, POSIX paths relative
  to `root` (`.` is the root). The function normalises each folder with
  `posixpath.normpath`, and uses a folder given two times one time. A
  `folders` value that is not a list, an item that is not a string, an
  absolute item and an item with a `..` part raise `ValueError`.
- It drops a candidate folder deeper than 4 path parts (`.` is 0, `a/b/c/d`
  is 4), and each folder that `helpers.tracked_folders` drops: a folder that
  git ignores, a submodule, a nested repository, and a folder with a part
  `.git`, `.config`, `node_modules` or `vendor`.
- For each other candidate folder that has the manifest, with a workspace
  declaration, it gives one entry, in the order of `folders`. The reader finds
  the manifest on the file system (`os.path.isfile`). The `go` reader is
  different: it reads a `go.work` only when
  `git ls-files -z --cached --others --exclude-standard -- <path>` lists it,
  because the `git` tool ignores `go.work`. A manifest without a workspace
  declaration gives no entry. A declaration with no members gives an entry
  with `members` `[]`.
- The members come from `helpers.glob_members`: sorted, relative to the
  repository root, and never the workspace root itself. A member counts only
  when the git file list has `<member>/<marker>`.
- The `rust` reader reads each `exclude` entry of Cargo as a literal path,
  not a glob: a member at or below an `exclude` path is dropped, unless it is
  at or below a plain `members` entry (with no `*`, `?` or `[`), as
  `is_excluded` of Cargo does. The `python` reader reads `exclude` as globs.
- The readers read YAML with `mise x -- yq -o json` (through `helpers.tool`)
  and the `json` module, and TOML with `tomllib`. They use the standard
  library only. An empty YAML document is a mapping with no keys, and a key
  whose value is null is missing.
- A manifest that cannot be read or parsed, a top level that is not a
  mapping, a list key that is not a list, an item that is not a string, a YAML
  file with more than one document, and a `yq` or `mise` call that fails raise
  `ValueError`. The text names the file by its path relative to the repository
  root.
- Run as a script, the reader reads one JSON object on stdin: the input of the
  scripts of the engine (`{"tool", "values", "repo": {"root", ...}}`) and an
  optional `"folders"` list, else `["."]`. It prints one JSON object
  `{"workspaces": [...]}` on stdout and exits 0. Each reader has the same
  error contract: a manifest error, a `ValueError` and an input that is not one
  JSON object with a `repo.root` string exit 2 with one stderr line, which
  `helpers.print_error` writes with no prefix; a git failure exits with the
  code of git.
- The import preamble puts the folder of its own file on `sys.path`. When
  that folder has no `helpers.py` (a run from the clone), it also puts the
  folder `../../mise/tasks` of its own file, the folder of `helpers.py` in
  the catalog layout. When `BOOTSTRAP_HELPERS` is set, its folder comes
  first. In a consumer, `_scripts/` holds the reader and `helpers.py`. The
  engine sets no `BOOTSTRAP_HELPERS` and names no path: it runs the reader
  from the clone with `MISE_ENV` set to `main_env`.

See
[`docs/memory/decisions/2026-12-12-workspace-readers.md`](../memory/decisions/2026-12-12-workspace-readers.md).

## The `[formatter]` table

A repo tool can have one `[formatter]` table: the formatter that the sync runs
on each rendered file before the compare. See
[cli.md](cli.md#the-formatter).

| Key       | Meaning                                                                                                              |
| --------- | -------------------------------------------------------------------------------------------------------------------- |
| `command` | A shell command. It runs in the stage folder, and gets the paths of the files on stdin, one for each line.           |
| `configs` | A list of the names of the config files of the formatter. The stage gets a copy of each one that the repository has. |

The table has exactly these two keys. At most one selected tool can have a
`[formatter]`. The `dprint` tool has it:

```toml
[formatter]
command = "dprint fmt --no-gitignore --allow-no-files --stdin-files"
configs = [ "dprint.json", "dprint.jsonc", ".config/dprint.jsonc" ]
```

## The `[lsp]` table

A repo tool can have `[lsp.<server>]` tables: each is a language server that
the tool provides for an editor. `bootstrap lsp`, the `lsp` field of
`describe` and the task `code:lsp:check` read them. `setup:ai` of the `claude`
tool also reads them, through `bootstrap lsp`, and writes them into the Claude
Code plugin `bootstrap-lsp` (see [repo.md](repo.md#the-lsp-plugin)). See
[cli.md](cli.md#lsp).

| Key                      | Meaning                                                                                                                                          |
| ------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------ |
| `command`                | Necessary. One binary, with no whitespace. The rest of the command line goes in `args`.                                                          |
| `args`                   | A list of strings, the arguments of `command`. The default is `[]`.                                                                              |
| `extensions`             | Necessary. A table of `".<ext>" = "<language id>"` that is not empty.                                                                            |
| `startup_timeout`        | An integer of milliseconds above 0. Left out of the output when it is not set.                                                                   |
| `initialization_options` | A table: the options that the editor sends in the initialize request. Left out of the output when it is not set.                                 |
| `source`                 | Necessary. The mise tool of the same tool that provides `command`, an `[install]` or `[install_env.<env>]` key with `via = "mise"`, or `"host"`. |

A server follows its source pin: it is listed only when its tool is in the main
environment (`main_env`)
and the `requires_found` of its source pin is met. `"host"` is a command of the
host, for example `sourcekit-lsp` of Xcode. An `[lsp]` table has no
`requires_found` of its own.

`bootstrap check` and the sync stop with code 2 for a table with no `command`,
a `command` with whitespace, no `extensions` or an empty one, a bad `args`,
`startup_timeout` or `initialization_options`, no `source`, a `source` that is
neither `"host"` nor a mise
tool that the same tool pins, any other key, and one server name in two tools.

```toml
[lsp.kotlin-lsp]
args = [ "--stdio" ]
command = "kotlin-lsp"
extensions = { ".kt" = "kotlin", ".kts" = "kotlin" }
source = "http:kotlin-lsp"
startup_timeout = 60000
```

## The header of a source file

Each file that is neither a seed nor a merge source has this header in its
source, in the comment syntax of the file. `<path>` is the path of the source in
the tool folder, for example `files/.gitignore` or `tasks/code-format.py.tmpl`:

```text
# Synced from bootstrap: repo/tools/<tool>/<path>. Do not edit this file.
# The next sync writes it again, and each change in this file is lost.
```

A file of a Mac tool has `macos/tools/<tool>/<path>` in the header.

| Kind of file   | Place of the header                                                              |
| -------------- | -------------------------------------------------------------------------------- |
| A script       | After the shebang.                                                               |
| YAML           | After `---` when the file has it.                                                |
| TOML           | After a `# :schema` line when the file has it.                                   |
| JSONC          | Inside `{`.                                                                      |
| Markdown       | As an HTML comment.                                                              |
| A `SKILL.md`   | On lines 2 and 3, as YAML comments inside the frontmatter that starts on line 1. |
| Any other file | On the first line.                                                               |

The sync does not add this header to a shipped file. The generator of the mise
config
writes the same two lines in each generated mise file. See
[mise.md](mise.md#the-generated-files). The detection of the header is in
[cli.md](cli.md#the-header).

Claude Code reads the frontmatter of a `SKILL.md` only when it starts on line
1, so the header of a skill is not an HTML comment above it. The header
detection reads the first 3 lines, so it finds the header on lines 2 and 3.

A seed and a merge spec have no header. The sync writes the shared header into
a shared file of a format with comments. See
[cli.md](cli.md#the-header).

## The `[defaults]`, `[questions]` and `[contributes]` tables

A `tools.toml` can have four optional tables for the values of a tool: these
three and `[choices]`. A template reads the values as `.config` (the values of
its tool) and `.all` (the values of each selected tool, by tool name). The
`pre-commit`, `dprint`, `vscode`, `mise` and `claude` tools of `repo/tools/` use
`[defaults]`, and so do `go`, `rust`, `swift`, `kotlin` and `android` for
`check_tests`, and `node`, `android`, `swift`, `cloudflare`, `gcloud` and
`firebase` for their lists (`skills`, `icons`, `services` and `deploy`). `node`,
`android` and `swift` use `[choices]` for `skills`, `cloudflare`, `gcloud` and
`firebase` for `services`, and `audit-store` uses `[questions]` and `[choices]`
for `datastore`. Many repo tools use `[contributes]` for the hooks of
`pre-commit`, the blocks of `dprint`, the extensions of `vscode` and the lines
of the `CLAUDE.md` section of `claude` (`[contributes.claude.claude_md.deps]`
and `[contributes.claude.claude_md.gates]`). A tool can also add `code_files`
patterns of `mise` there. Mac tools such as `fish`, `git`, `ssh`, `gh` and
`macos-defaults` use `[defaults]` or `[questions]`. The Mac tools `1password`,
`bitwarden`, `orbstack`, `bash`, `zsh`, `fish` and the Chromium browsers
(`google-chrome`, `brave-browser`, `microsoft-edge`, `opera`,
`thebrowsercompany-dia`, `comet`) use `[contributes]`, and the contributors of a
Mac skill add their lines in `[contributes.<owner>.skill.lines]` (see
[Skills](#skills)). The merge of these values is in
[cli.md](cli.md#the-values-of-a-tool).

```toml
[defaults]
registry = "https://registry.example.com"

[questions.team]
detect = "git config user.email"
example = "platform"
question = "Which team owns this repository?"

[contributes.vscode]
settings = [ "editor.formatOnSave" ]
```

| Table                                           | Keys                                                                                                                                             | Meaning                                      |
| ----------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------ | -------------------------------------------- |
| `[defaults]`                                    | Any key                                                                                                                                          | The values of the tool.                      |
| `[questions.<key>]`                             | `question` (necessary, a string), `detect` (a string, a shell command), `example`, `group` (a string), `note` (a string), `optional` (a boolean) | The question for one value.                  |
| `[contributes.<tool>]`                          | Any key                                                                                                                                          | Values for another selected tool.            |
| `[choices]`                                     | A dotted value key: a list of strings, or a table `{ from = "<path>" }`                                                                          | The permitted values of a value key.         |
| `[[contributes_items.<owner>."<target>".item]]` | The item keys of the merge spec of `<owner>` for `<target>`                                                                                      | Items for a merge-mode file of another tool. |

The repo side examines these tables for each selected tool, and the Mac side for
each tool of the clone. These stop the sync:

- `[defaults]` is not a table.
- `[questions]` or `[contributes]` is not a table, or one of its entries is not
  a table.
- A `[questions.<key>]` has another key, has no `question`, or has a `question`
  or a
  `detect` that is not a string.
- A `[questions.<key>]` has a `group` or a `note` that is not a string, or an
  `optional` that is not `true` or `false`.
- A `[questions.<key>]` has a `group` and `optional = true`. `optional = false`
  with a `group` is valid.

A string of a `[contributes.<tool>]` table can be a template (`<% %>`). The
engine renders it with the values of its own tool, the contributing tool, in
two passes of the merge (see [cli.md](cli.md#the-values-of-a-tool)). The
context has only these values:

| Value      | Content                                                                                                                                                                                                                                                     |
| ---------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `.config`  | The merged values of the contributing tool after the first pass, in which the contributions are not rendered.                                                                                                                                               |
| `.env`     | `HOME` and `USER`.                                                                                                                                                                                                                                          |
| `.install` | Each `[install]` entry of the selected tools, with the overrides of the values file, and each own `[install]` entry, by via: a map from the via to a map from the rendered key to the properties of the entry (see [mise.md](mise.md#the-install-context)). |

For example, a tool gives the folder of its app, which an override of the
values file can set as `appdir` of the cask:

```toml
[install."x<% with .config.channel %>@<% . %><% end %>"]
via = "cask"

[contributes.mise.features.browser.x]
path = '<% $p := index .install.cask (printf "x@%s" .config.channel) %><% if test.IsKind "map" $p %><% $p.appdir | default "~/Applications" %><% else %>~/Applications<% end %>'
```

A render that fails, or an `[install]` key that cannot render, stops the sync
with code 2. The context has no `.all`.

`[choices]` limits a value of the tool. Its key is a value key of the tool,
or a dotted path below the values of the tool, written as a quoted TOML key,
for example `"defaults.features.ssh-agent"`. Each segment of a dotted key must
not be empty. An entry is a list of strings, or a table `{ from = "<path>" }`
(see [The `from` choices](#the-from-choices)). For example, the
Mac browser tools select the channel of their cask:

```toml
[defaults]
channel = "" # the stable channel

[choices]
channel = [ "", "beta", "esr", "developer-edition", "nightly" ]

[install."firefox<% with .config.channel %>@<% . %><% end %>"]
via = "cask"
```

- Each list entry of `[choices]` must be a list of distinct strings that is
  not empty. Else the sync stops with code 2, on both sides.
- After the merge of the values (see
  [cli.md](cli.md#the-values-of-a-tool)), a key of a list entry with a value
  that is not in its list stops the sync with code 2:
  `[tools.<tool>] of <values file> sets <key> to <value>, which is not one of
  its choices - the choices are <list>`. A key with no value is not examined.
- When the value is a list, each item must be a choice. Else the sync stops with
  code 2, and the message names the items that are not:
  `[tools.<tool>] of <values file> sets <key> to a list with <items>, not one of
  its choices - the choices are <list>`.
- The value has the form of `[defaults]`: a string for a list, or a list for a
  string, stops the sync with code 2.
- A list in `[defaults]` follows the same rule: an item that is not a choice
  stops the sync with code 2. A `{ from }` choice takes only a string.
- `bootstrap mac detect` renders a template key of `[install]` once for each
  choice. See
  [cli.md](cli.md#the-package-scan-of-mac-detect).

### The `from` choices

A `{ from = "<path>" }` entry picks one of the tools that contribute to a
table. `<path>` is a dotted path into the merged values of the same tool. The
candidates are the keys of the table at `<path>` that are names of selected
tools; the other keys are not candidates. The value of the choice key is the
pick. For example, the `mise` tool of `macos/tools/` picks the SSH agent:

```toml
[defaults.defaults.features]
ssh-agent = ""

[choices]
"defaults.features.ssh-agent" = { from = "features.ssh-agent" }
```

Here the first segment `defaults` is a value key of the tool, not the
`[defaults]` table: a user writes the pick in `[tools.mise.defaults.features]`.

The pick rule, after the merge of the values:

| Candidates | No value, or `""`                                                                                                                                | A value that is a candidate | A value that is not a candidate |
| ---------- | ------------------------------------------------------------------------------------------------------------------------------------------------ | --------------------------- | ------------------------------- |
| 0          | The value is `""`.                                                                                                                               | -                           | Code 2.                         |
| 1          | The value is that candidate.                                                                                                                     | It stays.                   | Code 2.                         |
| 2 or more  | Code 2: `[tools.<tool>] of <values file> has no pick for <key> - the candidates are <list> - add <key> = "<first candidate>" to [tools.<tool>]`. | It stays.                   | Code 2.                         |

A value that is not a candidate gives `[tools.<tool>] of <values file> sets
<key> to <value>, which is not one of the tools that give <path> - the
candidates are <list>` (`none` with 0 candidates). A write command and a read
command merge with no pick check: they apply the pick rule, but a missing or
a wrong pick does not stop them (see
[cli.md](cli.md#the-values-of-a-tool)).

These stop the sync with code 2, on both sides:

- A table entry with a key other than `from`, or a `from` that is not a dotted
  path: `[choices] <key>: a table must have only the key from, a dotted path`.
- The last segment of the key of a `{ from }` entry does not match
  `[a-z0-9][a-z0-9-]*`.
- Two `{ from }` entries of the selected tools end in the same last segment.
- A parent segment of the choice key holds a value that is not a table.

The last segment of the key is the feature, for example `ssh-agent`. A tool
can have the script `scripts/default-<feature>`, for example
`scripts/default-ssh-agent`. The Mac sync runs the script of the picked tool
of each `{ from }` choice:

- When: at each sync that is not a dry run, after the `after` scripts of the
  end of the sync, one script after another, in the order of the picks (by
  owner tool, then key). A pick of no tool, and a picked tool with no such
  script, run nothing. The repo side runs no `default-<feature>` script.
- Input: the input of an `after` script, the merged values of the picked tool.
- Output: nothing, or one JSON object with the optional keys `warnings` (a
  list of strings), `errors` (a list of strings) and `restart` (a string). A
  warning prints as a warning, and an error as an error. `restart` asks for a
  new terminal, as for an `after` script.
- A feature script never stops the sync. An exit code that is not 0, or
  output that is not such an object, is an error that names the script, with
  its stderr lines. After all steps, the sync exits 1 when a script gave an
  error, and 4 when a script asked for a restart. See
  [mac.md](mac.md#the-run-order).
- The script must be idempotent: it runs at each sync.

`[[contributes_items.<owner>."<target>".item]]` adds items to the merge-mode
file `<target>` of the tool `<owner>`, in the item format of the merge spec of
the owner. The owner stays the one owner of the file. The values merge of
`[contributes.<tool>]` does not read this key. For example, `virajp-plugins`
adds the vwf lines to `.gitignore` of `git`:

```toml
[[contributes_items.git.".gitignore".item]]
value = "docs/scratchpad/"
```

- The sync adds the items of each selected tool after the items of the spec of
  the owner, in the order of the names of the contributing tools, with no
  duplicate: an item whose identity is already there is not added again.
- The override table of the owner's file applies to them. An override that
  names an item that any tool of the clone contributes to that file is known,
  also when that tool is not selected.
- A contribution to an owner that is not selected adds nothing.

The repo side examines this key for each tool of the clone. These stop the
sync and `bootstrap check` with code 2:

- `[contributes_items]` is not a table of `[contributes_items.<owner>]` tables,
  or a `[contributes_items.<owner>."<target>"]` holds another key than `item`,
  or an `item` is not a list of tables.
- `<owner>` is not a tool of the clone.
- `<owner>` declares no `[files."<target>"]` with `mode = "merge"`.
- An item that does not parse in the item format of the spec of the owner fails
  that file.

`group`, `note` and `optional` change the answer that a question needs:

- `group` gives the name of a group of questions of the tool, for example
  `group = "email"`. A group needs at least one answer that is not empty. A
  question of a group needs no key in the values file.
- `optional = true`: the question can have no answer.
- `note` is a line that `bootstrap migrate` shows under the question.
- An empty string `""` is a valid answer, and it means no answer. `migrate`
  writes `""` for an optional or a group question that the user leaves empty,
  so a later `migrate` does not ask it again.

`bootstrap migrate` and `bootstrap add` ask the questions, and `detect` of a
question gives the candidates: one for each line of its output,
`<value>` or `<value><tab><label>`. One candidate starts the field, and 2 or
more give a list. See
[cli.md](cli.md#the-candidates-of-a-detect). `sync` and `check` stop with
code 2 for a question of a selected tool without an answer: run
`bootstrap migrate`. A question with no `group` and no `optional = true` needs a
key, and `""` is an answer. An optional question can have no key or `""`. A
group whose answers are all empty or missing also stops `sync` and `check`
with code 2, for example
`the group git.email has no answer in macos.toml - run bootstrap mac migrate`.
A template that needs a value without a question uses
`required`, which fails that file with its message.

## Skills

A tool that owns a Claude Code skill ships its folder
`.claude/skills/<skill>/` with at least these three `[files]` entries:

| File                        | Mode       | Use                                                                      |
| --------------------------- | ---------- | ------------------------------------------------------------------------ |
| `SKILL.md`                  | `template` | The skill. It reads `.all` and `.config`, and names each reference file. |
| `references/conventions.md` | `copy`     | The conventions of the skill.                                            |
| `references/local.md`       | `seed`     | The own rules of the consumer. `SKILL.md` always names it.               |

A skill can have more reference files, each a `copy` entry
`references/<name>.md`. `git-workflow` of the Mac `git` tool has six entries:
`SKILL.md`, `references/conventions.md`, `references/landing.md`,
`references/long-runs.md`, `references/plain-git.md` and the seed
`references/local.md`.

The limits of the source files of a new skill are below. The frontmatter and the
lines of the `Synced from bootstrap` header do not count. Each new skill obeys
the limits, and an older skill can be longer.

| File                        | Limit                                                                               |
| --------------------------- | ----------------------------------------------------------------------------------- |
| `SKILL.md`                  | 60 lines. A tool with services also has one pointer line for each selected service. |
| `references/conventions.md` | 25 lines.                                                                           |
| `references/<service>.md`   | 40 lines.                                                                           |
| Each other reference file   | 40 lines.                                                                           |

A tool with services has one skill for the product: `cloudflare`, `gcloud` and
`firebase`. The list `services` of `[tools.<tool>]` selects the services:
`SKILL.md` gives one line for each, with a pointer to its reference file and to
its documentation. A service with
customisation has a fourth kind of entry,
`references/<service>.md` (mode `copy`), with
`when = ["claude.skills", "<tool>.services:<service>"]`. Today each choice of
`services` of the three tools has one. A service with no customisation has no
reference file, but its choice, its pointer line and its pack stay.

An owner can have two skills: the Mac `git` tool owns `git-identity` and
`git-workflow`. A contribution goes to one skill: `[defaults.skill.lines]` of
`git` is only for `git-identity`.

A short contribution of another tool is a value: on the Mac side, the owner
has `[defaults.skill.lines]` as an empty table, a contributor writes
`[contributes.<owner>.skill.lines] <tool> = "<line>"`, and `SKILL.md` renders
one bullet for each key, in key order. A long contribution is a copy file
`references/<tool>.md` that the contributing tool ships into the skill folder
of the owner. A template tests that a tool is selected with
`has .all "<tool>"`, because a tool with no `[defaults]` is an empty table.
The stale rule removes the synced files of a tool that leaves the selection.
The seed `references/local.md` stays.

Each skill entry has the condition `claude.skills`. An optional skill also has
an item of a list of its tool, for example
`when = ["claude.skills", "node.skills:effect"]`: `node` is in each repository
as a dependency of `linter`, so the repository selects the skill. The optional
skills are the choices of `skills` of `node`, `android` (`compose`) and `swift`
(`swiftui`). A skill can also have `requires_found`, for example `flutter` with
`pubspec.yaml` and `android` with a Gradle settings file, or `requires`, for
example `github-actions` with `.github/workflows`.

The `claude` tool of each side
has `[defaults] skills = true`, so a consumer without `claude`, or with
`skills = false`, gets no skill. On the repo side, `skills` does not stop the
bootstrap section of `CLAUDE.md`.

The folder `.claude/skills/bootstrap-lsp/` of a repository is a Claude Code
plugin, not a skill: it has a `.claude-plugin/plugin.json` and no `SKILL.md`.
`setup:ai` of the `claude` tool writes it, and `skills = false` does not stop
it. See [repo.md](repo.md#the-lsp-plugin).

| Side | Skill             | Owner             | Contributors                                  | Target                                   |
| ---- | ----------------- | ----------------- | --------------------------------------------- | ---------------------------------------- |
| Repo | `typescript`      | `node`            | None                                          | The repository                           |
| Repo | `pnpm`            | `pnpm`            | None                                          | The repository                           |
| Repo | `kotlin`          | `kotlin`          | None                                          | The repository                           |
| Repo | `gradle`          | `java`            | None                                          | The repository                           |
| Repo | `swift`           | `swift`           | None                                          | The repository                           |
| Repo | `swiftui`         | `swift`           | None                                          | The repository                           |
| Repo | `android`         | `android`         | None                                          | The repository                           |
| Repo | `compose`         | `android`         | None                                          | The repository                           |
| Repo | `flutter`         | `flutter`         | None                                          | The repository                           |
| Repo | `effect`          | `node`            | None                                          | The repository                           |
| Repo | `astro`           | `node`            | None                                          | The repository                           |
| Repo | `html`            | `node`            | None                                          | The repository                           |
| Repo | `hono`            | `node`            | None                                          | The repository                           |
| Repo | `react`           | `node`            | None                                          | The repository                           |
| Repo | `refine`          | `node`            | None                                          | The repository                           |
| Repo | `tailwindcss`     | `node`            | None                                          | The repository                           |
| Repo | `stylex`          | `node`            | None                                          | The repository                           |
| Repo | `plain-css`       | `node`            | None                                          | The repository                           |
| Repo | `turbo`           | `node`            | None                                          | The repository                           |
| Repo | `npm-registry`    | `node`            | None                                          | The repository                           |
| Repo | `cloudflare`      | `cloudflare`      | None                                          | The repository                           |
| Repo | `gcloud`          | `gcloud`          | None                                          | The repository                           |
| Repo | `firebase`        | `firebase`        | None                                          | The repository                           |
| Repo | `pulumi`          | `pulumi`          | None                                          | The repository                           |
| Repo | `fnox`            | `fnox`            | None                                          | The repository                           |
| Repo | `github-actions`  | `github`          | None                                          | The repository                           |
| Repo | `audit-store`     | `audit-store`     | None                                          | The repository                           |
| Repo | `container-image` | `container-image` | None                                          | The repository                           |
| Repo | `oidc`            | `oidc`            | None                                          | The repository                           |
| Repo | `otel-lgtm`       | `otel-lgtm`       | None                                          | The repository                           |
| Repo | `postgres`        | `postgres`        | None                                          | The repository                           |
| Repo | `temporal`        | `temporal`        | None                                          | The repository                           |
| Mac  | `secrets`         | `fnox`            | `1password-cli`, `age`                        | `~/.claude/skills/`                      |
| Mac  | `mac-setup`       | `mise`            | `homebrew`, `mas`, `setapp`, `macos-defaults` | The config repo (`root = "config-repo"`) |
| Mac  | `git-identity`    | `git`             | `1password`, `bitwarden`, `ssh`, `gh`, `glab` | The config repo (`root = "config-repo"`) |
| Mac  | `git-workflow`    | `git`             | None                                          | `~/.claude/skills/`                      |

A skill keeps only customisation: the opinions of the owner and the ties to
`bootstrap` (tasks, mise, seeds). For all that the documentation gives, a skill
points to `context7` or to the documentation site of the product. A rule that a
gate or a shipped seed enforces is not in a skill. A tool with gate rules only
gets no skill: each gate gives one
line of the `CLAUDE.md` section instead. See
[`docs/memory/decisions/2026-12-23-bootstrap-owns-stack-knowledge.md`](../memory/decisions/2026-12-23-bootstrap-owns-stack-knowledge.md).

## Tools and packs

A tool, for example `claude`, is a set of config for mise and for other CLIs.

A pack groups tools, for example the pack `base`. A tool never selects a
group of tools: `add pack` writes a table for each member of a pack, and the
values that the pack gives. The config,
the tasks and the files that all the
packs of one kind use are in one tool that each of these packs names as a
member, for example `flutter` for the Flutter packs, or in a common tool
`_<name>` that each member tool names in `depends`, for example
`_security_base`. See [packs.md](packs.md).

## The Flutter example

### Platforms

The Flutter documentation (Context7 `/flutter/website`) gives these platforms:

| Group   | Platform | Host OS for the build | Native toolchain                         |
| ------- | -------- | --------------------- | ---------------------------------------- |
| Mobile  | Android  | macOS, Windows, Linux | Android SDK, JDK, Gradle, Kotlin or Java |
| Mobile  | iOS      | macOS only            | Xcode, Swift or Objective-C, CocoaPods   |
| Desktop | macOS    | macOS only            | Xcode, Swift or Objective-C              |
| Desktop | Windows  | Windows only          | Visual Studio, C++                       |
| Desktop | Linux    | Linux only            | Clang, CMake, Ninja, GTK, C              |
| Web     | Web      | All                   | A browser (Chrome for `flutter run`)     |

### The Android dependencies

The user gave these dependencies for a Flutter app for Android:

- `Dart`: the primary language of Flutter. It has its own package manager.
- `Android-SDK`: necessary to build an Android app.
- `Kotlin`: necessary for `Android-SDK`. `Gradle` is the package manager and
  is part of `Kotlin`.
- Kotlin DSL (`kotlin-dsl`) is the only supported build script language.
  Android and Flutter support it since 2025.

### The core of Flutter

`repo/tools/flutter/tools.toml` has the mise tool `flutter`, which is the
Flutter SDK. `flutter` is its name in the mise registry. `flutter-sdk` is not a
name in the registry.

### The current state

- `repo/tools/flutter/tools.toml` has `depends = ["android"]`, so the mise tool
  `flutter` depends on `android-sdk`. `repo/tools/android/tools.toml` has
  `depends = ["java", "kotlin"]`. `java` stays a direct dependency, because the
  mise `depends` of a tool come from its direct `depends` only, and
  `android-sdk` needs the JDK of `java`. Thus each Flutter consumer gets
  `android`, `java` and `kotlin`, also a web-only or a desktop-only app.
  `flutter` gets `kotlin` through `android`: the ktlint and detekt gates, the
  compile gate `code:check:30-kotlin`, the seeds `.config/detekt.yml` and
  `.config/ktlint.editorconfig`, `setup:deps:30-kotlin` and the Kotlin LSP.
- Gradle does not come from mise. The Android tasks use the `gradlew` wrapper
  of the project. The `kotlin` tool ships `ktlint`, `detekt` and `kotlin-lsp`.

## Tasks of a shared tool for one platform

A task that is for Flutter on one platform goes in the `flutter` tool, not in
the platform tool. For example, a task that runs `flutter build apk` is in
`repo/tools/flutter/`, not in `repo/tools/android/`.

- Each Flutter consumer gets the task, also without an Android target.
- If the project has no `android/` folder, the task prints nothing and exits 0.

## Secrets

Each task that runs the application uses fnox. See [fnox.md](fnox.md).
