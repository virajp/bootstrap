# The `python` tool

Python and uv. dprint formats the Python files. In a repository with a
`pyproject.toml`, also ruff (lint), with its `code:lint` task, and pyrefly
(types), with its `code:check` task.

| Property     | Value                  |
| ------------ | ---------------------- |
| Root only    | No                     |
| Depends      | None                   |
| Parent       | None                   |
| Default envs | dev, ci                |
| Seeds        | `.config/pyrefly.toml` |

## When the tool is relevant

- The repository has `pyproject.toml`.
- The core language of the repository is Python.

`bootstrap detect` runs the detect script of the tool one time, in the root.
It reads the candidate folders of the repository (down to 4 levels below the
root, without a part `testdata`, `fixtures` or `__fixtures__`). It gives `match`
when a folder has a `pyproject.toml`, and
reports each such folder as a project of the tool. A `pyproject.toml` that only
lists a uv workspace is not a project (see "Scripts").

`python` is a required member of the `base` pack, so each repository has it,
and `bootstrap remove tool <tool…>` refuses it. The task files of bootstrap
need it: no task header names `python`, so each task runs on the Python of the
mise config of the repository. The `pre-commit` and `gcloud` tools also have
`python` in their `depends`. The
environments of a dependency are in
[`docs/design/mise.md`](../../design/mise.md).

## What the tool ships

| Path in the repository                            | Kind      | Use                                                                                                 |
| ------------------------------------------------- | --------- | --------------------------------------------------------------------------------------------------- |
| `.config/mise/tasks/setup/deps/50-python.py`      | Synced    | The task `setup:deps:50-python`. Only with a `pyproject.toml` (`requires_found`).                   |
| `.config/mise/tasks/code/check/50-pyrefly.py`     | Synced    | The task `code:check:50-pyrefly`. Only with a `pyproject.toml` (`requires_found`).                  |
| `.config/pyrefly.toml`                            | Seed      | The pyrefly config of the gate and of the editors. Only with a `pyproject.toml` (`requires_found`). |
| `.config/mise/tasks/code/lint/70-ruff.py`         | Synced    | The task `code:lint:70-ruff`. Only with a `pyproject.toml` (`requires_found`).                      |
| `.config/mise/tasks/code/lint/90-uv.py`           | Synced    | The task `code:lint:90-uv`. Only with a `pyproject.toml` (`requires_found`).                        |
| `.config/mise/conf.d/python/mise.<env>.toml`      | Generated | The mise config of this tool.                                                                       |
| `.config/mise/tasks/_scripts/workspace_python.py` | Library   | The workspace reader: the members of each `[tool.uv.workspace]`.                                    |

## The workspace reader

The library `_scripts/workspace_python.py` gives the workspace roots of the tool
and their members, from the native manifest. The key `workspace_reader` of the
tool names its `[tasks]` key. A workspace root is a candidate folder with a
`pyproject.toml` that has a `[tool.uv.workspace]` table. Its members are the
folders that the `members` globs name and that have a `pyproject.toml` in the
git file list. The folders that the `exclude` globs name are not members.

The library writes no manifest. The tasks of the tool use it through
`helpers.project_folders` (see "Tasks"), and `bootstrap detect` and
`bootstrap check` run it from the clone. The contract of a reader is in
[`docs/design/tools.md`](../../design/tools.md) ("Workspace readers").

## mise tools

| mise tool      | Version  | Environments | `requires_found` |
| -------------- | -------- | ------------ | ---------------- |
| `python`       | `latest` | dev, ci      |                  |
| `uv`           | `latest` | dev, ci      |                  |
| `ruff`         | `latest` | dev, ci      | `pyproject.toml` |
| `pipx:pyrefly` | `latest` | dev, ci      | `pyproject.toml` |

Many repositories get `python` only as a dependency of other tools. Thus the
sync installs `ruff` and `pyrefly`, and writes the four tasks of the tool,
only when the repository has a `pyproject.toml`. The rule of `requires_found` is
in [`docs/design/tools.md`](../../design/tools.md). If the repository adds its
first `pyproject.toml` later, run `mise run setup:configs` again.

The tool also sets:

- `python.uv_venv_auto = "create|source"`: mise makes and loads the virtual
  environment.
- `pipx.uvx = true` and `python.compile = false`.
- `UV_NO_MANAGED_PYTHON` and `UV_PYTHON_DOWNLOADS = "never"`. Thus uv uses
  only the Python of mise. The uv cache is on, so uv keeps one environment for
  each script path of a Python task.

The Python of the repository:

- The default Python is the latest Python of mise (`latest`, in
  `[install.python]`). A repository pins its own Python with
  `[overrides.install.python]`, or for one environment with
  `[overrides.install_env.<env>.python]`, in
  `.config/bootstrap/tools.toml`.
- The check script refuses a pin below 3.11, and a pin in a form that it
  cannot compare, and stops the sync with code 2. It
  accepts no override, `latest`, `3`, a version number `X.Y` or `X.Y.Z` of
  3.11 or later, `prefix:<number>` and a table `{ version = "<number>" }`,
  both compared as the number. It refuses each other form: `ref:`, `path:`,
  `sub-N:`, a table with another key, another string and a value that is not
  a string.
- Each Python library of `_scripts/`: `helpers.py`, `gate_files.py`,
  `checks.py`, `placeholder.py` and `worktrees_page.py` (the `mise` tool),
  `merge.py` (the `git` tool), `xcode.py` (the `swift` tool) and the
  `workspace_<tool>.py` reader of the `pnpm`, `aube`, `python`, `rust`,
  `flutter` and `go` tools, and each task
  file of `repo/tools/`, has no `python` in its `# MISE tools={...}` line, and
  `requires-python = ">=3.11"`, the lowest Python that the tasks accept, not a
  pin. A tool of that line replaces the tool of the mise config for the task,
  so a task without `python` there runs on the Python of the repository: the
  pin, else the latest. The repository has one Python. With `MISE_ENV=dev` or
  `ci`, the mise config has this Python. Without `MISE_ENV`, for example in a
  git hook or before the first sync, a task runs on the global Python of mise:
  on a Mac, the `python` tool of the Mac `base` pack. A machine without the Mac
  sync then uses the Python that uv finds. The e2e case
  `TestTaskHeadersNamePython` refuses a task header with `python`.
- The `gcloud` tool: `CLOUDSDK_PYTHON` is the Python of this tool, the pin of
  the repository, else the latest.

`helpers.gate_files` runs `gate_files.py` with `sys.executable`, the
Python of the task. Thus it has no version of its own.

The tool declares the language server `pyrefly` (`pyrefly lsp`, for `.py` and
`.pyi`), from the `pipx:pyrefly` pin, so it is listed only with a
`pyproject.toml`. The language server is in
[`docs/design/tools.md`](../../design/tools.md) ("The `[lsp]` table").
`bootstrap lsp` lists it, and `code:lsp:check` of the `mise` tool tests that it
resolves. `pyrefly lsp` has no config flag, so the server has
`initialization_options = { pyrefly = { configPath = ".config/pyrefly.toml" }
}`,
and the editor sends it in the initialize request. pyrefly reads a relative
`configPath` from the folder in which the server starts. Claude Code starts the
server in the folder of the session, so a session in a subfolder gets the
`basic` preset of pyrefly, not `.config/pyrefly.toml`. The gate is not
affected.

## The pyrefly config

`.config/pyrefly.toml` is a seed: the sync writes it once, and then the
repository owns it. The gate passes it with `-c`, VS Code reads it through
`python.pyrefly.configPath` (see "Contributions"), and the language server
through `configPath`. pyrefly reads each path of the file relative to the
folder of the file, so each path starts with `../`:

```toml
preset = "strict"
project-excludes = [ "mise/tasks/**" ]
project-includes = [ "../**/*.py" ]
search-path = [ ".." ]
```

`search-path = [".."]` lets pyrefly find the imports from the repository root.
`project-excludes` leaves out the synced task files below
`.config/mise/tasks/`, which import the libraries of `_scripts/` at run time.
Without a config, pyrefly uses its `basic` preset, which reports only a few
error kinds.

The key of `.vscode/settings.json` has no condition, so a repository without a
`pyproject.toml` gets it too, but no `.config/pyrefly.toml`. The pyrefly
extension then uses its `basic` preset, with no error.

## Tasks

| Task                    | Use                                                                                                                                                                                                                    |
| ----------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `setup:deps:50-python`  | In each run folder: install from `uv.lock` (`uv sync --locked`). `--upgrade` runs `uv sync --upgrade`: the newest versions that the ranges allow. Then the outdated report. It skips without a run folder.             |
| `code:check:50-pyrefly` | Type check the `.py` and `.pyi` files with `pyrefly check -c <root>/.config/pyrefly.toml`, in the run folder of each file. No `--fix`.                                                                                 |
| `code:lint:70-ruff`     | Lint the `.py` and `.pyi` files with `ruff check`, in the run folder of each file. `--fix` applies the fixes.                                                                                                          |
| `code:lint:90-uv`       | Fail when a `uv.lock` does not agree with its `pyproject.toml` (`uv lock --check`), in each run folder of the list that has a `uv.lock`. It has no fix: `mise run setup:deps:50-python --upgrade` writes the lockfile. |

The run folders: each task gets them from `helpers.project_folders("python",
("pyproject.toml",), reader="workspace_python")`. With a `projects` list in
`[tools.python]`, they are the folders of the declared projects. A declared
folder with no `pyproject.toml` gives one warning and the task skips it. Without
a list, they are each folder with a `pyproject.toml` in the git file list, down
to 4 levels, with no part `testdata`, `fixtures` or `__fixtures__`. The reader
replaces each member of a uv workspace with its workspace root, so a workspace
installs once. See
[`docs/design/bootstrap-config.md`](../../design/bootstrap-config.md) for
the `projects` key.

`setup:deps:50-python` prints one header, then a subheader `in <folder> ...`
for each run folder (`in the root ...` for the root). After the install, the
subheader `Checking for outdated Python dependencies in <folder> ...` comes
with the report `uv tree --outdated --depth 1`, in each run, also without
`--upgrade`. A report that fails gives one warning line, and the task
continues: the report never changes the exit code. When the mise config
declares uv but mise cannot find it, the task stops with code 1. A failed
install prints one error line with the command, the folder and the exit code,
and the task stops with that code. The install uses `--locked`: it fails, and
does not change `uv.lock`, when the lockfile does not agree with
`pyproject.toml`. `--upgrade` never takes a version outside a range, and never
changes a range.

`code:lint` runs the ruff and uv gates, and `code:check` runs the pyrefly gate.
When the mise config does not declare ruff, pyrefly or uv, the gate skips. When
the tool is declared but mise cannot find it, for example after a failed install
in CI, the gate fails with code 1. The tool has no format gate: dprint
(`code:format:05-dprint`, with the block `ruff` of `dprint.jsonc`) is the one
formatter of each `.py` and `.pyi` file, also the Python task files. Each gate
gets its files from `gate_files`: the given files, else with `--all` every file,
else the uncommitted files. The ruff and pyrefly gates use only the `.py` and
`.pyi` files, and skip without one. Their `# FILES` header excludes
`.config/mise/tasks/**`: the synced Python task files import the libraries of
`_scripts/` at run time, and are not for these gates. Each tool gets only that
list: a path exclude of the ruff or pyrefly config does not act in a gate run,
so put it in `code_files.excludes` of `[tools.mise]`, or for the type check only
in `code_files.check.excludes`. These lists also decide whether the type check
examines the test code: the tool has no `check_tests`.

Each gate maps each file of its list with `helpers.project_of` to the nearest
run folder that holds it. A file outside each run folder is not checked; with
`--debug`, the gate prints `drop <file>: outside each run folder` on stderr.
`--debug` gives no verbose flag to the tool. The ruff and pyrefly gates run once
in each run folder, under the header `Linting with ruff ...` or
`Checking the types with pyrefly ...`. They give each file as `./<path>`,
relative to the run folder, so a file name that starts with `-` is not an option
of the tool. xargs gives the files to the tool, so a failed check exits with the
code of xargs (1 on macOS, 123 with GNU xargs), not the code of the tool.
pyrefly gets the absolute path of `.config/pyrefly.toml` of the root. ruff reads
the `[tool.ruff]` config of the run folder. `code:lint:90-uv` (header
`Linting with uv ...`) runs `uv lock --check` once in each run folder of its
list that has a `uv.lock`, with the subheader
`Checking the uv.lock in <folder> ...`. A change that only deletes files gives
an empty list: run `code:lint --all` and `code:check --all` then. See
[`mise.md`](mise.md#the-file-sets-of-the-gates).

## Scripts

The sync runs the scripts of the tool from the clone, and never copies them.

| Script           | Kind   | Use                                                                                                                                                                                                                                                                                 |
| ---------------- | ------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `scripts/detect` | detect | `match` with a `pyproject.toml` in a candidate folder, else `none`. Its `projects` are the folders with such a `pyproject.toml`. A `pyproject.toml` with a `[tool.uv.workspace]` table and no `[project]` table is not a project: each member is a project, not the workspace root. |
| `scripts/check`  | check  | A Python pin of `[overrides.install.python]` or `[overrides.install_env.<env>.python]` below 3.11, or in a form that it cannot compare, stops the sync with code 2. So does an engine that cannot answer `bootstrap config show tools --format json`.                               |

## Contributions

| Tool     | Shared file               | Items                                                                                                                                                                                                    |
| -------- | ------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `vscode` | `.vscode/extensions.json` | `meta.pyrefly`.                                                                                                                                                                                          |
| `vscode` | `.vscode/settings.json`   | The key `python.pyrefly.configPath` = `.config/pyrefly.toml` (`[[contributes_items.vscode.".vscode/settings.json".item]]`).                                                                              |
| `dprint` | `dprint.jsonc`            | The block `ruff` (`indentWidth = 2`, `lineLength = 120`) and the plugin `@dprint/ruff`.                                                                                                                  |
| `claude` | `CLAUDE.md`               | The gate lines of `code:check:50-pyrefly`, `code:lint:70-ruff` and `code:lint:90-uv` (`[contributes.claude.claude_md.gates]`), and the dependency line `python` (`[contributes.claude.claude_md.deps]`). |

The `claude` tool writes each line into the bootstrap section of
`CLAUDE.md`, only when the repository selects `claude`. See
[`claude-tool.md`](claude-tool.md).

## Values

Only `env`. No questions. The keys of the values file are in
[`docs/design/bootstrap-config.md`](../../design/bootstrap-config.md).

## Files the repository supplies

| File             | Used by                                                                                                                                                                   |
| ---------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `pyproject.toml` | `setup:deps:50-python`, the gates, and the sync for ruff and pyrefly. `[tool.ruff]` configures the ruff gate. pyrefly reads `.config/pyrefly.toml`, not `[tool.pyrefly]`. |
| `uv.lock`        | `setup:deps:50-python` and `code:lint:90-uv`. The install uses its versions.                                                                                              |

## Adapt to the repository

1. If the repository needs a different Python version, tell the user. A pin
   goes in `[overrides.install.python]` and must be 3.11 or later.
2. If the repository uses pip, Poetry or a `requirements.txt`, tell the user.
   The task uses uv.
3. If the repository has its own ruff config, keep it. If it has a
   `[tool.pyrefly]` table or a `pyrefly.toml`, move its settings into
   `.config/pyrefly.toml`. The format step 4 of `bootstrap migrate` asks about
   it. If it pins ruff or pyrefly in
   its dev dependencies, tell the user. The gates use the mise versions.

## Migration

`bootstrap migrate` runs the tool step
`repo/tools/python/migrations/4.py`, which brings an older form of this tool
to version 4. It deletes `UV_NO_CACHE` of `[overrides.mise.env]`, changes
`code:format:40-ruff` to `code:format:05-dprint` in an own file, and asks about
a `[tool.ruff.format]` table and a Python pin below 3.11. When `bootstrap
migrate` exits 6, paste its prompt into an AI app. See
[The migration scripts](../../design/cli.md#the-migration-scripts).

- Remove python and uv from the repository-owned mise files.
- Move the old `UV_*` variables. The format step 4 asks about each old mise
  folder, for example `conf.d/_base/`.
- The old `code:check:uv` task of stackgen is now `code:lint:90-uv`. The
  format step 4 deletes the old task, or asks.
- The pyrefly gate moved from `code:lint` to `code:check:50-pyrefly`. The tool
  step of `mise` changes the old task name in an own file.
