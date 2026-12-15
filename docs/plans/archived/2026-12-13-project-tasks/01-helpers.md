# U1 — The project helpers of the tasks

- **Read first:** `repo/tools/mise/tasks/helpers.py` (with `tool_projects`,
  `tracked_folders` and `glob_members` of plan 1),
  `repo/tools/<tool>/tasks/workspace_<tool>.py` of plan 1 (the contract of
  `workspaces(root, folders)`), `e2e/repo/tasks/parts_test.go`,
  `e2e/repo/tasks/main_test.go`, `e2e/internal/harness/`.
- **Lazy-load:** `repo/tools/kotlin/tasks/setup-deps-kotlin.py:61-153` (its
  Gradle and Flutter rules), `repo/tools/flutter/tasks/setup-deps-flutter.py`.

## Ruling

> D2: User, 2026-12-12: 'Root fallback'. When [tools.<tool>].projects is
> missing or empty, the task uses the repository root as its one project, and
> only when the root holds the manifest of the tool (the run is the same as
> today). When the list has names, the task uses only those projects; the root
> is not added. A project with folder = "." declares the root. Superseded in
> part by D16: the fallback is each folder with the manifest, not the root
> only.

> D3: User, 2026-12-12 (model settled before plan 1: 'Declared projects',
> 'Native manifests'). A task runs once in each workspace root that the reader
> of its tool returns for its projects, skips each project that is a member of
> a workspace of its tool, and runs once in each other project. A tool with no
> reader (swift, kotlin, android) runs once in each project. Gradle (kotlin,
> android) runs once for each build root: the project folder, else its nearest
> parent folder with settings.gradle or settings.gradle.kts, inside the
> repository. The ios/ and android/ folders of a Flutter project (a folder
> with pubspec.yaml that has a flutter: key or the flutter SDK dependency)
> belong to that project: kotlin, android and swift skip a build root or
> package inside a Flutter project, as setup-deps-kotlin.py does today.
> Superseded in part by D17 (f) and D18 (j).

> D9: User, 2026-12-12: 'Accept all 13'. (1) A declared tool that mise cannot
> find stops setup:deps with exit 1, as `gate_tool` does in the gates; an
> optional helper (cargo-upgrade of cargo-edit, pod) gives one `print_warn`
> line. (2) One header: 'Installing the <Language> dependencies in <folder> ...'
> (folder '.' is written as 'the root'); the report subheader: 'Checking for
> outdated <Language> dependencies in <folder> ...'. (3) One error form:
> `print_error` with the command, the folder and the exit code; no task prints a
> success line (kotlin and android lose theirs). (4) A failed tool call exits
> with the code of that tool; a negative code (a signal) becomes 1; through
> `helpers.run_tool` (D13). (5) swift on a host that is not macOS prints nothing
> and exits 0. (6) One help text for each common gate flag: --all 'check every
> file of the repository', --fix 'fix the problems that the tool can fix',
> --debug 'print each file that the gate drops, on stderr', [files] 'the files
> to check'; the --debug of code:lint:20-dart gets that meaning. (7) Each gate
> header names its tool: 'Linting with <tool> ...'; a format gate says 'Checking
> the format with <tool> ...' without --fix and 'Formatting with <tool> ...'
> with it. (8) Each [tasks] entry of a language task has the `requires_found` of
> its manifest, also code:lint:90-uv, code:lint:45-gomod and the setup tasks of
> node, python and flutter. (9) A lockfile gate for each language with a check
> command (D10). (10) No renumbering; docs/design/tools.md says 'an order
> number; tens by convention'. (11) test:golden --record records, then compares,
> in all tools; android gets the compare. (12)
> `[contributes.claude.claude_md.deps]` lines for node, aube, go, rust and
> android. (13) Each docs/sync/tools/<tool>.md has the order setup, format,
> lint, tests, with the gate rows of kotlin and the outdated behaviour of each
> tool.

> D11: User, 2026-12-12: 'Nearest declared project'. code:lint:10-android,
> 40-go, 45-gomod, 90-uv and the new 91-node, 92-cargo, 93-pub map each file
> of their list with `helpers.project_of` to the nearest folder that is a run
> folder of the tool (D2, D3): a declared project, the workspace root of a
> member, or the root fallback. A file outside each run folder is not checked
> by that gate. The dart gates (code:format:10-dart, code:lint:20-dart), ruff,
> pyrefly, detekt, ktlint, swiftlint and swift-format keep their file lists
> and run in the run folder of each file (the dart gates no longer look only
> at the root).

> D13: Stated at the gate, approved 2026-12-13. helpers.py gets: (a)
> `project_folders(tool`, manifest, reader=None) returns the sorted run
> folders of D2 and D3 as POSIX paths relative to the root ('.' for the root):
> `tool_projects(tool`), else the root fallback when <manifest> is in the
> root; with reader (the module name `workspace_<tool>`), each folder that is
> a member of a workspace that the reader returns for those folders is
> replaced by its workspace root; duplicates go. A reader ValueError stops the
> task with one `print_error` line and exit 2. (b) `project_of(file`, folders)
> returns the deepest folder of <folders> that holds <file> (a path relative
> to the root), else None. (c) `run_tool(*args`, cwd=None, label=None) runs
> mise x -- <args> as helpers.tool does; on a non-zero code it prints the
> error of D9 (3) and returns the code, a negative code changed to 1; the
> caller exits with it. (d) A Gradle helper `build_root(folder`) returns the
> folder of D3 for Gradle, and `in_flutter_project(folder`) tells whether a
> folder is inside a Flutter project; both in helpers.py, used by kotlin,
> android and swift. Superseded in part by D16, D17 (b, e) and D18 (c).

> D14: Stated at the gate. The language tasks have no e2e test today. A new
> package e2e/repo/langtasks: U1 owns its `main_test.go` and a
> `harness_test.go` with a helper that builds a scratch consumer (git
> repository, values folder, the synced tasks of one tool through bootstrap
> sync, or a copy of the task files and `_scripts/`) and a fake bin folder
> first on PATH, where each fake command (pnpm, uv, cargo, go, flutter, swift,
> gradlew, pod) logs its argv and cwd to a file and exits with a code from an
> env var. Each tool unit owns `<tool>_test.go` and examines: the run folders
> (root fallback, declared projects, workspace members skipped), --upgrade
> within the ranges, the report as a warning, the missing tool exit 1, the
> error line and the exit code, and its gates with the file mapping.
> test:60-python runs e2e/repo/langtasks too.

> D16: User, 2026-12-13: Each folder with the manifest, after the correction
> that the root fallback is not the same as today for go, rust, flutter and
> swift, which search below the root. When [tools.<tool>].projects is missing
> or empty, the run folders are each candidate folder (the git filter and the
> depth 4 of plan 1 D8, D17 c, D21: `tracked_folders` over the folders of git
> ls-files) that holds a manifest name of the tool, with the workspace members
> collapsed by the reader of the tool (D3). A projects list replaces the
> fallback. This keeps the search of go, rust, flutter and swift, and node and
> python also find a nested manifest. In this repository the fallback finds
> cli/go.mod, so cli/ is its own go run folder.

> D17: (a) G3: go never collapses a module into a go.work root in the tasks:
> each go module (each go.mod folder) is its own run folder, and the go tasks
> do not call the reader. The go reader serves the links of detect and check
> only. (b) G4: `project_folders` gives the reader the declared folders plus
> each of their parent folders up to and with the root, so a declared member
> whose workspace root is not declared still collapses. (c) G5: a file-list
> gate (dart, ruff, pyrefly, detekt, ktlint, swiftlint, swift-format) skips a
> file outside each run folder of its tool, as the gates of a module do. (d)
> G6: a setup:deps task prints one `print_header`, "Installing the <Language>
> dependencies ...", or with --upgrade "Upgrading the <Language> dependencies
> ..."; each run folder is a `print_subheader` "in <folder> ..." (the root as
> "in the root ..."), and the report of that folder is a second subheader
> "Checking for outdated <Language> dependencies in <folder> ...". This
> follows rule 2 of Task output; D9 (2) is read this way. (e) G7:
> `project_folders(tool`, names, reader=None) takes a tuple of manifest names;
> a name with `*` matches a file or folder name of the folder (for
> `*.xcodeproj`). kotlin and android use ("settings.gradle.kts",
> "settings.gradle", "gradlew"); a Gradle run folder must have an executable
> gradlew, else one `print_warn` line and the folder is skipped. (f) G8:
> android keeps the android/ folder of a Flutter project as a run folder for
> its lint, tests and SDK setup, as today; only kotlin setup skips a build
> root inside a Flutter project (as today, because flutter setup runs that
> Gradle). swift setup skips the ios/ of a Flutter project (flutter setup runs
> pod install). (g) G9: swift uses the names ("Package.swift",
> "`*.xcodeproj`", "`*.xcworkspace`") in each run folder, with the fallback of
> D16 and with a projects list. (h) G10: swift keeps the deletion of the Xcode
> Package.resolved on --upgrade, with its restore on failure: xcodebuild has
> no update command, and the new file stays within the ranges; this is the one
> exception to "never deletes a lockfile" of D4. (i) G11: when code:sec fails,
> setup keeps its exit code, still runs the members, and exits with that code
> at the end (the largest code when a member also fails). (j) G12: detect and
> check run the reader of each catalog tool that has `workspace_reader`,
> selected or not, so an adoption still proposes the members. (k) G13: a tool
> with no reader keeps the evidence-name link of today; the reader output
> replaces it only for a tool with a reader. node links like pnpm or aube
> through the evidence of its package.json in each member folder, as today.
> (l) G14: aube: U4 examines aube install --help; if aube has no
> --frozen-lockfile with --lockfile-only, U4 returns a QUESTION. (m) G15: U2
> deletes the allow entries of `cli/internal/source/notools_test.go` that the
> removed Go reader needed; U13 closes
> docs/memory/gaps/2026-12-13-notools-b21-allow-entries-parked.md. (n) G16: U3
> also owns `e2e/repo/commands/tasks_test.go` and changes TestSetupUpgrade.
> (o) G17: U4 also owns `e2e/repo/selection/selection_test.go` and removes the
> audit value from its expectation. (p) G18: U14 also owns
> `e2e/repo/detect/selection_test.go` and `e2e/repo/config/config_test.go`,
> and updates the expectations that the `requires_found` additions of wave 2
> change. (q) G19: U6 rewrites the deps line of
> repo/tools/flutter/tools.toml:21 for D4.

> D18: (a) G1, G2: setup.py.tmpl keeps the code of a failed code:sec, runs
> each member, and a failed member does not stop the next member; at the end
> it exits with the largest code of code:sec and the members. It prints "Setup
> complete!" only when that code is 0; else one `print_error` line that names
> each failed step. U3 tests a failed code:sec with one member. (b) G8: the
> engine does not set `BOOTSTRAP_HELPERS` and names no path. Each reader
> preamble puts its own folder on sys.path, and, when helpers.py is not in
> that folder (a run from the clone), also the folder ../../mise/tasks of its
> own file (the catalog layout, in the catalog). The tool units U4 (pnpm, aube
> readers), U5, U6, U10 and U11 edit the preamble of their reader; U4 also
> owns repo/tools/pnpm/tasks/ and repo/tools/aube/tasks/. Plan 1 D15 stays
> valid for a caller that sets `BOOTSTRAP_HELPERS`. (c) G3: U1 builds and
> tests `project_folders` with the tuple of names, the fallback of D16 (each
> candidate folder with a name, depth 4, the git filter) and the parent
> folders of D17 (b); its test also covers a nested manifest under the
> fallback. (d) G5: `project_folders` matches a name against the git file list
> (git ls-files --cached --others --exclude-standard, as plan 1 D21 b), never
> the file system; the executable bit of gradlew is the mode that git ls-files
> -s gives (100755), or os.access for an untracked file. (e) G6, G7: in check,
> a folder is covered when it is a run folder or below one; check computes the
> run folders as the tasks do, but collapses members only through a reader,
> for each tool with a reader, so it does not need to name go; a go.work
> member is below no run folder only when it is not a module itself, which a
> go.mod folder never is. (f) G9: `requires_found` takes file names only; the
> swift entries get `requires_found` = ["Package.swift"] plus nothing for
> Xcode (a repository with only an Xcode project keeps the entries, as today),
> and the D12 (6) warning uses the `requires_found` names only. (g) G10: an
> android run folder is a Gradle run folder below which git lists an
> AndroidManifest.xml; a plain JVM Gradle build is not an android run folder.
> (h) G11: in the ios/ folder of a Flutter project, swift setup and
> test:golden:40-swift skip; the swift gates run on its files. In the android/
> folder of a Flutter project, kotlin setup skips; ktlint and detekt run on
> its files. (i) G12: 92-cargo and 93-pub get a
> `[contributes.claude.claude_md.gates]` line, as 91-node does; rust gets the
> table. (j) G13: `go_test.go` asserts that each go.work member stays its own
> run folder. (k) G14: the survey cite for the --upgrade part of setup:ai is
> repo/tools/claude/tasks/setup-ai.py:209-211. (l) G15: U8 also owns
> repo/tools/java/files/.claude/skills/gradle/SKILL.md.tmpl and
> repo/tools/java/files/.claude/skills/gradle/references/conventions.md, and
> changes the passages of the report for D5. (m) G16: U10 also owns
> `e2e/repo/pylib/helpers_test.go` and changes its `tool_value` sample from
> the audit key to another default key of a tool. (n) G17: the decisions doc
> of U13 records D16 to D18 too.

> D19: (a) G1: U1 (wave 1) edits the import preamble of the six reader files
> of plan 1 for D18 (b); the tool units do not edit a reader. U2 moves to wave
> 2 and waits for U1. (b) G2: the go tasks call `project_folders("go`",
> ("go.mod",)) with no reader (D17 a); 10-go.md Edits 1 is read this way. (c)
> G3: in check, a folder is covered when it is a run folder of the tool or
> below one; check uses no reader collapse for this test (this replaces the
> collapse sentence of D18 e). In the go.work example with projects [a], b is
> below no run folder, so check warns. (d) G4: swift gets no `requires_found`
> (as today, repo/tools/swift/tools.toml:78-89), so D9 (8) and the D12 (6)
> warning do not apply to swift; this replaces D18 (f). (e) G5:
> `run_tool(*args`, cwd=None, label=None, mise=True); with mise=False it runs
> the command directly (./gradlew, swift, xcodebuild, pod), with the same
> error line and code. (f) G6: gradlew is never a manifest name; a Gradle
> candidate folder is one with settings.gradle or settings.gradle.kts in the
> git file list, and its run needs a gradlew that os.access finds executable
> on the file system (a Flutter android/.gitignore ignores /gradlew). Without
> it: one `print_warn` line and the folder is skipped; this replaces the
> gradlew part of D17 (e) and D18 (d). (g) G7: a Gradle candidate folder with
> no gradlew below another Gradle run folder (an included build such as
> build-logic/) is dropped with no line. (h) G8: the D12 (6) warning skips a
> folder inside a Flutter project for kotlin. (i) G9: U13 is the docs unit:
> the no-doc-edit rule of the unit contract does not apply to it. (j) G10:
> git:worktree:setup (setup-worktree.py.tmpl) also runs mise run code:sec as
> its last step, with the exit rule of D18 (a); U3 owns it. (k) G11: the three
> lockfile gates can need the network, as 90-uv and 45-gomod do today; a
> commit offline can fail on them. This is accepted. (l) G12: the language
> task folders hold 22 task files and the library xcode.py.

> D20: (a) G3: git:worktree:setup runs code:sec after each of its other steps,
> and prints "Worktree ready!" only when its exit code is 0, as D18 (a). (b) G4:
> U8 also owns `e2e/repo/files/claude_test.go` (gradleKotlinLines) for D18 (l);
> U2 does not own e2e/repo/files/. (c) G5: the verification of U2 excludes the
> tests that U14 updates (the TOML golden of cli/internal/source and
> `e2e/repo/config/config_test.go`); U14 runs them green. (d) G6: a declared
> project whose folder holds no manifest name of the tool gives one `print_warn`
> line in the task and is skipped. (e) G7: for kotlin and android, a declared
> project that is a Flutter project also gives its android/ folder as a Gradle
> candidate. (f) G8: swift uses the names `("Package.swift", "*.xcodeproj")`;
> `*.xcworkspace` is not a name, and no folder inside a .xcodeproj or
> .xcworkspace bundle is a candidate. (g) G10, G11: the D12 (6) warning uses the
> manifest names that the tasks of the tool pass to `project_folders` (and for
> android the AndroidManifest.xml rule of D18 g), not every `requires_found`
> name. (h) G13: for a tool that is not selected, the engine passes "tool" as
> its name and "values" as {}. (i) G14: Manifests and marker of projects.go go
> too. (j) G15: the harness of U1 creates a fake command for each name that the
> caller gives. (k) G16: the decisions doc of U13 records D19 and D20 too.

> D21: User, 2026-12-13: 'Accept both'. (a) G9: swift searches to depth 4, as
> the other tools. setup:deps:swift, test:golden:swift and the swift gates take
> their run folders from
> `project_folders("swift", ("Package.swift", "*.xcodeproj"))` (D20 f), and
> each Xcode step runs once in each run folder. `find_xcodeproj(task,
> folder=None)` of xcode.py returns the one `*.xcodeproj` of the folder (the
> root when folder is None, so the pylib cases of today stay green). This
> corrects D16: swift globs the root only today (setup-deps-swift.py:46-47,
> test-golden-swift.py:41, xcode.py:148). (b) G12: in the fallback only,
> `project_folders` skips each candidate folder that has a path part
> `testdata`, `fixtures` or `__fixtures__`. A declared project is never
> skipped. The D12 (6) warning of the engine skips the same folders. (c) The
> decisions doc of U13 records D21.

## Edits

1. **`helpers.py`** — add `project_folders`, `project_of`, `run_tool`,
   `build_root` and `in_flutter_project` (D13), each with a docstring. A
   reader is imported by its module name from the `_scripts/` folder of the
   task. Do not change another function.
2. **`e2e/repo/tasks/project_helpers_test.go`** (new) —
   `TestProjectHelpers`: the root fallback with and without the manifest in
   the root; a projects list (the root not added); a workspace with two
   members collapsed to its root; a reader `ValueError` (exit 2, one line);
   `project_of` with nested folders (the deepest wins) and a file outside;
   `run_tool` with code 0, 3 and a signal (1); `build_root` with a nested
   subproject; `in_flutter_project`.
3. **`e2e/repo/langtasks/main_test.go`** and **`harness_test.go`** (new) —
   the package and the harness of D14, with one smoke test of the harness.

4. **The reader preambles** — the import preamble of each
   `repo/tools/{pnpm,aube,python,rust,flutter,go}/tasks/workspace_<tool>.py`
   (D18 b, D19 a), with one test case that runs a reader from a copy of the
   clone layout.

Edits 1 and 2 follow D16, D17 (b, e) and D18 (c, d) where they differ from
D13: the tuple of names, the fallback of each folder with a name, the parent
folders, the git file list.

D20 and D21 also change edits 1 to 3: a declared project with no manifest
name gives one `print_warn` line and is skipped (D20 d); for kotlin and
android, a declared Flutter project also gives its `android/` folder as a
Gradle candidate (D20 e); the fallback skips each folder with a path part
`testdata`, `fixtures` or `__fixtures__` (D21 b); the harness creates a fake
command for each name that the caller gives (D20 j). Add a case for each.

## Verification

- `mise x -- go test ./e2e/repo/tasks/ -run TestProjectHelpers` and
  `mise x -- go test ./e2e/repo/langtasks/` are green.
- `mise x -- python -c "import ast,sys; ast.parse(open(sys.argv[1]).read())"
  repo/tools/mise/tasks/helpers.py`
  exits 0.

## Guardrails

- Touch only the owned paths. Follow the unit contract of `index.md` (return
  block, no commit, no doc edit).

## Commit

`feat: add the project helpers of the tasks`
