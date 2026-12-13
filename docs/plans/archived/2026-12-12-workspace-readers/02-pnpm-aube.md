# U2 — The readers of pnpm and aube

- **Read first:** `repo/tools/pnpm/tools.toml`, `repo/tools/aube/tools.toml`,
  the new functions of `repo/tools/mise/tasks/helpers.py` (U1),
  `repo/tools/swift/tasks/xcode.py:1-30` (the form of a library),
  `e2e/repo/tasks/workspace_helpers_test.go` (U1).
- **Lazy-load:** `cli/internal/projects/projects.go:194-383` (the Go reader
  to match), `cli/internal/projects/projects_test.go:111-180`,
  `e2e/repo/tasks/parts_test.go`.

## Ruling

> D4: User, 2026-12-12: 'Native manifests'. pnpm-workspace.yaml,
> aube-workspace.yaml, [tool.uv.workspace] of pyproject.toml, [workspace] of
> Cargo.toml, the workspace: list of pubspec.yaml and go.work stay the only
> lists of members. bootstrap never writes them. repo.toml lists only the
> projects.

> D5: User, 2026-12-12: 'One Python file'. Each language tool with a native
> workspace ships one Python reader. The tasks import it from `_scripts/`, and
> the engine (plan 3) runs the same file from the clone.

> D6: User, 2026-12-12: 'Shebang with main env'. The engine runs <exec>
> <path>; the shebang #!/usr/bin/env -S uv run --script starts uv, and the
> engine sets `MISE_ENV` to the `main_env` of the catalog for the run. Plan 3
> builds it; this plan writes each reader so that it runs that way.

> D7: User, 2026-12-12: 'Key to a library'. The reader is a [tasks] entry with
> library = true, shipped to `_scripts/`. A new top-level key of the tool,
> `workspace_reader` = "`_scripts/workspace_<tool>.py`", names that [tasks]
> key. The repo side of the engine of today has no unknown-key check, so the
> key does no harm before plan 3 reads it.

> D8: User, 2026-12-12: 'Any folder, depth 4', and 'I hope that excludes the
> git ignored folders' (yes). A manifest can be in each candidate folder down
> to 4 levels. A folder that git ignores, a folder in a submodule, and a
> folder with a part .git, .config, `node_modules` or vendor is never a
> candidate, a workspace root or a member. The reader drops such a member
> itself with `helpers.tracked_folders`, because a task runs it without the
> engine.

> D9: Stated at the gate, approved 2026-12-12. (a) A function workspaces(root,
> folders) -> list of {"root": str, "members": [str]}: root is the absolute
> path of the repository; folders are the candidate folders, POSIX paths
> relative to root ('.' is the root). For each candidate folder that holds the
> manifest of the tool with a workspace declaration, one entry: root is that
> folder, members are the member folders, sorted, relative to the repository
> root, the root itself never a member. A folder with the manifest and no
> workspace declaration gives no entry. (b) A `__main__` block reads one JSON
> object on stdin, the input of the engine scripts ({"tool", "values", "repo":
> {"root", ...}}) plus a key "folders" (a list); without "folders" it uses
> ["."]. It prints one JSON object {"workspaces": [...]} on stdout and exits 0.
> (c) A manifest that cannot be read or parsed exits 2 with one line on
> stderr that names the file; the library function raises ValueError with the
> same text. (d) The reader owns the native rules: the globs, the excludes and
> the marker file of a member. (e) Standard library only, plus mise x -- yq
> for YAML (D11).

> D10: Stated at the gate, approved 2026-12-12. pnpm (packages of
> pnpm-workspace.yaml, marker package.json), aube (packages of
> aube-workspace.yaml, marker package.json), python ([tool.uv.workspace]
> members and exclude of pyproject.toml, marker pyproject.toml), rust
> ([workspace] members and exclude of Cargo.toml, marker Cargo.toml), flutter
> (the workspace: list of pubspec.yaml, marker pubspec.yaml), go (the use
> directives of a go.work that git tracks or does not ignore, marker go.mod).
> Gradle and swift get no reader. npm and yarn workspaces (the workspaces
> field of package.json) are not supported: bootstrap selects pnpm or aube.

> D13: Stated at the gate, approved 2026-12-12. The source is
> `repo/tools/<tool>/tasks/workspace_<tool>.py`, with a
> `[tasks."_scripts/workspace_<tool>.py"]` entry, library = true, source =
> "`workspace_<tool>.py`". The file has the form of a Python task library
> (shebang, Synced from bootstrap header, the script block, # MISE
> description, # MISE hide=true, # MISE tools={uv="latest"}), mode 755.

> D15: The import preamble of a reader puts the folder of `BOOTSTRAP_HELPERS`
> first on sys.path when that variable is set, else the folder of its own file
> (in a consumer, `_scripts/` holds both files). Plan 3 makes the engine set
> `BOOTSTRAP_HELPERS` to the clone folder of helpers.py. A reader does not
> read `MISE_PROJECT_ROOT` for the import.

> D17: (a) G2: `tracked_folders(folders`, root=None) runs git in root, else in
> `MISE_PROJECT_ROOT`; `glob_members` and workspaces pass their root on. The
> `__main__` block of a reader uses repo.root of the stdin JSON. (b) G3:
> workspaces() itself drops each candidate folder deeper than 4: the depth is
> the number of path parts, "." is 0, "a/b/c/d" is 4 and inside the limit,
> "a/b/c/d/e" is 5 and dropped. The callers may pass deeper folders. (c) G4:
> workspaces() also drops each candidate folder that `tracked_folders` drops
> (ignored, in a submodule, or with a part .git, .config, `node_modules` or
> vendor), "." included, before it reads a manifest. (d) G5: `glob_members`
> expands the patterns over the folder set of git, as projects.Folders does:
> the folders of the files that git ls-files -z --cached --others
> --exclude-standard lists in root, without a folder with a part .git,
> .config, `node_modules` or vendor. It never walks the file system and never
> follows a symlink. (e) G6: a pattern that is absolute or that has a .. part
> is dropped, as projects.Glob drops it; a member is always inside its
> workspace folder. (f) G7: a workspace declaration with no members (an empty
> or missing packages list of pnpm or aube, a [workspace] or
> [tool.uv.workspace] with no members, an empty workspace: list of
> pubspec.yaml, a go.work with no use) gives an entry with members []. A
> manifest with no workspace declaration gives no entry. (g) G8:
> `tool_projects` reads only [tools.<tool>].projects: projects is an engine
> key, and the values merge does not merge it
> (docs/design/bootstrap-config.md:594-596), so
> [overrides.tools.<tool>].projects is not read. A [projects.<name>] table
> with no folder string stops the task with sys.exit(2).

> D11: Stated at the gate, approved 2026-12-12. YAML with mise x -- yq -o json
> (through helpers.tool), then the json module: the mise tool installs yq in
> dev and ci (repo/tools/mise/tools.toml:63-65). TOML with tomllib.

> D19: (a) G1: no hand ruff check (ruff is not installed in this repository,
> which has no pyproject.toml); each unit with a .py file runs mise x --
> python -B -m `py_compile` <file> on it, and dprint (its ruff plugin) formats
> it through the unit gate. (b) G2: `BOOTSTRAP_HELPERS` is the path of the
> folder that holds helpers.py, not of the file. (c) G3: a pattern with a ..
> part, or an absolute pattern, is dropped; this wins over the path.Clean of
> projects.Glob, which plan 3 removes. In all other points `glob_members`
> matches projects.Glob. (d) G4: an empty YAML document (yq prints null)
> counts as a mapping with no keys; a key whose value is null counts as
> missing; a top level that is not a mapping, a list key that is not a list,
> an item that is not a string, and a YAML file with more than one document
> exit 2 with one stderr line that names the file and the key. (e) G5: a yq or
> mise call that fails exits 2 with one stderr line that names the command and
> its exit code. (f) G6: a `__main__` block whose stdin is not one JSON
> object, or has no repo.root string, exits 2 with one stderr line. (g) G7:
> the go reader checks the go.work file itself with a direct git ls-files -z
> --cached --others --exclude-standard -- <path> call in root (no new helper);
> a failed git call stops the reader with the code of git, as
> `tracked_folders` does.

> D20: (a) G1: the syntax check of a .py file is mise x -- python -c "import
> ast,sys; ast.parse(open(sys.argv[1]).read())" <file>, which writes no
> `__pycache__`; this replaces `py_compile` of D19 (a). (b) G2: the stderr
> line of a YAML file that yq cannot parse names the file and the exit code of
> yq; D19 (e) is for a yq or mise call that fails for each other reason, and
> its line names the command and its exit code. (c) G3: the library function
> workspaces() raises ValueError for each error of D9 (c), D19 (d) and (e),
> with the text of the stderr line; only the `__main__` block turns a
> ValueError, and bad stdin (D19 f), into one stderr line and exit 2.
> `tool_projects` and `tracked_folders` keep sys.exit (D12, D19 g). (d) G4: in
> pyproject.toml and Cargo.toml, a workspace table that is not a table, a
> members or exclude that is not a list, or an item that is not a string
> raises ValueError (exit 2), the same as YAML. (e) G5: the entries come in
> the order of folders, and a folder given twice gives one entry (the first).
> (f) G6: each item of folders is normalised with posixpath.normpath ("./a"
> and "a/" become "a"); an absolute item, an item with a .. part after
> normpath, an item that is not a string, and a folders value that is not a
> list raise ValueError. (g) G7: a folder "holds" a file when the file is at
> any depth below it; "." holds each file of the repository, so
> `tracked_folders` drops "." only outside a git work tree (where git fails,
> D19 g). (h) G8: `glob_members` matches each path part with the rules of Go
> path.Match: `*`, ?, [...] classes with ^ negation and ranges, and `\`
> escapes; a pattern that does not compile matches nothing. It is an own
> matcher, not fnmatch. (i) G9: in `tool_projects`, a projects value that is
> not a list, or an item that is not a string, stops the task with
> sys.exit(2); a name given twice gives one tuple. (j) G10: the signature is
> `tracked_folders(folders`, root=None), as D17 (a); U1 tests it with root set
> and with `MISE_PROJECT_ROOT`. (k) G11: the D11 citation is
> repo/tools/mise/tools.toml:63-65. (l) G12: mise run passes the arguments
> after the task name to the task, as 15 landed plans use code:lint --all; no --
> is needed. (m) G13: the plan gate runs code:precommit --all, because each
> unit commits before it.

> D21: (a) G3: a nested git repository that is not a submodule (git ls-files
> --others lists it as "<folder>/" with nothing below it, for example a
> sibling of the repo-siblings shape) is dropped as a submodule is, as
> `gate_files` drops it: it is never a candidate, a workspace root or a
> member. (b) G4: the marker file of a member is checked in the git file list
> of D17 (d), never on the file system: a member counts only when the git list
> has <member>/<marker>. This follows D17 (d) (no symlink is followed) and
> differs on purpose from os.Stat of projects.go:287, which plan 3 removes.

## Edits

1. **The reader.** Each tool gets `tasks/workspace_<tool>.py`: for each
   candidate folder with
   `<tool>-workspace.yaml`, read it with `helpers.tool("yq", "-o", "json", …)`
   (`mise x -- yq`), take the string items of `packages` (a missing or empty
   `packages` gives an entry with members `[]`, D17 f), and call
   `helpers.glob_members(root, folder, patterns, "package.json")`; a `!`
   pattern excludes. The two files differ only in the manifest name; each
   tool owns its own file (no import between them).
   The file has the form of D13 and the import preamble of D15. The
   function `workspaces(root, folders)` and the `__main__` block follow D9.
2. **`tools.toml`.**
   In `repo/tools/pnpm/tools.toml`, add the entry
   `[tasks."_scripts/workspace_pnpm.py"]` with `library = true` and
   `source = "workspace_pnpm.py"`, and the top-level key
   `workspace_reader = "_scripts/workspace_pnpm.py"` with a comment that says
   the engine (from plan 3) and the tasks read it.
   In `repo/tools/aube/tools.toml`, add the entry
   `[tasks."_scripts/workspace_aube.py"]` with `library = true` and
   `source = "workspace_aube.py"`, and the top-level key
   `workspace_reader = "_scripts/workspace_aube.py"` with a comment that says
   the engine (from plan 3) and the tasks read it.
3. **`e2e/repo/tasks/workspace_node_test.go`** (new) — `TestWorkspaceNode`: a
   scratch git
   repository with the files of the case, the reader and `helpers.py` copied
   into a scratch `_scripts/`; each case runs the reader once as a script
   (stdin JSON with `folders`, compare stdout and the exit code) and once as
   a library (`import workspace_<tool>`, compare the printed list). The
   cases: `packages: ["apps/*", "!apps/legacy"]`; a member with no
   `package.json`;
   an ignored member; an empty `packages`; a nested workspace in
   `apps/mobile/`; a folder 5 levels down that is not a candidate; a YAML
   file that does not parse (exit 2, one stderr line that names it). One `CHECK`
   line per case.

## Verification

- `mise x -- go test ./e2e/repo/tasks/ -run TestWorkspaceNode` is green.
- `mise x -- go vet ./e2e/...` and `gofmt -l e2e` report nothing.
- `mise x -- python -c "import ast,sys; ast.parse(open(sys.argv[1]).read())"
  <each changed .py file>` exits 0 (D20 a).
- `grep -n workspace_reader repo/tools/pnpm/tools.toml
  repo/tools/aube/tools.toml`
  finds one line in each file.

## Guardrails

- Do not edit `helpers.py` (U1) or a file of another tool. If a helper lacks
  a feature, return a QUESTION.
- Do not change a task of the tool: plan 2 makes the tasks use the reader.
- Standard library only; YAML only through `mise x -- yq`.
- Keep the `Synced from bootstrap` header form; mode 755.

## Commit

`feat: the pnpm and aube tools ship a workspace reader`
