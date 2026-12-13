# U1 — The shared helpers of the readers

- **Read first:** `repo/tools/mise/tasks/helpers.py` (top to bottom),
  `e2e/repo/tasks/parts_test.go`, `e2e/repo/tasks/main_test.go`.
- **Lazy-load:** `cli/internal/projects/projects.go:164-190` (the engine
  walk) and `:347-383` (`Glob`), `repo/tools/mise/tasks/gate_files.py` (its
  `ls-files` call), `e2e/repo/tasks/failopen_test.go`,
  `docs/design/bootstrap-config.md:469-493`, `:585-596`.

## Ruling

> D3: User, 2026-12-12: 'Declared projects'. The [projects.<name>] tables of
> repo.toml and the [tools.<tool>].projects list of tools.toml. This reverses
> the outermost rule and the file search of the earlier draft of this session,
> which was not committed.

> D8: User, 2026-12-12: 'Any folder, depth 4', and 'I hope that excludes the
> git ignored folders' (yes). A manifest can be in each candidate folder down
> to 4 levels. A folder that git ignores, a folder in a submodule, and a
> folder with a part .git, .config, `node_modules` or vendor is never a
> candidate, a workspace root or a member. The reader drops such a member
> itself with `helpers.tracked_folders`, because a task runs it without the
> engine.

> D11: Stated at the gate, approved 2026-12-12. YAML with mise x -- yq -o json
> (through helpers.tool), then the json module: the mise tool installs yq in
> dev and ci (repo/tools/mise/tools.toml:63-65). TOML with tomllib.

> D12: Stated at the gate, approved 2026-12-12. (a) `tool_projects(tool`)
> returns the declared projects of the tool as a sorted list of (name, folder)
> tuples: the names of [tools.<tool>].projects of tools.toml, each with the
> folder of [projects.<name>] of repo.toml, read with tomllib from
> `BOOTSTRAP_VALUES`, else .config/bootstrap/ (as `tool_value`). A missing
> file, a file that is not valid TOML, or a name with no [projects.<name>]
> stops the task with sys.exit(2). No projects gives []. (b)
> `tracked_folders(folders`) returns the folders of the list that hold at
> least one file that git ls-files -z --cached --others --exclude-standard
> lists in `MISE_PROJECT_ROOT`, with no part .git, .config, `node_modules` or
> vendor, in the order of the list; a git failure stops the task with the code
> of git. (c) `glob_members(root`, folder, patterns, marker) expands the
> patterns of a workspace in folder (relative to it; a pattern that starts
> with ! excludes), with the glob rules of the engine (projects.Glob: `*` and
> ? within one path part, `**` across parts), keeps a match that is a folder
> with the file marker, drops folder itself, passes the result through
> `tracked_folders`, and returns a sorted list of POSIX paths relative to
> root.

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

1. **`repo/tools/mise/tasks/helpers.py`** — add `tool_projects(tool)`,
   `tracked_folders(folders, root=None)` and `glob_members(root, folder,
   patterns,
   marker)` after `members`, each with a docstring that states its part of
   D12. Standard library only (`tomllib`, `subprocess`, an own matcher, never
   `fnmatch` (D20 h), `os`, `sys`). Match the glob rules of `projects.Glob`
   exactly.
   Do not change another function.
2. **`e2e/repo/tasks/workspace_helpers_test.go`** (new) —
   `TestWorkspaceHelpers` with `t.Parallel` cases through `helpersCall` in a
   scratch git repository, one `CHECK` line each:
   - `tool_projects`: two projects of a tool, sorted; a tool with no
     `projects` gives `[]`; a name with no `[projects.<name>]` exits 2; a
     missing `repo.toml` exits 2; `BOOTSTRAP_VALUES` wins over
     `.config/bootstrap/`.
   - `tracked_folders`: a tracked folder, an untracked folder that is not
     ignored, an ignored folder (dropped), a submodule folder (dropped), a
     `node_modules` folder (dropped), the order of the list kept; outside a
     git repository the call exits with the code of git.
   - `tool_projects` (D20 i): a `projects` value that is not a list exits 2;
     an item that is not a string exits 2; a name given twice gives one
     tuple.
   - `tracked_folders` (D20 j, D21 a): with `root` set and with
     `MISE_PROJECT_ROOT`; an untracked nested repository is dropped.
   - `glob_members` (D21 b): a member whose marker is only on the file
     system (ignored) is dropped; `apps/*`, `!apps/legacy`, `**`, a match with
     no marker
     (dropped), the folder itself (dropped), an ignored match (dropped), a
     workspace in a subfolder (paths relative to the root).

## Verification

- `mise x -- go test ./e2e/repo/tasks/ -run TestWorkspaceHelpers` is green.
- `mise x -- go vet ./e2e/...` and `gofmt -l e2e` report nothing.
- `mise x -- python -c "import ast,sys; ast.parse(open(sys.argv[1]).read())"
  repo/tools/mise/tasks/helpers.py`
  exits 0 (D20 a).

## Guardrails

- Do not touch a file of another tool: the wave 2 units own them.
- Keep the `Synced from bootstrap` header and the `# MISE` lines.

## Commit

`feat: add the workspace helpers to helpers.py`
