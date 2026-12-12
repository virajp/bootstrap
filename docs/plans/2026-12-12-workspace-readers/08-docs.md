# U8 — Docs

- **Read first:** `docs/sync/tools/pnpm.md`, `aube.md`, `python.md`,
  `rust.md`, `flutter.md`, `go.md`, `mise.md` (the row of `helpers.py`,
  about :29); `CLAUDE.md` "Task scripts" (the list of the `helpers.py`
  functions) and "Tests" (the `e2e/repo/tasks` cases);
  `docs/design/tools.md:41-101` and `:408-470`.
- **Lazy-load:** the vwf `docs-sync` skill
  (`/Users/virajpatel/Projects/github.com/virajp/claude-plugins/.dev-marketplace/plugins/vwf/skills/docs-sync/SKILL.md`),
  `docs/memory/decisions/2026-11-16-requires-found-any-of.md` (the form of a
  decisions doc), `README.md`.

## Ruling

> D1: User, 2026-12-12: 'all languages, and respective tasks'.

> D2: User, 2026-12-12: five chained plans, in the order 'Readers, tasks,
> engine': (1) this plan, the workspace readers of the catalog; (2) the tasks
> use the declared projects and the readers (finishes B21); (3) the engine
> runs the readers in detect and check, and the Go reader goes away, then a
> release by hand; (4) the consistency of the setup:deps tasks; (5) the
> consistency of the gate and test tasks.

> D3: User, 2026-12-12: 'Declared projects'. The [projects.<name>] tables of
> repo.toml and the [tools.<tool>].projects list of tools.toml. This reverses
> the outermost rule and the file search of the earlier draft of this session,
> which was not committed.

> D4: User, 2026-12-12: 'Native manifests'. pnpm-workspace.yaml,
> aube-workspace.yaml, [tool.uv.workspace] of pyproject.toml, [workspace] of
> Cargo.toml, the workspace: list of pubspec.yaml and go.work stay the only
> lists of members. bootstrap never writes them. repo.toml lists only the
> projects.

> D5: User, 2026-12-12: 'One Python file'. Each language tool with a native
> workspace ships one Python reader. The tasks import it from `_scripts/`, and
> the engine (plan 3) runs the same file from the clone.

> D7: User, 2026-12-12: 'Key to a library'. The reader is a [tasks] entry with
> library = true, shipped to `_scripts/`. A new top-level key of the tool,
> `workspace_reader` = "`_scripts/workspace_<tool>.py`", names that [tasks]
> key. The repo side of the engine of today has no unknown-key check, so the
> key does no harm before plan 3 reads it.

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

> D14: One review unit U7 covers U1 to U6, because the readers and the helpers
> are runnable code. Execution teams: the five reader units share one contract
> and one set of helpers. Model opus for each unit.

> D18: U8 owns docs/design/bootstrap-config.md and docs/design/mise.md. It
> changes "No synced file uses the projects." (bootstrap-config.md:493) and
> "No synced file uses projects." (:595-596) to name `helpers.tool_projects`,
> and adds `tool_projects`, `tracked_folders` and `glob_members` to the list
> of the helpers.py functions (mise.md:828).

## Edits

1. Run `/vwf:docs-sync` over the branch delta and apply its findings, plus
   each `DOCS FALSIFIED:` line of U1 to U6.
2. **`docs/sync/tools/<tool>.md`** of pnpm, aube, python, rust, flutter and
   go — the "What the tool ships" table gets the row of
   `_scripts/workspace_<tool>.py`, and one short section says what the
   reader reads (D10) and that the tasks and the engine use it (plans 2 and
   3).
3. **`docs/sync/tools/mise.md`** — the row of `helpers.py` names
   `tool_projects`, `tracked_folders` and `glob_members`.
4. **`docs/design/tools.md`** — the top-level key table gets
   `workspace_reader` (repo side; the engine reads it from plan 3), and a
   section "Workspace readers" states the contract of D9.
5. **`CLAUDE.md`** — "Task scripts": the three new functions of
   `helpers.py`, one sentence each. "Tests": the cases of
   `workspace_helpers_test.go` and of the five `workspace_<lang>_test.go`
   files.
6. **`docs/memory/decisions/2026-12-12-workspace-readers.md`** (new) — D3 to
   D9 with their rejected alternatives, in the form of the decisions doc
   named above.
7. **`docs/design/bootstrap-config.md`** and **`docs/design/mise.md`** — the
   passages of D18.
8. **`README.md`** — only a passage that docs-sync finds false.

## Verification

- `grep -n workspace_reader docs/design/tools.md` and
  `grep -n tool_projects CLAUDE.md docs/sync/tools/mise.md` find a line in
  each.
- `mise x -- mise run code:format --all` and
  `mise x -- mise run code:lint --all` are green.

## Guardrails

- Do not edit a file of `repo/`, `cli/` or `e2e/`.
- Do not edit `docs/plans/`, the archived plans or an older decisions doc.
- Do not edit the synced bootstrap section at the top of `CLAUDE.md`.

## Commit

`docs: the workspace readers and the workspace helpers`
