DECISION 2026-12-13 ★4 | repo:bootstrap, backlog:B21, repo/tools/mise,
repo/tools/{node,pnpm,aube,python,flutter,swift,kotlin,android,go,rust},
cli/internal/projects, cli/internal/core, cli/internal/repo | each language
task runs in the declared projects of its tool, else in each folder with its
manifest, with the workspace members collapsed by the reader of the tool;
detect and check run the readers from the clone; setup runs setup:ai in each
run and code:sec last | alt rejected: a root-only fallback, a task with its own
file search, newest majors on --upgrade, a report only with --upgrade, a
migrate script for audit, the scan after setup:deps only, an uncovered-folder
warning of check in this plan

# The tasks use the declared projects, and the engine uses the readers

The user ruled this during the planning and the run of
`docs/plans/2026-12-13-project-tasks` (its decisions D1 to D34). It finishes
B21.

## The plan

- One plan holds the tasks of all languages, the consistency fixes of the two
  parked gap records, and the engine change (D1). A split is only for a real
  dependency: the tasks run with the engine of today. Rejected: a tasks plan
  and an engine plan; five plans.

## The run folders

- A task runs once in each run folder of its tool (D3). With a `projects`
  list of the tool, the run folders are the folders of those projects; the
  root is not added. A declared folder with no manifest name gives one
  warning and is skipped (D20 d).
- Without a list, or with an empty list (D16, which replaces the root-only
  fallback of D2), the run folders are the root and each folder down to 4
  levels of the git file list that holds a manifest name of the tool. In the
  fallback only, a folder with a part `testdata`, `fixtures` or `__fixtures__`
  is skipped (D21 b). Rejected: the root only; no fixture exclusion.
- A tool with a workspace reader replaces each member with its workspace
  root; the reader gets the run folders and each of their parent folders, so
  a declared member whose root is not declared still collapses (D17 b). The
  go tasks never collapse: each `go.mod` folder is its own run folder, and the
  go reader serves only detect and check (D17 a, D19 b).
- `project_folders` matches a name against the git file list, never the file
  system (D18 d). A name with `*` matches a file or folder name
  (`*.xcodeproj`) (D17 e).
- Gradle (kotlin, android): a candidate is a folder with `settings.gradle` or
  `settings.gradle.kts` in the git file list; `gradlew` is never a manifest
  name. Setup and test runs need a `gradlew` that `os.access` finds
  executable, else one warning and a skip; an included build below another
  run folder is dropped with no line (D19 f, g). The ktlint and detekt gates
  skip the gradlew check (D24). A declared Flutter project also gives its
  `android/` folder (D20 e). An android run folder needs an
  `AndroidManifest.xml` below it (D18 g).
- The `ios/` and `android/` folders of a Flutter project belong to flutter:
  kotlin setup, android setup, swift setup and `test:golden:40-swift` skip
  them (D17 f, D18 h, D25); android lint and tests, and the swift, ktlint and
  detekt gates, use them.
- swift searches to depth 4 with the names `Package.swift` and
  `*.xcodeproj`; `*.xcworkspace` is not a name, and no folder inside a bundle
  is a candidate (D20 f, D21 a). swift gets no `requires_found` (D19 d).
- `project_folders` returns its warnings, and each task prints them after its
  header (D23). Rejected: lines before the header.

## The helpers

- `helpers.py` gets `project_folders`, `project_of`, `run_tool`,
  `build_root` and `in_flutter_project` (D13, D17 e, D19 e). Rejected: a copy
  of the code in each task.
- `tool_projects` refuses an absolute folder and a folder with a `..` part
  (review row, wave 3).
- A reader puts its own folder on `sys.path`, and `../../mise/tasks` of its
  file when that folder has no `helpers.py`. The engine sets no
  `BOOTSTRAP_HELPERS` and names no path (D18 b, D19 a).

## Setup

- `--upgrade` means the newest versions within the ranges for all languages;
  it never takes a new major, never edits a range, and never deletes a cache
  or a lockfile (D4). rust runs `cargo update`, flutter `flutter pub upgrade`
  with no `--major-versions` and no clean, android prints one info line. The
  one exception: swift keeps the deletion of the Xcode `Package.resolved`
  with its restore (D17 h). flutter keeps `pod install` (D28). Rejected:
  newest with majors; `pod update`.
- Each `setup:deps` run prints the outdated report in each run folder, as a
  warning only (D5). Rejected: the report only with `--upgrade`.
- The `audit` value of node and go goes, with its code and govulncheck (D6).
  No migrate script removes the key: a `migrate-<name>` script is for a
  replaced tool. migrate.md names `bootstrap config unset`. Rejected: a
  migrate script; keep the values.
- `setup` runs `code:sec` as its last own step in each run, also without
  `--upgrade`; a finding makes it exit with the code of `code:sec` (D7).
  `git:worktree:setup` runs it last too (D19 j, D20 a). A failed `code:sec`
  or member does not stop the next member; the task exits with the largest
  code and prints its done line only on 0 (D17 i, D18 a). Rejected: the scan
  after `setup:deps`; a warning only.
- `setup` runs `setup:ai` in each run, with `--upgrade` only when it has it
  (D8).

## Consistency

- The 13 items of D9: a declared tool that mise cannot find stops
  `setup:deps` with code 1; one header and subheader form (D17 d); one error
  line; a failed tool call exits with its code (a signal is 1); swift prints
  nothing off macOS; one help text for each gate flag; each gate header names
  its tool; `requires_found` on each language task; a lockfile gate for each
  language with a check command; no renumbering; `test:golden --record`
  records, then compares; the `claude_md.deps` lines; the order of the tool
  docs.
- The lockfile gates (D10): `code:lint:91-node`, `code:lint:92-cargo` and
  `code:lint:93-pub`. aube runs `aube install --frozen-lockfile --dry-run`,
  because it refuses `--lockfile-only` (D26). The gates can need the network
  (D19 k). flutter names `mise run setup --upgrade` after an edit of
  `pubspec.yaml` (D27).
- A gate of a module maps each file to the nearest run folder (D11); a
  file-list gate runs in the run folder of each file and skips a file outside
  each run folder (D17 c). Rejected: the nearest manifest.
- A file-list gate keeps `xargs -0` and its exit code, an exception to D9 (4)
  (D29). Rejected: the files as arguments.
- `--debug` passes no verbose flag to the tool (D30); each gate prints
  `drop <file>: outside each run folder` on stderr for each such file (D34).

## The engine

- detect and check run the reader of each catalog tool with
  `workspace_reader`, selected or not, from the clone, through its shebang,
  with `MISE_ENV` set to `main_env` and the input of the scripts plus
  `folders` (D12 1, D17 j). A tool that is not selected gets `"tool"` and
  `{}` as values (D20 h). A reader that fails or prints JSON of a wrong shape
  stops detect and check with code 2 (D12 2).
- The Go reader goes: `Manifests`, `marker`, `IsManifest`, `Members`,
  `stringList`, `goWorkUse`, `Glob` and `globMatch` (D12 3, D20 i). A tool
  with a reader links to the members that its reader gives, so go also links
  through a committed `go.work`; a tool with no reader keeps the link of its
  detect script (D12 4, D17 k). The Mac side refuses `workspace_reader`
  (D12 5). Release level MINOR (D12 9).
- The detect scripts examine the content of the manifest: a manifest that
  only lists workspaces gives `none` (D32): node for a `package.json` with
  workspaces, or a `pnpm-workspace.yaml` or `aube-workspace.yaml` beside it,
  and none of the entry fields (the pnpm and aube detect scripts do not
  change), python for a
  `pyproject.toml` with `[tool.uv.workspace]` and no `[project]`, rust for a
  virtual manifest, flutter for a `pubspec.yaml` with `workspace:` and no
  `lib/`.

## Moved to a new plan

- The uncovered-folder warning of check (D12 6, D22) and the rule that detect
  offers the root as a project beside other projects (D32) are not in this
  plan (D33). The engine must run each detect script one time, in the root,
  and the script reports the project folders of its tool; that new detect
  contract, and the warning on top of it, go into their own plan (gap G2).
  Rejected: a category filter in the engine; the new contract in this plan.
