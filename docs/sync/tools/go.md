# The `go` tool

Go, with golangci-lint, the `go.mod` check and `setup:deps:25-go`.
`osv-scanner` of the `base` pack audits the modules, or `govulncheck` with
`audit = "govulncheck"`. dprint formats the Go files with `gofmt`.

| Property     | Value   |
| ------------ | ------- |
| Root only    | No      |
| Depends      | None    |
| Parent       | None    |
| Default envs | dev, ci |
| Seeds        | None    |

## When the tool is relevant

- The repository has `go.mod` or `go.work`.

`bootstrap detect` runs the detect script of the tool. It gives `match` when
the root has a `go.mod` (see "Scripts").

## What the tool ships

| Path in the repository                        | Kind      | Use                                                  |
| --------------------------------------------- | --------- | ---------------------------------------------------- |
| `.config/mise/tasks/code/lint/40-go.py`       | Synced    | The task `code:lint:40-go`. Only with a `go.mod`.    |
| `.config/mise/tasks/code/lint/45-gomod.py`    | Synced    | The task `code:lint:45-gomod`.                       |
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

The library writes no manifest. Today no task and no engine command uses
it. A later change makes the tasks and `bootstrap detect` and
`bootstrap check` use it. The contract of a reader is in
[`docs/design/tools.md`](../../design/tools.md) ("Workspace readers").

## mise tools

| mise tool                              | Version  | Environments | Note                                                                                 |
| -------------------------------------- | -------- | ------------ | ------------------------------------------------------------------------------------ |
| `go`                                   | `latest` | dev, ci      |                                                                                      |
| `golangci-lint`                        | `latest` | dev, ci      | Only when the sync finds a `go.mod` (`requires_found`).                              |
| `go:golang.org/x/vuln/cmd/govulncheck` | `latest` | dev, ci      | Only when the sync finds a `go.mod`. The `go` backend builds it with the Go of mise. |
| `go:golang.org/x/tools/gopls`          | `latest` | dev          | The language server. In `[mise_env.dev.tools]`. The `go` backend builds it.          |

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
`go:golang.org/x/tools/gopls` pin. The pin is in `[mise_env.dev.tools]`, so it
stays in dev and does not stop `go` in ci. The language server is in
[`docs/design/tools.md`](../../design/tools.md) ("The `[lsp]` table").
`bootstrap lsp` lists it, and `code:lsp:check` of the `mise` tool tests that it
resolves.

## Tasks

| Task                 | Use                                                                                                                                                   |
| -------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------- |
| `code:lint:40-go`    | Run `golangci-lint run ./...` in each Go module. `--fix` applies the fixes that it can make.                                                          |
| `code:lint:45-gomod` | Run `go mod tidy -diff` in each Go module. It fails when `go.mod` or `go.sum` is not tidy. `--fix` runs `go mod tidy`.                                |
| `setup:deps:25-go`   | Download and verify the modules, report the outdated ones, and with `audit = "govulncheck"` audit them with `govulncheck`. `--upgrade` upgrades them. |

`code:lint` runs the two gates, and `setup` runs `setup:deps:25-go`. Without
the tool of a task in the mise config, the task prints nothing and exits 0. A
gate whose tool is declared but missing fails. A gate with no module
in its list also prints nothing.

- `code:lint:40-go` and `code:lint:45-gomod` examine modules, not files. A
  `.go` file, `go.mod` or `go.sum` of the list of `gate_files` selects the
  module of its nearest `go.mod`. The list is the given files, else with
  `--all` every file, so each module, else the uncommitted files, so the
  modules of the changed files. A change that only deletes files gives an
  empty list: run `code:lint --all` then. See
  [`mise.md`](mise.md#the-file-sets-of-the-gates).
- Without a config file, `golangci-lint` runs its standard linters: `errcheck`,
  `govet`, `ineffassign`, `staticcheck` and `unused`. A `.golangci.yml` in the
  module changes the set. The tool ships no config file.
- `setup:deps:25-go` runs `go mod download` and `go mod verify`: `go.sum`
  decides the versions. `--upgrade` runs `go get -u ./...` and `go mod tidy`.
  `-u` never changes a major version, because the major version is part of the
  module path. The report lists each direct dependency with a newer version.
  The value `audit` selects the audit. With `"osv-scanner"` (the default),
  the task does no audit: `code:sec:30-osv-scanner` reads `go.mod`, and its
  call analysis (the library of `govulncheck`, with the `go` of mise) hides a
  vulnerability that the code does not call. With `"govulncheck"`, the task
  also runs `govulncheck ./...`, which stops the setup when the code calls a
  vulnerable function.

dprint formats the `.go` files: the tool adds an `exec` command for `gofmt` to
the shared `dprint.jsonc` (see "Contributions"). `code:format:05-dprint` runs
dprint, so the tool has no format task of its own.

## Scripts

The sync runs the scripts of the tool from the clone, and never copies them.

| Script           | Kind   | Use                                   |
| ---------------- | ------ | ------------------------------------- |
| `scripts/detect` | detect | `match` with a `go.mod`, else `none`. |

## Contributions

| Tool     | Shared file               | Items                                                                                                  |
| -------- | ------------------------- | ------------------------------------------------------------------------------------------------------ |
| `dprint` | `dprint.jsonc`            | The plugin `@dprint/exec`, and an `exec` command for the `go` files: `mise x -- gofmt`.                |
| `vscode` | `.vscode/extensions.json` | `golang.go`                                                                                            |
| `claude` | `CLAUDE.md`               | The gate lines of `code:lint:40-go` and `code:lint:45-gomod` (`[contributes.claude.claude_md.gates]`). |

The `claude` tool writes each line into the bootstrap section of
`CLAUDE.md`, only when the repository selects `claude`. See
[`claude-tool.md`](claude-tool.md).

## Values

| Key     | Default         | Use                                                                                                                                              |
| ------- | --------------- | ------------------------------------------------------------------------------------------------------------------------------------------------ |
| `audit` | `"osv-scanner"` | The audit of the modules: `"osv-scanner"`, or `"govulncheck"` for `govulncheck` in `setup:deps:25-go`. Another value stops the task with code 2. |

No questions. The keys of the values file are in
[`docs/design/bootstrap-config.md`](../../design/bootstrap-config.md).

## Files the repository supplies

| File      | Used by                                                                                         |
| --------- | ----------------------------------------------------------------------------------------------- |
| `go.mod`  | Each task of the tool, and the install of `golangci-lint` and `govulncheck`. It marks a module. |
| `go.work` | The `go` command, when the modules are in one workspace.                                        |

## Adapt to the repository

1. If `go.mod` or `go.work` needs a newer Go than the mise version, tell the
   user. `GOTOOLCHAIN = "local"` stops the `go` command in that module.
2. If the repository has its own golangci-lint config, keep it:
   `code:lint:40-go` uses it. If the repository has another Go linter, tell
   the user.
3. If `code:lint:40-go` finds problems in the code, show them to the user.

## Migration

- Remove go, golangci-lint, govulncheck, gopls and `GOTOOLCHAIN` from the
  repository-owned mise files.
- See M39 of `migrate.md` for a repository with `code:format:20-gofmt`.
