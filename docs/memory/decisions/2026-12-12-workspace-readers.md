DECISION 2026-12-12 ★4 | repo:bootstrap, repo/tools/mise, repo/tools/pnpm,
repo/tools/aube, repo/tools/python, repo/tools/rust, repo/tools/flutter,
repo/tools/go | the tasks get their project folders from the declared
projects, the native manifests own the members of a workspace, and each
language tool ships one Python workspace reader that the key
workspace_reader names | alt rejected: a file search of 4 folders with the
outermost folder first, workspace tables with members in repo.toml, the Go
reader for detect and a second Python reader for the tasks, a fixed script
name scripts/workspace, the engine applies the globs and the marker

# The declared projects and the workspace readers

The user ruled this during the planning of
`docs/plans/2026-12-12-workspace-readers` (its decisions D3 to D9). It is
plan 1 of 5 of the B21 chain: the readers, then the tasks, then the engine,
then the consistency of the setup:deps tasks and of the gate and test tasks.

- **Declared projects (D3).** A task gets its project folders from the
  `[projects.<name>]` tables of `repo.toml` and the `[tools.<tool>].projects`
  list of `tools.toml`, through `helpers.tool_projects(tool)`. This reverses
  an earlier draft of the same session, which was not committed: each task
  searched its project files 4 folders deep, and the outermost folder took
  precedence.
- **Native manifests (D4).** `pnpm-workspace.yaml`, `aube-workspace.yaml`,
  `[tool.uv.workspace]` of `pyproject.toml`, `[workspace]` of `Cargo.toml`,
  the `workspace:` list of `pubspec.yaml` and `go.work` are the only lists of
  members. bootstrap never writes them, and `repo.toml` lists only the
  projects. Rejected: workspace tables with members in `repo.toml`, which the
  sync writes into the native manifests.
- **One Python file (D5).** Each language tool with a native workspace ships
  one Python reader. The tasks import it from `_scripts/`, and the engine
  (plan 3) runs the same file from the clone. Rejected: the Go reader of the
  engine for `detect`, and a second Python reader for the tasks.
- **The engine runs the shebang (D6).** The engine runs the file by its
  shebang `#!/usr/bin/env -S uv run --script`, with `MISE_ENV` set to the
  `main_env` of the catalog. Rejected: the shebang with no `MISE_ENV` (a
  global uv).
- **A key to a library (D7).** The reader is a `[tasks]` entry with
  `library = true`, shipped to `_scripts/`. The top-level key
  `workspace_reader = "_scripts/workspace_<tool>.py"` names that `[tasks]` key.
  The repo side of the engine of today has no unknown-key check, so the key
  does no harm before plan 3 reads it. Rejected: a fixed script name
  `scripts/workspace`, with a second entry that copies it into `_scripts/`.
- **Any folder, depth 4 (D8).** A manifest can be in each candidate folder
  down to 4 levels. A folder that git ignores, a folder in a submodule or in a
  nested repository, and a folder with a part `.git`, `.config`,
  `node_modules` or `vendor` is never a candidate, a workspace root or a
  member. The reader drops such a folder itself with
  `helpers.tracked_folders`, because a task runs it without the engine.
  Rejected: the repository root only.
- **The contract of a reader (D9).** `workspaces(root, folders)` gives one
  `{"root", "members"}` entry for each candidate folder with a workspace
  declaration. As a script, it reads one JSON object on stdin and prints
  `{"workspaces": [...]}`. A manifest or input error exits 2 with one stderr
  line that `helpers.print_error` writes, with no prefix, and that names the
  file by its path relative to the repository root (D23, D24); a git failure
  exits with the code of git. The reader owns the native rules: the globs,
  the excludes and the marker file of a member. Rejected: the engine applies
  the globs and the marker file.

Later rulings of the same run:

- The reader finds the workspace manifest of a candidate folder on the file
  system (`os.path.isfile`), as the Go reader does. The `go` reader reads a
  `go.work` only when git tracks it or does not ignore it (D22).
- The marker file of a member counts only when the git file list has it
  (D21). `glob_members` gets the members from one git file list, so its
  result needs no second pass through `tracked_folders`.
- Cargo `exclude` entries are literal paths, not globs. A member at or below
  an `exclude` path is dropped, unless it is at or below a plain (no `*`, `?`
  or `[`) `members` entry, as `is_excluded` of Cargo does (D26). Rejected: an
  exclude path always wins.
- A reader imports `helpers.py` from the folder of `BOOTSTRAP_HELPERS`, else
  from the folder of its own file (D15). `CLAUDE.md` ("Python tasks") states
  this exception to the task preamble (D25).

The contract is in `docs/design/tools.md` ("Workspace readers").
