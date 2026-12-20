# The `go` tool

Go, with golangci-lint, the type check `code:check:40-go`, the `go.mod` check
and `setup:deps:25-go`. `osv-scanner` of the `base` pack audits the modules.
dprint formats the Go files with `gofmt`.

| Property     | Value   |
| ------------ | ------- |
| Root only    | No      |
| Depends      | None    |
| Parent       | None    |
| Default envs | dev, ci |
| Seeds        | None    |

## When the tool is relevant

- The repository has `go.mod` or `go.work`.

`bootstrap detect` runs the detect script of the tool one time, in the root.
It reads the candidate folders of the repository (down to 4 levels below the
root, without a part `testdata`, `fixtures` or `__fixtures__`). It gives `match`
when a folder has a `go.mod`, and reports
each such folder as a project of the tool (see "Scripts").

## What the tool ships

| Path in the repository                        | Kind      | Use                                                  |
| --------------------------------------------- | --------- | ---------------------------------------------------- |
| `.config/mise/tasks/code/check/40-go.py`      | Synced    | The task `code:check:40-go`. Only with a `go.mod`.   |
| `.config/mise/tasks/code/lint/40-go.py`       | Synced    | The task `code:lint:40-go`. Only with a `go.mod`.    |
| `.config/mise/tasks/code/lint/45-gomod.py`    | Synced    | The task `code:lint:45-gomod`. Only with a `go.mod`. |
| `.config/mise/tasks/setup/deps/25-go.py`      | Synced    | The task `setup:deps:25-go`. Only with a `go.mod`.   |
| `.config/mise/conf.d/go/mise.<env>.toml`      | Generated | The mise config of this tool.                        |
| `.config/mise/tasks/_scripts/workspace_go.py` | Library   | The workspace reader: the members of each `go.work`. |

## The workspace reader

The library `_scripts/workspace_go.py` gives the workspace roots of the tool and
their members, from the native manifest. The key `workspace_reader` of the tool
names its `[tasks]` key. A workspace root is a candidate folder with a `go.work`
that git tracks or does not ignore. The `git` tool ignores `go.work`, so the
reader reads it only when the repository commits it or removes that ignore line.
Its members are the folders of the `use` directives that have a `go.mod` in the
git file list. `use .` is the root, and the root is never a member.

The library writes no manifest. `bootstrap detect` and `bootstrap check` run
it from the clone, for the links of the projects. The tasks of the tool do not
use it: each go module is its own run folder (see "Tasks"). The contract of a
reader is in [`docs/design/tools.md`](../../design/tools.md) ("Workspace
readers").

## mise tools

| mise tool                     | Version  | Environments | Note                                                                     |
| ----------------------------- | -------- | ------------ | ------------------------------------------------------------------------ |
| `go`                          | `latest` | dev, ci      |                                                                          |
| `golangci-lint`               | `latest` | dev, ci      | Only when the sync finds a `go.mod` (`requires_found`).                  |
| `go:golang.org/x/tools/gopls` | `latest` | dev          | The language server. In `[install_env.dev]`. The `go` backend builds it. |

mise sets `GOBIN` to the folder of the active Go version, unless the
environment already sets `GOBIN`. Thus `go install` puts its binaries there.

The tool also sets `GOTOOLCHAIN = "local"`. The Go docs
([Go Toolchains](https://go.dev/doc/toolchain)) define a toolchain as "the
standard library as well as the compiler, assembler, and other tools". With
`local`, the `go` command always runs the Go of mise, and never downloads
another toolchain. The setting has no effect on module dependencies: they
download as before. When the `go` line of `go.mod` or `go.work` needs a
newer Go than the mise version, the `go` command stops with an error.

The tool declares the language server `gopls` (`.go`), from the
`go:golang.org/x/tools/gopls` pin. The pin is in `[install_env.dev]`, so it
stays in dev and does not stop `go` in ci. The language server is in
[`docs/design/tools.md`](../../design/tools.md) ("The `[lsp]` table").
`bootstrap lsp` lists it, and `code:lsp:check` of the `mise` tool tests that it
resolves.

## Tasks

| Task                 | Use                                                                                                                                                                 |
| -------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `setup:deps:25-go`   | In each run folder: download and verify the modules, then report the outdated ones. `--upgrade` runs `go get -u ./...` and `go mod tidy`: minor and patch versions. |
| `code:check:40-go`   | Run `go vet ./...` in each run folder of the list, or `go build` with `check_tests = false`. No `--fix`.                                                            |
| `code:lint:40-go`    | Run `golangci-lint run ./...` in each run folder of the list. `--fix` applies the fixes that it can make.                                                           |
| `code:lint:45-gomod` | Run `go mod tidy -diff` in each run folder of the list. It fails when `go.mod` or `go.sum` is not tidy. `--fix` runs `go mod tidy`.                                 |

`setup` runs `setup:deps:25-go`, `code:check` runs the type check, and
`code:lint` runs the two lint gates. Without a run folder, or without the tool
of a task in the mise config, the task prints nothing and exits 0. A task whose
tool is declared but missing stops with code 1. A gate with no run folder in its
list also prints nothing.

- The run folders: each task gets them from
  `helpers.project_folders("go", ("go.mod",))`, with no reader. With a
  `projects` list in `[tools.go]`, they are the folders of the declared
  projects; a declared folder with no `go.mod` gives one warning and the task
  skips it. Without a list, they are each folder with a `go.mod` in the git
  file list, down to 4 levels, with no part `testdata`, `fixtures` or
  `__fixtures__`. Each go module is its own run folder, also a member of a
  `go.work`: the tasks never collapse a module into its `go.work` folder.
- `setup:deps:25-go` prints one header, then a subheader `in <folder> ...` for
  each run folder (`in the root ...` for the root). It runs `go mod download`
  and `go mod verify`: `go.sum` decides the versions. `--upgrade` runs
  `go get -u ./...` and `go mod tidy`. `-u` never changes a major version,
  because the major version is part of the module path. A failed command
  prints one error line with the command, the folder and the exit code, and
  the task stops with that code.
- The report runs in each run, also without `--upgrade`: the subheader
  `Checking for outdated Go dependencies in <folder> ...`, then `go list -m -u`
  with each direct dependency that has a newer version. A report that fails
  gives one warning line, and the task continues.
- The task does no audit. `code:sec:30-osv-scanner` of the `osv-scanner` tool
  reads `go.mod`, and its call analysis (the library of `govulncheck`, with the
  `go` of mise) hides a vulnerability that the code does not call. `setup` runs
  `code:sec` as its last step.
- `code:check:40-go`, `code:lint:40-go` and `code:lint:45-gomod` are gates of a
  module: they examine modules, not files. Each maps a `.go` file, `go.mod` or
  `go.sum` of the list of `gate_files` with `helpers.project_of` to the nearest
  run folder that holds it. A file outside each run folder is not checked; with
  `--debug`, the gate prints `drop <file>: outside each run folder` on stderr.
  The headers are `Checking the types with go ...`, `Linting with golangci-lint
  ...` and `Linting with go mod tidy ...`, with one subheader for each module.
  The list is the given files, else with `--all` every file, so each module,
  else the uncommitted files, so the modules of the changed files. A change that
  only deletes files gives an empty list: run `code:check --all` and `code:lint
  --all` then. See [`mise.md`](mise.md#the-file-sets-of-the-gates).
- `code:check:40-go` runs `go vet ./...`, which compiles each package and its
  tests, and also reports the findings of vet. With `check_tests = false` of
  `[tools.go]`, it runs `go build -o /dev/null ./...`, which compiles no test
  and writes no file. A module where `go list ./...` gives no package gets one
  warning, and the gate skips it. `golangci-lint` reports a compile error too:
  this repeated work is accepted.
- Without a config file, `golangci-lint` runs its standard linters: `errcheck`,
  `govet`, `ineffassign`, `staticcheck` and `unused`. A `.golangci.yml` in the
  module changes the set. The tool ships no config file.

dprint formats the `.go` files: the tool adds an `exec` command for `gofmt` to
the shared `dprint.jsonc` (see "Contributions"). `code:format:05-dprint` runs
dprint, so the tool has no format task of its own.

## Scripts

The sync runs the scripts of the tool from the clone, and never copies them.

| Script           | Kind   | Use                                                                                                         |
| ---------------- | ------ | ----------------------------------------------------------------------------------------------------------- |
| `scripts/detect` | detect | `match` with a `go.mod` in a candidate folder, else `none`. Its `projects` are the folders with a `go.mod`. |

## Contributions

| Tool     | Shared file               | Items                                                                                                                                                                                            |
| -------- | ------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `dprint` | `dprint.jsonc`            | The plugin `@dprint/exec`, and an `exec` command for the `go` files: `mise x -- gofmt`.                                                                                                          |
| `vscode` | `.vscode/extensions.json` | `golang.go`                                                                                                                                                                                      |
| `claude` | `CLAUDE.md`               | The gate lines of `code:check:40-go`, `code:lint:40-go` and `code:lint:45-gomod` (`[contributes.claude.claude_md.gates]`), and the dependency line `go` (`[contributes.claude.claude_md.deps]`). |

The `claude` tool writes each line into the bootstrap section of
`CLAUDE.md`, only when the repository selects `claude`. See
[`claude-tool.md`](claude-tool.md).

## Values

The keys of `[tools.go]` in `.config/bootstrap/tools.toml`:

| Key           | Use                                                                                                        |
| ------------- | ---------------------------------------------------------------------------------------------------------- |
| `env`         | The environments of the tool.                                                                              |
| `projects`    | The declared projects of the tool (see "Tasks").                                                           |
| `check_tests` | Whether `code:check:40-go` also checks the test code. The default is `true`. `code:lint` does not read it. |

No questions. The key `audit` is gone: a values file with it stops the sync with
the unknown-key error. Remove it with `bootstrap config unset tools.go.audit`
(the format step 4 of `bootstrap migrate` removes it). The keys of the values
file are in
[`docs/design/bootstrap-config.md`](../../design/bootstrap-config.md).

## Files the repository supplies

| File      | Used by                                                                                       |
| --------- | --------------------------------------------------------------------------------------------- |
| `go.mod`  | Each task of the tool, and the install of `golangci-lint`. It marks a module (a run folder).  |
| `go.work` | The `go` command, when the modules are in one workspace, and the links of `bootstrap detect`. |

## Adapt to the repository

1. If `go.mod` or `go.work` needs a newer Go than the mise version, tell the
   user. `GOTOOLCHAIN = "local"` stops the `go` command in that module.
2. If the repository has its own golangci-lint config, keep it:
   `code:lint:40-go` uses it. If the repository has another Go linter, tell
   the user.
3. If `code:check:40-go` or `code:lint:40-go` finds problems in the code, show
   them to the user.

## Migration

- Remove go, golangci-lint, govulncheck, gopls and `GOTOOLCHAIN` from the
  repository-owned mise files.
- The tool no longer installs `govulncheck`, and the key `audit` is gone. A
  values file with `audit` stops the sync: run
  `bootstrap config unset tools.go.audit`. `code:sec:30-osv-scanner` audits
  the modules.
- `bootstrap migrate` runs the tool step
  `repo/tools/go/migrations/2.py`, which brings an older form of this tool
  to version 2. It deletes `code:format:20-gofmt` with the bootstrap header, and
  asks about an own copy. When `bootstrap migrate` exits 6, paste its prompt
  into an AI app. See
  [The migration scripts](../../design/cli.md#the-migration-scripts).
- `code:check:40-go` is a new gate. The tool step of `mise` asks about an
  own `code:check` task.
