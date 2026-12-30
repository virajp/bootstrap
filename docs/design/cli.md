# Sync engine design

This document holds the rules that both sides of the sync share: the command
line, the cache and the clone, the version check, the engine variables, the
config file, the tool calls, the scripts of a tool, the templates, the write of
one target, shared files, the header, the manifest and the stale rule, the
values, the `bootstrap_commit` key, the output, the exit codes and the release
of the engine. It is the one place of these rules.

See also: [packs.md](packs.md), [tools.md](tools.md), [mise.md](mise.md),
[repo.md](repo.md), [mac.md](mac.md).

## The engine knows features, not tools

The engine is the CLI `bootstrap`. Each tool describes itself in its
`tools.toml`, with the optional folders `files/`, `tasks/` and `scripts/`. See
[tools.md](tools.md). No Go file of the engine names a tool, a value of the
`git` tool or a package kind. Two tests of `internal/source` examine this
rule. They read each string literal of the engine code, and take each word in
lower case, whole and also split on `-`:

- `TestEngineNamesNoTool` fails a word that is the name of a tool folder of
  `repo/tools/` or `macos/tools/`, in any case, except the frame tools `mise`,
  `git` and `bash`, the English words `go` and `tree`, and the words of an
  exact allow list (the clone URL and some message words).
- `TestEngineNamesNoGitValue` fails a word that equals a value of the `git`
  tool of a side (each string of `core_branch_candidates`, `[defaults]` and
  `[choices]`), or the via of an `[installers.<via>]` table of a Mac tool. The
  common words `remote`, `folder` and `both` do not count. Its allow list
  lets `main` in the Mac stage `main` and in the branch of the clone of
  bootstrap. The test fails when it finds no value of the `git` tool.

Both tests skip no file: the old forms of a values file are in the migration
scripts of the clone, not in the engine (see
[The migration scripts](#the-migration-scripts)).

The engine knows only its frame:

- mise: it generates the mise config of each tool and writes it first, it runs
  `mise x`, and on the Mac it needs the standalone mise. It runs
  `mise bootstrap --yes` only for the first setup of a Mac. The environment
  names, the main environment, these commands and the own folder of
  `conf.d/` come from the mise keys of the catalog (see
  [tools.md](tools.md#the-mise-keys)). The engine has no fixed value for
  them.
- git: the repository, the members, the clone and `bootstrap_commit`. The
  engine fetches the branch `main` of its own clone of bootstrap. It names no
  branch of a consumer: the core branches of a new `repo.toml` come from
  `core_branch_candidates` of the catalog (see [tools.md](tools.md)).
- The values folder `.config/bootstrap/` (the Mac values file and its
  overrides file), its schema, the packs, the manifest, the header,
  the symlink rules, the stages and the exit codes.
- The frame names: the pack `base`, whose required members each values file
  selects (see [packs.md](packs.md); a side with no pack `base` selects no
  pack automatically), and the Mac stages `init` and `main`.

Each tool lists what it installs in its `[install."<key>"]` table (see
[tools.md](tools.md)). An entry with `via = "mise"` goes into the mise config:
`via = "mise"` is the one via that the engine knows. Each other via comes from
the `[installers.<via>]` table of a tool: on the Mac, Homebrew installs each
entry with `via = "formula"`, `"cask"` or `"mas"` from the Brewfile of the
`homebrew` tool. bootstrap
touches only the files of the tools that a values file selects. Each other
file belongs to the user. Each sync handles only its own repository, never a
submodule: each submodule runs its own sync.

## The files of `cli/`

`cli/` is not a tool. The sync never copies it to a consumer. It is the
Go module `github.com/virajp/bootstrap/cli`.

| Path                 | Job                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| -------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `VERSION`            | The minimum version of the engine that a clone of `main` needs. See [The version check](#the-version-check).                                                                                                                                                                                                                                                                                                                                                                                                                   |
| `go.mod`             | The module.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    |
| `cmd/bootstrap`      | The command `bootstrap`. It calls `internal/cli`. `version` prints `main.version`, which the release build sets. A local build has `dev`.                                                                                                                                                                                                                                                                                                                                                                                      |
| `internal/cli`       | The command line: it parses the arguments, calls `internal/core`, prints the results and the errors, and asks the questions and the consent, or starts `internal/tui`. It also holds the hidden command `toml` (`toml.go`), the TOML writer of the migration scripts.                                                                                                                                                                                                                                                          |
| `internal/core`      | The preflight, the clone and its lock, the version check, the change list (`Plan`, `Apply`, `Effect`, `StateOf`, `CheckList`), the rules of `config set` and `config unset` (`config.go`: `SetConfig`, `UnsetConfig` and the edits of `List.Config`), the check for the TUI (`Check`), the picks (`PicksOf`), the change and the state of `migrate` (`InitChange`, `InitState`), the scan of `detect` (`DetectState`) and its projects, the kind of a Mac tool (`KindOf`), and the clean-target rule. It never prints or asks. |
| `internal/contract`  | The JSON contract: the envelope and its version. See [The JSON contract](#the-json-contract).                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| `internal/tui`       | The TUI. See [The TUI](#the-tui). It calls `internal/core`, and never `internal/cli`.                                                                                                                                                                                                                                                                                                                                                                                                                                          |
| `internal/config`    | The user config file of the engine: its path, its keys and its checks. See [The config file](#the-config-file).                                                                                                                                                                                                                                                                                                                                                                                                                |
| `internal/migrate`   | The runtime of the migration steps: the plan of the format steps and the tool steps, the run of each step, the scratch copy of the repository and the save of the Mac paths, the change list, the version records and the items of a step that exits 6. It names no tool and no format number. See [The migration scripts](#the-migration-scripts).                                                                                                                                                                            |
| `internal/questions` | The questions of the selected tools, their proposals and their answers.                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| `internal/field`     | The text field of a question: the question, its note, and a field that starts with the detected value, or the list of the candidates of a detect. It uses Bubble Tea v2 and the `textinput` of Bubbles v2.                                                                                                                                                                                                                                                                                                                     |
| `internal/scripts`   | The run of the scripts of a tool. See [The scripts of a tool](#the-scripts-of-a-tool).                                                                                                                                                                                                                                                                                                                                                                                                                                         |
| `internal/fail`      | The typed errors of the exit codes, and a collector where the highest code wins. See [The exit codes](#the-exit-codes).                                                                                                                                                                                                                                                                                                                                                                                                        |
| `internal/report`    | The output of a run. See [The output of a run](#the-output-of-a-run).                                                                                                                                                                                                                                                                                                                                                                                                                                                          |
| `internal/source`    | The read of the clone: the packs file with the labels and the member values, the categories file, the `tools.toml` of each tool, the entries and the files of a tool folder, and the checks of these files.                                                                                                                                                                                                                                                                                                                    |
| `internal/projects`  | The projects of a repository: the `[projects.<name>]` tables, the names, the declared folders of a tool (`Declared`), the rule of a `projects` list of a detect script (`Refused`), the folders that git does not ignore, and the run of the workspace readers of the tools. `detect` and `check` use it. See [`detect`](#detect).                                                                                                                                                                                             |
| `internal/values`    | The values files and the overrides files of both sides, and the values merge. See [The values of a tool](#the-values-of-a-tool).                                                                                                                                                                                                                                                                                                                                                                                               |
| `internal/selection` | The checks of the packs, the own packs of a repository, the packs that a project records, the values that a pack gives, the required members of `base`, the depth-first walk of the `depends`, and the stages of the Mac.                                                                                                                                                                                                                                                                                                      |
| `internal/tmpl`      | `text/template` with the delimiters `<%` and `%>`, and our own copy of the gomplate functions that the templates use. It does not import gomplate.                                                                                                                                                                                                                                                                                                                                                                             |
| `internal/format`    | The parse check, and the merge of a shared file: JSON, JSONC, YAML, TOML and text. See [Shared files](#shared-files).                                                                                                                                                                                                                                                                                                                                                                                                          |
| `internal/header`    | The header of a synced file and of a shared file, and its detection. See [The header](#the-header).                                                                                                                                                                                                                                                                                                                                                                                                                            |
| `internal/target`    | The write of one target, the modes, `bootstrap_commit`, and the tables of the required members of `base`. See [The write of one target](#the-write-of-one-target).                                                                                                                                                                                                                                                                                                                                                             |
| `internal/tomledit`  | The line editor of a values file, which keeps each other line. See [The layout of a values file](#the-layout-of-a-values-file).                                                                                                                                                                                                                                                                                                                                                                                                |
| `internal/yqedit`    | The edits of a TOML file: with `internal/tomledit`, or with the yq code for a form that it does not edit, and then the compare of all the values. See [The layout of a values file](#the-layout-of-a-values-file).                                                                                                                                                                                                                                                                                                             |
| `internal/manifest`  | The manifest and the stale rule, in the link modes `repo` and `macos`. See [The manifest](#the-manifest-and-the-stale-rule).                                                                                                                                                                                                                                                                                                                                                                                                   |
| `internal/misegen`   | The mise config generator of both sides. See [mise.md](mise.md).                                                                                                                                                                                                                                                                                                                                                                                                                                                               |
| `internal/repo`      | The repo front-end, the sync of `bootstrap sync`. See [repo.md](repo.md).                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
| `internal/macos`     | The Mac front-end, the sync of `bootstrap mac sync`. See [mac.md](mac.md).                                                                                                                                                                                                                                                                                                                                                                                                                                                     |

The task `test` of this repository runs `go test` in the module, and the
task `test:10-go`, a part of `test` that runs before `test:50-local`, runs
`go vet` and a `gofmt` check. Some unit tests compare the
output of a case with a
golden file in `testdata/`. `UPDATE_GOLDEN=1 go test ./internal/<package>`
writes the golden files of `selection`, `misegen`, `source`, `tmpl`, `manifest`,
`report` and `tui` again.
The golden files of `internal/tmpl` hold the output of the gomplate CLI for the
template functions and the inline templates.

The golden files of `internal/tui` are the screens of the TUI, one file for
each screen: `cli/internal/tui/testdata/screens/<name>.golden`. A file holds
the text and the color codes of the screen, so `cat` in a terminal shows it in
color. Each line ends with the mark `¶`, because a pre-commit hook removes the
spaces at the end of a line. The tests use a small catalog of their own, so a
change of `repo/` or `macos/` changes no screen.

A change of a screen changes its golden file in the same commit. Write the files
again with `UPDATE_GOLDEN=1 go test ./internal/tui` in `cli/`, and read each
changed file before the commit. The command deletes no file: delete the file of
a removed screen by hand, because a test fails for a file that no case names.

## The command line

```text
bootstrap <command> [<kind>] [<name>…] [flags]
bootstrap mac <command> [<kind>] [<name>…] [flags]
```

The group `mac` names the Mac side. Thus a folder with both `macos.toml` and
`.config/bootstrap/` has no doubt. Each command without `mac` is for the
repository of the current folder. The `mac` commands have the same grammar.
The current folder is `PWD` when it names the current folder, else the physical
path, as `$PWD` of bash. A parent that changes the folder and keeps its own
`PWD`, for example `mise x --cd=<dir>`, thus gives `<dir>`.

The kind word tells what the names are: `tool` or `pack`. `add` takes `tool` or
`pack`. `remove` and `replace` take `tool` only. The other commands take no
kind word.

| Command                    | Job                                                                                                                                                                                                                                                                                                                     |
| -------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `migrate`                  | Creates the values folder with a table for each member of `base`, or runs the pending migration steps (the format steps and the tool steps), asks each question without an answer, then syncs (`mac migrate` does not sync). A step that needs a decision stops it with code 6 and a prompt. See [`migrate`](#migrate). |
| `tui`                      | Opens the TUI on the values. It needs a terminal. With a pending migration step, it shows the migration first. It stops with code 2 for a first adoption, for a missing values file, and before a migration for a change that is not committed. See [The TUI](#the-tui).                                                |
| `sync`                     | The sync of the side. A pending migration step stops it with code 2. When `migrate` has another change to make, `sync` does the `migrate` first. `setup:configs` and `updateall:configs` run it. See [`migrate` before `sync`](#migrate-before-sync).                                                                   |
| `check`                    | Examines the values folder against its schema and runs the check scripts. On the Mac, a dry run of the sync. `--json` reports each stage and its findings.                                                                                                                                                              |
| `questions [tool…]`        | Lists the questions, their proposals and their answers. Without names, the questions of the selected tools. `--json` prints the envelope with the questions in `data`.                                                                                                                                                  |
| `add tool <tool…>`         | Writes a table for each named tool, asks the questions of the new tools and of their dependencies, then syncs. A dependency gets no table. See [`add` and `remove`](#add-and-remove).                                                                                                                                   |
| `add pack <pack…>`         | Writes a table for each member of the packs that is not selected, or only as a dependency, writes the values of the packs, asks the questions, records the packs on each project of `--project` (repo side), then syncs. See [`add` and `remove`](#add-and-remove).                                                     |
| `remove tool <tool…>`      | Removes the tools, and each dependency with no table that no other tool needs, then syncs. It names each other tool that no tool needs any more. Each seed of a removed tool stays, with a line. See [`add` and `remove`](#add-and-remove).                                                                             |
| `replace tool <old> <new>` | Runs the removal script of `<old>` and the migrate script of `<new>` for `<old>`, swaps the tools, then syncs. See [`replace`](#replace).                                                                                                                                                                               |
| `detect`                   | Runs the detect scripts, or on the Mac the package scan, and lists each tool that matches. See [`detect`](#detect).                                                                                                                                                                                                     |
| `list`, `ls`               | Prints the selected tools as a tree. See [`list`](#list). It writes nothing.                                                                                                                                                                                                                                            |
| `config get <key>`         | Prints the value of a key of `.config/bootstrap/`, with its source. See [`config`](#config). On the Mac, the four `config` commands read and write `macos.toml`: see [`mac config`](#mac-config).                                                                                                                       |
| `config set <key> <value>` | Writes a key of `.config/bootstrap/`, and changes nothing else. See [`config`](#config).                                                                                                                                                                                                                                |
| `config unset <key>`       | Removes a key of `.config/bootstrap/`. See [`config`](#config).                                                                                                                                                                                                                                                         |
| `config show [<file>]`     | Prints `repo.toml`, `tools.toml`, `releases.toml` or `packs.toml`, or the first three files as one table by file name. See [`config`](#config).                                                                                                                                                                         |
| `settings`                 | Prints the config file and each setting, with its value and its source. See [The config file](#the-config-file). There is no `mac settings`.                                                                                                                                                                            |
| `contract`                 | Prints the versions of the JSON contract, the version of the engine, the commands that take `--json` and the names of the task ports. It needs no repository. It reads the config file and opens the clone for the ports, but a clone that does not open is not an error: see [The task ports](#the-json-contract).     |
| `catalog`                  | Prints the tools of the clone by category. `--json` also gives the categories, the questions and defaults of each tool, and the packs with their labels and values. It needs no repository.                                                                                                                             |
| `describe`                 | Prints the values of `repo.toml`, the selected tools with their values, the members, the task ports of the repository, each port present or missing. Only `--json` also gives its language servers, in `lsp`, and its own packs, in `packs`.                                                                            |
| `lsp`                      | Prints the language servers of the selected tools of the repository, one line each: the server, its tool, its command and its extensions. See [`lsp`](#lsp).                                                                                                                                                            |
| `version`, `--version`     | Prints the version. There is no `mac version`.                                                                                                                                                                                                                                                                          |

`toml set|delete|table <file> <path> [<json-value>]` is a hidden command: the
TOML writer of the migration scripts, not a command for users. It keeps each
comment of the file, and refuses text after the JSON value. The help, the
commands of `contract` and the list of an error do not name it. See
[The migration scripts](#the-migration-scripts).

| Flag                            | Commands                                                                                                                                                         | Effect                                                                                                                                                       |
| ------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `--dry-run`                     | `migrate`, `sync`, `add`, `remove`, `replace`, `detect`                                                                                                          | Prints the change list, and writes nothing.                                                                                                                  |
| `--yes`, `-y`                   | `migrate`, `add`, `remove`, `replace`, `detect --add`                                                                                                            | Writes the changes without a prompt, and asks no pick. See [The picks](#the-picks).                                                                          |
| `--add`                         | `detect`                                                                                                                                                         | Adds each matched tool that is not selected, after the consent.                                                                                              |
| `--exclude <member>`            | `add pack`                                                                                                                                                       | Leaves out a member of the pack, as the packs file writes it. The flag can repeat. It needs exactly one pack name.                                           |
| `--project <name>`              | `add pack`                                                                                                                                                       | Required on the repo side: a `[projects.<name>]` of `repo.toml` that records the packs. The flag can repeat. `mac add pack` does not have it.                |
| `--config-repo <path>`          | `mac migrate`                                                                                                                                                    | The config repo: the key `config_repo` of `macos.toml`. The old flag `--backup` stops with code 2 and names this flag. See [mac.md](mac.md#the-config-repo). |
| `--answer <tool>.<key>=<value>` | `migrate`, `sync`, `add`, `replace`, `detect --add`                                                                                                              | The answer of a question. The flag can repeat. `--answer <tool>.<key>=` gives an empty answer, only for an optional or a group question.                     |
| `--json`                        | `contract`, `catalog`, `describe`, `lsp`, `check`, `questions`, `mac questions`, `config`, `mac config`, `migrate`, `sync`, `add`, `remove`, `replace`, `detect` | Prints one JSON envelope on stdout, and each other line on stderr, for an AI agent. See [The JSON contract](#the-json-contract).                             |
| `--format json\|yaml\|toml`     | `config get`, `config show`, `mac config get`, `mac config show`                                                                                                 | The output format. The default is `json` when stdout is not a terminal, else `toml`. With `--json`, it is a usage error (code 2).                            |
| `--no-bootstrap`                | each `mac` command except `questions` and `config`                                                                                                               | Skips the `before` scripts and the `mise bootstrap` of the first setup of a Mac. See [mac.md](mac.md#the-first-setup-and-exit-4).                            |
| `--jobs <n>`                    | each command except `questions`, `list`, `config`, `contract`, `catalog`, `describe`, `lsp` and `version`                                                        | The jobs at a time. The default is 2 × the CPU count.                                                                                                        |
| `--verbose`                     | `migrate`, `tui`, `sync`, `check`, `add`, `remove`, `replace`, `detect`                                                                                          | Sets `BOOTSTRAP_VERBOSE=1`. See [The output of a run](#the-output-of-a-run).                                                                                 |
| `--config <path>`               | each command except `version`                                                                                                                                    | The config file. See [The config file](#the-config-file).                                                                                                    |
| `--cache-dir <path>`            | each command except `version`                                                                                                                                    | The cache folder. It sets `BOOTSTRAP_CACHE`.                                                                                                                 |
| `--url <url>`                   | each command except `version`                                                                                                                                    | The clone URL. It sets `BOOTSTRAP_URL`.                                                                                                                      |
| `--clone <path>`                | each command except `version`                                                                                                                                    | A clone of bootstrap, with no lock and no fetch. It sets `BOOTSTRAP_CLONE`.                                                                                  |

A flag of a repo command also applies to the same `mac` command, for example
`mac sync --verbose`. The one exception is `--project`. A flag with a value
takes `--flag value` and
`--flag=value`. An empty value is a usage error, except the
empty answer `--answer <tool>.<key>=`. See [The questions](#the-questions).

The first word `--` of the arguments ends the flags of each command:

- Each word after it is a name, a key or a value, also when it starts with `-`,
  for example `bootstrap config set tools.github.min_age -- -3`. Put each flag
  before it.
- It ends the flags also right after a flag that needs a value: that flag stops
  with `<flag> needs a value`.
- A `--` that is the last word has no effect.
- A command that takes no argument refuses a word after it:
  `sync takes no argument -x`.
- A `--` before the command word is a usage error: `-- is not a command`.
- The hidden command `toml` has no end of the flags.

A flag that a command does not take, an unknown command, and `add`, `remove`
or `replace` without a name are usage errors (code 2). `add`, `remove` and
`replace` without a kind word stop with code 2 and the hint of the new form,
for example `use: bootstrap add tool node`. `migrate` with names stops with code
2
and the hint `use: bootstrap add tool <names>`. A usage error prints the
problem, the usage line of that command only, and a pointer to the help. See
[The output of a run](#the-output-of-a-run). `bootstrap --help` and
`bootstrap <command> --help` print the full help on stdout, in the groups
`Repository`, `Mac` and `Flags`. With `--json` in the arguments before the first
word `--`, the help goes to stderr, and a usage error also prints the envelope
on stdout. See [The JSON contract](#the-json-contract).

### The preflight

Before the preflight, each command except `version` reads the
config file. An error of the file stops the command with code 2. See
[The config file](#the-config-file).

Each command except `version`, `settings`, `contract` and `catalog` then
examines these items. A failure stops it with code 2. `config` examines only
the git repository and the values folder.

- `mise` is on `PATH`.
- On the repo side, the folder is in a git repository: `MISE_PROJECT_ROOT`,
  else the git top level of the current folder. The Mac side needs no git
  repository.
- The values are the folder `.config/bootstrap/` of the repository, or the
  folder of `BOOTSTRAP_VALUES`. On the Mac, they are the fixed file
  `~/.config/bootstrap/macos.toml` (below `$XDG_CONFIG_HOME` when it is set),
  from any folder: see [mac.md](mac.md#the-place-of-macostoml).

`migrate` outside a git repository tells the user to create one with `git init`
(the repo side only).
On
the repo side, each command except `migrate`, `contract` and `catalog` needs the
values folder with its `repo.toml` and `tools.toml`: without them, it stops with
code 2 and the fix "run bootstrap migrate". `add`, `remove`, `replace` and
`detect`
need the values on both sides. The old values file `.config/bootstrap.toml`
stops each command except `migrate`, `version`, `settings`, `contract`,
`catalog`
and the `mac` commands with "run bootstrap migrate, then bootstrap sync". The
old file next to the
folder stops each command except `version`, `settings`, `contract`, `catalog`
and the `mac` commands, `migrate` included, with the fix "remove one: compare
.config/bootstrap.toml with .config/bootstrap/". A values file at an old
format, or with no key `format`, stops each command that reads the values
except `migrate` with "run bootstrap migrate, then bootstrap sync" ("run
bootstrap mac migrate, then bootstrap mac sync" on the Mac). A tool step that
did not run stops `sync` and `check` in the same way (see
[`migrate` before `sync`](#migrate-before-sync)). An unknown key, a wrong type
or a value outside its enum
in
the values folder stops each command that reads the values with code 2. See
[bootstrap-config.md](bootstrap-config.md#the-schema). `sync` and `check` also
stop for a question of a selected tool without an answer, and for a group of
questions without an answer that is not empty. `check` shows a warning for each
tool with `selectable = false` that the `[tools]` table of `tools.toml` names:
`<tool> is not selectable - remove [tools.<tool>] from <file>; a tool that needs
it selects it`. The warning does not change the exit code. `mac check` does the
same.

### The change list

Each writing command (`migrate`, `add`, `remove`, `replace`, `detect --add`)
builds one change list: the items `add tool`, `add pack` (with its `--exclude`
members and its `--project` projects), `remove tool`, `replace tool`, the
answers and the picks, on the repo side the projects and the links of
`detect --add`, and on the Mac the packages of `mac detect --add`. Only the TUI
also gives these parts of the list (`core.List`):

- `Config`: the edits of the values files. Each edit does what one `config set`
  or `config unset` does, with the same rules and messages.
- `Unrecord`: the records of packs that leave the projects. No tool leaves with
  a record.
- `Keep`: the item ids that the user keeps. See [The protocol](#the-protocol).
- `AskAll`: ask each open question of a selected tool. With no change in the
  list, the plan is the one of `bootstrap sync`.

`internal/core` has these functions for the change list, and the TUI calls the
same functions:

- `Plan` applies the list to a temporary copy of the values (a temporary values
  folder on the repo side), in this order: the edits of `repo.toml`,
  `releases.toml` and `packs.toml` (on the Mac, of `config_repo` and
  `[install]`), the projects of a detection, the removed records, the items in
  their order, the edits of the keys of a tool, the links, the answers and the
  picks. Thus a new project or a new own pack can take part in an item of the
  same list. An edit runs the rules of its single command at once, and the rules
  of the end state of its file run one time, after the last step. Thus two edits
  that are only valid together are permitted. `Plan` examines the answers, finds
  the questions without an answer, and runs a quiet dry run of the front-end
  with the new values, with `BOOTSTRAP_VALUES` set to the temporary folder. The
  temporary folder has the path of the values folder below the root (for example
  `<temp>/.config/bootstrap/`), so the dry run names the real values file, and a
  second `migrate` after a successful one prints "Nothing to change". It gives
  the new values, the migrations, and each file that the sync writes, changes or
  removes. It runs the pending migration steps and the removal scripts in a
  scratch copy (see [The migration scripts](#the-migration-scripts)), and takes
  their change list. It writes nothing. On the repo side, when the change list
  has a file outside the values folder, for example a `zz-repo` file that the
  format step 4 changes, the dry run of the sync runs no check script, because a
  check script reads the files on disk, without the planned changes. Thus
  `migrate --dry-run` and the consent screen do not show a check problem that
  stays after the planned changes; only the real run shows it. A command that
  changes the values also adds the missing tables of the required members of
  `base`, so `tools.toml` gets one write. When a removal script changes
  `repo.toml`, `releases.toml` or `packs.toml`, the plan applies the list again
  on the result of the script, and the list wins for the same key. A plan that
  does not stop adds each id of `Keep` to `keep` of `[migrations]`.
- `Apply` writes the changes of the removal scripts, runs the script that
  comes before the writes, writes the values and the changes of the migration
  steps, and runs the sync, with `BOOTSTRAP_VALUES` set to the values folder.
  Thus each command writes one time and syncs one time. The check scripts of
  the real sync run before it writes a file of a tool, so they examine the
  written changes. When the sync fails,
  `Apply` puts each file that it changed before the sync back as it was before
  the command, and removes a file that did not exist. The other files stay as
  the sync left them. A plan that a step stopped for a decision (exit 6) runs
  no sync. The
  exceptions are code 4 of the Mac (a new terminal is necessary), and a sync
  whose only failures are errors of `default-<feature>` scripts: the sync did
  its work, so the values file stays. `mac migrate` runs no sync: on a Mac
  with no manifest, `Apply` runs the first setup in its place, else nothing.
  `Apply` gives an `ApplyResult`:

  - `Code`: the code of the sync, or of the problem before it.
  - `Synced`: the sync or the first setup ran.
  - `Feature`: the code is not 0 or 4, and only feature scripts gave errors, so
    the changes stay.
  - `PutBack`: the path of each file that went back after a failed sync, sorted,
    also the values file when only the sync changed it. After a migration of the
    repo side, it holds only the values folder. It is empty when no sync ran,
    and when a file did not go back.
  - `Outcomes`: the outcome of each target of the sync, also when the sync
    fails, for the `data` of `--json`. The front-ends give them from `RunWith`.
  - `Err`: a problem before the sync, or a file that did not go back. When both
    occur before the sync, it holds the two problems.
- `Effect` applies the items and the answers in order to the selection, as
  `Plan` does, and gives the tools that they add and remove, the values that
  their packs give, the tools that stay but that no other tool needs, the reason
  of each item with nothing to add, and the `[tools.*]` tables after the items.
  It writes nothing, and runs no script and no sync. Only the TUI calls it:
  after each change of its list, and for the mark of each pack with values.
- `StateOf` gives the state of the values after the edits of `repo.toml`,
  `releases.toml` and `packs.toml`, the accepted projects and the removed
  records of the list. The items of the TUI see this state. It writes nothing.
- `CheckList` gives the first problem of the list. It does the steps of `Plan`
  up to the answers, applies the rules of the edits, and applies the rule of
  `[choices]` of a sync to each edited key of a tool. It runs no script, no
  migration step and no dry run of the sync, and a question with no answer is no
  problem. Only the TUI calls it, before it accepts an edit.
- `PicksOf` gives each pick of the selection after the change list, also a pick
  that is set, and tells if a layer sets it and if the overrides file sets it.
  It writes nothing, and runs no removal script, no migrate script and no dry
  run of the sync. Only the TUI calls it, for the key `e`. `OpenPicks`,
  `SplitPicks`, `PickAnswers` and `MissingPickLine` hold the rules of
  [The picks](#the-picks), for the command line and the TUI.

- An empty change list prints `✔ Nothing to change` and exits 0. When the
  command has a reason, for example that a tool is already selected, the line
  adds it after `·`: `✔ Nothing to change · python is already selected`.
- `--dry-run` prints the list, names each dirty target, and writes nothing.
- Else the command applies the clean-target rule, asks for consent, writes the
  values and the migrations, and then runs the sync.

`sync` has no consent step. It builds the same plan with a quiet dry run, on
the Mac on each real run, and on the repo side when the work tree has a change
outside the values folder, and on each `sync --json`. Then it applies the
clean-target rule and writes.

### The picks

A `{ from }` entry of `[choices]` picks one of the tools that contribute to a
table. See [tools.md](tools.md#the-from-choices). After the plan, each writing
command (`migrate`, `add`, `remove`, `replace`, `detect --add`, and their `mac`
forms) finds each pick of the new selection that needs an answer: a pick with
no value and 2 or more candidates, or a pick that is not a candidate, for
example after a `remove` or a `replace` of the picked tool. A pick with 1
candidate needs no answer: the merge sets it.

- On a terminal, without `--yes`, the command asks one question for each such
  pick with 2 or more candidates:
  `? Which tool is the default for <key> of <owner>? (<candidates>)`. An
  answer that is not a candidate gets an error line, and the question again.
  An empty answer picks none. Before the question of a wrong pick, an info line
  names the wrong value.
- With `--yes`, with `--json` or without a terminal, the command asks nothing.
- The answers join the change list, before the consent. The consent covers
  them, and a "no" writes nothing. An answer writes the pick at the dotted key
  below `[tools.<owner>]`.
- A wrong pick with no new answer is cleared: the change removes the pick from
  the values file, with each table of its key path that is then empty. When a
  layer below the values file (a default, a contribution or a derive script)
  gives the wrong pick, the change writes `""` at the dotted key below
  `[tools.<owner>]` of the values file, so the pick is missing.
- Each pick with 2 or more candidates that stays without a pick prints one
  line. With `--json`, the line is a warning of the envelope. It is
  `<key> of <owner> has no pick - run bootstrap config set tools.<owner>.<key>
  <candidate> (the candidates are <list>)`. On the Mac, it names
  `bootstrap mac config set`, for example:

  ```text
  defaults.features.chromium of mise has no pick - run bootstrap mac config set tools.mise.defaults.features.chromium <candidate> (the candidates are "brave-browser" and "google-chrome")
  ```

- A pick that the overrides file sets wins over each answer. When it needs an
  answer, the command asks no question and prints no line. A warning names the
  overrides file, for example `<key> of <owner> has no pick in <overrides
  file>, which wins over <values file> - the candidates are <list> - change it
  there`. An answer to such a pick stops the command with code 2.

The TUI uses the same rules in its forms: see [The TUI](#the-tui).

The dry run of the plan and the sync of `Apply` run the front-end with the
hidden flag `--no-pick-check`: the merge applies the pick rule, but a missing or
a wrong pick does not stop them. Thus a command that leaves a pick without an
answer still writes, and the next `sync` stops with code 2. Exception: the sync
of the TUI with no change (see [The sync of the TUI](#the-sync-of-the-tui)) does
not pass the flag, as `bootstrap sync`. `config get` and `config show` also
merge with no pick check: a read command never stops on a missing pick.

### The consent

`--yes` writes the changes. Else the command asks at a prompt in a terminal:
`? Write <n> changes? [y/N]` (`1 change` for one). A "no" writes nothing and
exits 0 with `· Nothing changed`. Without a terminal, and without `--yes`, the
command stops with code 2: `changes need --yes`.

`--json` never prompts. `migrate`, `add`, `remove`, `replace` and `detect --add`
with `--json` also need `--yes` or `--dry-run`, else they stop with code 2:
`<command> --json needs --yes or --dry-run`. `sync --json` applies with no
`--yes`, as `sync` does, and a plain `detect --json` only reads. See
[The JSON contract](#the-json-contract).

### The clean-target rule

git is the history: the engine makes no backup and no commit. Thus a command
does not write when a target has changes that are not committed (modified,
staged or untracked). It names each such target and stops with code 2, and it
writes nothing.

- The rule applies only to a target inside a git work tree.
- `--dry-run` never stops. It names each dirty target in a warning line.
- `sync` does not apply the rule to the values folder, because it writes only
  `bootstrap_commit`, `[home]`, the manifest, the missing tables of the
  required members of `base` and the `mise` template
  `.config/bootstrap/config-files.toml` there. `migrate` applies the rule to the
  values. Exception: the `mac migrate` that `mac sync` starts edits only keys
  of `macos.toml`, as the sync does, so it does not apply the rule to
  `macos.toml`. A task of `updateall`, for example `vorssaint:backup`, can
  write `macos.toml` before that sync.
- `migrate`, `remove tool` and `replace tool` (also their `mac` commands) do
  not apply the rule to a values file
  (`repo.toml` on the repo side, `macos.toml` on the Mac) when its only
  uncommitted change, staged or not, is in `keep` of `[migrations]`. The test:
  the parsed TOML equals the TOML of `HEAD` with `migrations.keep` removed, and
  the lines outside the `[migrations]` table equal the lines of `HEAD`. Each
  other change still stops the run. Thus the answers of an item (code 6) go
  into the commit of the result of the run, and the AI does not commit them
  first.
- A command that asks a question or a pick applies the rule before the first
  question, also to the file that gets the answers, so that no answer is lost.
  It applies the rule again before it writes.
- The sync of the TUI with no change skips the values files, as `sync` does.
  When a question or a pick is open, it does not skip them, so that no answer is
  lost.
- `replace` needs a clean work tree, because its migrate script can change any
  file. A keep-only change of the values file (above) does not stop it.

### `migrate`

`migrate` is the first adoption, and also the update of an adopted repository or
Mac. It takes no tool or pack names: `add tool` and `add pack` select tools.
`init` is the old name of `migrate`, and stays as a hidden alias: `init` and
`mac init` run `migrate` and `mac migrate`. The help and the commands of
`contract` name only `migrate`, and the JSON envelope names `migrate`.

1. On the repo side, a new values folder gets `tools.toml` and `repo.toml`,
   each with a header comment and `format = 4`. `repo.toml` also gets
   `core_branches`, `environments = [ "<main env>" ]` and `repo_name`, the name
   of the folder, because the templates need it. `<main env>` is `main_env` of
   the catalog of the clone (see [tools.md](tools.md#the-mise-keys)), also of a
   catalog that opens with a problem when one tool declares both `env_names`
   and `main_env`. Without `main_env`, `repo.toml` gets no `environments`
   line. `core_branches` is each branch of `core_branch_candidates` of the
   catalog (see [tools.md](tools.md#the-task-keys)) that exists locally or on
   `origin`, in the order of the list, else the current branch, born or
   unborn. With no clone, a catalog that opens with a problem, or no tool that
   declares the key, it is the current branch. With none and a detached
   `HEAD`, `migrate` stops with code 2,
   `<root> has no branch of core_branch_candidates, and HEAD is not on a
   branch` (with no candidates: `<root>: HEAD is not on a branch`), and the fix
   "check out a branch, then run bootstrap migrate again". `tools.toml` gets a
   table for each member of `base`, as `add pack base` does, when the side has
   the pack `base`. A folder without one of the two
   files gets the missing file. A new Mac values file starts with a header
   comment and `format = 4`. The engine records the version of each tool of a
   new values file, and runs no tool step of it (see
   [The migration scripts](#the-migration-scripts)).
2. When a step is pending, `migrate` runs the migration steps: the format
   steps of the side from the format of the values file to the newest format,
   then the tool steps of each selected tool. See
   [The migration scripts](#the-migration-scripts). An old
   `.config/bootstrap.toml` (formats 1 and 2) gets the format steps 2 and 3,
   which split it into `.config/bootstrap/`, then step 4. See
   [bootstrap-config.md](bootstrap-config.md#old-forms) for the old forms. On
   the repo side, the format step 4 also removes each known old copy of a test
   part and each old copy of a dispatcher, moves each own task at the place of
   a test port to the part `50-local` of its group, and writes
   `mise run git:worktree:setup` in place of `mise run setup:worktree` in
   `.config/wt.toml` and `repo.toml`. A later `migrate` does not add a removed
   member of `base` again.
3. The steps run in a scratch copy of the repository, or on the Mac in place
   with a save of each path that they change, which goes back after the run.
   Thus the plan of `migrate` writes nothing. The changes of the steps are a
   part of the change list of `migrate`, with the note `migrated`, and `Apply`
   writes them after the consent. A dry run shows them and writes nothing.
4. A step that needs a decision exits 6 with its items. `migrate` then runs no
   later step and no sync, and it writes nothing: on the repo side it discards
   the scratch copy, and on the Mac it puts each saved path back. It shows no
   change list. Only a round that exits 0 writes the changes of all steps and
   their format and version records. Then it prints the prompt of the side,
   which names each item, and exits 6
   (see [The exit codes](#the-exit-codes)). The user pastes the prompt into an
   AI app. The AI asks the user each question, writes each answer with
   `bootstrap toml`, and runs `migrate` again. A dry run writes nothing, and
   also prints the prompt and exits 6. With `--json`, the prompt and the items
   are in `data` (see [The JSON contract](#the-json-contract)).
5. `mac migrate` runs the package scan of `mac detect` (see
   [The package scan of `mac detect`](#the-package-scan-of-mac-detect)) when
   its steps moved `macos.toml` from a format below 3, or when it makes a new
   `macos.toml`. Each installed entry of a catalog tool offers that tool: in a
   terminal the user accepts or declines each offer, and with `--yes` each
   offered tool is selected. Each installed entry of a declined tool, and each
   installed entry of no tool, goes into the own `[install]` table of
   `macos.toml`, so the first cleanup of `upgrade:brew` removes nothing that
   the user has now. A dry run runs no scan. A failed scan writes nothing and
   stops with code 2. A real `mac migrate` with no terminal and no `--yes`
   stops with code 2 before any step, when a step is pending or `macos.toml`
   is not there.
6. The command asks each question of a selected tool that has no answer. See
   [The questions](#the-questions).
7. It plans the sync, shows the change list, and after the consent writes the
   changes and syncs. `mac migrate` does not sync: on a Mac with no manifest it
   runs the first setup, and it ends with `Next: run bootstrap mac sync`. See
   [mac.md](mac.md#the-first-setup-and-exit-4).

`migrate` never opens the TUI, in a terminal or not. A person and an agent
run the same steps. In a terminal, the command asks each question without an
answer in a field, and asks for the consent. `--no-tui` is an old flag of
`migrate`: the command takes it, and it does nothing. The help does not name
it. `migrate` does not run the detect scripts.

### `migrate` before `sync`

A migration step can need the consent of the user, so `sync` never runs a
migration step. `sync` and `mac sync` (also `--dry-run`, and `setup:configs`
and `updateall:configs` through them) stop with code 2 and write nothing when a
step is pending: a values file at an old format or with no key `format`, the
old values file `.config/bootstrap.toml`, or a tool step of a selected tool
that did not run. The message names the file and its format, or each tool
step as `<tool> <recorded> to <version>`, and the hint is
`run bootstrap migrate, then bootstrap sync` (on the Mac,
`run bootstrap mac migrate, then bootstrap mac sync`). `check` stops in the
same way. In a terminal, the Mac task `updateall` runs `bootstrap mac migrate`,
with its consent, before its sync (see [mac.md](mac.md#the-entry-tasks)).

Two other changes of `migrate` need no consent, so `sync` still does them
first (`core.MigrateNeeded`):

- a values folder without `repo.toml` or `tools.toml`;
- in a terminal only, a question of a selected tool without an answer. Without
  a terminal, the sync names such a question, with "run bootstrap migrate".

This examination runs no script and no dry run of the sync, so a `sync` with
nothing to migrate is as fast as before. A repository without values, and
without an old form, is not adopted: `sync` does not migrate it, because the
adoption is an explicit `migrate`.

When `migrate` has such a change to make, `sync` prints the clone line and the
info line `bootstrap migrate has a change to make: it runs before the sync`.
Then it does the steps of `migrate`, with no consent, because `sync` writes
with no consent. In a terminal, it asks each question without an answer.
Without a terminal, a question without an answer of a tool that the migration
selects stops it with code 2, with the hint `--answer`. `sync --answer` is a
usage error (code 2) when `migrate` has no change to make: its hint names
`bootstrap config set`, and on the Mac `bootstrap mac config set`. `sync
--dry-run` shows the change list and writes nothing. `sync
--json` keeps the plan and the outcomes in `data`, as `migrate --json`. `mac
migrate` runs no sync, so after it `mac sync` runs its own sync, unless the
migrate was a first setup that stopped with exit 4.

### The TUI

`tui` and `mac tui` open the full-screen TUI on the values. The TUI is for a
person; the command line is for an agent. `migrate` never opens it. A person can
do each job of `bootstrap` in the TUI, except a first adoption and the commands
for agents and scripts (for example `contract` and `describe`).

The TUI is only another way to use `bootstrap`. Each rule on what is valid, what
a change writes and what stops is in `internal/core` or below it, and the
command line and the TUI use the same function and the same message. The TUI
decides only how it shows a thing, and which key does it.

The tabs of the two sides are Tools, Packs, Config and Detected.

The TUI builds the change list of [The change list](#the-change-list) one key
at a time, with the same items. The review calls `Plan`, and Apply calls
`Apply`. The TUI gives each answer to `internal/core` directly, so the
questions of the command line never ask under the TUI. The review applies the
clean-target rule: it names each dirty target, Apply is then off, and the
change list stays.

A text of a repository, a values file, a script or an error can hold characters
that a terminal does not print. The TUI shows each of them as an escape, for
example `\x1b`, and a tab as 4 spaces.

At the start, the TUI examines the work tree of the repository of the values, or
on the Mac, of the config repo. It does not examine the changes of a submodule
or the values files. A change that is not committed opens the dialog "Not
committed", which names each such file and asks
"Continue in read-only mode? [y/N]". With a pending migration step, other rules
apply: see [The migration of the TUI](#the-migration-of-the-tui). `y` opens the
TUI in read-only mode, and each other key quits with code 0. Read-only mode
shows the tabs, the search, the help and the check (`c`), and refuses each key
that changes the change list (`space`, `e`, `a`, `n`, `d`, `m`, `p`), the review
(`r`) and its key `k`. The key line starts with `read-only`.

- `tui` and `mac tui` take the flags of `migrate` and `mac migrate` except
  `--yes`, `--dry-run`, `--answer` and `--json`. They take no names.
  `mac tui` opens the fixed `macos.toml`.
- Without a terminal, `tui` stops with code 2 and the hint
  `use: bootstrap add tool, bootstrap remove tool or bootstrap migrate` (the
  `mac` commands on the Mac).
- A pending migration step opens the TUI with the migration. These cases stop
  `tui` with code 2 before the TUI opens:
  - A values folder without `repo.toml` or `tools.toml`, also when a step is
    pending: `<folder> has no <file>`, with the hint `run bootstrap migrate`.
  - A repository with only the old values file `.config/bootstrap.toml`: the
    message of the pending format step, with the hint
    `run bootstrap migrate, then bootstrap sync`, as for `sync`.
  - A pending step on a Mac with no manifest, because `mac migrate` then runs
    the first setup: `bootstrap mac migrate has a change to make`, with the hint
    `run bootstrap mac migrate, then bootstrap mac tui again`.
- A terminal smaller than 100 × 25 at the start stops `tui` and `mac tui` with
  code 2: `<command> needs a terminal of 100 × 25 or larger`.
- The screen fills the terminal. A terminal larger than 100 × 25 keeps the
  proportions of the panes: the left pane keeps 30 % of the width, and the top
  panes and the bottom pane share the extra lines 11 to 7. In a row of the
  left pane, the name gets the extra columns, and the counter stays at the
  right edge. The columns of a row of the right pane keep their proportions.
- The count of the changes is the count of the changes that have a line in the
  review. An item with no line is not a change, for example the add of a tool
  that a later item removes. Thus a list whose items cancel each other has 0
  changes. The answers, the picks and the edits of the keys of one tool that `e`
  changed are one change. Each accepted project, each changed row of the tab
  Config, and the removed records of one pack are also one change. The removed
  records of a pack that the list adds are a part of that change.
- The key line starts with `r apply`, bright green when the count is not 0. `r`
  opens the review. With 0 changes, the key line starts with `r sync`: see [The
  sync of the TUI](#the-sync-of-the-tui). `q` then quits with no question. The
  review starts its key line with `enter apply`, also bright green. When a
  target has a change that is not committed, or when an item of a decision is
  open, the key line of the review has no `enter apply`.
- `r` in the review plans again, for example after a commit of a target. Each
  `r` first reads the values files again, because the user can edit them by
  hand; in a migration, only the plan reads them. A problem shows in a dialog,
  and the old review stays.
- A slow step shows a spinner. Before the TUI opens, the fetch of the clone
  shows `Updating the clone of bootstrap ...` on stderr, as in each command (see
  [The progress](#the-progress)). The plan of the review, and the plan again
  after the questions of Apply and after its picks, show the dialog
  `Planning ...`. It takes no key but `ctrl+c`, which quits. This is also so for
  the dialog `Checking ...` of `c`: a plan and a check change the environment of
  the process, so they never run at the same time. The dialogs `Detecting ...`
  of the tab Detected and `Reading the picks ...` of `e` take `esc`, which
  cancels the step.
- `space` on a tool that is selected only as a dependency gives it its own
  table, as `add tool` does, and opens the form of its questions with no answer.
  `space` again takes the select back, with the answers of that form: the tool
  is a dependency again, and the list has no change of it. An answer of `e`
  stays while its tool is selected. When only a pack of the change list gives
  such a tool its table, `space` does nothing and the bottom pane says
  `<pack> on the change list selects it.` The tab of the packs shows the same
  text for that member.
- The dialog of a removal lists the tools that leave too, also the dependencies
  with no table that no tool needs. It also shows the line of each tool that
  stays (see [`add` and `remove`](#add-and-remove)).
- `e` opens a form with the values of a selected tool: its questions, its
  `{ from }` choices, then its other keys. Accept answers each question of the
  form, also a field that the user did not change: an empty optional field
  writes `""`, and no command asks that question again. For a tool with
  `{ from }` choices, the TUI first reads the picks.
  - After the questions, the form has the field `Which tool is the default for
    <key>?` for each pick that has 2 or more candidates or is wrong, and that
    the overrides file does not set. The field starts with the pick of now, and
    `ctrl+n` and `ctrl+p` move through the candidates.
  - The text must be a candidate, else Accept refuses it with
    `Give one of: <candidates>`. Under the label of a wrong pick, the form says
    `<tool> is not one of the tools that give <from>`. With no candidate, it
    says `No selected tool gives <from>`, and Accept refuses a text with
    `Leave it empty`.
  - Accept takes an empty text only for a pick that no layer sets, or that is
    wrong. A wrong pick is then cleared. A pick that did not change writes
    nothing.
  - When the TUI cannot read the picks, a dialog shows the problem, and then the
    form opens with no pick.
  - Under the heading `Other keys`, the form has `env`, `files` and `projects`
    (on the Mac only `files`), each key of `[defaults]` of the tool, and each
    other key of its table in the file. `[overrides]` has no field. See [The
    fields of a key](#the-fields-of-a-key).
  - When the overrides set a key, the dim line under its label says so: an edit
    has no effect. The edit is still permitted, as with `config set`.
  - The edit of a tool that is selected only as a dependency gives it its own
    table.
  - A pick leaves the change list when its owner or its tool is not selected any
    more. An answer, a pick, a link or an edit of a key on the change list does
    not keep a dependency: it leaves the list with the dependency.
- In the tab of the packs, the mark of a pack is `[x]` when each of its members
  is selected, none of them only as a dependency, and `add pack` writes no value
  of it. It is `[~]` when only some members are selected, when a member is only
  a dependency, or when a value is not set. A required member never counts as
  only a dependency. The counter `<n>/<all>` leaves out a member that is only a
  dependency, and the row of that member has the status `dependency`. When no
  member is missing, the status of the pack is
  `<n> tools are only dependencies` (`1 tool is only a dependency` for one). The
  bottom pane counts the tools and the values that the pack adds, with such a
  member as a tool to add. The own packs follow the packs of the catalog. A
  selected pack that gives values has no
  deselect. The review shows the values and the new records under their pack. A
  value of a pack answers its question in the form.
- The right pane of the tab of the packs shows the members as a tree: a nested
  pack has the row `pack:<name>`, with its members below it. When a change of
  the list adds the pack, `space` on a member leaves it out, as
  `add pack --exclude <member>` does, and `space` again takes it back. The
  status is then `left out`.
  - `space` on the row of a nested pack leaves out all its members. On one of
    these members, the bottom pane then says `Take back pack:<name> first`.
  - With no such change of the list, it says `Select the pack first`. A member
    that is installed already does nothing.
  - A required member, and a member that another new member needs, stay: the
    bottom pane shows the message of `add pack`. When nothing is left to add,
    the member also stays, and the bottom pane shows
    `<pack> is already selected`.
- The tab Detected runs the detection each time it opens. `space` accepts the
  proposal under the cursor, and `a` accepts each proposal to add. When the
  change list has an edit of the values and core refuses a part of `a`, the
  whole list goes back to its state before the key. The notes and the warnings
  of the detection show in the bottom pane of a category, or in the right pane
  when there is no proposal.
- On the repo side, the last category of the tab Detected is Projects, with one
  row for each new project, and for each project of `repo.toml` that gets a new
  link. The bottom pane shows the folder, `new` or `already in repo.toml`, and
  the tools that get the link.
  - Only a tool that is selected after the change list gets its link, because
    the table of a link selects its tool. The TUI finds the links again after
    each change of the list. The bottom pane marks each other tool with
    `not selected`.
  - A new project is accepted also with no link. For a project of `repo.toml`
    with no link to a selected tool, `space` does nothing and the bottom pane
    says `Select <tools> first.` Such a project leaves the change list with its
    last link.
  - `a` adds the tools first, then accepts the projects, also after a Cancel in
    the form of a tool. Thus the links of the new tools count.
  - After a new detection, an accepted project stays only when the detection
    gives the same name and folder. A project that leaves the change list also
    leaves each pack of the list, and a pack leaves with its last project. An
    edit of the values that names the project stays: the bottom pane shows the
    problem, and the plan of the review stops on it.
  - A project whose name or folder the tab Config changes is not accepted:
    `space` says `<name> is on the tab Config already`, and `a` skips it.
- On the Mac, a package whose key has an edit on the tab Config is not accepted:
  `space` says `<key> is on the tab Config already`, and `a` skips it.
- The review has the sections Packs, Tools, Projects, Config, Packages (on the
  Mac), Answers, Warnings, Not committed and Decision, each only when it has a
  line, and then the section Files. A plan that stopped for a decision has no
  section Files. The section Config shows each changed row with `+`, `~` or `-`.
  An edit shows as `<key>: <old> → <new>` under its row, and the edit of a key
  of a tool under the line of the tool in the section Tools. The section
  Projects shows the folder of each project, and `linked to <tools>` or
  `no link`. The section Warnings shows the warnings of the plan, one line for
  each tool that stays, and one line for each pick that needs an answer: the
  line of [The picks](#the-picks), or for a wrong pick what Apply does with it.
  A pick that needs an answer does not turn Apply off.
- The review shows the answers of a tool as `answers: <keys>`:
  - For a tool that an `add tool` item names, on its line in the section Tools.
  - For each other tool, on a line in the section Answers, when `e` gave an
    answer, or when Apply asked it for a tool that the files select. This is
    also so for a tool that a pack or a replacement adds, and for a new
    dependency. For these tools, an answer that only the form of the select or
    of Apply gave has no line.
  - The section Answers also shows each pick of the change list:
    `<key> = <tool>`, or `<key> has no pick`.
- Apply asks the questions with no answer, one form for each tool, and plans
  again. Then it asks each missing or wrong pick with 2 or more candidates, one
  form for each owner with the title `Apply · <owner> needs <n> picks`. Each
  field starts empty, and an empty answer means no pick. A wrong pick with no
  new answer is cleared. When a pick got an answer or was cleared, Apply plans
  again. Then it asks `Write <n> changes? [y/N]`.
  - Apply asks each pick one time. These picks are for that Apply only: when it
    writes nothing, they do not stay on the change list, and the next Apply asks
    again.
  - A Cancel in a form stops Apply, keeps the change list and shows the main
    screen. In a migration, it shows the review again. A no to the last question
    shows the review from before the picks.
  - When a target of the last plan has a change that is not committed, the
    review shows it, and Apply stops.
- When a removal script or a migration step needs a decision (exit 6), the
  review shows the section `Decision · <n> open`: for each item, the mark `[ ]`
  or `[x]`, the question, the file with its key, and the instruction. Apply is
  off while an item is open, and the change list stays.
  - `↑` and `↓` move through the items, and `k` changes the mark. `[x]` keeps
    the item as it is. When `k` marks the last open item, the TUI plans again.
  - For another answer, the user changes the file by hand, then presses `r`.
  - A new plan can stop on new items. They show as open, and the kept items stay
    kept. `esc`, and an Apply that ends, drop the marks.
  - Apply writes the id of each kept item to `keep` of `[migrations]`, as the AI
    does after the prompt. A kept item is no change in the count.
  - When the plan stops on kept items only, the catalog is older than
    `BOOTSTRAP_KEEP`. Apply stays off, and the section says `This catalog does
    not know k. Change the file by hand, then press r.`
- After Apply, the TUI shows the result under the output of the sync:

  | Result                                              | Last line                                                                 | Change list |
  | --------------------------------------------------- | ------------------------------------------------------------------------- | ----------- |
  | The sync passed, or stopped with code 4             | `Done. Press any key to go back.`                                         | Empty       |
  | Apply stopped before the sync                       | `Apply stopped before the sync. Your <n> changes are kept.`               | It stays    |
  | The sync failed, and the files went back            | `The sync failed. Your <n> changes are kept.`                             | It stays    |
  | The sync failed, and a file did not go back         | `The sync failed, and a file did not go back. Your <n> changes are kept.` | It stays    |
  | On the Mac, a migration failed                      | `The migration failed.`                                                   | None        |
  | On the Mac, only `default-<feature>` scripts failed | `Your changes are written, but a script failed.`                          | Empty       |

  - For a sync with no change and for a migration, a last line has no sentence
    on kept changes.
  - The lines before it show the errors or the exit code, each file that went
    back, and with code 4 or a failed script each failed outcome. When Apply
    ended and only the terminal did not come back, that error is the first line.
  - Each last line of a failure ends with ` Press any key to go back.`, and for
    a migration that failed with ` Press any key to quit.`
  - When the change list is empty after Apply, the TUI reads the values again.
    After a migration that failed, it ends.
- On the repo side, the select of a pack needs a project (the Mac has none):
  - The projects are the ones of `repo.toml` after the change list, so a project
    of the tab Config and an accepted project count too.
  - With two or more projects, a window shows each project with its name and its
    folder, and no project is marked. `↑` and `↓` move, `space` marks, and
    `enter` adds the pack with the marked projects, or does nothing with no
    mark. `esc` or `ctrl+c` closes the window with no change. The window opens
    before the form of the questions.
  - With one project, no window opens: the pack gets that project.
  - With no project, a window says `Add a project on the tab Config`, and the
    pack is not added.
  - `p` on a pack opens the same window with a mark on each project that records
    the pack, also for a complete pack and for `base`. A new mark adds the pack
    to the change list with that project, and thus also each missing member. A
    cleared mark removes the record, and no tool leaves with it.
  - A deselect of a pack and removed records of it are never on the list
    together: `p` says `Take the deselect back with space first`, and `space`
    says `Change the records with p first`.
  - The review shows each new record as
    `record the pack <pack> on the project <project>`, each removed one as
    `- record of <pack> on <project>`, and each member that is left out as
    `leaves out <member>`.
  - `Same as:` in the bottom pane shows, for a pack in the change list, the
    command `bootstrap add pack` with `--exclude <member>` for each member that
    is left out and `--project <name>` for each project. For a removed record,
    it shows `bootstrap config set repo.projects.<project>.packs <list>`, or
    `config unset` when the list is empty. For a deselected pack, it names one
    `bootstrap remove tool` for each member, as on the Mac.
  - The undo of a pack in the change list also removes its new records. The
    records that `p` removed stay removed. The deselect of a pack of the file
    changes no record.
- `tui` without the values folder stops with code 2: `<folder> is not there`,
  with the hint `run bootstrap migrate first`.
- A quit by the user after the TUI opened exits 0, also after a failed Apply:
  the TUI shows the failure. Exception: after a migration that failed, the TUI
  ends with the code of the failure. Each error before the TUI opens keeps its
  code.
- `Same as:` in the bottom pane shows the commands that make the same change.
  - Each word is quoted so that sh, bash, zsh and fish read the same command.
  - A long command is cut only between two characters inside single quotes. When
    that is not possible, or when it needs more lines than the pane, the pane
    shows `the command is too long to show here`. When only a part of a command
    is in the pane, it shows `Scroll to see the full command.`
  - A value that starts with `-` comes after the word `--`:
    `bootstrap config set <key> -- <value>`. Each other command has no `--`.
  - An edit that no command can make has no line: a value that `config set`
    cannot read from a text. On the Mac, an edit of a key of a tool shows its
    `bootstrap mac config` command.
- On the Mac, the detail of a tool and its removed line show its kind: the
  `kind` of the `[installers.<via>]` table of the side for the via of its
  `[install]` entries (see [tools.md](tools.md)), or `mise tool` for
  `via = "mise"`, else `config only`. Of two kinds, the higher `rank` wins.
  Under
  a change that removes Mac tools, the review prints one line for each pair of
  kind and `note` of the removed tools, `<tools> — <kind>: <note>`, from the
  highest `rank` down, then in the order of the entries of the side. A kind
  with no note and a `config only` tool get no line. The engine names no
  kind but the frame installer `mise tool`: with no `[installers]` table,
  each Mac tool with no `via = "mise"` entry is `config only`.

#### The tab Config

The tab Config edits `repo.toml`, `releases.toml` and `packs.toml` on the repo
side, and `macos.toml` on the Mac. The left pane has the groups, the right pane
has the rows of the group, and the bottom pane shows the fields, the file and
the status of the row, and `Same as:`. On the repo side, the keys come from the
schema of the files.

These are the groups of the repo side. For the Mac, see [The tab Config of the
Mac](#the-tab-config-of-the-mac).

| Group          | Rows                                                                                                                            |
| -------------- | ------------------------------------------------------------------------------------------------------------------------------- |
| Repository     | Each key of `repo.toml` outside a table with names, also when it is not set, and the table `[home]`                             |
| Branches       | Each name of `core_branches` and each `[branches.<name>]`                                                                       |
| Members        | Each `[members.<name>]`                                                                                                         |
| Projects       | Each `[projects.<name>]`, and each new project that the user accepted on the tab Detected. `p` on the tab Packs changes `packs` |
| Release tasks  | Each `[release.<project>.<kind>]`                                                                                               |
| Release levels | Each key of `releases.toml`                                                                                                     |
| Own packs      | Each pack of `packs.toml`, with its members below it                                                                            |

The tab does not show the keys that the engine writes: `format`,
`bootstrap_commit` and `[migrations]`.

- `e` edits the row, `n` adds a row to the group, and `d` removes the row. `d`
  on a removed row takes it back, and `d` on a new row takes it off the list.
  `n` adds no row to Repository and Branches. `space` does nothing.
- The mark is `[+]` for a new row, `[~]` for a changed one, `[-]` for a removed
  one, and `[!]` for a row that cannot be read or an own pack that is not valid.
- Each edit goes on the change list, and Apply writes it and syncs. An edit that
  gives the value of the file again leaves the list.
- `CheckList` examines the list before an Accept and a `d`, so they refuse what
  `config set` and `config unset` refuse, with the same message. The form shows
  the message in a red line and stays open, and `d` shows it in a dialog. With
  an edit of the values on the list, a key of another tab that changes the list
  also calls `CheckList`, and its message shows in the bottom pane. Exception:
  after `enter` in the window of `p`, the window stays open and shows the
  message in a red line.
- A release level of the form is the level of the file or a higher one, because
  `config set` keeps the higher level. For a lower one, remove the level first
  with `d`, then use `e` on the removed row.
- `d` on a project of the file also takes its removed records and its place in
  each pack off the change list. An accepted project of the detection changes
  only on the tab Detected.
- An own pack: `n` asks the name, then a window lists the tools and the packs,
  and `space` marks the members. `m` opens this window again. `e` on the pack
  edits its description and its labels, and `e` on a member that is a tool edits
  the values that the pack gives. An edit writes the whole pack, as `config set`
  does. A new own pack shows on the tab Packs at once.
- `Same as:` shows one `bootstrap config` command for each edit. A new table,
  and a table with two or more edits, is one command with the whole table as
  JSON, because `config` examines the file after each command.

#### The tab Config of the Mac

| Group        | Rows                                                                                                  |
| ------------ | ----------------------------------------------------------------------------------------------------- |
| Config repo  | The one row `config_repo`, also when it is not set                                                    |
| Own packages | Each `[install."<key>"]` of `macos.toml`, and each package that the user accepted on the tab Detected |

The tab Tools has the keys of the tools. The tab does not show `[overrides.*]`,
`[mise.*]`, `format`, `bootstrap_commit` and `[migrations]`: change them by
hand.

- The keys, the marks, the change list and the review are the same as on the
  repo side. `m` does nothing. `n` in the group Config repo says
  `Edit the row with e`.
- `d` on `config_repo` removes the key, and the links stay. With a new
  `config_repo` and links into the old folder, the plan of the review stops on
  them, so Apply writes nothing. Exception: the plan does not see the link that
  holds `macos.toml`, because it reads the file from a temporary folder. When
  this is the only link, Apply writes the key through it, and the sync then
  stops and names the link. See [mac.md](mac.md#the-config-repo).
- `macos.toml` has no schema, so the type of a field comes from its value.
- The form of a new package asks for the key, `via` and `version`. The key and
  `via` are necessary, and the form refuses the key of another row. The choices
  of `via` are `mise` and each installer that a tool declares that is selected
  after the change list. A `via` of the file that is not one of them, for
  example a template, is one more choice.
- The form of a package of the file also has a field for each other property
  that the package has. To add another property, use `bootstrap mac config set`
  or an edit by hand.
- The rules of [`mac config`](#mac-config) apply to the edits, also the version
  `latest` that the engine adds.
- An accepted package of the detection changes only on the tab Detected: `e` and
  `d` say `Change it on the tab Detected`. When `macos.toml` has the key with
  another `via`, the accepted package changes that row, and there is no second
  row.
- `Same as:` shows one `bootstrap mac config` command for each edit. For two or
  more edits of one package, it shows them only when they give the values and
  the types of Apply. Else it shows one command with the whole table, and no
  line when that command also gives another result.

#### The fields of a key

A key that is not a question and not a pick has a field of one line with a type.
The dim line under the label shows the type or the choices, and the default.

| Type   | Text                                                                                                           |
| ------ | -------------------------------------------------------------------------------------------------------------- |
| Text   | The text as it is. A text that starts with `"` is a JSON string, for example for an empty string               |
| Choice | One of the choices, or `true` or `false`. `ctrl+n` and `ctrl+p` move through them                              |
| Number | A number                                                                                                       |
| List   | The items with a comma between them. A text that starts with `[` is a JSON list, for example for an empty list |
| JSON   | Each other value                                                                                               |

- A field starts with the value of the file after the change list, not with the
  default. An empty field means that the key is not set: Accept removes the key,
  or refuses the removal of a required key.
- A field that did not change writes nothing.
- In a list with choices, `ctrl+n` and `ctrl+p` change the text after the last
  comma.

#### The sync of the TUI

With 0 changes, `r` opens `Review · sync` with the files of the dry run, and
`enter` runs the sync of `bootstrap sync`, with no consent. With no file to
write, the review says `No file to write. The sync still runs.`

- Apply first asks each open question of a selected tool, then each missing or
  wrong pick. After an answer, it asks `Write the answers? [y/N]`.
- These answers live for that Apply only: a Cancel, a no and a failure drop
  them.
- While a question or a pick is open, a values file that is not committed shows
  under Not committed, and Apply is off.
- A pick that stays missing or wrong stops the plan or the sync, as it stops
  `bootstrap sync`.
- When the items of a list cancel each other, the list also has 0 changes. A
  sync that passes clears it.

#### The check of the TUI

`c` runs the check of `bootstrap check` (on the Mac, `bootstrap mac check`) and
opens a screen with the result. The check examines the files on disk, not the
change list, and the screen says so when the list has a change.

- The title is `Check · passed`, `Check · <n> errors` or
  `Check · exit code <n>`, with the count of the warnings.
- The repo side shows each stage with `✓`, `✗` or `–` (skipped), and its
  findings below it. A finding shows its message alone: when the finding has a
  path, the message already names it. The Mac shows the lines of the dry run of
  the sync.
- `c` runs the check again, `↑` and `↓` scroll, and `esc` goes back.

#### The migration of the TUI

When a migration step is pending (`core.StepsPending`), the TUI cannot read the
values, so it does the migration first. A first adoption stays with
`bootstrap migrate`.

- Before the TUI opens, a change that is not committed, outside the values
  files, stops `tui` with code 2. One line names each path, and the hint is
  `commit or discard the changes, then run bootstrap tui again`. On the Mac, the
  test examines the config repo. It comes from the key `config_repo`, or from
  its old name `backup` in a file before format 4. With none of the two keys,
  there is no test.
- The dialog `A migration waits` asks `Show the migration? [y/N]`. `y` opens
  `Review · migration`, and each other key quits with code 0.
- In the review, `enter` asks the open questions and the picks, then
  `Write the migration? [y/N]`. A step that needs a decision shows in the
  section Decision. `r` plans again. `esc` and `q` quit with code 0.
- After a success, the main screen shows. On the Mac no sync runs, as for
  `mac migrate`: the result says `Press r to sync.`
- After a failure, the TUI shows the problem, and a key ends it with the code of
  the failure.
- The TUI does not run the package scan of `mac migrate`. The tab Detected
  offers the installed packages.

### The questions

A question is a `[questions.<key>]` table of a `tools.toml`. See
[tools.md](tools.md#the-defaults-questions-and-contributes-tables). `migrate`
asks
the questions of each selected tool, and `add` the questions of the tools that
it adds.

- An answer is a value of `[tools.<tool>]` or of `[overrides.tools.<tool>]` in
  `tools.toml` (on the Mac, the values file or its overrides file). A question
  with an answer gets no prompt. An empty string
  `""` is an answer, and it means no answer.
- `--answer <tool>.<key>=<value>` gives the answer, and that question gets no
  prompt. An `--answer` for a question that no selected tool has is a usage
  error. When `--answer` names one question two times, the last one wins.
- `--answer <tool>.<key>=` writes `""`, so a later `migrate` does not ask the
  question. It is only for an optional or a group question. For another
  question, it is a usage error (code 2):
  `--answer <tool>.<key>=: an empty answer is only for an optional or a group
  question`.
- In a terminal, the command asks only the questions that have no key in the
  files and no `--answer`. It also asks an optional question. If `--answer`
  gives 3 of 4 answers, it asks the fourth.
- The prompt shows `? <question> (<tool>.<key>)`, followed by
  ` Example: <example>` when the question has an `example`, the `note` of the
  question on the next line, and a text field. The field starts with the
  detected value: the value of the one candidate of the `detect` command of
  the question, in full (see
  [The candidates of a detect](#the-candidates-of-a-detect)). Without a
  candidate, the field is empty. With 2 or more candidates, the prompt shows
  a list of their labels and a last row `Type a value`: the arrow keys,
  ctrl+n and ctrl+p move the cursor, round the list. Enter on a candidate
  accepts its full value, and the prompt then shows its label. Enter on
  `Type a value` opens the empty text field, and esc goes back to the list.
  The field
  never starts with the `example`, because Enter on it writes a value that is
  not real. The user can edit or delete the text, and Enter accepts it. An empty
  text is accepted
  for an optional or a group question, and the command writes `""`. For
  another question, the field stays open and shows `an answer is necessary`.
  ctrl+c stops the command with code 2, and it writes nothing. The field uses
  Bubble Tea v2. The consent prompt `? Write <n> changes? [y/N]` stays a plain
  line.
- A group needs at least one answer that is not empty. The command also asks
  each question of a group whose answers in the files are all empty or
  missing. After the last question of a group, if all its answers are empty,
  the command shows `Give at least one answer: <key>, <key>` and asks again
  each question of the group, also the questions that an `--answer` gave, each
  field started with its detected value. It asks again until the group has an
  answer
  that is not empty.
- With `--yes`, or without a terminal, the command does not accept a proposal:
  a question without a key in the files and without an `--answer` stops the
  command with code 2. The hint is
  `give it with --answer <tool>.<key>=<value>`, and for an optional or a group
  question it adds `, or leave it empty with --answer <tool>.<key>=`. A group
  passes when one of its answers in the files or in the flags is not empty.
  Else the command stops with code 2: `the group <tool>.<group> has no answer`,
  with the hint
  `give at least one with --answer <tool>.<key>=<value>: <key>, <key>`.
- `questions` lists the questions in one group for each tool. Each question has
  its key, its text, and its answer: `✔ <answer>`, or `✗ no answer`. An answer
  `""` shows as `✔` alone. An optional question without an answer shows
  `· no answer (optional)`. A question of a group without an answer, in a group
  that has an answer, shows `· no answer (group <group> has an answer)`. Each
  question of a group without an answer that is not empty shows `✗ no answer`.
  A line `· proposal (<source>): <proposal>` follows only when the question has
  a proposal that is not the answer. The proposal is the value of the first
  candidate, else the example, and the source is `detect` or `example`. A
  value longer than 40 characters shows its first 20 characters, `…` and its
  last 4 characters. A question with 2 or more candidates shows one line
  `· candidate: <label>` for each candidate, with the full label, and no
  proposal line. The last line counts the questions:
  `· 6 questions · 5 answered · 1 without an answer` (a zero part is absent). A
  question with `· no answer` is not in the count of `without an answer`.
  Without a question, the output is `✔ No questions`. `--json`, also of
  `mac questions`, prints the envelope of
  [The JSON contract](#the-json-contract). Its `data` is a list with one item
  for each question: `tool`, `key`, `question`, `proposal` and `source` (`null`
  without a proposal), `candidates` (a list of `{value, label}` in the order
  of the detect, `[]` without a candidate), `answer` (`null` without an
  answer), `group` (a string, `""` without a group), `note` (a string) and
  `optional` (a boolean). An AI agent shows each candidate by its label, and
  gives the value of the one that the user selects.

#### The candidates of a detect

The `detect` command of a question runs with bash in the repository, or in
`$HOME` on the Mac. `BOOTSTRAP_TOOL_DIR` holds the folder of its tool in the
clone, so the command can run a script of its tool:
`"$BOOTSTRAP_TOOL_DIR/scripts/question-<name>"` (see
[tools.md](tools.md#the-folder-rules)). Each line of its output is one
candidate: `<value>`, or `<value><tab><label>`. The label is the text that a
list shows; without a label, the list shows the value. The engine removes the
spaces at the ends of the value and of the label, skips a line with an empty
value, and skips a value that an earlier line gave. The order of the lines is
the order of the list, so the tool puts the best candidate first. A command
that exits with a code other than 0 gives no candidate, also when it printed
lines. The engine knows nothing about a value: the tool decides what a
candidate is.

| Candidates | Terminal prompt                        | TUI form                                    | `questions --json`        |
| ---------- | -------------------------------------- | ------------------------------------------- | ------------------------- |
| 0          | An empty field                         | An empty field, with the example dim        | `proposal` is the example |
| 1          | The field starts with the value        | The field starts with the value             | One candidate             |
| 2 or more  | The list of the labels, `Type a value` | The first value and its label; ctrl+n moves | Each candidate            |

```text
git
  github_email     Which email do your GitHub commits use?
                   ✔ me@users.noreply.github.com
  github_auth_key  Which SSH public key logs in to GitHub?
                   ✔ ssh-ed25519 AAAAC3Nz…ICGo
                   · proposal (detect): ssh-ed25519 AAAAC3Nz…CBSM ssh-digitalocean

1password
  ssh_vault        Which 1Password vault holds your SSH keys?
                   ✗ no answer
                   · proposal (example): Personal

· 3 questions · 2 answered · 1 without an answer
```

### `add` and `remove`

A `[tools.<name>]` table means that the user selected the tool. A dependency
with no table is selected only while a selected tool needs it. This is so on
both sides, and also for `replace tool`, `detect --add` and the TUI.

`add tool` writes an empty `[tools.<name>]` table for each named tool, and the
change list shows `select <tool>`. It refuses some named tools: see
[Named tools that a command refuses](#named-tools-that-a-command-refuses). A
new dependency gets no table: the sync installs it through `depends`, and the
change list shows `select <tool> (a dependency)`. A dependency with
`selectable = false` gets no such line, also when it leaves. The command asks
the questions of a new dependency too. An answer, a pick or a project link of a
dependency writes its table, and the tool is then a tool of the user.

A named tool that is selected only as a dependency gets its table, and the
command asks its questions with no answer. A tool that has a table, or that is
a required member of `base`, gets no new table. The reason
`<tool> is already selected` shows in the last line when the command has
nothing else to do.

`add pack <pack…>` writes a table for each member of the packs that is not
selected yet, or that is selected only as a dependency. A new dependency of a
member gets no table, as for `add tool`. The command also writes the values of
the packs, also for a member that is already selected: see
[packs.md](packs.md#the-values-of-a-member). The change list shows each value as
`set <tool>.<key> = <value>` or `add "<item>", … to <tool>.<key>`. A nested pack
`pack:<name>` expands the same way. A name can also be an
[own pack](packs.md#the-own-packs-of-a-repository) of the repository.

- `--project <name>` is mandatory on the repo side, also with one project, with
  `--dry-run` and with `--json`. It records each named pack on each named
  project: the names go at the end of `[projects.<name>].packs` of `repo.toml`,
  in the order of the command. A name that the list has is not added again. The
  change list shows `record the pack <pack> on the project <name>`. Without the
  flag, the command stops with code 2:
  `add pack needs --project <name> - name the project of the pack, or the
  project of the root (folder = ".") for a pack of the whole repository`.
- A name with no `[projects.<name>]` table stops the command with code 2, and
  the hint names `bootstrap config set repo.projects.<name>.folder <folder>`.
- Only the names of the command are recorded, not a nested pack. `--exclude`
  does not change the record. The command does not write
  `[tools.<tool>].projects`: `detect --add` does.
- An adopted repository records its packs with the same command. With a new
  record, the command writes `repo.toml` too, so a change of `repo.toml` that is
  not committed stops it (see [The clean-target rule](#the-clean-target-rule)).
- `mac add pack` has no `--project` and no record.

- `--exclude <member>` leaves out a member, with its key as the packs file
  writes it, also a nested pack (`pack:<name>`) or a tool that a nested pack
  adds. The flag needs exactly one pack name. A name that is not a member, a
  required member, and a member that another added member needs stop the
  command with code 2.
- It leaves out, with an info line, a member whose `hosts` do not name the
  host, a member with `selectable = false`, and in a submodule member a member
  with `root_only`.
- A pack that adds no table, no value and no record writes nothing:
  `<pack> is already selected`.
- There is no `remove pack`. To remove a record, use `config set` or
  `config unset` of `repo.projects.<name>.packs`, or `p` in [the TUI](#the-tui).
  `remove tool` changes no record.

`remove tool` removes the `[tools.<name>]` table of each named tool. It refuses
each of these with code 2:

- A required member of `base`.
- A tool that is not selected.
- A tool that another selected tool needs.

A dependency with no table leaves with the last tool that needs it. It is a
removed tool as each other, and the change list shows
`remove <tool> (a dependency that no tool needs)`.

The table of a tool that the command does not name always stays. One line names
each tool that stays with no use: `<tool> stays: no other tool needs it - run
bootstrap remove tool <tool> to remove it` (`bootstrap mac remove tool` on the
Mac). With `--json`, the line is a warning of the envelope.

- The line is for a tool that has a table, that at least one tool of the catalog
  names in `depends`, and that no other selected tool needs. The tool can have
  no use since before the command.
- A tool that only another such tool needs gets no line until that other tool is
  gone.
- A required member of `base`, a member of a pack that a project records (also
  of a nested pack), and a tool that the same command adds get no line. This
  rule skips a recorded pack that is unknown or not valid.

An empty `[tools]` table goes too. An unknown tool name is code 3 for `add tool`
and `remove tool`. For `add pack`, a name that is not a pack of the catalog and
not
an own pack is code 3, and an own pack that is not valid is code 2.

Before the sync deletes the files of the removed tools, `remove tool` (also
`mac remove tool`) runs the removal script `migrations/remove.py` of each
removed tool that has one, in name order, with the protocol of a migration
step (see [The migration scripts](#the-migration-scripts)). A script that
exits 6 stops the command with code 6 and the prompt. Of the catalog, the
`claude` tool ships a removal script. The command also removes the version
record of
each removed tool, and each `[overrides.install."<key>"]` and
`[overrides.install_env.<env>."<key>"]` of a key that no selected tool ships
after the removal.

#### Named tools that a command refuses

`add tool` and `replace tool` refuse a tool that the command names, with code 2,
when the tool has `selectable = false` or when its `hosts` do not name the
host. `replace` examines only its new tool: the old tool can be one that a
values file names directly. The command examines only the names, not their
dependencies. See [tools.md](tools.md#the-catalog-keys).

- `selectable = false`: `<tool> is not selectable. Select <tool>, <tool> or
  <tool>.`
  The message names the tools of the side whose `depends` name it, sorted.
  Without such a tool, it is only `<tool> is not selectable.`
- `hosts`: `<tool> needs the host <hosts> - this host is <host>`.

`detect` does not propose such a tool. `sync` accepts a values file that names
a tool with `selectable = false`, and `sync` and `check` do not examine
`hosts`. `questions` and `list` show such a tool when the values file names
it.

### `replace`

`replace tool <old> <new>` works only between two tools with the same `parent`,
for example `pnpm` and `aube` with `parent = "node"`. The new tool must have the
script `scripts/migrate-<old>`. `replace` refuses a new tool that is already
selected, also only as a dependency, and an old tool that another tool needs. It
refuses a new tool with `selectable = false`, or whose `hosts` do not name the
host. See
[Named tools that a command refuses](#named-tools-that-a-command-refuses).

The removal script `migrations/remove.py` of the old tool, when it has one,
runs first, as in `remove tool`. The migrate script runs after the consent
and before the writes. Its input has `tool` = the new tool and `values` = the
old `[tools.<old>]` table. The new table gets only the `env` of the old table.
The dependencies of the two tools follow the rules of
[`add` and `remove`](#add-and-remove), also the line of a tool that stays.

### `list`

`list` prints a tree. It writes nothing. Each root is a selected tool that no
selected tool needs: a tool of a `[tools.<name>]` table, or a required member
of `base`, also without a table. The tree has no pack roots: the packs that a
project records select no tool, and `macos.toml` keeps no record of a pack.

Below a root are its dependencies, sorted by name, and a dependency of a
dependency goes one level lower. The subtree of a tool shows in full at its
first copy only, in the order of the print. Each later copy of a tool that has
dependencies shows `<name> ↑` and no children. A required tool has the marker
`● required`, also on a later copy, and all markers are in one column. The
last line counts the tools. It adds ` · ↑ = the subtree shows above` only when
the tree has an arrow.

```text
bash
└── mise          ● required
    └── cli
claude
fish
└── mise ↑        ● required
vscode

· 6 tools · ↑ = the subtree shows above
```

### `lsp`

`lsp` prints the language servers of the selected tools: each `[lsp.<server>]`
table of a selected tool (see
[tools.md](tools.md#the-lsp-table)). It writes nothing. A server is listed only
when its tool is in the main environment (`main_env`), and the
`requires_found` of its source pin, an entry with `via = "mise"` in
`[install]` or `[install_env.<main env>]`, is met: any one of its names is
found
at the root or down to 4 folders below it. A pin without `requires_found`, and
the source `host`, are always met. An `[lsp]` table has no gate of its own.

Each line has the server, its tool, its command with its args, and its
extensions. The last line counts the servers. With `--json`, `data` is
`{"servers", "checks"}`:

- `servers` maps each server to an entry of the `lspServers` of Claude, so a
  plugin copies it verbatim: `command` and the first `args` are the `exec`
  prefix of `[runner]`: with `mise x --`, `command` is `mise`, `args` is
  `["x", "--", <command>, <args>…]`. Without `exec`, `command` and `args` are
  those of the server. `extensionToLanguage` is the
  `extensions` table, `startupTimeout` is `startup_timeout`, and
  `initializationOptions` is the `initialization_options` table. Each of the
  two is left out when it is not set. The task `setup:ai` of the `claude` tool
  copies `servers` into the Claude Code plugin `bootstrap-lsp` of the repository
  (see [repo.md](repo.md#the-lsp-plugin)).
- `checks` maps each server to `{"command", "source"}`: the command of its
  `[lsp]` table and its source. The task `code:lsp:check` reads it.

`describe --json` gives the same object in its `lsp` field. Outside a
repository, or without `.config/bootstrap/`, `lsp` stops with code 2 and "run
bootstrap migrate".

### `detect`

`detect` runs the detect script of each tool, in parallel, in the root of the
repository, one time for each tool. Each script prints a result. See
[The scripts of a tool](#the-scripts-of-a-tool). On the repo side, each script
also gets the candidate folders of the repository, and reports the folders that
are projects of its tool. `detect` then proposes the projects and their links.
See [The projects of `detect`](#the-projects-of-detect).

The output is the tree of the selected tools, as in [`list`](#list), with the
same roots and the same order. It shows only a tool that has a detect script,
and the path from its root to it. The result of each script is in one column,
and the evidence and the reason follow:

| Result     | Column                                                                                                  |
| ---------- | ------------------------------------------------------------------------------------------------------- |
| `match`    | `✔ found`, then `<evidence>: <reason>`. A list of more than one evidence shows the first and `+N more`. |
| `none`     | `· nothing found` (dim) for a required tool or a dependency. The user cannot remove it.                 |
| `none`     | `○ nothing found` (yellow) for a tool with a `[tools.<name>]` table. The user can remove it.            |
| `mismatch` | `✗ mismatch`. A `mismatch` of a selected tool is an error.                                              |

A tool that matches and is not selected shows after the tree, in the group
`Found, not selected`. Its rows use the columns of the tree: the status
(`offered` or `not offered`) is in the result column, and the evidence is in
the evidence column.

- `· <tool>  not offered  <evidence> is the evidence of <tool>`: the evidence is
  only the evidence of a selected tool that matches. The tool is not offered.
- `✚ <tool>  offered  <evidence>: <reason>`: `detect --add` adds the tool.

A tool with `selectable = false`, or whose `hosts` do not name the host, does
not show in `Found, not selected`, also on the Mac. Thus `detect --add` never
stops for such a tool.

```text
android                ✔ found           android/settings.gradle: the Gradle files use the Android Gradle plugin
├── java               ✔ found           android/settings.gradle: Gradle files exist
└── kotlin             · nothing found   no Gradle file uses the Kotlin plugin
    └── java           ✔ found           android/settings.gradle: Gradle files exist
go                     ○ nothing found   no go.mod
linter
└── node               · nothing found   no package.json

Found, not selected
  ✚ github             offered           .github/: .github/ exists
```

- Without a flag, `detect` only lists, also in a terminal, and writes nothing.
  Each offered tool prints `✗ <tool> is found, but it is not selected` with the
  fix `Run bootstrap add tool <tool>, or bootstrap detect --add`, and the
  command exits 1. When each detected tool is selected, it exits 0, also with
  projects or links to write: then it prints the info line
  `run bootstrap detect --add to write the projects`.
- `--add` adds each offered tool, the new projects and the new links through
  the change list, after the consent `? Write <n> changes? [y/N]`. `--yes`
  answers the consent. `--yes` and `--answer` need `--add`, else code 2 with
  the hint `add --add`. `--dry-run` works with or without `--add`.
- `--no` is gone: it is an unknown flag (code 2).
- When nothing is offered, the command prints `✔ No tool to add`. With
  `--add`, no project and no link to write, and a selected tool with a
  `{ from }` choice, it then goes on to the picks (see [The picks](#the-picks)).
  It runs only the merge of the picks, with no dry run of the sync, and the
  derive scripts run once. With no pick that needs an answer, it exits 0. On
  a terminal, a missing pick gets its question, and an answer goes to the plan
  with the dry run, the change list and the consent. Without an answer, and
  with no wrong pick, the command prints the line of each missing pick and
  writes nothing. A wrong pick is cleared as in [The picks](#the-picks). A
  merge that fails stops the command with its code.
- A plain `detect`, without `--add`, runs no derive script and reads no pick.

#### The projects of `detect`

On the repo side, `detect` also proposes the `[projects.<name>]` tables of
`repo.toml` and the `projects` list of each tool in `tools.toml`. See
[bootstrap-config.md](bootstrap-config.md#projectsname). The code is in
`internal/projects` and `internal/core`.

The engine walks no folder, and has no depth limit and no category rule. It
reads git one time: the candidate folders are the root `.` and each folder of
`git ls-files -z --cached --others --exclude-standard`, without `.git`,
`.config`, `node_modules` and `vendor`, sorted. A `.config` folder holds the
configs of the tools, never a project. When git fails, `detect` gives one
warning and the candidates are only `.`. Each detect script gets the
candidates as `folders`, and the folders of the declared projects of its tool
as `declared`. It runs one time, in the root, and reports the folders that are
projects of its tool in `projects` (see
[The scripts of a tool](#the-scripts-of-a-tool)). The script applies its own
rules, for example the depth and the fixture folders: see
[tools.md](tools.md#the-detect-script).

It finds the project folders in this order:

1. The folders in `projects` of the detect script of each selected tool and
   each offered tool. A tool with the result `mismatch` counts only when it is
   selected, because a `mismatch` tool is never offered.
2. The members of the workspaces that the workspace reader of each tool of
   the clone gives, selected or not, so an adoption still proposes the
   members. The engine names no manifest: the reader of a tool, which its
   key `workspace_reader` names, reads its native manifest (see
   [tools.md](tools.md#workspace-readers)). The engine runs each reader from
   the clone, in the root, through its shebang after the `exec` prefix of
   `[runner]`, with `MISE_ENV` set to the `main_env` of the catalog. Its stdin
   is the input of the scripts of the tool (see
   [The scripts of a tool](#the-scripts-of-a-tool)) with `folders`, the same
   candidates as the detect scripts get. A tool that is not selected gets its
   name as `tool` and `{}` as `values`. A reader that exits with a code that is
   not 0, or that prints JSON that is not one object with the one key
   `workspaces` (a list of `{"root", "members"}`, each folder a path of the
   repository below the root), stops `detect` with code 2 and the stderr lines
   of the reader. A member inside a listed project, or inside an earlier
   member, is not a new project.

- A folder that `repo.toml` lists is never proposed again: it gets only the
  links that it does not have.
- A member of a workspace whose root `repo.toml` lists, or whose root this run
  proposes, is not a project of its own, also when a script reports it. It
  links through the reader.
- The engine has no nesting rule across tools: a `package.json` in `api/web/`
  is a project also when `api/` is a Go project.
- The name of a project is the basename of its folder in lowercase kebab case:
  `My_App` is `my-app`. When two new folders have one name, or a listed project
  has it, the new name is the path with each `/` as `-`: `a/api` is `a-api`. A
  folder with no such name is skipped with a warning.
- When a script reports `.`, the root is a project beside the other projects,
  with the folder `.`. Its name is `repo_name`, else the basename of the root.
  When a project in another folder has that name (a listed project, or a
  project that this run proposes), the root gets the name `root`. When `root`
  is also in use, `detect` proposes no root project and gives one warning
  with the fix `bootstrap config set repo.projects.<name>.folder .`, with a
  free name.

`detect` links a tool to a project, and proposes the name for the `projects`
list of the tool, when:

- the detect script of the tool reports the folder of the project;
- the tool has a workspace reader, and the folder of the project is a member
  of a workspace that its reader gives. For example, `pnpm` links to the
  `packages` of `pnpm-workspace.yaml`, and `go` to the `use` folders of a
  committed `go.work`;
- the folder of the project is the root of a workspace of a reader of this
  run, and the detect script of the tool reports a member of that workspace.
  For example, `node` links to the root of a pnpm workspace whose members have
  a `package.json`. The engine names no tool for this rule.

Only a selected or an offered tool gets links, and a `root_only` tool never
does. A name that the list already has is not proposed again.

The new projects and links show after the tree, in the group
`Projects, not written`:

```text
Projects, not written
  ✚ web   project  apps/web
  ✚ api   project  services/api
  ✚ go    link     api
  ✚ node  link     web
  ✚ pnpm  link     web
```

`detect --add` writes them with the offered tools, in one change list.

#### The package scan of `mac detect`

`mac detect` runs no detect script. It lists the installed packages of the
Mac with the inventory scripts of the catalog, and the installed mise tools
itself. The engine names no package manager, no command and no via other than
`mise`. Today the `homebrew` and `mas` tools of `macos/tools/` ship an
`inventory` script (see [the Mac tools](../setup/tools.md)). An entry is its
key and its via together: `node` with `via = "formula"` and `node` with
`via = "mise"` are two entries.

| Source                                            | Entry                                               |
| ------------------------------------------------- | --------------------------------------------------- |
| The `inventory` script of each Mac tool           | A key and a via of an `[install]` entry             |
| `mise ls --global --installed --json`, in `$HOME` | `<name>` with `via = "mise"` (mise is a frame tool) |

- The engine runs `scripts/inventory` of each Mac tool that has one, also of a
  tool that is not selected (see
  [The scripts of a tool](#the-scripts-of-a-tool)). Its input has the key
  `install`: each `[install]` entry of all the Mac tools as
  `{"key", "via"}`, rendered as the scan below renders it, each once. Its
  output is one JSON object
  `{"installed": [{"key", "via"}, ...], "present": [...], "notes": [...]}`.
  `installed` are the entries that the user installed: each one can be an
  offer. `present` are the other entries on the Mac, for example a
  dependency: they match a Mac tool, but they are never an offer. Each line of
  `notes` is an info line, for example that a package manager is not
  installed. The inventory of `homebrew` reads all the leaves of Homebrew, so
  an orphan dependency is also an installed entry.
- An entry that two scripts report is listed once, and `installed` wins over
  `present`. A script that fails, or that prints no such object, stops
  `mac detect` with code 2. A failed `mise ls` stops the run.
- The scan compares each key and via exactly: the inventory script gives each
  key in the form of the catalog.
- An `[install]` key that holds `<% %>` is a template (see
  [mise.md](mise.md)). The scan renders it with the `[defaults]` of the tool,
  then once for each other value of each key of `[choices]` (see
  [tools.md](tools.md#the-defaults-questions-and-contributes-tables)). The
  context has `.config`, an empty `.all` and `.env`. A render that fails, or
  that holds `<no value>`, gives no key.
- When a key of a non-default choice is installed, and no default key of the
  tool is installed, the choice is the value of the tool: the first installed
  one in the order of `[choices]`. `--add` writes it to `[tools.<tool>]` of
  `macos.toml` when it adds the tool, for example `channel = "beta"`. An
  installed default key wins, and a second installed channel is an offered
  package of no tool.
- Each `[install]` entry of a `tools.toml` belongs to that tool. A Mac tool
  with one or more installed entries gives `match`, with their keys as the
  evidence and the reason `installed`. A Mac tool with entries and none
  installed gives `none`, with the reason `no package installed`. The tree and
  the offers of tools are as above.
- An installed entry of no Mac tool, and not in the own `[install]` table of
  `macos.toml`, is an offered row of the group `Found, not selected`, with the
  reason `no Mac tool has it: add it to [install."<key>"] of macos.toml`.
- An accepted entry goes into the own `[install]` table of `macos.toml` with
  its `via`, and a mise tool also with the version `latest`. See
  [mac.md](mac.md) for the own config of the values file.
- An accepted entry also adds the tool whose inventory script reported it as
  installed (the first one in the order of the tools of the side), when it is
  not selected: the own config has no `depends`.
- Without `--add`, each offered entry prints
  `✗ <key> is installed, but no Mac tool has it` with the fix
  `add it to [install."<key>"] of macos.toml, or run bootstrap mac detect
  --add`,
  and `mac detect` exits 1. `--add` adds each offered tool and each offered
  entry, in one write of the values file and one sync.
- `mac migrate` runs the same scan once, when its steps move `macos.toml` from a
  format below 3 or when it makes a new `macos.toml` (see
  [`migrate`](#migrate)).

### The layout of a values file

The engine changes only the keys that it must change in a values file. The
package `cli/internal/tomledit` edits the lines of the file: it replaces the
line, or the lines, of a key, adds a key at its sorted place in its group, adds
items to a list, adds a table with its keys in sorted order, and removes a key
or a table. A new `[tools.<name>]` table goes after the last `[tools.*]` table,
and each other new table at the end of the file. Each other line stays as it
is, with its comments and its layout. The blank lines have three exceptions: an
edit removes the blank lines that it leaves between a header and the comment or
the key below it, a remove can add one blank line above a comment that
stays, and a new key in a table with no key adds one blank line above the
comment below the header, so a later remove of the table keeps that comment. A
new value has the layout of dprint, for example
`[ "a", "b" ]`. Thus the format hook of the repository does not change the file
again. These writes use it: the plans of `add`, `remove`,
`replace`, `migrate` and `detect --add`, `config set`, `config unset`, the
`[home]` of a member sync, the empty `[tools.<name>]` tables of a sync, and the
hidden command `bootstrap toml` of the migration scripts.

The comments of a removed table and of a changed list:

- A comment directly above the header of a removed tool stays in the file. A
  comment above a sub-table of that tool, for example above `[tools.x.files]`,
  goes with the tool.
- Items that `add pack` adds to a list keep each comment of the list. In a list
  on more than one line, each new item gets its own line.

The editor also edits a dotted key (`a.b = 1`) and a quoted key with dots or
slashes (`"a/b.c" = 1`). It writes an inline table on the path of the change
again as one inline table, with its keys sorted, and keeps the comment after
it. The editor does not edit a file with an array of tables (`[[x]]`) anywhere,
or, on the path of the change, a dotted key that a change turns into a
`[table]`, a value inside an array, or a date or a time in an inline table. For
these forms, the engine uses the yq code for that one edit. It writes the whole
file in its own layout, and it can move or lose a comment.

After an edit with the yq code, the engine compares all the values of the file.
It stops with code 2 and writes nothing when a value outside the edit changed,
or when the file is not valid TOML before or after the edit. The message names
the key of the edit, and tells the user to edit the file by hand. An edit whose
own path or value has a key `<<`, or whose path has a key with `*` or `?`, also
stops with code 2 when it needs the yq code. Such a key elsewhere in the file
stops the edit only when yq would change or lose another value because of it, as
for a key `<<`. The same rules are for the tables that a sync writes, `[home]`
and the empty `[tools.<name>]` tables.

TOML has no null. A `null` anywhere in the value of `config set` or of
`bootstrap toml set` stops with code 2, and nothing is written.

### `config`

`bootstrap config get|set|unset|show` reads and writes the values of the
repository in `.config/bootstrap/`. It is the one reader of a repo value for a
script, a task and a plugin: none of them reads a file of the folder. For
`macos.toml`, see [`mac config`](#mac-config). A person can also edit the values
in the TUI, with the same rules: see [The tab Config](#the-tab-config) and, for
a key of a tool, `e` in [The TUI](#the-tui). The settings of the engine are
`bootstrap settings`: see [The config file](#the-config-file).

A key is a path whose first segment names the file: `repo.<key>`,
`tools.<tool>.<key>`, `releases.<project>` or `packs.<name>`, for example
`repo.repo_name` or `tools.node.registry`. A segment with a dot is
double-quoted, as in yq:
`repo.branches."release.1".landing`. The keys and their schema are in
[bootstrap-config.md](bootstrap-config.md).

| Subcommand                 | Job                                                                                                                                                                                                                                                                            |
| -------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `config get <key>`         | Prints the object of the key: `{"key": <key>, "value": <value>, "source": "file" \| "default" \| "contributed" \| "derived" \| "unselected"}`, with `"contributed_by": [<tool>, …]` when other tools contributed to the value. The value is a scalar, a list or a whole table. |
| `config set <key> <value>` | Writes the value, typed by the schema or by the catalog: a string as it is, an integer, and a list or a table as JSON, for example `'["main"]'`. A value that starts with `-` comes after the word `--`: see [The command line](#the-command-line).                            |
| `config unset <key>`       | Removes the key, or a whole table such as `repo.members.<name>` or `repo.branches.<b>`.                                                                                                                                                                                        |
| `config show [<file>]`     | Prints `repo`, `tools`, `releases` or `packs`, or the first three files as one table by file name.                                                                                                                                                                             |

- `get` of a `repo.*` or `releases.*` key exits 0 for each valid key, set or
  not. A key that is not set prints its schema default with
  `"source": "default"`, or `null` when the schema has none. It never needs the
  clone.
- `get` of a `tools.*` key prints the value that the engine uses, as the merge
  of a sync makes it (see [The values of a tool](#the-values-of-a-tool)): the
  defaults, the contributions of the selected tools, the derive scripts of the
  selected tools, the file and its overrides, in that order. `get` runs the
  derive scripts from the clone, with the input of a sync. `source` names the
  last layer of that order that has the path: `file` when the values file or
  its overrides have it, else `derived` when the derive script of the tool gave
  it, else `contributed` when a contribution changed the value, else
  `default`. The source is one for the value as a whole. When a contribution
  changed the value, `contributed_by` lists the contributing tools, sorted. A
  value that a contribution changes and the values file does not have is
  `contributed`, also when the tool has a default for it.
- An engine key of a tool that the values merge does not merge, `env` and
  `projects`, prints the value of the file (`file`), else the default of the
  engine (`default`): for `env` the `default_envs` of the tool, for `projects`
  `[]`. Thus `set` then `get` of `tools.<tool>.env` gives the value that `set`
  wrote. `get` of a whole tool table, `tools.<tool>`, also has its `env`, and
  its `projects` when the file has them, with the source of the table.
- `get` of a `tools.*` key of a tool that is not selected prints `null` with
  `"source": "unselected"`.
- `get` of a `tools.*` key needs the catalog: `--clone`, else
  `BOOTSTRAP_CLONE`, else the cache clone of the origin. It reads either one as
  it is, with no age. `get` never fetches: with no catalog it stops with code
  2, an error, and no value.
- `--format json|yaml|toml` chooses the output of `get` and `show`. The default
  is `json` when stdout is not a terminal, else `toml`. `get` prints the
  object in each format: one line of JSON, a YAML map or a TOML document.
  TOML has no null, so a TOML object without a `value` key means `null`; JSON
  and YAML print `null`.
- `--json` on `get`, `set`, `unset` and `show` prints the envelope of
  [The JSON contract](#the-json-contract). Its `data` is the object of `get`,
  the files of `show`, `{"key": <key>, "value": <value>}` for `set`, with the
  value that the file holds after it, and `{"key": <key>}` for `unset`. The
  info lines of `set` and `unset` go to stderr only. `--json` with `--format`
  is a usage error (code 2). `--format` without `--json` stays as it is, so a
  hook or a tool script that reads `config get` does not change.
- `set` and `unset` of a `tools.*` key read the catalog of the clone: the key is
  `env`, a key below `files`, `projects`, or a question or a default of the
  tool. A tool
  that is not selected stops `set` with code 2 and the fix "run bootstrap add
  tool <tool>".
- `set` and `unset` write only the file of the key, as
  [The layout of a values file](#the-layout-of-a-values-file) tells, and run no
  sync. A change of a key that a sync reads prints the info line
  `run bootstrap sync to apply it`: each `tools.*` key, and each `repo.*` key
  except `topology`, `topology_reason`, `bootstrap_commit` and `format`. A
  change whose result breaks a rule of the
  schema writes nothing and stops with code 2. `unset` of a required key stops
  with code 2.
- `set repo.projects.<name> '{"folder": "<folder>"}'` writes a project. Each
  name of `tools.<tool>.projects` must be a `[projects.<name>]` of `repo.toml`,
  and a `root_only` tool has no `projects`, else code 2. Thus a `set` or an
  `unset` in either file that breaks this rule writes nothing.
  `unset repo.projects.<name>` stops with code 2 while a tool lists the name,
  and the error names those tools. It also removes the recorded packs of the
  project, with no stop.
- `set repo.projects.<name>.packs '<JSON list>'` and
  `unset repo.projects.<name>.packs` change the recorded packs of a project.
  They examine the form of the list and not the names, so they need no clone.
- `set releases.<project> <level>` keeps the higher level when the file already
  has one, and creates `releases.toml` with `format = 4` when it is not there.
  `show` of a missing `releases.toml` prints an empty table.
- A key of the [own packs](packs.md#the-own-packs-of-a-repository) is
  `packs.<name>`, one whole pack, or for `get` also `packs`. A longer key, and
  `set` or `unset` of `packs`, stop with code 2.
  - `set packs.<name> '<JSON object>'` writes the pack, for example
    `'{"<tool>": {"<key>": ["<item>"]}}'`, and makes the file when it is not
    there. It refuses a pack that is not valid, a loop, and the name of a tool
    or of a pack of the catalog.
  - `unset packs.<name>` removes the pack, also one that is not valid, and
    removes the file with its last pack. It stops with code 2 while another own
    pack names the pack, and while a project records it: the error names those
    projects. When the catalog has a pack of that name, a record does not stop
    it. It reads the clone only when a project records the name.
  - `show packs` prints the file, an empty table when it is not there. `show`
    with no name does not print the own packs.
  - A sync reads the own packs only to find a pack that a project records, so
    `set` and `unset` print no info line about a sync.
- With `BOOTSTRAP_VALUES` set, `config` reads and writes that folder and skips
  the stop of the old form. Else, without `.config/bootstrap/`, or without its
  `repo.toml` or `tools.toml`, each subcommand stops with code 2 and the fix
  "run bootstrap migrate".

| Code | `config`                                                                                                                                                                                                                                                                                                                                                                                                                     |
| ---- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 0    | A valid key, set or not (`get`), and a write that is done.                                                                                                                                                                                                                                                                                                                                                                   |
| 1    | A file of the folder that cannot be read or parsed, except in the cases of code 2.                                                                                                                                                                                                                                                                                                                                           |
| 2    | A key that is not valid, a value that breaks the schema, no `.config/bootstrap/`, a `tools.*` `get` with no catalog, a derive script that fails, a `packs.toml` that does not parse (for a key of the own packs), an own pack that `set` or `unset` refuses, a `set` of a `repo.*` or a `tools.*` key in a file that is not valid TOML, and a `get` or a `set` of a `tools.*` key with a `repo.toml` that is not valid TOML. |
| 5    | `set` or `unset` of a `tools.*` key, `set` of a `packs.<name>` key, or `unset` of a `packs.<name>` key that a project records, or `mac config set` of a package whose `via` is not `mise`, when the fetch fails and the cached clone cannot be used. See [The cache and the clone](#the-cache-and-the-clone).                                                                                                                |

### `mac config`

`bootstrap mac config get|set|unset|show` reads and writes `macos.toml`. The
rules of [`config`](#config) apply, with the differences of this section.

| Key                                         | Value                                                                                            |
| ------------------------------------------- | ------------------------------------------------------------------------------------------------ |
| `config_repo`                               | The path of the [config repo](mac.md#the-config-repo)                                            |
| `install.<key>`, `install.<key>.<property>` | An own package, or one property of it. A longer path is valid, because a property can be a table |
| `tools.<tool>.<key>`                        | A question, a default or a key below `files` of a tool                                           |

A key names a key of `macos.toml` as the file writes it, with no word for the
file. A segment with a dot is double-quoted. `get` also takes `install` and
`tools.<tool>`, each the whole table. `set` and `unset` refuse these two, and
for `install` the fix names `install.<key>`. Each other key stops with code 2
and `a key of the Mac is config_repo, install.<key> or tools.<tool>.<key>`.
Change `[overrides.*]`, `[mise.*]`, `format`, `bootstrap_commit` and
`[migrations]` by hand.

- `get` of `config_repo` and of an `install` key gives the value of the file
  with the source `file`, else `null` with the source `default`. It needs no
  clone. `get` of a `tools.*` key gives the merged value and its source, as on
  the repo side, and never fetches.
- The Mac has no environments and no projects. Thus `tools.<tool>.env` and
  `tools.<tool>.projects` are not keys, and the whole table of a tool has
  neither.
- `show` prints `macos.toml`, and takes no name of a file.
- `set config_repo <path>` writes the text as given, and refuses an empty text.
  It examines no folder: the sync does. When the file had another value, two
  info lines tell about the links: `the links of $HOME into <old value> stop the
  next sync - it names each one, replace it by hand` and `the link that holds
  macos.toml must point to the new folder, and the new folder must have the
  file`. `unset config_repo` removes the key, and the links stay.
- `set install.<key> '<JSON object>'` writes the whole package, for example
  `'{"via": "mise"}'`, and refuses a value that is not an object. The value of
  `via` and of `version` is a text. The value of each other property is JSON
  when the text is JSON, else the text.
- mise needs one of `version`, `path`, `prefix` and `ref`, and takes only one.
  Thus a package with `via = "mise"` and none of the four gets
  `version = "latest"`, after each `set` or `unset` that names it. Two or more
  of the four stop with code 2, only for `via = "mise"`: `[install."<key>"] in
  <file> has version and path - mise takes only one of version, path, prefix and
  ref, so set the whole entry`.
- The result must pass the reader of the sync, which needs a `via` and refuses
  `requires_found`. When a `set` names a package, its `via` must be `mise` or an
  installer that a selected tool declares. Another `via` stops with code 2 and
  the message of the sync. Only the sync examines a `via` that is a template. A
  `set` with another `via` than `mise` reads the catalog of the clone.
- `unset install.<key>` removes the package, and an `[install]` table that is
  then empty. `unset` of a property removes only that property.
- `set` and `unset` run no sync, and each change prints
  `run bootstrap mac sync to apply it`.
- With no `macos.toml`, each subcommand stops with code 2: `<file> is not
  there`, with the hint `run bootstrap mac migrate`. An older format gives the
  stop of the sync, with its hint. The key `backup` gives
  `backup in <file> has the new name config_repo - rename the key`. Another
  problem of the file does not stop `get` and `show`. A tool step that did not
  run stops none of the four subcommands.

## The JSON contract

A plugin or an AI agent reads and drives the engine only through one JSON
envelope. `bootstrap contract`, `catalog`, `describe`, `lsp`, `check`,
`questions`, `mac questions`, `config get|set|unset|show`,
`mac config get|set|unset|show`, `migrate`, `sync`, `add`, `remove`, `replace`
and `detect` take `--json`. The code is in `internal/contract`.

**The envelope.** With `--json`, the command prints one JSON object on stdout,
on one line, then a newline:

```text
{"contract":1,"command":"config set","ok":true,"code":0,"data":{"key":"repo.repo_name","value":"orders-api"},"errors":[],"warnings":[]}
```

| Key        | Value                                                                                                                                   |
| ---------- | --------------------------------------------------------------------------------------------------------------------------------------- |
| `contract` | The version of the contract, `1`.                                                                                                       |
| `command`  | The full command words, joined by one space: `check`, `config get`, `mac questions`, `mac config get`. `""` when no command was parsed. |
| `ok`       | `true` only when `code` is `0`.                                                                                                         |
| `code`     | The exit code of the command. The process exits with this code.                                                                         |
| `data`     | The result of the command, below. `null` when the command fails before it has a result.                                                 |
| `errors`   | The errors, each `{"code", "message", "path"}`.                                                                                         |
| `warnings` | The warnings, each `{"code", "message", "path"}`, with `code` `0`.                                                                      |

`message` is the text that a person sees, with the fix after `-`. `path` is
the file when one is known, and is left out otherwise. A list is always `[]`,
never `null`.

- Each human line goes to stderr: the clone line, the change list, the trees,
  the output of the sync, the info lines and the errors. stdout holds the
  envelope only.
- Before the parse, the engine looks for a literal `--json` in the arguments
  before the first word `--`. A `--json` after that word is text. The hidden
  command `toml` is the exception: there, the engine looks in all the words.
  With a `--json`, a usage error also prints the envelope, with code 2, and the
  help goes to stderr. `--json` on a command that does not take it, for
  example `list` or `tui`, is such a usage error.
- On the Mac side, only `mac questions` and `mac config` take `--json`. Each
  other `mac` command with `--json` stops with code 2. `contract`, `catalog`,
  `describe` and `lsp` have no `mac` form.

**The version.** `contract` is one integer. A new field, command or enum value
keeps it. A removed or renamed field, or a changed type or meaning, raises it.
`bootstrap contract` lists the versions that the engine supports.

**The data of each command.**

| Command                                                            | `data`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |
| ------------------------------------------------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `contract`                                                         | `{"versions": [1], "cli_version", "commands", "ports"}`. `cli_version` is the version of the binary, `dev` for a local build. `commands` are the full words of each command that takes `--json`. `ports` are the names of the task ports of the catalog, sorted, else an empty list (see [The task ports](#the-json-contract)). It needs no repository.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| `catalog`                                                          | `{"fetched_at", "categories", "tools", "packs"}`. `fetched_at` is the time of the last successful fetch in ISO-8601 UTC, `""` under `--clone` or `BOOTSTRAP_CLONE`. Each tool has `name`, `category`, `description`, `questions` and `defaults`. In `packs`, `labels` maps each pack to its labels (`{}` without labels), and each item of `members` has `pack`, `key`, `state` and `values` (`{}` without values). It reads the repo side of the clone, and needs no repository.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| `describe`                                                         | `{"repo", "tools", "members", "ports", "lsp", "packs"}`: the values of `repo.toml`, each selected tool with `name`, its `category` in the catalog and its `values` of `tools.toml` (with its `projects` list, without `env`), each `[members.<name>]` with `name`, `type`, `folder`, `url` and `present` (the folder exists), each port with `name` and `present`, `lsp`, the `data` of `lsp`, and `packs`, the valid own packs in the form of `packs` of `catalog`. Each problem of an own pack is a warning of the envelope.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
| `lsp`                                                              | `{"servers", "checks"}`: each listed server as an entry of the `lspServers` of Claude, and its command and source. See [`lsp`](#lsp).                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              |
| `check`                                                            | `{"valid", "checks"}`. `checks` has one entry for each stage, in order: `{"name", "status", "findings"}`, with `status` `pass`, `fail` or `skipped`, and each finding `{"code", "severity", "message", "path"}`, with `severity` `error` or `warning`.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |
| `questions`, `mac questions`                                       | The list of the questions. See [The questions](#the-questions).                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    |
| `config get`, `config show`, `mac config get`, `mac config show`   | The object of `get`, and the files of `show`. See [`config`](#config).                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |
| `config set`, `config unset`, `mac config set`, `mac config unset` | `{"key", "value"}` for `set`, and `{"key"}` for `unset`.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           |
| `migrate`, `sync`, `add`, `remove`, `replace`, `detect --add`      | `{"plan", "outcomes"}`. `plan` is `{"changes", "files", "skipped", "values", "pending", "notes"}`: the writes before the sync (`path`, `content`, `remove`, `note`: first the changes of the removal scripts, with the note `removal`, then the changes of the migration steps, with the note `migrated`, the version rows of the manifest, with the note `record the tool versions`, and for a new record of `add pack` the change of `repo.toml`, with the note `record the pack <pack> on the project <name>`), the files of the sync (`path`, `kind`), the members that `add pack` leaves out (`tool`, `why`), the values that the packs give (`pack`, `tool`, `key`, `value`; for a list, only the added items), the questions without an answer, and the notes (one `run <step>` for each step that ran). `outcomes` has one `{"kind", "path", "message"}` for each target of the sync, `[]` for a dry run, and one with the kind `script` and the path `scripts/default-<feature> of <tool>` for each error of a feature script of the Mac sync. The warnings of the plan, the line of each pick without a pick (see [The picks](#the-picks)), and the line of each tool that stays with no use (see [`add` and `remove`](#add-and-remove)) are the warnings of the envelope. When a step stops for a decision (code 6), `data` also has `prompt`, the rendered prompt, and `items`, each `{"step", "id", "file", "key", "question", "instruction"}` in the order of the steps (`key` and `instruction` only when set), `plan` has no changes, and `outcomes` is `[]`. See [The migration scripts](#the-migration-scripts). |
| `detect`                                                           | `{"detected", "projects", "links"}`: one entry in `detected` for each tool that `detect` reports, with `tool`, `selected`, `result`, `evidence`, `message`, `offered`, `shared` and `of`. `projects` maps the name of each new project to `{"folder"}`, and `links` maps a tool to the project names to add to its `projects` list. Both are `{}` on the Mac side.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |

**The stages of `check`.** `envs`, `values`, `old-forms`, `env-rules`,
`core-tools`, `overrides`, `members`, `releases`, `packs`, `projects`,
`scripts` and `project-links`, 12 in all. A stage whose input failed is
`skipped`. `packs` examines the own packs: a loop is an error (code 2), and each
other problem a warning (see
[packs.md](packs.md#the-own-packs-of-a-repository)).
`projects` holds an error (code 2) for each `[projects.<name>]` whose folder
is not a folder of the repository. `scripts` also holds an error (code 2) for
each recorded pack of a project that is not a pack: see
[bootstrap-config.md](bootstrap-config.md#the-packs-of-a-project).
`project-links` runs the detect script of
each selected tool that is not `root_only` and that has a detect script and a
non-empty `projects` list, one time, in the root, with `folders` and
`declared`, as `detect` runs it (see
[The projects of `detect`](#the-projects-of-detect)). It gives two warnings
(code 0):

- The link warning: a project of the `projects` list whose folder the script
  does not report, that is not a member of a workspace of the reader of the
  tool, and that is not the root of a workspace of a reader with a member that
  the script reports. The text:
  `[tools.<tool>].projects in <tools file> lists <name>, but the detect script
  of <tool> gives no match in <folder> - remove <name> from the list, or run
  bootstrap detect`.
- The uncovered warning: a folder that the script reports and that no run
  folder of the tool covers. A run folder is a declared folder of the tool, or
  the root of a workspace of a reader that holds the folder as a member and
  that is a declared folder of the tool. The text:
  `the detect script of <tool> reports the project folder <folder>, but no
  project of [tools.<tool>].projects in <tools file> covers it - run bootstrap
  detect --add`,
  with `the root` for `.`.

`check` runs the readers of the selected tools only when the scripts alone do
not pass each link and each reported folder. A script or a reader that fails
or prints no valid result, and a `projects` list that the contract refuses
(see [The scripts of a tool](#the-scripts-of-a-tool)), are an error (code 2).
A project whose folder is missing gets no link warning. When `check` warns
about each link after an update of the engine, the clone can be older than the
engine: run `bootstrap sync`, which fetches the clone. A tool with no project
concept, for example a cloud or a forge tool, reports no project, so each link
of its `projects` list gets the link warning: remove the list with
`bootstrap config unset tools.<tool>.projects`.

`old-forms` holds an error for each tool step of a selected tool that did not
run, with the hint `run bootstrap migrate, then bootstrap sync` (see
[`migrate` before `sync`](#migrate-before-sync)), and a warning for each
executable file in a group folder whose file name and task name do not match
the part rule.
When `BOOTSTRAP_CLONE` is a clone, `check` opens the catalog before its
`envs` stage. The `envs` and `env-rules` stages read the environment names and
the main environment from it (see [tools.md](tools.md#the-mise-keys)): from a
catalog that opens, and also from one that opens with a problem when one tool
declares both `env_names` and `main_env`. Else they examine only that
`environments` is a list of strings and that each `env` names an environment of
`environments`, with no name rule and no main environment rule. Then the
`overrides` stage reports an environment that is not declared as `is not in
environments: <envs>`.
In `old-forms`, which uses only a catalog that opens with no problem, the groups
are the `dispatches` of each tool of the catalog,
selected or not, below its `tasks_root`, and the rule is its `part_pattern`,
with the warning `<file> has no name that matches <pattern> (part_pattern of
<tool>), so its dispatcher does not run it`. A catalog that does not open is
no catalog here: the `scripts` stage reports its error. With no catalog,
`check` skips this warning, and the one warning of the `scripts` stage says
so: `no clone of bootstrap - the check scripts of the tools and the NN- check
of the task groups were skipped`. With no tool that declares `dispatches` or
`part_pattern`, there is no warning. A name that starts with `_` gets no
warning. A `# MISE depends` line does not stop the warning: a helper task in a
group folder has a name that starts with `_`. The task name of a file has no
`.py` when no file of that name without the extension exists, as in mise.
`core-tools`
always passes: its line is a warning finding, and it never changes the code.
`valid` is `true` only when the code is `0`, and the code is the highest code of
the stages. A failure before the first stage gives
`{"valid": false, "checks": []}`, with the cause in `errors`.

**The write commands.** With `--json`, a command never prompts.

- `migrate`, `add`, `remove`, `replace` and `detect --add` need `--yes` or
  `--dry-run`, else they stop with code 2.
- `sync --json` applies with no `--yes`, as `sync` does. It always runs the
  quiet dry run of the plan first, reports its files in `data.plan.files`, and
  applies the clean-target rule.
- A plan with questions without an answer: with `--yes`, the command writes
  nothing and stops with code 2, and one error names the questions. With
  `--dry-run`, it exits 0, and one warning names them. `data.plan.pending`
  lists them, and a plugin gives the answers with `config set` (on the Mac,
  `mac config set`) or `--answer`.
- A plain `detect --json` only reads, and needs no `--yes` or `--dry-run`.

**The task ports.** A port is the name of a task that a plugin runs. The
tools of the repo side of the catalog declare them with `ports` (see
[tools.md](tools.md#the-task-keys)), and `contract` and `describe` give them
sorted by name, each one time. The engine has no fixed list of ports: a
catalog where no tool declares `ports` gives an empty list.
`contract` lists the names only. It opens the clone with the fetch rule of
the catalog reads, but it shows no spinner and no note, and it waits at most
5 seconds for the lock of the cache. A clone that is missing, cannot be
fetched, does not open, or needs a newer engine is not an error: `contract`
exits 0, gives an empty list of ports, and adds one warning that tells why (in
the envelope with `--json`, else one line on stderr). When the fetch fails
but the cached clone opens, it gives the ports of the cached clone and the
warning of the fetch. `describe`
runs `mise tasks ls --json --no-global --hidden` (`tasks` of `[runner]`) in
the repository, so a global
task is left out and a hidden task is in, and gives each port `present`. A
patterned port, such as `git:merge:<branch>`, also has `tasks`, the names of
the tasks that match it: `<branch>` and `<id>` match one segment without a
colon, and `present` is `true` when one task matches. When mise cannot list the
tasks, for example for a config that it does not trust, `describe` stops with
code 1 and the fix names `mise trust`. Outside a repository, or without
`.config/bootstrap/`, `describe` and `lsp` stop with code 2 and "run bootstrap
migrate".

## The cache and the clone

The cache is `${XDG_CACHE_HOME:-~/.cache}/bootstrap/`. `--cache-dir`,
`BOOTSTRAP_CACHE` or the key `cache_dir` of the config file changes the folder.
All the consumers of the machine and the Mac side share it.

| Entry                 | Use                                                  |
| --------------------- | ---------------------------------------------------- |
| `repo/`               | One shallow clone of this repository, branch `main`. |
| `lock/`               | The lock folder, with the `pid` of its holder.       |
| `lock.takeover/`      | The short lock of the removal of a dead lock.        |
| `fetched`             | The time of the last fetch of `repo/`.               |
| `macos-generated.tsv` | The manifest of the Mac side. See [mac.md](mac.md).  |

Each command except `version`, `settings` and `config` takes the
clone in `internal/core`. For `contract`, a clone that does not open is not
an error (see [The task ports](#the-json-contract)). `config show`,
`config get` of a `repo.*`, a `releases.*` or a `packs` key, and `config unset`
of a `packs.<name>` key that no project records never need the clone. `config
get` of a `tools.*` key
reads
`--clone`, `BOOTSTRAP_CLONE` or the cached clone as it is, and never fetches:
with no clone it stops with code 2.
After each successful fetch, the engine writes its time to the file `fetched`
in the cache root. The catalog reads (`config set` and `config unset` of a
`tools.*` key, `config set` of a `packs.<name>` key, `config unset` of a
`packs.<name>` key that a project records, `mac config set` and
`mac config unset` of a `tools.*` key, `mac config set` of a package whose `via`
is not `mise`, `catalog`, `describe` and `contract`) follow one fetch rule:

1. A last fetch of 30 minutes or less: the command uses the cached clone, with
   no fetch.
2. An older last fetch, or no recorded time: the command fetches.
3. A fetch that fails: the command uses the cached clone when its last fetch
   is less than 7 days old, with a warning. Else it stops with code 5, also
   for a cached clone with no recorded time.

Under `--clone` or `BOOTSTRAP_CLONE` the clone is used as it is, with no fetch
and no age rule. Each other command fetches each time.
With `--clone`, `BOOTSTRAP_CLONE` or the key `clone` of the config file, the
command uses that folder as it is: it takes no lock and makes no fetch. Else it
takes the lock, fetches, and copies the clone to a temporary folder. The sync
reads only this copy. Thus a change of the clone applies to a whole run, and the
next run can update the cache.

The URL is `https://github.com/virajp/bootstrap.git`. `--url`, `BOOTSTRAP_URL`
or the key `url` of the config file changes it. The fetch does these steps:

- It clones when `repo/` is missing or is an empty folder.
- It fetches the branch `main` when `repo/` is a clone whose `origin` matches
  the URL. It fetches from the URL, not from `origin`, because the compare
  drops the scheme, and the transport must not come from the cached `origin`.
  Then it runs `git reset --hard FETCH_HEAD` and `git clean -ffdx`. Do not keep
  work in the clone.
- It clones again when `repo/` is a clone with another `origin`, for example
  after a test with `BOOTSTRAP_URL`.
- It stops with code 2 when `repo/` is not a git clone and is not empty. It
  does not delete the folder.

The origin compare is normalized. Two URLs match when they are equal without the
scheme, the user name, the `user@host:path` form, a trailing `/` and a trailing
`.git`. Thus the SSH and the HTTPS URL of one repository match. A git call
that uses the network has no terminal prompt and uses SSH `BatchMode`. Thus a
missing key fails and does not wait for a password. A failed clone or fetch is
code 5. For a catalog read, a failed fetch is code 5 only when the cached clone
cannot be used: see the fetch rule above.

The sync uses the pushed `main` branch. Local changes have no effect on
consumers until you push them. To test a change before you push it, set
`BOOTSTRAP_URL` to a local clone with a commit of the change on `main` of that
clone, or set `BOOTSTRAP_CLONE` to a folder with the change. Use
`bootstrap sync --dry-run` to show a diff.

### The old clone at the cache root

A git repository at the cache root is the old layout. When its raw `origin`
normalizes to the URL, the run removes each entry of the cache root, except
`repo/`, `lock/`, `lock.takeover/`, `macos-generated.tsv` and `fetched`. Another
`origin`
or no `origin` stops the run with code 2, and the run deletes nothing in the
cache root.

### The lock

`lock/` makes a second run wait, with no limit. `contract` waits at most 5
seconds: then it gives an empty list of ports with a warning that another sync
holds the clone (see [The task ports](#the-json-contract)). The run creates the
folder and writes its
`pid`. A waiter removes the lock of a dead holder, and a lock without a `pid`
that is older than one minute. The removal has its own lock, `lock.takeover/`:
without it, a second waiter can remove the lock that the first waiter took
after the removal. A signal removes the lock and the copy.

| Command                                                                                    | Release                      |
| ------------------------------------------------------------------------------------------ | ---------------------------- |
| Each repo command, `mac questions`, `mac config`, `mac check` and `mac sync --dry-run`     | After the copy of the clone. |
| `mac sync`, `mac migrate`, `mac tui`, `mac add`, `mac remove`, `mac replace`, `mac detect` | At the end of the command.   |

## The version check

`cli/VERSION` of the clone is the minimum version of the engine that
the clone needs. After it takes the clone, each command compares its own
version with that value.

- A `VERSION` that is not `MAJOR.MINOR.PATCH` stops the command with code 5.
- An older binary stops the command with code 2, and tells the user to run
  `mise use -g github:virajp/bootstrap`.
- A build without a version, for example `dev`, is new enough.

mise installs the binary with `github:virajp/bootstrap`. The `mise` tool of each
side has it as a mise tool.
See [repo.md](repo.md) and [mac.md](mac.md).

## The engine variables

| Variable            | Use                                                                                                                                                                                                                                                                             |
| ------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `BOOTSTRAP_CLONE`   | A folder with a clone of bootstrap. The command uses it, with no lock and no fetch. The gate `code:lint:60-bootstrap` sets it.                                                                                                                                                  |
| `BOOTSTRAP_URL`     | The clone URL. A test uses it for a change that is not pushed.                                                                                                                                                                                                                  |
| `BOOTSTRAP_CACHE`   | The cache folder. A test uses it.                                                                                                                                                                                                                                               |
| `BOOTSTRAP_VERBOSE` | `1` prints the log line of each target in place of the list. See [The output of a run](#the-output-of-a-run).                                                                                                                                                                   |
| `BOOTSTRAP_BIN`     | The path of a build of the engine. The entry tasks, the gate, the tool scripts and the tests run it in place of the `bootstrap` of mise. The engine exports its own path in it to each script and task that it runs.                                                            |
| `BOOTSTRAP_JOBS`    | The jobs at a time. `--jobs` sets it.                                                                                                                                                                                                                                           |
| `BOOTSTRAP_VALUES`  | The values folder. The default is `.config/bootstrap/` of the repository, and on the Mac the fixed folder of `macos.toml`. `migrate` and the sync set it to the folder of the planned values, so `config` reads the new keys; with it, `config` skips the stop of the old form. |
| `BOOTSTRAP_HOME`    | The home repository of a member. `setup:configs` sets it for the sync of a member, which writes `[home]`.                                                                                                                                                                       |
| `BOOTSTRAP_MEMBER`  | The name of the member in the `[members.*]` tables of its home. `setup:configs` sets it with `BOOTSTRAP_HOME`.                                                                                                                                                                  |
| `BOOTSTRAP_CONFIG`  | The config file. See [The config file](#the-config-file). The tests set it to a missing path.                                                                                                                                                                                   |

A flag sets its variable for the run: `--jobs`, `--cache-dir`, `--url`,
`--clone`, `--config` and `--verbose` (`BOOTSTRAP_VERBOSE=1`).
The config file sets `BOOTSTRAP_JOBS`, `BOOTSTRAP_CACHE`, `BOOTSTRAP_URL` and
`BOOTSTRAP_CLONE` when no flag and no variable sets them. See
[The config file](#the-config-file).

## The config file

The user config file holds the defaults of the settings of the engine. Thus a
user sets them one time, and does not export a variable in each shell. The path
of the file is the first of these that is set:

1. The flag `--config <path>`. It also sets `BOOTSTRAP_CONFIG`, so a child
   `bootstrap` reads the same file.
2. The variable `BOOTSTRAP_CONFIG`.
3. `$XDG_CONFIG_HOME/bootstrap/config.toml`.
4. `~/.config/bootstrap/config.toml`, when `XDG_CONFIG_HOME` is not set.

The engine reads only that path. When the file at that path is missing, the
engine does not try the next path: it uses the defaults. An empty
`BOOTSTRAP_CONFIG` or `XDG_CONFIG_HOME` is not set. The file has these keys:

| Key         | Type                | Variable          | Flag          |
| ----------- | ------------------- | ----------------- | ------------- |
| `jobs`      | An integer above 0. | `BOOTSTRAP_JOBS`  | `--jobs`      |
| `cache_dir` | A path.             | `BOOTSTRAP_CACHE` | `--cache-dir` |
| `url`       | A string.           | `BOOTSTRAP_URL`   | `--url`       |
| `clone`     | A path.             | `BOOTSTRAP_CLONE` | `--clone`     |

For example:

```toml
cache_dir = "~/.cache/bootstrap"
jobs = 4
```

Each value comes from the flag, then the variable, then the file, then the
default. An empty variable is not set, so the value of the file applies. A
variable with a value is set, also when the value is bad, for example
`BOOTSTRAP_JOBS=abc`: it blocks the value of the file. The engine reads the file
for each command except `version` and help, before the preflight. For each key
without a flag and without a variable, it sets the variable of the process from
the file. Thus the scripts of a tool and mise get the value of the file as a
variable, the same as an exported variable.

The rules of the file:

- A missing file gives the defaults, with no message.
- A path of `cache_dir` or `clone` is absolute or starts with `~/`. The engine
  expands a leading `~/` with `HOME`. The engine uses the value of a flag or of
  a variable as it is.
- The file is for the repo side and for the Mac side. A `[mac]` table is for the
  keys of the Mac side only. The table has no key now, so a key in it is an
  unknown key. An empty `[mac]` table is valid. The place of `macos.toml` is
  fixed, so
  the file has no key for it: see [mac.md](mac.md#the-place-of-macostoml).
- `verbose` is a flag only. A `verbose` key is an unknown key.
- The file holds only the settings of the engine, never the config of a tool.
  No sync, no seed and no tool writes the file. Only the user writes it.

These errors stop the command with code 2. The message names the file, and the
key when it has one, for example
`✗ <file>: jobs: needs a number above 0, not 0`:

- A file that is not valid TOML.
- An unknown key or table, for example `mac.verbose`.
- A wrong type, for example `jobs = "4"`.
- An empty string, a `jobs` below 1, and a path of `cache_dir` or `clone` that
  is not absolute and does not start with `~/`.
- A path that is a folder or that the engine cannot read.

`bootstrap settings` prints the file and each key, and changes nothing. It needs
no git repository, no mise and no clone. The first line is `file`, the path of
the file and its source (`flag --config`, `variable BOOTSTRAP_CONFIG` or
`default`), with `(missing)` after the path of a missing file. Then each key has
one line with its value and its source: `flag --<name>`, `variable <NAME>`,
`file` or `default`. `-` is no value. For example:

```text
file           /Users/me/.config/bootstrap/config.toml  default
jobs           4                                        flag --jobs
cache_dir      /Users/me/.cache/bootstrap               default
url            https://github.com/virajp/bootstrap.git  default
clone          -                                        default
```

Only the engine reads the file. The gate `code:lint:60-bootstrap` and the
cleanup of the old files of `updateall:configs` find the cache only from
`BOOTSTRAP_CACHE` or the default. With `cache_dir` only in the file, the gate
skips with no message, and the cleanup uses the default cache.

## The tool calls

The engine does not call gomplate, jq or yq as commands. It has its own
template code (`internal/tmpl`), and it parses and merges JSON, YAML and TOML
in its own process (`internal/format`). Thus the sync operates in a shell
without `MISE_ENV=dev`, before a first sync, on a new machine and in a scratch
folder.

The engine runs these commands. mise stays the config format and the task
runner of the engine, but the commands come from `[runner]` of the `mise` tool
of the side (see [tools.md](tools.md#the-mise-keys)): `mise x --` is `exec`,
the task list of `describe` is `tasks`, and `mise bootstrap --yes` is
`bootstrap`. The table shows the commands that the `mise` tools declare. A key
that no tool declares has no command: see
[tools.md](tools.md#the-mise-keys).

| Side    | Command                                                                                                                                          |
| ------- | ------------------------------------------------------------------------------------------------------------------------------------------------ |
| Both    | `git` of `PATH`, for the clone, the commit, the work tree status and the branches. `diff -u` for the diff of a dry run.                          |
| Both    | `mise x -- env -0` once for each folder of the scripts of a tool, then `bash <script>`. See [The scripts of a tool](#the-scripts-of-a-tool).     |
| `repo`  | `mise x -- <reader>` with `MISE_ENV=<main_env>`: the workspace reader of a tool, through its shebang, in the root. See [`detect`](#detect).      |
| `repo`  | `mise x -- which <formatter>` and `mise x -- bash -c <formatter command>`. See [The formatter](#the-formatter).                                  |
| `repo`  | `describe`: `mise tasks ls --json --no-global --hidden` of the `mise` of `PATH`, in the repository. See [The JSON contract](#the-json-contract). |
| `macos` | The first setup: `mise bootstrap --yes` of the `mise` of `PATH`, in `$HOME`.                                                                     |
| `macos` | `mac detect`: `mise ls --global --installed --json` of `PATH`, in `$HOME`, and the `inventory` scripts of the tools. See [`detect`](#detect).    |

## The scripts of a tool

A tool can have scripts in `scripts/` of its tool folder. The engine runs them
from the clone, and never copies them.

| Script               | When                                                                                                                                                                                                                                                                                                                            | Output                                                                                                                                                                                                                                          |
| -------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `derive`             | Each sync and each plan, before the render.                                                                                                                                                                                                                                                                                     | One JSON object: the derived values of the tool. It can have a `mise` and a `mise_env` table, which merge into the mise config of the tool. See [mise.md](mise.md).                                                                             |
| `default-<feature>`  | Mac only: at the end of a sync that is not a dry run, after the `after` scripts, for the picked tool of each `{ from }` choice.                                                                                                                                                                                                 | Nothing, or `{ "warnings": [...], "errors": [...], "restart": "<reason>" }`, each key optional. It never stops the sync. See [tools.md](tools.md#the-from-choices).                                                                             |
| `check`              | `sync` and `check`, before a write.                                                                                                                                                                                                                                                                                             | Exit 0. Or each line of stdout is a message, and the exit code is 2.                                                                                                                                                                            |
| `before`             | Mac only: the first setup of a Mac, for each selected tool of the init stage, one at a time in the order of the `after` scripts, after the write of the manifest and before `mise bootstrap`. `--no-bootstrap` skips it; a dry run and a normal sync never run it. The repo side refuses the file with `is for Mac tools only`. | Its output goes to the terminal. A code that is not 0 ends the first setup with code 1. See [mac.md](mac.md#the-first-setup-and-exit-4).                                                                                                        |
| `after`              | Mac only: at the end of a sync, and of a first setup.                                                                                                                                                                                                                                                                           | Nothing, or `{ "restart": "<reason>" }`, which asks for a new terminal (exit 4). See [mac.md](mac.md).                                                                                                                                          |
| `detect`             | Repo side, `detect`, and `check` for the projects of a tool. One time, in the root.                                                                                                                                                                                                                                             | `{ "result": "match" \| "none" \| "mismatch", "evidence": [...], "projects": [...], "message": "..." }`. See [tools.md](tools.md#the-detect-script).                                                                                            |
| `inventory`          | Mac only: `mac detect` and the package scan of `mac migrate`, for each Mac tool that has one, also a tool that is not selected. The repo side refuses the file with `is for Mac tools only`.                                                                                                                                    | `{ "installed": [...], "present": [...], "notes": [...] }`, each key optional: `installed` and `present` each a list of `{ "key", "via" }`, `notes` a list of strings. See [The package scan of `mac detect`](#the-package-scan-of-mac-detect). |
| `migrate-<old tool>` | `replace tool <old tool> <this tool>` only.                                                                                                                                                                                                                                                                                     | Exit 0. It moves the repository from the old tool to this tool.                                                                                                                                                                                 |

- The engine runs each script as `bash
  <clone>/<side>/tools/<tool>/scripts/<name>`,
  in the root of the repository, or in `$HOME` on the Mac. The script gets the
  environment of `mise x` in its folder: the engine runs `mise x -- env -0`
  once for each folder of the scripts of one kind, and runs the bash of that
  `PATH`. Thus mise installs the missing tools, as for `mise x -- bash`, but
  resolves each folder once, not once for each script. When
  `mise x -- env -0` fails, each script of that folder runs as
  `mise x -- bash <script>`, so the error of mise goes into the messages.
  `mise x --` is the `exec` prefix of `[runner]` of the side. Without `exec`,
  each script runs as `bash <script>` with the environment of the engine.
  A detect script also runs in the root: one time for each tool, also for
  the projects. `detect` and `check` also run
  the workspace reader of a tool, a library of its `tasks/` folder, not a script
  of `scripts/`. See [The projects of `detect`](#the-projects-of-detect).
- Its stdin is one JSON object: `tool`, `values`, and on the repo side `repo`
  (`root`, `name` and `members`, each member with `name`, `folder` and `type`:
  `submodule`, `folder` or `sibling`),
  or on the Mac side `home`. The input of a `detect` script also has
  `folders`, the candidate folders of the repository (`.` first), and
  `declared`, the folders of the declared projects of the tool (`[]` when
  none). See [The projects of `detect`](#the-projects-of-detect).
- `values` of a `derive` script is the values of levels 1 and 2. `values` of a
  `check` and an `after` script is the merged values of the tool. `values` of a
  `detect` script is the `[tools.<tool>]` table of `tools.toml`. A
  `default-<feature>` and a `before` script get the input of an `after`
  script. `values` of an `inventory` script is the `[tools.<tool>]` table of
  `macos.toml`, else `{}`, and its input also has `install`: each `[install]`
  entry of all the Mac tools as `{ "key", "via" }`.
- The scripts of one kind run in parallel, at most `--jobs` at a time. The
  results come back in tool order, so the writes and the report stay in a fixed
  order.
- A script that fails, prints JSON that is not one object, or exits with a code
  that its kind does not allow stops the run with code 2. Its stderr lines go
  into the messages. A `default-<feature>` script is the exception: its
  failure, or output that is not its object, is one error line that names the
  script, with its stderr lines, and the sync goes on. After all steps, the
  sync exits 1.
- A script parses JSON with `jq` of `PATH`, else with `mise x jq@latest`.
- A script cannot read the output of a script of another tool.
- Evidence of a detect script is config files, never lock files, each path
  relative to the root. The script does the precise detection. Its
  `projects` are the folders that are projects of its tool, each a POSIX path
  relative to the root, `.` for the root. A script with no project concept
  omits `projects` or gives `[]`. `result` stays the decision for the tool
  itself. The engine stops with code 2 for the result `none` with a non-empty
  `projects`, for a `root_only` tool with a non-empty `projects`, and for a
  folder that is absolute, that has a `..` part, that is not clean, or that is
  not in `folders` of the run. The Mac side runs no detect script: `mac detect`
  runs the `inventory` scripts and scans the installed packages. See
  [`detect`](#detect).

Any other file in `scripts/` stops the sync. See [tools.md](tools.md).

The migration steps and the removal script of a tool are not in `scripts/`:
they are Python scripts in `migrations/` of the tool folder. See
[The migration scripts](#the-migration-scripts).

## The migration scripts

A migration moves the files of a consumer from an older form to the newest
form. Python scripts in the clone hold each migration: the engine runs them,
and the sync never copies them. The engine names no format number, no tool
and no old key: it reads the scripts of the clone (`internal/migrate`).

### The two levels

- A format step changes the structure of bootstrap: the values files, the
  layout, the generator or the contract of the engine. It is
  `repo/migrations/<N>.py` on the repo side and `macos/migrations/<N>.py` on
  the Mac side. Each side has its own format numbers. Step `<N>` brings the
  values from format `<N> - 1` to format `<N>`, and writes `format = <N>`
  last. The newest format of a side is its highest step: 4 on the repo side
  and 4 on the Mac side. The old values file `.config/bootstrap.toml` has the
  formats 1 (no key `format`) and 2; the repo steps 2 and 3 read it, and step
  3 splits it into `.config/bootstrap/`. `repo/migrations/packs-v2/repo.toml`
  and `macos/migrations/packs-v2/macos.toml` are the frozen packs that the
  steps 2 read. See [bootstrap-config.md](bootstrap-config.md#old-forms).
- A tool step changes one tool: a renamed or removed value key, a renamed or
  removed shipped file or task, or a moved file. It is
  `<side>/tools/<tool>/migrations/<N>.py`. The top-level `version` of the
  `tools.toml` of the tool is its version: no key is version 1, with no step.
  Each structural change raises the version by 1, and the step of the new
  version brings each older form of the tool to the newest form in one run.
  Thus a tool has one step, for its version; the catalog check refuses a tool
  whose highest `migrations/<N>.py` is not its `version`.
- A removal script `<side>/tools/<tool>/migrations/remove.py` is optional. It
  runs when `remove tool`, `replace tool` or their `mac` commands drop the
  tool, also for each dependency with no table that the removal drops, in name
  order, before the sync deletes the files of the tool. It does not run for a
  tool whose table stays, or that a later item of the change list needs or names
  again. The `claude` tool ships one,
  `repo/tools/claude/migrations/remove.py`: it deletes the LSP plugin that
  `setup:ai` wrote, because the manifest has no row for that file.

A file `_<name>.py` of a `migrations/` folder is a helper library of the
steps of that folder. The engine skips it, and skips `__pycache__/` and each
name that starts with a dot.

### The order and the records

`migrate` (and `mac migrate`) runs the format steps first: from the format of
the values file + 1 to the newest. A file at format `<N>` above 1 also runs
step `<N>` again, then each step above it: a clean file finishes step `<N>`
unchanged, and a file with a leftover of an older form migrates. Then, from
the values in their newest form, it runs the tool steps of each selected tool,
in the order of the tool names, each from its recorded version + 1 to its
version.

The manifest of the side (`repo-generated.tsv`, `macos-generated.tsv`) holds
one version row for each selected tool:
`#version<TAB><tool><TAB><N>`. The reader of an older engine skips a line that
starts with `#`, so it ignores the row. A tool with no row and no file row is
new: the engine records its current version and runs no step of it, because
its files come new from the sync. This is so for `add tool`, `add pack`,
`replace tool`, a selection in the TUI, a new required member of `base`, a new
`depends`, a `[tools.<tool>]` added by hand, a new adoption and a new
`macos.toml`. A tool with file rows and no version row is at version 1. The
rows of a step change only when that step finished with exit 0 and the user
consented, in a round that exits 0. `migrate` writes them with the sync that
follows; `mac migrate` writes them at its end. A round that stops with exit 6
writes no row. Each sync keeps
the version rows of the selected tools, and a removed tool loses its row.
The dry run of the sync in a plan reads the planned manifest, with the new
rows of the steps that the plan ran: on the repo side from the temp values
folder, and on the Mac a temp copy in place of the manifest of the cache.
Thus the dry run does not stop on a step that the plan ran.

### The protocol

The engine runs each step through its shebang (`uv run --script`), after the
`exec` prefix of `[runner]` of the side, with no stdin. The working folder is
the root: the root of the repository (its scratch copy) on the repo side, and
`HOME` on the Mac side. The environment has:

| Variable                    | Value                                                                                                                                                                                     |
| --------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `BOOTSTRAP_BIN`             | The engine, for `bootstrap toml`.                                                                                                                                                         |
| `BOOTSTRAP_CLONE`           | The clone of bootstrap.                                                                                                                                                                   |
| `BOOTSTRAP_VALUES`          | The values folder. On the Mac side it can be a link, and can be outside `HOME`.                                                                                                           |
| `BOOTSTRAP_SIDE`            | `repo` or `macos`.                                                                                                                                                                        |
| `BOOTSTRAP_MANIFEST`        | The manifest of the side.                                                                                                                                                                 |
| `BOOTSTRAP_SELECTION`       | A JSON file with the selected tools and their install keys: `{"tools": [{"name", "install": [...], "install_env": {"<env>": [...]}}]}`, sorted by name.                                   |
| `BOOTSTRAP_KEEP`            | A JSON list of the item ids that the user keeps in the TUI and that are not in `keep` of `[migrations]` yet. It is not set for an empty list, and the engine drops a value of the caller. |
| `GIT_OPTIONAL_LOCKS`        | `0`. On the repo side, `GIT_DIR` and `GIT_WORK_TREE` also name the git folder of the repository and the scratch copy.                                                                     |
| `MISE_TRUSTED_CONFIG_PATHS` | Repo side only: the value of the run, then the scratch copy, so that mise trusts the config of the scratch copy, also in paranoid mode. No other path gets the trust.                     |

`BOOTSTRAP_SELECTION` is set only for a format step whose input is at format 3
or newer on the repo side (2 or newer on the Mac side), and for each tool
step. The engine reads it from the `[tools.*]` tables, the packs and the
members alone, with the keys of each selected tool from the catalog of the
clone, rendered as a sync renders them.

- Exit 0: the step is done, and it prints nothing on stdout.
- Exit 6: the step needs a decision. Each line of stdout is one item, a JSON
  object `{"id", "file", "key", "question", "instruction"}`: `key` and
  `instruction` are optional, and `file` is a path of the input of the step.
  The engine runs no later step, and discards the changes of that step, so
  each item names a file that exists in the real tree.
- Each other exit, a line that is not an item, and a line with exit 0 are a
  failure with code 2: the stderr lines of the step go into the messages, and
  the real files do not change.

A step stops with exit 6 only for a point that a script cannot decide. The
engine renders the prompt of the side, `repo/migrations/prompt.md.tmpl` or
`macos/migrations/prompt.md.tmpl`, with the template engine of the catalog (see
[Templates](#templates)): `.items` (each item with its `step`, the script
relative to the clone), `.clone`, `.command` (`bootstrap migrate`, or the
command of the run) and `.root`. It prints the prompt in one block and exits 6
(see [The exit codes](#the-exit-codes)); with `--json` the prompt and the items
are in `data` (see [The JSON contract](#the-json-contract)). The user pastes the
prompt into an AI app. The AI asks the user each question, writes each answer
with `bootstrap toml`, does each instruction, and runs the command again. When
the user keeps a file as it is, the AI adds the item id to the list `keep` of
the table `[migrations]` of `repo.toml` (on the Mac, of `macos.toml`): an id in
that list never asks again. In the TUI, `k` keeps an item: the steps and the
removal scripts of the next plan get its id in `BOOTSTRAP_KEEP`, and Apply
writes it to the same list. A script gives no item for an id of the list or of
the variable.

### The protection of the real files

- Repo side: the engine copies the tracked and the untracked, not ignored
  files of the repository (`git ls-files --cached --others
  --exclude-standard`), with their modes and links, into a scratch folder, and
  runs each step there. A `# PATHS <path>…` header line of a step also copies
  each ignored path that it names. The difference of the scratch copy is the
  change list of the steps: the engine shows it, also in a dry run, and writes
  it into the real repository only after the consent. A failure of any step
  leaves the real repository unchanged.
- Mac side: the steps run in place. A step declares each path that it changes
  outside the values folder on a `# PATHS` header line, relative to `HOME`,
  with no `..` part. Before a step, the engine saves the values folder and
  each declared path, and after the run it puts them back: the plan of
  `mac migrate` writes nothing, and `Apply` writes the change list after the
  consent. The put back swaps each saved path in with a rename. When a put
  back fails, the engine keeps the save and names its folder in the error.
  During the run, the engine traps `SIGINT`, `SIGTERM` and `SIGHUP`. Each step
  runs in its own process group, and a signal goes on to that group. A step
  that has not ended 5 s after the first signal, or after a second signal, is
  killed with its group. The put back runs only after each process of the
  group is gone, so no child of a step writes to `HOME` during the put back.

An error after the steps names the real path of a file, never the path of the
scratch copy.

### The library

Each step changes a file only through the guarded library
`repo/migrations/_migrate.py`, which the Mac steps and the tool steps also
import:

```python
sys.dont_write_bytecode = True
sys.path.insert(0, os.path.join(os.environ["BOOTSTRAP_CLONE"], "repo", "migrations"))
import _migrate  # noqa: E402
```

| Function                                               | Job                                                                                                                                                         |
| ------------------------------------------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `root()`, `path(rel)`, `values(rel)`                   | The root, and the checked absolute path of a path relative to the root or to the values folder.                                                             |
| `read_toml(rel)`                                       | Reads a TOML file with `tomllib`, or `None`.                                                                                                                |
| `toml_set`, `toml_delete`, `toml_table`                | Write a TOML file through `bootstrap toml`. See [The layout of a values file](#the-layout-of-a-values-file).                                                |
| `write_text`, `replace_text`, `move`                   | Write, edit or move a file.                                                                                                                                 |
| `delete(rel, item_id, question)`                       | Deletes a file or a folder whose files are synced files (the `Synced from bootstrap` header in the first 5 lines, or a manifest row), else prints the item. |
| `delete_known(rel, hashes, item_id, question)`         | Deletes a file whose sha256 is in `hashes`, else prints the item.                                                                                           |
| `retire(rel)`                                          | Deletes an old values file (`.config/bootstrap.toml`, `.config/bootstrap.overrides.toml` or `.config/repo-generated.tsv`) after a step wrote its content.   |
| `selection()`                                          | Reads `BOOTSTRAP_SELECTION`.                                                                                                                                |
| `git(*args)`                                           | Runs a git read command: `ls-files`, `rev-parse`, `config --get`, `branch --list`, `show-ref`, `status --porcelain` or `log`.                               |
| `item(id, file, question, key=None, instruction=None)` | Prints one item, except for an id in `[migrations] keep` or in `BOOTSTRAP_KEEP`. A `BOOTSTRAP_KEEP` that is not a JSON list of strings is refused.          |
| `set_format(rel, n)`                                   | Writes `format = <n>`: the last write of a format step.                                                                                                     |
| `finish()`                                             | The last call of each step: exits 6 after an item, else 0.                                                                                                  |

The library refuses (with the exception `Refused`) an absolute path outside
the values folder, a `..` part, a link below the root (the values folder
itself can be a link), a `.git` part in any case, an ignored path of the
repository that no `# PATHS` line names, and on the Mac a path outside the
values folder and the `# PATHS` lines.

### The safety tests

The tests of `e2e/migrations` and of `internal/migrate` hold each script to
these rules:

- S1: each step writes, moves and deletes only through `_migrate.py`, and a
  delete needs the header or a manifest row, else it is an item.
- S2: `TestStatic` reads each step and each helper of a tool with the Python
  `ast` module, and refuses a write, a move, a delete or a mode change outside
  the library, an import of a network module, a subprocess call and `eval`.
  Each step starts with the shebang and the header, has mode 755, and calls
  `finish()`.
- S3: `TestCoverage` refuses a step with no fixtures: each step has a case
  `old-*`, a case `new-*` (exit 0, no item, no change) and a case for each
  item id that its source can print.
- S4 and S5: `TestCases` runs each case two times. The first run must give
  the tree `after/` byte for byte (each written and deleted file, each mode),
  the item lines of `items.jsonl` and the exit code of `code`. The second run
  must change nothing and give the same items and code.
- S6: `test:60-python` runs the package on Python 3.11 and on the newest
  Python minor, except the minor of the pin, which `test:50-local` runs.
- S8: the tests of `internal/migrate` and `internal/core`: a failure in any
  step leaves the real tree byte-identical, a dry run writes nothing, no write
  comes before the consent, the records of a step change only after exit 0
  and the consent, and exit 6 stops before the next step and discards the
  changes of that step. On the Mac side, a signal and a failed put back.

The fixtures are below `e2e/migrations/testdata/`: `repo-<N>/<case>/`,
`mac-<N>/<case>/`, `tools/<side>/<tool>/<N>/<case>/`,
`tools/<side>/<tool>/remove/<case>/` and `library/<case>/`. A case holds `code`,
`items.jsonl`, `before/`, `after/`, and optional files such as `selection.json`,
`manifest.tsv`, `branches`, `git` and `keep` (the value of `BOOTSTRAP_KEEP`).
See the package comment of `e2e/migrations/main_test.go`.

### Add a step

- A format step: add `<side>/migrations/<N + 1>.py`, which ends with
  `set_format` and `finish()`, and raise the format of the side in the engine
  (`schema.Format` or `macos.Format`; `TestFormats` holds them to the highest
  step). Update the examples and the fixtures to the new format.
- A tool step: raise the top-level `version` of the `tools.toml` of the tool
  to `<N>`, and write `migrations/<N>.py`, which brings each older form of
  the tool to the newest form. A tool with an older step deletes it: the new
  step does its work too.
- Each new step gets its fixture set: an old-form case, an already-new case,
  and a case for each item id that it can print. Run `mise run test`.

## Templates

- The entry of a file makes it a template: `mode = "template"`, a seed with
  `render = true`, or `mode = "merge"` (the merge spec). See
  [tools.md](tools.md#the-files-table). Any other file is copied byte for byte.
  The `.tmpl` suffix of a source is a name convention only.
- The output file takes the mode of its source, or `perm` of its entry. Make a
  template that renders a task or a script executable (`755`).
- The delimiters are `<% %>`. Do not use `{{ }}` or `[[ ]]` for template logic.
  mise uses `{{ }}` and bash uses `[[ ]]`, and both must reach the output
  unchanged.
- `.config` is the values of the tool of the template. `.all` is the values of
  each selected tool, by tool name. A tool without values has an empty table.
  See [The values of a tool](#the-values-of-a-tool).
- A top-level key `all` or `config` of the repo values does not reach a
  template.

The other values of the context are different on each side. See
[repo.md](repo.md#the-template-context) and
[mac.md](mac.md#the-template-context).

## The write of one target

| Side    | Order                                                                              |
| ------- | ---------------------------------------------------------------------------------- |
| `repo`  | Render or copy, parse check, merge, formatter, compare, write.                     |
| `macos` | Render or copy, parse check, merge, compare, write. The Mac side has no formatter. |

- A destination is replaced only after a complete render or copy. The temp file
  is next to the destination, so the final `mv` is atomic. A dry run puts the
  temp file in `${TMPDIR:-/tmp}`.
- A failure leaves the existing file as it was, and the other files continue.
- A file takes the mode of its source, or `perm` of its entry, also when it
  exists already. An existing shared file keeps its own mode, and a new one
  takes the mode of its source. When only the mode differs, the sync runs
  `chmod`.
- `dir_perm` of an entry sets the mode of the folder of the target, once in
  each run, on a new folder and on an existing folder. A dry run reports the
  change only for an existing folder with another mode. A failed `chmod` fails
  that target and each later target in the folder.
- An entry whose `when` value is false is not shipped. See
  [tools.md](tools.md#the-files-table).
- A dry run lists the target as `would change`, `would add` or `would seed`,
  with a unified diff when the file exists. A change of the mode alone lists as
  `would change`, with no diff. See [The output of a run](#the-output-of-a-run).
- A file with the bootstrap header at a path where a target needs a folder is
  removed. A file without the header, or a seed or a shared file of a tool of
  the run on the repo side, fails that target.
- On each side, the generated mise files are written first: a later file can
  need the tools of the new mise config.

### Owned files, shared files and seeds

The modes of a file are in [tools.md](tools.md#the-files-table).

- An owned file (`copy` or `template`) is written on each run, when its content
  differs. It has a manifest row, and the stale rule removes it when its tool
  goes.
- A shared file (`merge`) is merged item by item on each run. A change of the
  user stays. See [Shared files](#shared-files).
- A seed is written only when the target is missing. After that, it belongs to
  the user. An existing seed gets no parse check, because the sync does not
  write it. A seed has no manifest row and is never in the stale rule. When its
  tool goes, the seed stays, and `remove` and `replace` list it.

### The parse check

Each JSON, YAML or TOML target must parse, after its render or copy and before
its merge and the formatter. The engine reads JSON as jq does, and YAML and
TOML with the yq code in its own process. The `format` key of its `[files]`
table selects the format, else the extension of the target.

- A `.json` target without a `format` key, with a line that starts with `//`
  after spaces, is JSONC. The sync does not examine it. This rule does not
  apply to a shared file.
- An empty JSON target does not parse.
- A target that does not parse keeps its existing file, the other files
  continue, and the run does not set `bootstrap_commit`.
- A dry run examines each target too.

### The formatter

A repo tool can have a `[formatter]` table: the command and the config file
names of a formatter. See [tools.md](tools.md#the-formatter-table). The `dprint`
tool has one. At most one selected tool can have a `[formatter]`; two such
tools stop the sync with code 2.

The sync copies each rendered template, each generated mise file and each
shared file to a stage folder, at its path in the repository, with a copy of
each config file of the formatter that the repository has. Then it formats the
stage in one call: `mise x -- bash -c "cd <stage> && <command>"`, with the
paths of the files on stdin, one for each line. A plain file needs no step,
because its source in bootstrap is already formatted.

`mise x --` is the `exec` prefix of `[runner]`. Without `exec`, the engine
finds the command of the formatter on `PATH` and runs it with no prefix.
Without the command of the formatter (`mise x -- which`), or if the formatter
fails for a file, the raw render of that file stays. Without this step, the
format hook changes the render, and the next sync writes it back.

## Shared files

A shared file is a target that bootstrap and the user both change, for example
`.config/pre-commit-config.yaml`, `dprint.jsonc`, `.gitignore` or
`.vscode/extensions.json`, and app settings on the Mac. Its entry has
`mode = "merge"`, and its source is a merge spec `files/<name>.merge.toml`.
The code is in `internal/format`.

On each run, the sync does these steps:

1. It renders the spec with the values. A spec is always a template. The
   result is a list of `[[item]]` tables. After them, it adds the items that the
   selected tools contribute to the target in
   `[[contributes_items.<owner>."<target>".item]]`, in the order of the tool
   names, each in the item format of the spec, without an item whose identity
   is already there. See
   [tools.md](tools.md#the-defaults-questions-and-contributes-tables).
2. It reads the live file. An absent file starts as an empty document.
3. For each item, it finds the item in the live file. A found item is kept or
   written again, as its kind says. An item that is not found is added, unless
   an override says `"$skip" = true`. An item with `"$mode" = "remove"` is
   removed if found. The override table applies to the contributed items too.
   An override of an item that any tool of the clone contributes to the target
   is known, also when that tool is not selected.
4. It removes each item that the manifest records as added by bootstrap, and
   that no rendered spec and no contributed item has now (a tool went, or
   bootstrap dropped the item).
   The identity of the item finds it, not its value.
5. It formats, compares and writes the file with the comments of the live
   file. It records the added items in the manifest.

### The spec

The top-level keys of a spec are `format`, `comment` and `[[item]]`. Any other
key stops that target.

- `format` is `text`, `json`, `jsonc`, `yaml` or `toml`. The default is the
  `format` of the entry, else the extension of the target.
- `comment` is the comment marker of a text file, for example `#`. The marker
  `<!--` writes each comment line as `<!-- <text> -->`, for a Markdown file.

| Key of an item       | Meaning                                                                                                                                                                         |
| -------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `kind`               | `key`, `keys`, `item`, `block` or `section`. A text file has only `item` and `section`.                                                                                         |
| `path`               | The place in the file: a list of keys. An item of a text file has no path.                                                                                                      |
| `value`              | The bootstrap value.                                                                                                                                                            |
| `match`              | A regex for an item of a list of scalars or for a line. A non-empty list of keys for a block in a `table[]`; a key path through a list (`hooks.id`) compares the set of values. |
| `id`                 | The name of a block for an override. The live file does not have it. A block with `match` needs an `id`.                                                                        |
| `ignore`             | The keys of a found block that the engine never writes, for example `rev`.                                                                                                      |
| `type`               | Optional. Necessary for an empty list. One of `string`, `boolean`, `integer`, `float`, `<scalar>[]`, `table`, `table[]`.                                                        |
| `"$mode"`, `"$skip"` | `"$mode" = "remove"` removes the item. `"$skip" = true` does not add it.                                                                                                        |

| Kind      | What it is                                                                                                   | Found                                                                                |
| --------- | ------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------ |
| `key`     | One leaf key. A list value is one value.                                                                     | The live value stays. A live value of another type is written again, with a warning. |
| `keys`    | A table of leaf keys: one `key` item for each leaf. The user can add keys to the table.                      | As `key`, for each leaf.                                                             |
| `item`    | One item of a list of scalars, or one line of a text file. Found by an equal `value`, or by a `match` regex. | The live item stays. A new item or line goes at the end, in spec order.              |
| `block`   | A value that bootstrap owns: a table, a list, or one table of a `table[]`, found by its `match` keys.        | Written again from the spec, except the `ignore` keys.                               |
| `section` | The part of a text file that bootstrap owns: a string of lines between two marker lines at the top.          | Written again from the spec. Each line outside the markers stays.                    |

A text file has at most one `section`, and its spec needs the `comment` key.
The marker lines are comments that start with `bootstrap:start` and
`bootstrap:end`. The section has an empty line after the start line and before
the end line, as a Markdown formatter writes them, so a formatter does not
change it. A new section goes at the top of the file, after the shared
header, with an empty line before the lines of the user. A change of the user
between the markers is lost at the next sync; the user adds own text after
`bootstrap:end`. A start line without an end line gets a warning, and the
section replaces that start line. A section has no override: `"$mode" =
"remove"` in the spec removes it, with the empty line after it.

A spec renders its items from the values, for example from the contributions of
the other tools: `[[contributes.pre-commit.repos]]` gives one block for each
hook repository, and `[contributes.vscode] extensions` gives one item for each
extension. The template function `data.ToTOMLInline` writes a value as inline
TOML.

### Overrides of a shared file

The user adds own items directly in the file: own lines, own excludes, own hook
blocks, own extensions. bootstrap never touches them. An override is only for a
bootstrap item, in the values of its tool:

```toml
[tools.dprint.files."dprint.jsonc".markdown]
emphasisKind = { "$skip" = true } # bootstrap does not add it
strongKind = "underscore" # own value

[tools.git.files.".gitignore"]
"*.log" = { "$mode" = "remove" }

[tools.pre-commit.files.".config/pre-commit-config.yaml".repos]
"conventional-commits" = { "$mode" = "remove" }
```

- The path of an override is the `path` of the item, then the value of an
  `item`, or the `id` of a `block`.
- An override has an own value, or `"$skip" = true`, or `"$mode" = "remove"`.
  Any other `$` key stops that target.
- An override with no bootstrap item at its path stops that target: remove it.

### The output of a shared file

- A JSON file is written in the form of jq: a 2-space indent, the key order of
  the live file, new keys at the end of their table, and one trailing newline.
- A JSONC file keeps its comments and its trailing commas.
- A YAML or TOML file is written with the yq code, so the comments of the live
  file stay. In TOML, a comment on a table-header line can be lost. yq reads a
  `*` or a `?` in a key of the path of an item as a pattern, and it can lose
  some keys of a TOML file, for example `<<` or `[]`. Thus the engine compares
  all the values after the merge. When a value outside the items changed, the
  live file keeps its content and that target fails.
- A text file keeps each live line. New lines go at the end. The section goes
  at the top.
- A file in a format with comments gets the shared header. See
  [The header](#the-header).

A live file that does not parse, or whose top level is not a table, keeps its
content and fails that target. A shared file has no manifest row of its own,
so the stale rule leaves it. When its tool leaves the selection, the file
stays, and the sync removes the items that bootstrap added.

| Rule     | `repo`                                                                                                            | `macos`                                       |
| -------- | ----------------------------------------------------------------------------------------------------------------- | --------------------------------------------- |
| Path     | The path in the repository. A target that is a symlink, or is below a symlinked folder, stays as it is and fails. | The real path. See [mac.md](mac.md#symlinks). |
| Format   | The formatter formats the result before the compare.                                                              | No formatter.                                 |
| Requires | `requires` and `requires_found`.                                                                                  | `requires` only.                              |

## The header

The header of an owned file is two comment lines:

```text
# Synced from bootstrap: <source>. Do not edit this file.
# The next sync writes it again, and each change in this file is lost.
```

The header of a shared file is three comment lines:

```text
# Shared with bootstrap: <spec>.
# A change in this file stays. A removed bootstrap item comes back at the next
# sync, unless <values file> has an override for it.
```

`<values file>` is `.config/bootstrap/tools.toml` on the repo side and
`macos.toml` on the Mac. A header whose third line names another values file,
for example the old `.config/bootstrap.toml`, is the same header: the sync
replaces it with the new line.

A file counts as a synced file (it "has the bootstrap header") when one of its
first 3 lines is a comment line that starts with a header text. The comment
line has an optional indent, then `#`, `//` or `<!--`. A text directly after a
`<!--` line that has nothing else also counts. A text in the middle of a
comment does not count.

| Header text               | Use                          |
| ------------------------- | ---------------------------- |
| `Synced from bootstrap: ` | The header of each side now. |

Which file gets the header, and where, is in
[tools.md](tools.md#the-header-of-a-source-file).

## The manifest and the stale rule

A manifest lists the owned files of the last clean run and the items that
bootstrap added to each shared file. Its first line is
`# Written by bootstrap. Do not edit this file.`. Each other line is one row,
sorted, with the path relative to the target root:

- `<tool><TAB><path>` for an owned file.
- `<tool><TAB><path><TAB><item>` for an item that bootstrap added to a shared
  file. `<item>` is the identity of the item as JSON on one line.

On the Mac side, a `[files]` entry with `root = "config-repo"` has its target in
the config repo. Its row has the path `@config-repo/<target>`, relative to the
clone. The engine reads an old Mac row `@backup/<target>` as that path, and the
next sync writes the new form.

A seed gets no row. A reader skips each `#` line. The sync writes the file
only when its content changes, with an atomic `mv` and the mode `644`. A write
counts as `changed` or `new`. On the repo side, a dry run lists the manifest as
`would change` or `would add` when the content differs. The dry run of the Mac
side writes no manifest and prints nothing for it. The item rows of a shared
file that a run did not merge stay, so a later run can still remove those
items.

| Side    | Manifest                               | Target root    | Details                         |
| ------- | -------------------------------------- | -------------- | ------------------------------- |
| `repo`  | `.config/bootstrap/repo-generated.tsv` | The repository | [repo.md](repo.md#the-manifest) |
| `macos` | `<cache>/macos-generated.tsv`          | `$HOME`        | [mac.md](mac.md#the-manifest)   |

The sync does not trust a manifest. A row with no TAB, an empty tool or path, an
absolute path, or an empty, `.`, `..` or `.git` segment (in any case) is skipped
with a log line. A Mac row accepts `@config-repo`, or its old name `@backup`, as
its first segment only, and this segment alone is a bad row. A repo row whose
first segment is one of the two is skipped in the same way.

**The stale rule** examines each owned-file row of the old manifest whose path
this run did not handle.

- A file that is not there, or that has no bootstrap header, stays with no log
  line.
- A listed path that is the same file as a handled path stays, which covers a
  case variant.
- Else the sync removes the file, then its empty parent folders, up to the
  target root and never past a symlinked folder. A dry run lists the file as
  `would remove`.
- A failed removal is a failure, and the other rows still run.
- The first sync has no manifest, so the stale rule removes nothing.
- On the Mac side, a `@config-repo/<target>` row uses the config repo as its
  target root. Without `config_repo` in `macos.toml`, the run keeps each old
  `@config-repo/` row in the new manifest and removes none of their files, so a
  later run with `config_repo` can still remove them. When `config_repo` moves
  from one clone to another, a row resolves to the new clone, and a file in the
  old clone stays.

| Rule               | `repo` link mode                                                                                                    | `macos` link mode                 |
| ------------------ | ------------------------------------------------------------------------------------------------------------------- | --------------------------------- |
| A link             | A listed path that is a symlink, or is below a symlinked folder, stays. With verbose, it logs `kept <path> (link)`. | The sync removes the real file.   |
| Another repository | A file below a folder with its own `.git` stays. With verbose, it logs `kept <path> (another repository)`.          | Not examined.                     |
| Manifest file      | A manifest that is a symlink, is below a symlinked folder or is not a regular file is not read.                     | The sync reads the file as it is. |

## The values of a tool

`internal/values` merges the values of each selected tool in this order. A
later level wins:

1. `[defaults]` of the tool.
2. `[contributes.<tool>]` of each selected tool, in tool-name order.
3. The derived values: the output of the `derive` script of the tool. The
   script gets levels 1 and 2 on stdin. See
   [The scripts of a tool](#the-scripts-of-a-tool).
4. `[tools.<tool>]` of the values, without `env` and `projects`, then the
   overrides: `[overrides.tools.<tool>]` of `tools.toml` on the repo side,
   `[tools.<tool>]` of `macos.overrides.toml` on the Mac.

A contribution merges over `[defaults]`: tables merge key by key, a list appends
its new items, and any other value replaces the default. Two contributions that
set one key to different values stop the sync, unless both values are tables or
both are lists. A value in `[tools.<name>]` does not clear this conflict,
because the sync merges the contributions first. Remove one of the two.

The derived values merge over levels 1 and 2: tables merge key by key, and any
other value replaces. The `mise` and `mise_env` tables of the derived values do
not stay in the values: the mise generator gets them. See [mise.md](mise.md).

A contribution to a tool of the side that is not selected is ignored. A
contribution of a selected tool to a tool that is not in the clone stops the
sync with code 3.

A value of `[tools.<name>]` of the values depends on the tool:

- A base or dependency tool is a required member of the pack `base`, or a
  tool in the depends closure of a selected tool, a tool that a mise `depends`
  adds included. For such a tool, a list
  appends its new items, tables merge key by key, and a value whose type
  differs from the merged value stops the sync.
- For any other tool, a list appends its new items, tables merge key by key,
  and any other value replaces the merged one.

So a list of the values never removes an item of `[defaults]` or of a
contribution. To replace a list, give it in the overrides.

On the repo side, the overrides are the `[overrides.tools.<name>]` tables of
`tools.toml`. On the Mac, they are the `[tools.<name>]` tables of
`macos.overrides.toml` next to `macos.toml`. Their values win over all. An
answer in them counts as the answer of a question. A key of `repo.toml` has no
override. A leftover `.config/bootstrap.overrides.toml` next to the values
folder is not read.

A string of a `[contributes.<tool>]` table can be a template (see
[tools.md](tools.md#the-defaults-questions-and-contributes-tables)). Then the
merge has two passes. Pass 1 merges the contributions as they are and runs the
derive scripts. It reports no conflict of two contributions and no choice or
pick problem. Each template of a contribution then renders with the values of
its own tool after pass 1. Pass 2 merges the rendered contributions, reuses
the output of the derive scripts of pass 1, and reports each problem. Without a
template, the merge has one pass.

After the merge, each key of a list entry of `[choices]` of a tool with a
merged value must have one of its choices, and each item of a list value must be
one, else the sync stops with code 2. The rules are in
[tools.md](tools.md#the-defaults-questions-and-contributes-tables).
Each `{ from }` entry gets the pick rule of
[tools.md](tools.md#the-from-choices): a missing or a wrong pick stops the
sync with code 2. The hidden flag `--no-pick-check` of the
front-end, and `config get` and `config show`, apply the rule but report no
missing or wrong pick (see [The picks](#the-picks)). A value that is not a
table at a parent segment of a choice key stops the sync also with that flag.
The Mac sync runs the `default-<feature>` script of each pick.

The merge runs before the mise config and the file loop, so a failure stops the
sync before it writes a file of a tool, and `bootstrap_commit` stays. A dry run
merges too. Across tools, each message logs and the highest code returns.

When a contributor leaves the selection, its values are gone at the next render.
A seed gets its contributions only when it is first written. A shared file gets
them on each run.

The shape of these tables is in
[tools.md](tools.md#the-defaults-questions-and-contributes-tables).

## `bootstrap_commit`

After a sync without a failure, the front-end sets the top-level
`bootstrap_commit` of its values (`repo.toml` on the repo side, `macos.toml` on
the Mac) to the full commit of its clone. An agent
compares it with `main` to find what changed since the last sync.

- A sync that changed no file keeps a `bootstrap_commit` that has a value, so
  it adds no commit to the consumer. A changed, new, seeded or removed target
  (the manifest too), an added `[tools.<name>]` table or a changed `[home]`
  is a change. A dry run uses the same rule. An empty or missing key always
  gets the commit.
- A line that has the key before the first table is replaced. A line with the
  same value causes no write.
- Else the key goes after the header comments, when a blank line ends them, or
  else on the first line. A comment just above a key belongs to that key.
- A `format` key at that place, with a blank line and more keys after it, is
  a block of its own and stays first. The key goes after that blank line, in
  the block of the other keys, so the dprint `sortKeys` of a consumer keeps
  each line.
- Each other line stays. `sync` writes only this key and the tables of the
  required members of `base` to the values. See
  [The tables of the required members](#the-tables-of-the-required-members).
- Through a symlink, the sync writes the real file, so the link stays.
- A real run prints the info line `· bootstrap_commit changed to <short
  commit>`,
  and a dry run prints `· bootstrap_commit would change to <short commit>`. With
  verbose,
  the lines are `set bootstrap_commit <commit> in <path>` and
  `would set bootstrap_commit <commit> in <path>`.
- A missing `macos.toml` is created. See [mac.md](mac.md#macostoml). On the repo
  side, a missing values folder stops the sync before this step.

### The tables of the required members

`sync`, on both sides, writes an empty `[tools.<name>]` table into the values
(`tools.toml` on the repo side) for each required member of `base` that has no
table, so that the user
can add values to it. This also applies when the user deleted the table by
hand. It skips a member whose `hosts` do not name the host, a member with
`selectable = false`, and in a submodule member a member with `root_only`. A
dependency without a table gets no table: the sync installs it through
`depends`.

- The write keeps each other line of the file (see
  [The layout of a values file](#the-layout-of-a-values-file)), and it comes
  before the files of the tools.
- Each table prints the info line `[tools.<name>] added to <values file>`.
- `sync --dry-run` and `check` write nothing. They print
  `[tools.<name>] would be added to <values file>` for each table. The line
  does not change the exit code.

## The output of a run

The code of the output is in `internal/report`, so both front-ends print the
same lines. `internal/cli` prints its own lines, for example the change list,
the prompts and the status lines, with the same glyphs and the same style rule.
With `--json`, stdout holds the envelope only, and each line of this section
goes to stderr. See [The JSON contract](#the-json-contract).

**The characters.** A name or a value of a file can hold a character that
controls the terminal, for example an escape character, a C1 character or a
bidirectional character. Each line of `internal/report` shows such a character
as an escape. The output of `config get`, `config show` and `describe`, and the
envelope of `--json`, also have an escape in its place. In JSON, YAML and TOML
it is an escape of that format, so the value stays the same.

**The glyphs.** One set of glyphs is for all commands. Each glyph is one column
wide, so the columns stay aligned.

| Glyph     | Meaning                                 | Color                    | Style off            |
| --------- | --------------------------------------- | ------------------------ | -------------------- |
| `✔`       | A success, a match, a valid item        | Green                    | `[OK]`               |
| `✗`       | An error                                | Red                      | `[ERROR]`            |
| `!`       | A warning                               | Yellow                   | `[WARN]`             |
| `·`       | An info line                            | Dim                      | `[INFO]`             |
| `↻`       | The clone and its commit                | Dim                      | `[INFO]`             |
| `▸`       | A step that runs a command              | Bold                     | `[INFO]`             |
| `→`       | The fix of an error                     | Dim                      | `  -> <fix>`         |
| `○`       | A tool selected directly, nothing found | Yellow                   | `[WARN]`             |
| `●`       | A required tool in `list`               | None                     | `*`                  |
| `↑`       | A later copy of a subtree in a tree     | None                     | `^`                  |
| `✎ ✚ ❋ ✖` | A changed, new, seeded, removed file    | Yellow, green, blue, red | The word of the kind |

An error line is `✗ <problem>`. When the error has a fix, a second line
`  → <fix>` follows, with an upper case first letter. The fix is a command to
run, for example `  → Run bootstrap add tool github`, or a short instruction. An
error that has no fix is one line.

**The first line.** A command that uses the clone prints one line after the
clone update, except `tui` and `mac tui`: `↻ bootstrap <short commit> · <cache
path>`, with `$HOME` shown as
`~`. With `--clone` or `BOOTSTRAP_CLONE`, the path is the clone that the command
uses. `sync`, `mac sync` and `mac check` print `↻ bootstrap <short commit> ·
<n> tools · env <environments>` in place of that line, and the Mac side has no
env part. A command prints one clone line only: after the change list of
`migrate`, `add`, `remove`, `replace` and `detect --add`, the sync does not
print
its own. The other lines of the clone are info lines: `· Cloning into <path>`,
`· Waiting for another sync (pid <pid>) ...` and `· Removed an old clone at
<path>`.

**The outcome of a target.** The outcome of a target (a kind, a path, and an
optional text and log line) replaces each per-file log line. It increments the
count of the kind and prints the correct line.

| Kind        | Lines of the log                                      | List                | Dry-run word   | Count in the last line |
| ----------- | ----------------------------------------------------- | ------------------- | -------------- | ---------------------- |
| `changed`   | `updated`, `chmod`, `wrote` of a manifest that exists | `✎ changed`, yellow | `would change` | In the headline        |
| `new`       | `updated`, `wrote` of a target that does not exist    | `✚ new`, green      | `would add`    | `new`                  |
| `seeded`    | `updated` of a seed                                   | `❋ seeded`, blue    | `would seed`   | `seeded`               |
| `removed`   | `removed`                                             | `✖ removed`, red    | `would remove` | `removed`              |
| `failed`    | Each failure message of a target                      | `✗ failed`, red     | `failed`       | `failed`               |
| `unchanged` | `unchanged`                                           | None                | None           | `unchanged`            |
| `kept`      | `kept seed`                                           | None                | None           | `kept seeds`           |
| `skipped`   | `skip seed`, `skip merge`, `skip file`, `skip env`    | None                | None           | `skipped`              |
| `script`    | An error of a `default-<feature>` script (Mac)        | None                | None           | None                   |

The list lines start at the start of the line, with no indent and no blank line
before the list: `✎ changed  <path>`, `✚ new      <path>`.

- **A failed target:** It counts once, and it has one list line, from its first
  failure message: `✗ failed   <path>: <text>`. `<path>` is the target, and the
  text does not repeat it. A target that fails with no message gets the text
  `cannot write the target`. A later line for the same target, for example
  `kept existing`, prints only with verbose.
- **No count:** A failure of the mise config of a tool or of the manifest file
  has no count, and its message stays. The info line `FAILED: <list>` stays
  before the last line. It names the source file of each failure, not the
  target, so it does not repeat the list lines of the failed targets.
- `bootstrap_commit` prints the info line `· bootstrap_commit would change to
  <short commit>` (`changed to` for a real run) before the last line.

**The last line.** The summary of a run prints it once, as the last output of
the run: after the stale rule, the manifest write and `bootstrap_commit`. A run
prints it after the file loop, also on a failure. A run that stops before the
file loop has no last line. There is no table. `n` is the sum of the counts
`changed`, `new`, `seeded` and `removed`.

| Run              | Headline                                                                  |
| ---------------- | ------------------------------------------------------------------------- |
| Real run, code 0 | `✔ Synced: <n> files changed`, or `✔ Synced: no file changed`             |
| Dry run, code 0  | `✔ Dry run: <n> files would change`, or `✔ Dry run: no file would change` |
| Another code     | A red `✗ The sync failed with code <rc>`                                  |

The headline uses `1 file` for one file. After the headline, ` · <count>
<label>` follows for each kind that is not zero, in the order `new`, `seeded`,
`removed`, `unchanged`, `kept seeds`, `skipped`, `failed`; the kind `changed` is
in the headline. A run with another code lists `failed` first, and then each
other kind that is not zero, with `changed` after `failed`. For example:

```text
✎ changed  ~/.config/mise/config.toml
✚ new      ~/.config/zed/settings.json
✔ Synced: 2 files changed · 1 new · 161 unchanged · 4 kept seeds
```

```text
✗ failed   .vscode/settings.json: the merge spec is not valid JSON
✗ The sync failed with code 1 · 1 failed · 1 changed · 60 unchanged
```

On a terminal, the last line of `sync` and `mac sync` ends with the time of the
command, for example `✔ Synced: no file changed · 161 unchanged (12.4s)`:

- **The time:** It starts with the command, so it includes the fetch of the
  clone and the plan.
- **The format:** `12.4s` below 60 seconds, `3m 41s` below 60 minutes, else
  `1h 2m`. Each form drops the rest and never rounds up.
- **When it shows:** Only when stderr is a terminal, and never with `--json`. It
  also shows with `--dry-run` and on a failure. `NO_COLOR` does not remove it.
- **No time:** A sync that runs the `migrate` first shows no time, because the
  `migrate` can ask questions. The last line of each other command shows no
  time.

**The change list.** The change list of `migrate`, `add`, `remove`, `replace`
and
`detect --add` has the header `Changes`. Each line is `  <glyph> <path>` with
the glyph of what the sync does to the file (`✎` changed, `✚` new, `❋` seeded,
`✖` removed), and a note column that is aligned, for example `remove claude` for
the values file. A script that runs before the writes has the glyph `▸`. A dry
run ends with `✔ Dry run: <n> changes, nothing written`. Else the prompt is
`? Write <n> changes? [y/N]`.

```text
Changes
  ✎ .config/bootstrap/tools.toml          remove claude
  ✖ .config/mise/tasks/setup/ai.py
  ✎ .config/bootstrap/repo-generated.tsv

✔ Dry run: 3 changes, nothing written
```

When the sync of the command fails, the values go back as they were before
the command (see [The change list](#the-change-list)), and one info line
`· Put back <file> as it was before the command` for each file that went back
follows the error of the sync. After a failed migration of the repo side, the
one line names the values folder `.config/bootstrap`. On the Mac, code 4 keeps
the values file and prints no such line.

**Errors.** Each error prints `✗ <problem>` and, when it has a fix, the line
`  → <fix>`. The problem is a short statement, and the name of a tool has no
quotes: `✗ nosuchtool is not a bootstrap tool`, `✗ git is required by the base
pack, so remove cannot remove it`. The front-ends and the packages below them
write a fix after `-` in the message; the output puts it on its own line.
Verbose does not change an error.

A usage error prints `✗ <problem>`, then `  usage: bootstrap <command> <its
flags>` for that command only, then `  → Run bootstrap --help for all commands`.
An unknown command, or a command that is missing, has no usage line:
`✗ frob is not a command`.

```text
✗ sync has no flag --bogus
  usage: bootstrap sync [--dry-run] [--jobs <n>] [--verbose] [--json]
  → Run bootstrap --help for all commands
```

**The check.** `check` prints `✔ <values folder> is valid` when the local rules
and the schema of the values folder pass. It lists each missing table of a
required member of
`base` and writes nothing. See
[The tables of the required members](#the-tables-of-the-required-members). Then
it prints `✔ check script of <tool>` for each check
script that ran. A script that fails prints `✗ check script of <tool>: <text>`
and, when the script gives a fix after `-`, the fix line. The exit codes do not
change. The local rules are the rules that the engine checks without a tool
script: the environments, the packs, the members, the overrides and the
project folders. After the check scripts, it runs the detect script of each
tool with a `projects` list one time, in the root, and prints a warning for
each link that no longer matches and for each reported project folder that no
declared project covers (see [The stages of `check`](#the-json-contract)). When
`BOOTSTRAP_CLONE` is not set, the check scripts do not run, and a
warning says so.

**The step of the first setup.** The first setup of a Mac prints
`▸ Running mise bootstrap --yes` before the command and `✔ mise bootstrap done`
after a success. The output of
mise stays as it is. A failure is the error `✗ mise bootstrap failed with exit
code <rc>`. With a `bootstrap` of `[runner]`, the first line names the whole
command, and the other lines its arguments before the first one that starts
with `-`.

**The style rule.** One rule turns the glyphs and the colors on and off
together: `FORCE_COLOR` (not `0`) turns them on, `NO_COLOR` turns them off, and
otherwise they need a terminal on stderr and a `TERM` that is not `dumb`. This
is the rule of `style_enabled` of `helpers.py`. The engine does not call
`helpers.py`, because the local copy can be stale and the Mac side does not have
it. The style table:

| Line    | Style on                          | Style off                      |
| ------- | --------------------------------- | ------------------------------ |
| List    | `<glyph> <word> <path>`, color    | `<word> <path>`                |
| Change  | `  <glyph> <path>  <note>`, color | `  <word> <path>  <note>`      |
| Success | `✔ <text>`                        | `[OK] <text>`                  |
| Error   | `✗ <text>`, red                   | `[ERROR] <text>`               |
| Fix     | `  → <fix>`, dim                  | `  -> <fix>`                   |
| Warning | `! <text>`                        | `[WARN] <text>`                |
| Info    | `· <text>`, dim                   | `[INFO] <text>`                |
| Clone   | `↻ <text>`, dim                   | `[INFO] <text>`                |
| Step    | `▸ <text>`, bold                  | `[INFO] <text>`                |
| Tree    | `●`, `↑`, `✔ ○ ·`                 | `*`, `^`, `[OK] [WARN] [INFO]` |
| Prompt  | `? <text>`                        | `? <text>`                     |

The usage line of a usage error and the output of `settings` and `config` have
no glyph, except the info lines of `config set` and `config unset`. The
verbose log lines have the prefix `bootstrap: ` with style on and with style
off.

**Verbose.** `--verbose` of the engine sets `BOOTSTRAP_VERBOSE=1`, on `migrate`,
`tui`, `sync`, `check`, `add`, `remove`, `replace` and `detect`. `--verbose` of
`setup:configs` and `updateall:configs` also sets the variable. Each entry task
consumes the flag and does not pass it to the engine. A user can also set the
variable, and only the value `1` turns it on. The config file has no `verbose`
key. Each target then prints its log line in place of its list line, for
example `unchanged  <path>`, `updated    <path>`, `kept seed  <path>`,
`skip env   <path>` or `would update <path>`. The last line stays. These lines
print only with verbose:

- `using bootstrap at <commit>`, `tools:` and, on the repo side,
  `environments:`. By default, they are the first line. See
  [repo.md](repo.md#the-entry-tasks) and [mac.md](mac.md#the-output).
- `kept <path> (link)` and `kept <path> (another repository)`.
- `done: <ok>/<total> files in sync`, `<ok>/<total> files in sync; existing
  copies of the rest were left untouched` and, on the Mac side, `dry run:
  <ok>/<total> files checked, nothing written`.

The tests set the variable, so a case compares the log lines. The cases of
the default output unset it.

### The progress

Each command shows a spinner `<frame> <text>` on the last line of stderr while
a slow step runs. The lines of the step show above the spinner, and the
spinner line goes at the end of the step. The spinner shows only when stderr
is a terminal, and never with `--json`.

| Step                                         | Text                                  | Commands                                                                                                                                                                                                                                                                    |
| -------------------------------------------- | ------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| The fetch of the clone (not with `--clone`)  | `Updating the clone of bootstrap ...` | Each command that uses the clone, except `config get`, which never fetches                                                                                                                                                                                                  |
| The plan: the dry run of the sync            | `Planning ...`                        | `migrate`, `sync`, `add`, `remove`, `replace`, `detect --add`. With no tool to add and no pick answer, `detect --add` runs only the merge of the picks. With a planned change outside the values folder, the dry run runs no check script (see [`Plan`](#the-change-list)). |
| The write and the sync                       | `Syncing ...`                         | `migrate`, `sync`, `add`, `remove`, `replace`, `detect --add`                                                                                                                                                                                                               |
| The detect scripts, or the package scan      | `Detecting ...`                       | `detect`                                                                                                                                                                                                                                                                    |
| The check scripts, or the dry run of the Mac | `Checking ...`                        | `check`                                                                                                                                                                                                                                                                     |

A step that asks the user for input never spins: the questions and the consent
come between the spinners. The first setup of a Mac does not spin, because
its `mise bootstrap` can ask for a password; with `--no-bootstrap`, it spins.

## The exit codes

A failure of one file does not stop the other files. A run returns the highest
code of all its failures. This section is the one place of the codes 1, 2, 3,
5 and 6. Code 4 is only for the Mac side: see
[mac.md](mac.md#the-first-setup-and-exit-4).

| Code | Meaning                                                                                                                                                                                                |
| ---- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| 0    | Done, nothing to change, a "no" at the consent prompt, or a quit of the TUI, except after a migration that failed.                                                                                     |
| 1    | Any other failure, for example a local file system error. `detect` without `--add` with a tool to add. An error of a `default-<feature>` script, after all steps of the Mac sync; code 4 wins over it. |
| 2    | A usage error, or a config that breaks a rule. See the lists below.                                                                                                                                    |
| 3    | A name that the clone does not have. See the lists below.                                                                                                                                              |
| 5    | A failure of the network side or of the clone. See the lists below.                                                                                                                                    |
| 6    | A migration step or a removal script needs a decision: the command prints the prompt. See the list below.                                                                                              |

**Code 2, of the command line:**

- A bad flag or command, `add`, `remove` or `replace` without a kind word or
  without a name (the old grammar, with the hint of the new form), `migrate`
  with
  names, `remove pack` and `replace pack`, `--exclude` outside `add pack` or
  with more than one pack, `add pack` of the repo side without `--project`,
  `--project` with another command or on the Mac, and `--check` with `--dry-run`
  of the front-end.
- A config file that breaks a rule: see [The config file](#the-config-file).
- A missing `mise`, a folder outside a git repository, and a missing values
  folder, `repo.toml` or `tools.toml` for each command except `migrate`,
  `version`, `settings`, `contract`, `catalog` and `mac`. Each `config`
  subcommand also stops with code 2 and "Run bootstrap migrate" when
  `.config/bootstrap/` is absent, unless `BOOTSTRAP_VALUES` is set.
- The old values file `.config/bootstrap.toml` (except for `migrate`, `version`,
  `settings`, `contract`, `catalog` and `mac`), and the old file next to the
  values folder (each command but `version`, `settings`, `contract`, `catalog`
  and `mac`). A values file at an old format or with no key `format` (except
  for `migrate` and `mac migrate`), with the hint
  `run bootstrap migrate, then bootstrap sync` (on the Mac,
  `run bootstrap mac migrate, then bootstrap mac sync`). A `format` above `4`
  is not valid, in the values folder and on the Mac.
- A tool step of a selected tool that did not run, for `sync` (also
  `--dry-run`) and `check`, with the same hint. See
  [`migrate` before `sync`](#migrate-before-sync).
- A real `mac migrate` with no terminal and no `--yes`, before any step, when
  a step is pending or `macos.toml` is not there: `changes need --yes`.
- A fresh `migrate` with no branch of `core_branch_candidates` and a detached
  `HEAD`, and a migration of a repository with no `main` and no `develop`, or
  with a `[tools.git.branch.<b>]` table of another branch or of a branch that
  does not exist.
- A `config` key that is not valid: not a key path, a first segment other than
  `repo`, `tools`, `releases` or `packs`, a key that the schema does not have,
  or
  on `set` and `unset` a `tools.*` key that is not `env`, `files.*`, a question,
  a default of the tool, or a key that starts with the first segment of the
  key of a `{ from }` choice of the tool. A `config set` of a value of the wrong
  type or outside
  its enum, of a key of a tool that is not selected (fix "run bootstrap add tool
  <tool>"), a `config unset` of a required key, and a `config set` or `unset`
  whose result breaks a rule of the schema. For an own pack, each refusal of
  `config set` and `config unset`: see [`config`](#config).
- For `mac config`, each refusal of [`mac config`](#mac-config), and a
  `macos.toml` that is not there, has an older format or has the key `backup`.
- An edit of a values file with the yq code that changes another value, and an
  edit of a file that is not valid TOML. See
  [The layout of a values file](#the-layout-of-a-values-file).
- A question of a selected tool without an answer, and a group of questions
  without an answer that is not empty, with the message "run bootstrap migrate"
  ("run bootstrap mac migrate" on the Mac).
- An `--answer` for a question that no selected tool has, an empty `--answer`
  for a question that is not optional and not in a group, a question without
  an answer with `--yes` or without a terminal, a group without an answer that
  is not empty with `--yes` or without a terminal, and ctrl+c in the field of
  a question.
- An `add tool` or `replace tool` of a named tool with `selectable = false`,
  or whose `hosts` do not name the host. See
  [Named tools that a command refuses](#named-tools-that-a-command-refuses).
- Changes without `--yes` and without a terminal: `changes need --yes`.
- `--json` on `migrate`, `add`, `remove`, `replace` or `detect --add` without
  `--yes` and without `--dry-run`, `--json` on a command that does not take it
  (also each `mac` command except `mac questions` and `mac config`), `--json`
  with `--format`, and with `--json --yes` a question without an answer. See
  [The JSON contract](#the-json-contract).
- `tui` and `mac tui` without a terminal, in a terminal smaller than 100 × 25,
  for a first adoption or a missing values file, and with a pending migration
  step and a change that is not committed. See [The TUI](#the-tui).
- A dirty target: see [The clean-target rule](#the-clean-target-rule).
- A binary that is older than `VERSION` of the clone.
- A `remove tool` of a required tool, of a tool that is not selected, or of a
  tool that another tool needs.
- An `add pack --exclude` of a name that is not a member of the pack, of a
  required member, or of a member that another added member needs.
- An `add pack --project` of a name with no `[projects.<name>]` table in
  `repo.toml`.
- A pack that a project records and that is not a pack of the catalog or of
  `packs.toml`, for the sync, `check` with a clone and each command that plans a
  sync, and a `packs.toml` that does not parse when they read it for such a
  name. See [bootstrap-config.md](bootstrap-config.md#the-packs-of-a-project).
- An `add pack` of an own pack that is not valid, of a name that is not in the
  catalog when `packs.toml` does not parse, or of a pack that gives a list for a
  key whose value in the file is not a list. A loop of own packs, also for
  `check`.
- A `replace` between tools without the same `parent`, without a migrate
  script, of a new tool that is already selected, or of an old tool that
  another tool needs.
- A `detect --yes` or `detect --answer` without `--add`, and a `mismatch` of a
  selected tool.

**Code 2, on both sides:**

- A `repo/` of the cache that is not a clone and not empty, and a repository at
  the cache root with another `origin` or no `origin`.
- A `tools.toml` that cannot be read or that breaks a rule, also an old key.
- A `[pack.*]` table that breaks a rule: an old key, a member that is not a
  table or is not on one line, the key `default` in a member (the old form),
  a value of a member that breaks a rule (see
  [packs.md](packs.md#the-values-of-a-member)), a `description` that is not a
  string, `labels` that is not a table, a pack name
  that is also a tool folder, and a pack loop.
- A catalog key of a tool that breaks a rule, and a categories file that breaks
  a rule. See [tools.md](tools.md#the-catalog-keys).
- A `required` key outside the pack `base`, or on a nested pack.
- A tool folder that has the name of the own folder of its side
  (`own_folder` of `[runner]`), or whose name
  sorts after that name. The engine examines this rule after it loads each
  `tools.toml`, so a `tools.toml` that does not load stops the sync first.
  Then the errors come in this order: a bad `own_folder` of each tool (which
  declares no own folder), the second owners of the mise keys and the pair
  errors of `env_names` and `main_env` (`env_names and main_env must be in
  the same tool: …`, and `env_names needs main_env in the same tool - declare
  both` or the reverse), then the folder. When two tools declare `own_folder`,
  the name is not certain, and the
  folder error is left out.
- A bad mise key (see [tools.md](tools.md#the-mise-keys)): a bad value of
  `env_names`, `main_env` or a key of `[runner]`, a `[runner]` key of the other
  side or an unknown one, a second tool that declares one of them,
  `env_names` and `main_env` that are not together in one tool, and a `path`
  without `install_hint` or the reverse.
- A file of a tool folder outside `files/`, `tasks/`, `scripts/` and
  `migrations/` (the old form), a file below `files/` or `tasks/` without an
  entry, a file of `scripts/` that is not a script of a tool, and a file of
  `migrations/` that is not `<N>.py`, `remove.py` or a `_*.py` helper.
- A tool that ships a mise file that the sync also generates.
- A bad `[files]` or `[tasks]` table: another key, a target or a source that
  fails, or a bad value, for example a bad `when` condition. A `parent` that is
  not another tool. A `replaces`
  that is not a non-empty list of `sha256:<64 hex>` in lower case, or of a
  task outside the folder of a group.
- A bad `[defaults]`, `[questions]` or `[contributes]` table, and two
  contributions or a user value that conflict. A contribution template that
  cannot render, or a package key of its tool that cannot render.
- A bad `[choices]` entry, a key of a `{ from }` entry whose last segment does
  not match `[a-z0-9][a-z0-9-]*`, two `{ from }` entries of the selected tools
  that end in the same segment, a value of a list choice, or an item of it, that
  is not one of its choices, and a string for a list of `[defaults]` or the
  reverse. A missing or a wrong pick, except with `--no-pick-check`. See
  [tools.md](tools.md#the-from-choices).
- With a pick answer of a writing command: an answer that is not a candidate,
  that names no `{ from }` choice, or that answers a pick that the overrides
  file sets. See [The picks](#the-picks).
- A bad `[[contributes_items.<owner>."<target>".item]]` table (repo side): a
  bad shape, an owner that is not a tool of the clone, or a target that the
  owner does not declare as a merge-mode file.
- A bad overrides file: a key other than `[tools.<name>]` tables.
- A script that fails, prints bad output, or a check script that finds a
  problem.
- A template that cannot render, and a target that does not parse.
- A merge spec that breaks a rule, an override of a shared file that breaks a
  rule, and a live shared file that cannot merge.
- A `[mise.*]` config that the generator cannot write: another section, a failed
  render, a rendered copy that is not valid TOML or that changes the key paths.
- A bad `[install]` or `[install_env]` entry of a `tools.toml`: no `via`, a key
  of an entry that is not valid, and an old install table, with the fix to
  write `[install."<key>"]` (or `[installers.<via>]` for the old kinds table).
  Two selected tools with the same key and the same via on one side, with the
  fix `keep one`. An entry, also a rendered one, whose via no selected tool
  declares in `[installers.<via>]`, with the fix
  `select the tool that declares it`.
- A bad `[overrides.mise.<path>]`: a path that no selected tool has, another
  key of `[overrides]`, and an environment outside `environments`.
- A bad `[overrides.install."<key>"]` or
  `[overrides.install_env.<env>."<key>"]`:
  a key that no selected tool ships (the fix names the own entry to write),
  a `via` (the via of an entry is fixed), the `envs`, the `depends`, the
  `requires`, the `requires_found` or the `files` of an entry, and an old
  override path (`[overrides.mise.tools]` and the others), with the fix that
  names the new path.
- A script of a migration step or a removal script that fails, prints a line
  that is not an item, or exits 0 with a line on stdout, and a path of a
  `# PATHS` line that is not a relative path with no `..` part. See
  [The migration scripts](#the-migration-scripts).
- A `version` of a `tools.toml` that is not an integer of 1 or more, and a
  tool whose highest `migrations/<N>.py` is not its `version`.

**Code 2, only on the repo side:**

- A values file in the old list format (`tools = [...]`, `packs = [...]`).
- A bad `environments`: an unknown name, or a list without the main
  environment. The names are `env_names` and the main environment is
  `main_env`. Without them, each name is unknown.
- A bad `env`: a name that is not in `environments`, a list without the main
  environment, an empty list, or an item with a space.
- A name that is not in `env_names` in the
  `default_envs` or the `envs` of a `tools.toml`, and a `default_envs` without
  the main environment, also of a tool that is not selected.
- An environment that a mise tool does not allow in its `envs`, also of a
  dependency or through `default_envs`.
- A via other than `mise` in an `[install]` or an `[install_env]` entry, of a
  tool or of the values folder: no repo tool declares an installer.
- `envs` in an `[install_env]` entry, and a `requires_found` that is not a
  non-empty list of file names.
- An own `[install."<key>"]` or `[install_env.<env>."<key>"]` entry of
  `tools.toml` whose key and via a selected tool also ships, in `[install]` or
  in `[install_env.<env>]` (the scope is not part of the identity), when the
  environments of the two entries overlap (see
  [mise.md](mise.md#the-own-install-entries)), for `sync` and `check`, with
  the fix that names the override of the scope of the overlapping tool
  entry: `use [overrides.install."<key>"]`, or
  `use [overrides.install_env.<env>."<key>"]`.
- Two selected tools with a `[formatter]`.
- A bad `[lsp]` of a `tools.toml`, also of a tool that is not selected: an
  `[lsp]` that is not a table, an `[lsp.<server>]` that is not a table, a key
  of a server other than `command`, `args`, `extensions`, `startup_timeout`
  and `source`, no `command` or a `command` with whitespace, `args` that is
  not a list of strings, no or empty `extensions` or a key of it that is not
  `".<ext>" = "<language id>"`, a `startup_timeout` that is not an integer
  above 0, and no `source`.
- One server name in two tools, and a `source` that is neither `"host"` nor a
  mise tool of the same tool.
- A key of the values folder that the schema does not have, a value of the
  wrong type or outside its enum, a missing required key, and a key of
  `repo.toml` in `[tools.*]` or `[overrides.tools.*]`. See
  [bootstrap-config.md](bootstrap-config.md#the-schema).
- A `root_only` tool that a `[tools.*]` entry names in a submodule member.
- A bad `[projects.<name>]` table: a name that is not lowercase kebab case, no
  `folder`, a folder that is absolute or has a `..` segment, two projects with
  one folder, and, for `check`, a folder that is not there. A
  `[tools.<tool>].projects` that is not a list of strings, that names a project
  that `repo.toml` does not have, or of a `root_only` tool. A detect script that
  fails, or that prints a `projects` list that the contract refuses (see
  [The scripts of a tool](#the-scripts-of-a-tool)), for `detect` and `check`.
- A bad `[members.*]` table: a name with other characters, two members with one
  name, no `type`, a `sibling` without `url`, a folder that is not in the
  repository, a `folder` of `.`, and a `type` that is not correct. A `[home]`
  without `folder` or `type`.
- A shared file that is a symlink or is below a symlinked folder.
- A `.config/bootstrap/repo-generated.tsv` that is a symlink, is below a
  symlinked folder or is not a regular file.
- A `before` script in a repo tool, and an `[installers]` table in a repo
  tool: each is for Mac tools only.

**Code 2, only on the Mac side:**

- A `mise` that is not at `path` of `[runner]`. Without `path`, the sync has
  no mise check.
- A `HOME` that is not set.
- A Mac with a manifest and no `macos.toml` at its fixed place. See
  [mac.md](mac.md#the-place-of-macostoml).
- A `BOOTSTRAP_CLONE` without `cli/` or `macos/tools/`.
- A `macos.toml` that breaks a rule, also a `[overrides.mise_env.*]` or an
  `[overrides.install_env]` table, and an `[install_env]` table.
- A nested run of `updateall:configs`.
- A key of a Mac `tools.toml` that is for repo tools only (also `env_names`
  and `main_env`), a `requires_found` of
  a `[files]` table, and an `[install_env]` table, an `envs` or a
  `requires_found` of an `[install]` entry.
- Two selected tools that ship one target, and a tool that ships a file below
  `.config/mise/conf.d/`.

**Code 3:**

- A tool that is not in the clone, also a member of a pack that is not a tool
  folder or a pack, and a tool in a `depends`.
- A packs file that is missing:
  `base is not a bootstrap pack (named in <side>/packs.toml)`. A packs file
  with no `[pack.base]` is no error: the side selects no pack automatically.
- A tool name of `add tool`, `remove tool`, `replace tool` or `questions`, or a
  pack name of `add pack`, that is not in the clone. `add pack` also
  finds the own packs of the repository.
- A contribution of a selected tool to a tool that is not in the clone.

**Code 5:**

- A clone or a fetch that fails. For a catalog read, only when the cached
  clone cannot be used: see [The cache and the clone](#the-cache-and-the-clone).
- A `cli/VERSION` of the clone that is not `MAJOR.MINOR.PATCH`.
- A `BOOTSTRAP_CLONE` that is not usable, on the repo side.

**Code 6:**

- A migration step (`migrate`, `mac migrate`) or a removal script
  (`remove tool`, `replace tool` and their `mac` commands) that exits 6 with
  its items. The command writes nothing (it discards the work of all steps),
  runs no sync, prints the prompt of the side, and exits 6, also with
  `--dry-run`. See [The migration scripts](#the-migration-scripts).

`bootstrap check` returns the highest code of its stages. See
[The JSON contract](#the-json-contract) for the stages. With `--json`, the
exit code of each command is the `code` of its envelope.

## The release of the engine

The engine is a binary of a GitHub release of `virajp/bootstrap`. mise
installs it with its `github:` backend:
`mise use -g github:virajp/bootstrap`. The release tags
are `bootstrap@X.Y.Z`, so that other tags of the repository can have other uses.
mise removes a tag prefix that is the name of the repository, so it shows the
tag `bootstrap@2.0.2` as the version `2.0.2`, and a command needs no option. The
workflow
`.github/workflows/release-engine.yml` builds the binary and makes
the release.

### `VERSION`

`cli/VERSION` is the minimum version of the engine that a clone of
`main` needs. See [The version check](#the-version-check).

- It has one line, `MAJOR.MINOR.PATCH`, with no `v` and no comment.
- The tag `bootstrap@X.Y.Z` is the source of the version. The binary gets
  `X.Y.Z`
  from
  the build, and the release workflow writes `X.Y.Z` to `VERSION`.
- Nobody edits `VERSION` by hand. A manual change can name a version that has no
  release.

### The rule

The release exists before `VERSION` moves. The workflow commits `VERSION` only
as its last step, after a successful build and release. If a step fails before
it, `VERSION` does not change, so no consumer needs a version without a release.

A tool change that needs a new feature of the engine lands after the pin commit.
Before that commit, the clone does not ask for the new engine.

### Release a version

**CAUTION:** Do not tag a commit that is not on `main`. The workflow stops, and
the ruleset `all-tags` does not let you move or delete the tag.

1. Land the engine change on `main` with `mise run git:merge:main <branch>`.
2. Pull `main`.
3. Select the next version `X.Y.Z`.
4. Make a signed tag on the commit of `main`:
   `git tag -s bootstrap@X.Y.Z -m "bootstrap@X.Y.Z"`.
5. Push the tag: `git push origin bootstrap@X.Y.Z`.
6. Monitor the run of `release-engine` in GitHub Actions.
7. When the run is done, pull `main`. Its last commit is
   `ops: pin bootstrap X.Y.Z`.

The ruleset `all-tags` requires a signed tag. The tag must be
`bootstrap@MAJOR.MINOR.PATCH`, with no leading zero and no suffix.

### What the workflow does

The workflow starts on a push of a tag `bootstrap@*.*.*`. Its one job runs on
`macos-15`,
an arm64 runner, with the permission `contents: write` only.

1. It examines the tag. The tag must be `bootstrap@MAJOR.MINOR.PATCH`, and its
   commit
   must be on `main`. Else the run stops.
2. It installs the Go version of `cli/go.mod`.
3. It builds `./cmd/bootstrap` in `cli/` for `darwin/arm64`, with
   `CGO_ENABLED=0` and `-ldflags "-X main.version=X.Y.Z"`.
4. It runs `bootstrap version`. The output must be `X.Y.Z`.
5. It writes the SHA-256 checksum of the binary.
6. It creates the GitHub release `bootstrap@X.Y.Z` with two assets:
   `bootstrap-darwin-arm64` and `bootstrap-darwin-arm64.sha256`.
7. It commits `cli/VERSION` = `X.Y.Z` on `main`.

The build is for macOS arm64 only. No Linux build and no Intel build exist. The
pre-commit hook runs the gate, and a gate without its tool exits 0, so a CI job
without `bootstrap` passes.

mise reads release assets, not workflow artifacts. It selects the asset of the
OS and the CPU, and it removes the OS and CPU suffix from a single-file binary.
Thus `bootstrap-darwin-arm64` installs as `bootstrap`. mise also examines the
download against the digest of the asset or the checksum file.

### The pin commit

The ruleset `all-branches` requires signed commits. A `git push` from the runner
is not signed, so the ruleset refuses it. Thus the last step uses the GraphQL
mutation `createCommitOnBranch`, and GitHub signs that commit.

- The step reads the head of `main`, and gives it to the mutation as
  `expectedHeadOid`.
- If `main` moves before the mutation, the mutation fails. The step reads the
  head again and tries again, up to five times.
- If `VERSION` on `main` is already `X.Y.Z`, the step does nothing.
- The commit is from `github-actions[bot]`. A commit of the workflow token
  starts no other workflow.

If the last step fails, the release exists and `VERSION` does not move. Run the
failed job again in GitHub Actions. The release step finds the release and does
not change it, and the last step tries the pin commit again.
