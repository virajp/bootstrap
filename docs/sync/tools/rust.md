# The `rust` tool

Rust and the zola site generator. In a repository with a `Cargo.toml`, also
cargo-edit, `setup:deps:55-rust`, `code:check:70-cargo`, `code:lint:75-clippy`
and `code:lint:92-cargo`.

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

`bootstrap detect` runs the detect script of the tool one time, in the root.
It reads the candidate folders of the repository (down to 4 levels below the
root, without a part `testdata`, `fixtures` or `__fixtures__`). It gives `match`
when a folder has a `Cargo.toml` with
`[package]`, and reports each such folder as a project of the tool. A virtual
workspace manifest is not a project (see "Scripts"). It does not find a zola
site.

## What the tool ships

| Path in the repository                          | Kind      | Use                                                            |
| ----------------------------------------------- | --------- | -------------------------------------------------------------- |
| `.config/mise/conf.d/rust/mise.<env>.toml`      | Generated | The mise config of this tool.                                  |
| `.config/mise/tasks/setup/deps/55-rust.py`      | Synced    | The task `setup:deps:55-rust`. Only with a `Cargo.toml`.       |
| `.config/mise/tasks/code/check/70-cargo.py`     | Synced    | The task `code:check:70-cargo`. Only with a `Cargo.toml`.      |
| `.config/mise/tasks/code/lint/75-clippy.py`     | Synced    | The task `code:lint:75-clippy`. Only with a `Cargo.toml`.      |
| `.config/mise/tasks/code/lint/92-cargo.py`      | Synced    | The task `code:lint:92-cargo`. Only with a `Cargo.toml`.       |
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

The library writes no manifest. The tasks of the tool use it through
`helpers.project_folders` (see "Tasks"), and `bootstrap detect` and
`bootstrap check` run it from the clone. The contract of a reader is in
[`docs/design/tools.md`](../../design/tools.md) ("Workspace readers").

## mise tools

| mise tool                      | Version  | Environments | Note                                                 |
| ------------------------------ | -------- | ------------ | ---------------------------------------------------- |
| `core:rust`                    | `latest` | dev, ci      | The `default` profile, which has clippy and rustfmt. |
| `zola`                         | `latest` | dev, ci      |                                                      |
| `cargo:cargo-edit`             | `latest` | dev, ci      | Only with a `Cargo.toml`. For the outdated report.   |
| `aqua:rust-lang/rust-analyzer` | `latest` | dev          | The language server. In `[install_env.dev]`.         |

The tool declares the language server `rust-analyzer` (`.rs`), from the
`aqua:rust-lang/rust-analyzer` pin. The pin is in `[install_env.dev]`, so it
stays in dev and does not stop `rust` in ci. The language server is in
[`docs/design/tools.md`](../../design/tools.md) ("The `[lsp]` table").
`bootstrap lsp` lists it, and `code:lsp:check` of the `mise` tool tests that it
resolves.

cargo-edit is not in the mise registry, and its releases have no prebuilt
binary. The cargo backend compiles it with the Rust of mise, one time for each
version. In CI without a mise cache, this compile adds some minutes to each
run.

## Tasks

| Task                  | Use                                                                                                                                                                          |
| --------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `setup:deps:55-rust`  | In each run folder: fetch the crates from `Cargo.lock`, then report the outdated ones. `--upgrade` runs `cargo update`: the newest versions that the ranges allow, no major. |
| `code:check:70-cargo` | Type check with `cargo check`, in each run folder of the list. No `--fix`.                                                                                                   |
| `code:lint:75-clippy` | Lint with `cargo clippy`, in each run folder of the list. A warning fails the gate. `--fix` applies the fixes that clippy can make.                                          |
| `code:lint:92-cargo`  | Fail when a `Cargo.lock` does not agree with its `Cargo.toml` (`cargo metadata --locked`), in each run folder of the list.                                                   |

`setup` runs `setup:deps:55-rust`. Without a run folder, the task prints
nothing and exits 0. When the mise config does not declare `rust`, the task
skips. When `rust` is declared but mise cannot find `cargo`, the task stops
with code 1. dprint formats the `.rs` files with rustfmt (see
"Contributions"), so `code:format:05-dprint` of the `dprint` tool formats
them.

- The run folders: each task gets them from
  `helpers.project_folders("rust", ("Cargo.toml",), reader="workspace_rust")`.
  With a `projects` list in `[tools.rust]`, they are the folders of the
  declared projects; a declared folder with no `Cargo.toml` gives one warning
  and the task skips it. Without a list, they are each folder with a
  `Cargo.toml` in the git file list, down to 4 levels, with no part
  `testdata`, `fixtures` or `__fixtures__`. The reader replaces each member of
  a Cargo workspace with its workspace root, because the members share one
  `Cargo.lock`. A crate outside a workspace is its own run folder.
- The task prints one header, then a subheader `in <folder> ...` for each run
  folder (`in the root ...` for the root).
- Without `--upgrade`, it runs `cargo fetch --locked`: `Cargo.lock` decides the
  versions, and the task never changes it. A run folder without a `Cargo.lock`
  stops the task. Run `mise run setup --upgrade` one time, then commit
  `Cargo.lock`.
- With `--upgrade`, it runs `cargo update`: `Cargo.lock` takes the newest
  versions that the ranges of `Cargo.toml` allow. The task never changes a
  range and never takes a new major version. To take a new major version,
  edit its range in `Cargo.toml`, then run `mise run setup --upgrade`.
- A failed command prints one error line with the command, the folder and the
  exit code, and the task stops with that code.
- The report runs in each run, also without `--upgrade`: the subheader
  `Checking for outdated Rust dependencies in <folder> ...`, then
  `cargo upgrade --incompatible --dry-run`: each direct dependency that has a
  newer version, also a new major version. It changes no file. A report that
  fails gives one warning line, and the task continues.
- Without cargo-upgrade of cargo-edit, for example before the first sync after
  a `Cargo.toml` was added, the task prints one warning line and no report.
  The install and `--upgrade` do not need it. Run `mise run setup:configs`,
  then `mise install`.
- The task does no audit. `code:sec:30-osv-scanner` of the `osv-scanner` tool
  scans each `Cargo.lock`, and `setup` runs `code:sec` as its last step.

`code:lint:92-cargo` is a gate of a module. It gets its files from
`gate_files` (`# FILES include="Cargo.toml Cargo.lock"`), and maps each file
with `helpers.project_of` to the nearest run folder that holds it. A file
outside each run folder is not checked; with `--debug`, the gate prints
`drop <file>: outside each run folder` on stderr. Under the header
`Linting with cargo ...`, it runs
`cargo metadata --locked --format-version=1` once in each of these run folders,
with the subheader `Checking the Cargo.lock in <folder> ...`. cargo exits with
an error when it must change `Cargo.lock`. The gate has no fix: with `--fix`,
it prints one info line, and `mise run setup --upgrade` writes the lockfile.
The check can need the network, as `code:lint:90-uv` does.

`code:check:70-cargo` and `code:lint:75-clippy` are gates of a module too, with
the same map of the files to the run folders. Their `# FILES` header takes the
`.rs` files, `Cargo.toml` and `Cargo.lock`. Each runs one time in each selected
run folder, under the header `Checking the types with cargo ...` or
`Linting with clippy ...`:

- The type check is `cargo check --workspace --all-targets --locked`. With
  `check_tests = false` of `[tools.rust]`, it has no `--all-targets`, so it
  leaves out the tests, the benches and the examples.
- The lint is `cargo clippy --workspace --all-targets --locked -- -D warnings`.
  `--fix` adds `--fix --allow-dirty --allow-staged`. It does not read
  `check_tests`.
- `--locked` fails when cargo must change `Cargo.lock`.
- cargo writes the folder `target/` in the folder of the workspace. The shared
  `.gitignore` ignores only `/target/` of the root, so a repository with a
  nested workspace must ignore the `target/` of that workspace itself.

## Scripts

The sync runs the scripts of the tool from the clone, and never copies them.

| Script           | Kind   | Use                                                                                                                                                                                                                      |
| ---------------- | ------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `scripts/detect` | detect | `match` with a `Cargo.toml` in a candidate folder, else `none`. Its `projects` are the folders with such a `Cargo.toml`. A virtual workspace manifest (a `[workspace]` table and no `[package]` table) is not a project. |

## Contributions

| Tool     | Shared file    | Items                                                                                                                                                                                                     |
| -------- | -------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `dprint` | `dprint.jsonc` | The plugin `@dprint/exec`, and an `exec` command for the `rs` files: `mise x -- rustfmt --edition 2024`.                                                                                                  |
| `claude` | `CLAUDE.md`    | The gate lines of `code:check:70-cargo`, `code:lint:75-clippy` and `code:lint:92-cargo` (`[contributes.claude.claude_md.gates]`), and the dependency line `rust` (`[contributes.claude.claude_md.deps]`). |

The `claude` tool writes each line into the bootstrap section of
`CLAUDE.md`, only when the repository selects `claude`. See
[`claude-tool.md`](claude-tool.md).

## Values

The keys of `[tools.rust]` in `.config/bootstrap/tools.toml`:

| Key           | Use                                                                                                                                     |
| ------------- | --------------------------------------------------------------------------------------------------------------------------------------- |
| `env`         | The environments of the tool.                                                                                                           |
| `projects`    | The declared projects of the tool (see "Tasks").                                                                                        |
| `check_tests` | Whether `code:check:70-cargo` also checks the tests, the benches and the examples. The default is `true`. `code:lint` does not read it. |

No questions. The keys of the values file are in
[`docs/design/bootstrap-config.md`](../../design/bootstrap-config.md).

## Files the repository supplies

| File         | Used by                                              |
| ------------ | ---------------------------------------------------- |
| `Cargo.toml` | `setup:deps:55-rust`, the three gates, and the sync. |
| `Cargo.lock` | `setup:deps:55-rust` and the three gates. Commit it. |

## Adapt to the repository

1. If the repository has `rust-toolchain.toml`, tell the user. It can select
   a different toolchain than mise.
2. If the repository has its own clippy task, delete it: `code:lint:75-clippy`
   does its work. Keep the lint levels of the repository in `[lints]` of
   `Cargo.toml`.
3. If a Cargo workspace is not in the root, add its `target/` to the
   `.gitignore` of the repository.

## Migration

`bootstrap migrate` runs the tool step
`repo/tools/rust/migrations/2.py`, which brings an older form of this tool
to version 2. It asks about each own task that fetches or upgrades the crates.
When `bootstrap migrate` exits 6, paste its prompt into an AI app. See
[The migration scripts](../../design/cli.md#the-migration-scripts).

- Remove `core:rust`, zola, rust-analyzer and cargo-edit from the
  repository-owned mise files.
- Remove an own task that installs or upgrades the crates, for example
  `setup:deps:rust`. `setup:deps:55-rust` replaces it.
- `--upgrade` no longer runs `cargo upgrade --incompatible`, so it no longer
  writes a new major version into `Cargo.toml`. Edit a range by hand to take a
  new major version.
- `code:check:70-cargo` and `code:lint:75-clippy` are new gates. The tool step
  of `mise` asks about an own `code:check` task.
