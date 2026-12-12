# Plan — The language tools ship a workspace reader (2026-12-12)

## Goal

Each language tool that has a native workspace ships one Python reader. The
reader gives the workspace roots and their members from the native manifest
of the tool. Two later plans use it: the tasks (plan 2, which finishes B21)
and the engine `detect` and `check` (plan 3). `helpers.py` gets the shared
functions: the declared projects of a tool, the git filter of a folder, and
the glob expansion of the members.

This is plan 1 of 5 of the B21 chain (D2). It lands a piece of B21.

**Reversal:** an earlier draft of this session (`2026-12-12-project-folders`,
never committed) had each task search its project files 4 folders deep, with
the outermost folder taking precedence. The user replaced it with the
declared projects and the native workspaces (D3, D4). No decisions doc is
reversed; U8 writes a new one.

## Facts the survey established

**The project model exists, and no task uses it.** `[projects.<name>]` of
`repo.toml` (`docs/design/bootstrap-config.md:469-493`) and
`[tools.<tool>].projects` of `tools.toml` (`:585-596`). `bootstrap detect`
proposes both (`docs/design/cli.md:823-885`). Both docs say "No synced file
uses the projects". This repository has `[projects.bootstrap] folder = "cli"`.

**The Go reader of today.** `cli/internal/projects/projects.go:194-342`
(`Manifests`, `marker`, `IsManifest`, `Members`, `goWorkUse`, `Glob`). It
reads only the root manifests `pnpm-workspace.yaml`, `aube-workspace.yaml`,
`go.work`, `Cargo.toml` (`[workspace]`) and `pyproject.toml`
(`[tool.uv.workspace]`). It applies the `!` patterns of pnpm and aube and the
`exclude` lists of Cargo and uv, and keeps a member only with the marker file
(`:287`). `projects.Glob` and `globMatch` (`:347-383`) are the glob rules to
match. The tests `TestMembers` and `TestGlob` of
`cli/internal/projects/projects_test.go:111-180` hold fixtures to copy,
also a `go.work` with comments at `:115`. pub workspaces are not read today.

**The engine walk.** `projects.Folders` (`projects.go:164-190`) uses
`git ls-files -z --cached --others --exclude-standard` and skips `.git`,
`.config`, `node_modules` and `vendor`.

**Native rules (examined in the docs of each tool, 2026-12-12).** uv:
`[tool.uv.workspace]` needs `members` and takes an optional `exclude`, both
lists of globs; each matched folder must hold a `pyproject.toml`. Dart: a pub
workspace (Dart 3.6 or newer) is a root `pubspec.yaml` with a `workspace:`
list of paths. Go: the Go reference advises against a committed `go.work`,
and the `git` tool ignores `go.work` and `go.work.sum`
(`repo/tools/git/files/gitignore.merge.toml:374-376`), so the go reader reads
a `go.work` only when git tracks it or does not ignore it.

**Tools and their folders.** `repo/tools/pnpm/` and `repo/tools/aube/` have
`files/`, `scripts/` and `tools.toml`, and no `tasks/` yet.
`repo/tools/python/`, `rust/`, `flutter/` and `go/` have `tasks/`. A library
entry has the form of `repo/tools/swift/tools.toml:74-76`
(`[tasks."_scripts/xcode.py"] library = true source = "xcode.py"`), and a
library file the form of `repo/tools/swift/tasks/xcode.py:1-10`.

**yq.** The `mise` tool installs `yq` and `jq` in dev and ci
(`repo/tools/mise/tools.toml:58-65`). `helpers.tool(*args)` runs
`mise x -- <args>`.

**`helpers.py`** (`repo/tools/mise/tasks/helpers.py`) has `tool_value`
(`:506`), which reads `tools.toml` of `BOOTSTRAP_VALUES` else
`.config/bootstrap/` with `tomllib` and stops with `sys.exit(2)` on a missing
or bad file: the model of `tool_projects`. `gate_files.py` has the
`ls-files` call and the gitlink detection.

**Tests.** The helper test pattern is `e2e/repo/tasks/parts_test.go:13-43`
(`partsRoot`, `helpersCall`) and `e2e/repo/tasks/failopen_test.go:17`.
`test:60-python` runs `e2e/repo/tasks` on each Python minor from 3.11. The
harness mise shim runs `mise x -- <cmd>` directly with the PATH of the test,
so the yq of the test PATH answers.

**The golden.** `cli/internal/source/testdata/toml-yq.golden` hashes each
TOML file of `repo/` (`cli/internal/source/toml_test.go`); a change to a
`tools.toml` changes it (`UPDATE_GOLDEN=1`).

**The engine and the new key.** The repo side of the engine has no
unknown-top-level-key check (`cli/internal/source/manifest.go:218-276`), so
`workspace_reader` is ignored until plan 3. The Mac side refuses unknown keys,
but no Mac tool gets the key.

**Commit convention.** `.config/git-conventional-commits.yaml`: `feat`,
`fix`, `perf`, `refactor`, `revert`, `test`, `ops`, `docs`, `merge`, `wip`;
no scopes.

**Docs.** `docs/sync/tools/<tool>.md` of each changed tool (the "What the tool
ships" tables), `docs/sync/tools/mise.md:29` (the row of `helpers.py`),
`CLAUDE.md` "Task scripts" (the list of the `helpers.py` functions) and
"Tests", `docs/design/tools.md` (the top-level keys, `:41-101`; the `[tasks]`
table, `:408-470`).

## Unit contract

Every unit prompt carries, in order: its ruling quoted from this plan, its
owned paths plus "touch nothing outside this list", the facts section, the
plan's shared files, and the return block below. A unit never bumps a version,
never runs a generator, never edits a doc, never adds a dependency the plan
does not list, never commits. A unit deletes with plain `rm`, never `git rm` —
it stages nothing. A unit never writes a lock file — the file a package
manager or a toolchain manager writes to pin what it resolved — with Write,
Edit, `sed` or a script: a lock file changes only as the output of the CLI
that owns it, the command the stack's package-manager conventions name, and
the unit keeps what that CLI wrote. A unit whose manifest change moves a lock
file lists that lock file in its `owns` beside the manifest.

A unit returns exactly this block and nothing else — no file contents, no diff:

    CHANGED: <path> — <one line>            (one per file)
    DECIDED: <what> — <why>                 (choices made inside scope, or none)
    DOCS FALSIFIED: <path> — <passage>      (reported, never edited; or none)
    QUESTION Q<n>: <the question, readable alone>
    OPTIONS Q<n>: <option 1, the recommendation> — <consequence> | <option 2> — <consequence> [| <option 3> | <option 4>]
    WHY Q<n>: <path:line or plan section> — <why the plan does not decide it>

The three QUESTION lines repeat per question, `n` counting from 1 in the
block, with two to four options; a block with no question carries the one
line `QUESTION: none`. A question is a point the plan does not decide and the
unit cannot settle inside its scope; the unit never proceeds on an
assumption.

A unit completes every edit that does not depend on an answer, never builds on
a part an answer can change, then returns all its open questions in one block.
Its edits stay uncommitted in the worktree. The orchestrator asks the user,
records each answer in `decisions`, and resumes the unit with the question ids
and answers; the resumed unit applies them and returns the whole block again.

## Out of scope

- The tasks: no task uses the readers or `tool_projects` in this plan (D2:
  plan 2).
- The engine: `detect` and `check` keep the Go reader; the engine does not
  read `workspace_reader` or run a reader (D2: plan 3).
- The consistency of the tasks (D2: plans 4 and 5).
- A reader for Gradle or swift, and npm or yarn workspaces (D10).

## Parked

- B21: the tasks use the declared projects and the readers, and run once in
  each workspace root (plan 2 of the chain).
- B21: the engine runs the readers in `detect` and `check` with
  `MISE_ENV=<main_env>` and `BOOTSTRAP_HELPERS`, refuses `workspace_reader`
  on the Mac side, and drops the Go reader; then an engine release by hand
  (plan 3 of the chain).
- The consistency of the setup:deps tasks (plan 4):
  `docs/memory/gaps/2026-12-12-setup-deps-consistency-parked.md`.
- The consistency of the gate and test tasks (plan 5):
  `docs/memory/gaps/2026-12-12-gate-test-consistency-parked.md`.

## Launch

This folder is already committed and pushed on the branch it was planned on, so
the run's worktree — cut from the integration branch — can see it.

Run in a fresh context — a fresh session, or a runner that `all` dispatches —
whichever kind the plan is:

/vwf:execute docs/plans/2026-12-12-workspace-readers

or let the queue pick it, by priority:

/vwf:execute next

or run every runnable plan, highest priority first:

/vwf:execute all
