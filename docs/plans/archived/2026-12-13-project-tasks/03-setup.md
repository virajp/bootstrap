# U3 — The setup orchestrator

- **Read first:** `repo/tools/mise/tasks/setup.py.tmpl`,
  `repo/tools/mise/tasks/code-sec.py`, `repo/tools/claude/tasks/setup-ai.py`
  (its `--upgrade` part), the entry of `setup/_default.py` in
  `repo/tools/mise/tools.toml`.
- **Lazy-load:** `e2e/repo/commands/` (the setup case), `CLAUDE.md` "Task
  output".

## Ruling

> D4: User, 2026-12-12: 'Within the ranges for all'. --upgrade updates the
> lockfile to the newest versions that the ranges of the manifest allow. It
> never takes a new major, never edits a range, never deletes a cache or a
> lockfile. node: as today. python: uv sync --upgrade (as today). swift: as
> today. go: as today (minor and patch; a major is a new module path). rust:
> cargo update (cargo upgrade --incompatible goes away). flutter: flutter pub
> upgrade without --major-versions and without the clean of caches and
> lockfiles. kotlin: as today (refresh the dependencies, write new lockfiles).
> android: prints one `print_info` line that the SDK packages have nothing to
> upgrade.

> D7: User, 2026-12-12: 'Remove them but I want the audit (code:sec) to run
> after every setup (even if there's no package upgrade being done). This is
> important to detect any vulnerable package being installed.' and 'Yes, last
> step, all three, exit 1'. The setup orchestrator runs mise run code:sec as
> its last own step: after setup:ai, before the members, with and without
> --upgrade. All three scanners run (gitleaks, grype, osv-scanner). A finding
> makes setup exit with the code of code:sec, after all install steps. Each
> member runs its own setup and so its own scan.

> D8: User, 2026-12-12: 'setup:ai not only installs but upgrades as well.
> While install part must happen during setup, upgrade must be done only with
> flag --upgrade'. setup-ai.py already separates the parts (install and
> uninstall always, marketplace and plugin update only with --upgrade). The
> setup orchestrator runs setup:ai in each run when the task exists, and
> passes --upgrade only when setup has it; the comment 'It updates the
> plugins, so only on request' goes.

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

## Edits

1. **`setup.py.tmpl`** — run `setup:ai` in each run when the task exists,
   with `*upgrade` (D8); then, as the last own step before the members,
   `mise run code:sec`; its code and the codes of the members decide the exit
   of `setup`, as D18 (a) says (D7).
2. **`repo/tools/mise/tools.toml`** — only if the `setup` entry describes its
   steps; keep the rest.
3. **`e2e/repo/commands/setup_scan_test.go`** (new) — with stub tasks: plain
   `setup` runs `setup:ai` without `--upgrade` and then `code:sec`; with
   `--upgrade` both get it where D7 and D8 say; a `code:sec` that exits 1
   makes `setup` run its one member and then exit 1, with no "Setup
   complete!" line (D18 a).

4. **`e2e/repo/commands/tasks_test.go`** — change `TestSetupUpgrade` for D8
   (D17 n).
5. **`setup-worktree.py.tmpl`** — run `mise run code:sec` after each other
   step, and print "Worktree ready!" only when its exit code is 0 (D19 j,
   D20 a). Add a case to `setup_scan_test.go`.

## Verification

- `mise x -- go test ./e2e/repo/commands/ -run Setup` is green.

## Guardrails

- Touch only the owned paths. Follow the unit contract of `index.md` (return
  block, no commit, no doc edit).

## Commit

`feat: setup runs code:sec last and setup:ai in each run`
