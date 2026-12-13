# The `rust` tool

Rust and the zola site generator. In a repository with a `Cargo.toml`, also
cargo-edit and `setup:deps:55-rust`.

| Property     | Value   |
| ------------ | ------- |
| Root only    | No      |
| Depends      | None    |
| Parent       | None    |
| Default envs | dev, ci |
| Seeds        | None    |

## When the tool is relevant

- The repository has `Cargo.toml`.
- The repository has a zola site, for example a `config.toml` with
  `base_url` and a `content/` folder.

`bootstrap detect` runs the detect script of the tool. It gives `match` when
the root has a `Cargo.toml` (see "Scripts"). It does not find a zola site.

## What the tool ships

| Path in the repository                          | Kind      | Use                                                            |
| ----------------------------------------------- | --------- | -------------------------------------------------------------- |
| `.config/mise/conf.d/rust/mise.<env>.toml`      | Generated | The mise config of this tool.                                  |
| `.config/mise/tasks/setup/deps/55-rust.py`      | Synced    | The task `setup:deps:55-rust`. Only with a `Cargo.toml`.       |
| `.config/mise/tasks/_scripts/workspace_rust.py` | Library   | The workspace reader: the members of each Cargo `[workspace]`. |

## The workspace reader

The library `_scripts/workspace_rust.py` gives the workspace roots of the tool
and their members, from the native manifest. The key `workspace_reader` of the
tool names its `[tasks]` key. A workspace root is a candidate folder with a
`Cargo.toml` that has a `[workspace]` table. Its members are the folders that
the `members` globs name and that have a `Cargo.toml` in the git file list. An
`exclude` entry is a literal path, not a glob, as in Cargo: a member at or below
an `exclude` path is not a member. A member at or below a plain `members` entry
(with no `*`, `?` or `[`) stays a member, also below an `exclude` path, as the
`is_excluded` rule of Cargo does.

The library writes no manifest. Today no task and no engine command uses
it. A later change makes the tasks and `bootstrap detect` and
`bootstrap check` use it. The contract of a reader is in
[`docs/design/tools.md`](../../design/tools.md) ("Workspace readers").

## mise tools

| mise tool                      | Version  | Environments | Note                                                 |
| ------------------------------ | -------- | ------------ | ---------------------------------------------------- |
| `core:rust`                    | `latest` | dev, ci      | The `default` profile, which has clippy and rustfmt. |
| `zola`                         | `latest` | dev, ci      |                                                      |
| `cargo:cargo-edit`             | `latest` | dev, ci      | Only with a `Cargo.toml`. For `setup:deps:55-rust`.  |
| `aqua:rust-lang/rust-analyzer` | `latest` | dev          | The language server. In `[mise_env.dev.tools]`.      |

The tool declares the language server `rust-analyzer` (`.rs`), from the
`aqua:rust-lang/rust-analyzer` pin. The pin is in `[mise_env.dev.tools]`, so it
stays in dev and does not stop `rust` in ci. The language server is in
[`docs/design/tools.md`](../../design/tools.md) ("The `[lsp]` table").
`bootstrap lsp` lists it, and `code:lsp:check` of the `mise` tool tests that it
resolves.

cargo-edit is not in the mise registry, and its releases have no prebuilt
binary. The cargo backend compiles it with the Rust of mise, one time for each
version. In CI without a mise cache, this compile adds some minutes to each
run.

## Tasks

| Task                 | Use                                                                                                                                         |
| -------------------- | ------------------------------------------------------------------------------------------------------------------------------------------- |
| `setup:deps:55-rust` | Fetch the crates of each workspace from `Cargo.lock`, and report the outdated ones. `--upgrade` upgrades them, also to a new major version. |

`setup` runs `setup:deps:55-rust`. Without `cargo` in the mise config, or
without a `Cargo.toml` that git lists, the task prints nothing and exits 0.
dprint formats the `.rs` files with rustfmt (see "Contributions"), so
`code:format:05-dprint` of the `dprint` tool formats them.

- The task finds each `Cargo.toml` that git lists, and its workspace root with
  `cargo locate-project --workspace`. It runs one time in each root, because
  the members of a workspace share one `Cargo.lock`. A crate outside a
  workspace is its own root.
- Without `--upgrade`, it runs `cargo fetch --locked`: `Cargo.lock` decides the
  versions, and the task never changes it. A root without a `Cargo.lock` stops
  the task. Run `mise run setup --upgrade` one time, then commit `Cargo.lock`.
- With `--upgrade`, it runs `cargo upgrade --incompatible`, then
  `cargo update`. cargo-edit writes the latest version of each direct
  dependency into its `Cargo.toml`, also a new major version, and the compiler
  finds each break. A pinned requirement (`=`) stays as it is. `cargo update`
  then moves the transitive dependencies in `Cargo.lock`.
- The report is `cargo upgrade --incompatible --dry-run` in each root: each
  direct dependency that has a newer version. It changes no file.
- Without cargo-edit, for example before the first sync after a `Cargo.toml`
  was added, `--upgrade` stops with code 1, and a fetch skips the report with
  a warning. Run `mise run setup:configs`, then `mise install`.
- The task does no audit. `code:sec:30-osv-scanner` of the `osv-scanner` tool
  scans each `Cargo.lock`.

## Scripts

The sync runs the scripts of the tool from the clone, and never copies them.

| Script           | Kind   | Use                                       |
| ---------------- | ------ | ----------------------------------------- |
| `scripts/detect` | detect | `match` with a `Cargo.toml`, else `none`. |

## Contributions

| Tool     | Shared file    | Items                                                                                                    |
| -------- | -------------- | -------------------------------------------------------------------------------------------------------- |
| `dprint` | `dprint.jsonc` | The plugin `@dprint/exec`, and an `exec` command for the `rs` files: `mise x -- rustfmt --edition 2024`. |

## Values

Only `env`. No questions. The keys of the values file are in
[`docs/design/bootstrap-config.md`](../../design/bootstrap-config.md).

## Files the repository supplies

None.

## Adapt to the repository

1. If the repository has `rust-toolchain.toml`, tell the user. It can select
   a different toolchain than mise.
2. If the repository needs a Rust linter in `code:lint`, for example clippy,
   write a task `code:lint:NN-<name>`.

## Migration

- Remove `core:rust`, zola, rust-analyzer and cargo-edit from the
  repository-owned mise files.
- Remove an own task that installs or upgrades the crates, for example
  `setup:deps:rust`. `setup:deps:55-rust` replaces it. See M65 of
  [`migrate.md`](../migrate.md).
