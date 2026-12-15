# U13 — Docs

- **Read first:** the vwf `docs-sync` skill, `docs/sync/index.md`
  ("Files that bootstrap no longer ships"), `docs/sync/migrate.md`,
  `docs/sync/tools/{node,pnpm,aube,python,flutter,swift,kotlin,android,go,rust,mise,claude-tool}.md`,
  `docs/design/tools.md:430-445`, `docs/design/cli.md` ("The projects of
  detect"), `docs/design/bootstrap-config.md:469-493, 585-596`, `CLAUDE.md`
  ("Task scripts", "Tests").
- **Lazy-load:** `docs/memory/decisions/2026-11-16-requires-found-any-of.md`
  (the form of a decisions doc).

## Ruling

> D1: User, 2026-12-12: 'Yes, one plan', after 'I don't want too many plans, I
> still have to run them manually. Only split plans when they are required'
> and 'why these 2 plans, why not 1?'. One plan holds the tasks (B21 for all
> language tasks), the consistency fixes of the two parked records, and the
> engine change. The engine rule (engine folder, release by hand, catalog
> folder) needs a split only when a catalog change needs the new engine; here
> the tasks run with the engine of today.

> D6: User, 2026-12-12: 'Remove them'. The audit key of [tools.node] and
> [tools.go] goes away: its question, its default, its comment, the code of
> setup-deps-node.py:72-90 and setup-deps-go.py:94-end that runs pnpm/aube
> audit or govulncheck, and govulncheck as a tool of the go tool. Correction
> at the gate (2026-12-13, user approved the shape with it): a migrate-<name>
> script is for a tool that replaces an older tool
> (cli/internal/source/inventory.go:26-32), so no script removes the key. No
> local consumer sets audit. A consumer with the key gets the unknown-key
> error of the sync; migrate.md names the fix bootstrap config unset
> tools.<tool>.audit.

> D9: User, 2026-12-12: 'Accept all 13'. (1) A declared tool that mise cannot
> find stops setup:deps with exit 1, as `gate_tool` does in the gates; an
> optional helper (cargo-upgrade of cargo-edit, pod) gives one `print_warn`
> line. (2) One header: 'Installing the <Language> dependencies in <folder>
> ...' (folder '.' is written as 'the root'); the report subheader: 'Checking
> for outdated <Language> dependencies in <folder> ...'. (3) One error form:
> `print_error` with the command, the folder and the exit code; no task prints
> a success line (kotlin and android lose theirs). (4) A failed tool call
> exits with the code of that tool; a negative code (a signal) becomes 1;
> through `helpers.run_tool` (D13). (5) swift on a host that is not macOS
> prints nothing and exits 0. (6) One help text for each common gate flag:
> --all 'check every file of the repository', --fix 'fix the problems that the
> tool can fix', --debug 'print each file that the gate drops, on stderr',
> [files] 'the files to check'; the --debug of code:lint:20-dart gets that
> meaning. (7) Each gate header names its tool: 'Linting with <tool> ...'; a
> format gate says 'Checking the format with <tool> ...' without --fix and
> 'Formatting with <tool> ...' with it. (8) Each [tasks] entry of a language
> task has the `requires_found` of its manifest, also code:lint:90-uv,
> code:lint:45-gomod and the setup tasks of node, python and flutter. (9) A
> lockfile gate for each language with a check command (D10). (10) No
> renumbering; docs/design/tools.md says 'an order number; tens by
> convention'. (11) test:golden --record records, then compares, in all tools;
> android gets the compare. (12) `[contributes.claude.claude_md.deps]` lines
> for node, aube, go, rust and android. (13) Each docs/sync/tools/<tool>.md
> has the order setup, format, lint, tests, with the gate rows of kotlin and
> the outdated behaviour of each tool.

> D12: User, 2026-12-12: 'Accept all 9' (item 7 corrected as D6). (1) detect
> and check run the reader of each selected tool that has `workspace_reader`,
> from the clone, through its shebang, with `MISE_ENV` set to the `main_env`
> of the catalog and `BOOTSTRAP_HELPERS` set to the clone folder of
> repo/tools/mise/tasks/ (which holds helpers.py), with the stdin JSON of plan
> 1 D9 (b) plus folders: the candidate folders of projects.Folders, '.'
> included. (2) A reader that exits non-zero or prints JSON that is not of the
> D9 shape stops detect and check with code 2 and the stderr line of the
> reader. (3) The Go reader goes away: IsManifest, Members, stringList,
> goWorkUse, Glob, globMatch of cli/internal/projects/projects.go and their
> tests, and their callers in core/projects.go and repo/projects.go; Folders
> stays. (4) A tool links to the members that its own reader returns, in place
> of the evidence-name rule, so go also links through a committed go.work. (5)
> The Mac side refuses the `workspace_reader` key. (6) check warns about each
> folder with the manifest of a tool (the `requires_found` names of the tool)
> that no run folder of the tool covers, when the tool has a projects list;
> the warning names the folder and bootstrap detect --add. (7) see D6. (8)
> migrate.md gets an item: run bootstrap detect --add, so the tasks use the
> declared projects. (9) Release level MINOR. Superseded in part by D17 (j, k)
> and D18 (b, e, f).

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

1. Run `/vwf:docs-sync` over the branch delta; apply its findings and each
   `DOCS FALSIFIED:` line of U1 to U11.
2. Each `docs/sync/tools/<tool>.md`: the order of D9 (13), the run folders,
   `--upgrade`, the report, the new gates, the removed `audit`.
3. `docs/sync/migrate.md`: the items of D6 and D12 (8).
4. `docs/design/tools.md`: the number rule of D9 (10), and the
   `workspace_reader` key as the engine now reads it.
5. `docs/design/cli.md` and `docs/design/bootstrap-config.md`: detect and
   check with the readers, the new warning, "the tasks use the projects".
6. `CLAUDE.md`: the new helpers, `e2e/repo/langtasks` in "Tests", the
   setup steps.
7. `docs/memory/decisions/2026-12-13-project-tasks.md` (new): D1 to D7, D11, D12
   and D16 to D21, with the rejected options.
8. The two parked gap records: mark each closed by this plan, with one line.

## Verification

- `mise x -- mise run code:format --all` and `mise x -- mise run code:lint
  --all`
  are green.

## Guardrails

- Do not edit `repo/`, `cli/`, `e2e/` or the synced bootstrap section of
  `CLAUDE.md`. Follow the unit contract of `index.md` (return block, no commit).
  D19 (i): the no-doc-edit rule does not apply to
  U13.

## Commit

`docs: the tasks use the declared projects`
