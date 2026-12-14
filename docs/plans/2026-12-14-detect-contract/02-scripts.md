# U2 — The detect scripts report their project folders

- **Read first:** each of the 23 owned scripts, top to bottom, before you
  edit it. Start with `repo/tools/node/scripts/detect` (the `jq_` helper and
  the D32 check) and `repo/tools/mise/tasks/helpers.py:849-1063` (the fallback
  rules of the tasks: `_MAX_DEPTH`, `_FIXTURE_PARTS`, `_BUNDLE_SUFFIXES`,
  `build_root`).
- **Lazy-load:** `cli/internal/scripts/scripts.go:56-93` (the stdin JSON),
  `cli/internal/core/detect.go:17-21` (the output struct).

## Ruling

> D1: User, 2026-12-14: '(a)'. The output of a detect script keeps result,
> evidence and message, and gets one more key, projects: the list of the folders
> that are projects of the tool, as POSIX paths relative to the root, with '.'
> for the root. Each evidence path is relative to the root. result stays the
> decision for the tool itself (select, offer or mismatch). A script with no
> project concept omits projects or gives []. An old engine ignores the new key
> (Go JSON decoding skips unknown keys). Example of the go script in a pnpm and
> Go monorepo: {"result": "match", "evidence": ["api/go.mod"], "projects":
> ["api"], "message": ""}.

> D2: User, 2026-12-14: 'a, your recommendation'. The engine puts the candidate
> list in the stdin JSON of each detect script as the key folders, the same key
> and list that the workspace readers get today (projects.Candidates: '.' plus
> each folder of git ls-files --cached --others --exclude-standard, without
> .git, .config, node_modules and vendor, sorted). Each script filters the list
> with its own rules and reads only those folders. The engine reads git one time
> and walks no folder. To make detect and the tasks agree, each script that
> reports projects uses the rules of the task fallback (helpers.project_folders,
> repo/tools/mise/tasks/helpers.py:1054-1063): a folder at most 4 levels below
> the root, no path part testdata, fixtures or **fixtures**, and no folder
> inside a .xcodeproj or .xcworkspace bundle. The scripts stay bash.

> D3: User, 2026-12-14: 'yes, approve the table'. A candidate is a folder of the
> D2 list after the D2 filter. node: a candidate with a package.json that passes
> the D32 content check of node/scripts/detect (workspace members pass too).
> python: a pyproject.toml that passes the D32 check. rust: a Cargo.toml with
> [package]. go: a go.mod. flutter: a pubspec.yaml with the Flutter SDK (sdk:
> flutter) that is not workspace-only (the D32 check). swift: a Package.swift or
> a *.xcodeproj. kotlin, android, java: a Gradle build root (a folder with
> settings.gradle.kts or settings.gradle) where a build file of that build
> (*.gradle, *.gradle.kts or libs.versions.toml in the build root or one level
> below it, as the scripts search today) has the plugin text of the tool
> (kotlin: kotlin( or org.jetbrains.kotlin; android:
> com.android.(application|library) or com.android.tools.build; java: any Gradle
> build file); a Gradle module is not a project. pnpm: a candidate with
> pnpm-workspace.yaml; aube: a candidate with aube-workspace.yaml. apko,
> melange, docker: no projects; result comes from the same search as today.
> cloudflare, firebase, gcloud, pulumi, doppler, fnox, github, gitlab, claude:
> no projects; these scripts read the root only, as today. The engine applies no
> filter of its own and no nesting rule across tools: a package.json in api/web/
> is reported even when api/ is a Go project.

> D5: User, 2026-12-14: 'yes, approve the proposal'. (1) detect runs every
> detect script of the clone one time, in the root, as the root pass does today,
> with folders. (2) The offered projects are the union of the projects lists of
> the selected and the offered tools; a folder that repo.toml already declares
> gets no new project, only the missing links. (3) Root (D32 of the
> project-tasks plan): when a tool reports '.', detect offers the root as a
> project beside the other projects; its name follows the rule of today
> (repo_name, else the basename of the root). (4) Each project links to each
> tool that reported its folder; reader members link as today. The RootLinks
> category rule goes away. (5) A script that reports a project gives match or
> mismatch, never none. The engine stops with code 2 for: none with a non-empty
> projects list; a root_only tool with a non-empty projects list; a projects
> path that is absolute, has a '..' part, is not clean, or is not in the folders
> list of the run. The promotion of today (core/projects.go:169-185, a tool that
> is not selected and matches only in a project folder becomes a match) goes
> away, because the script itself gives match. (6) The naming rule of today and
> the writes of --add stay as they are.

> D7: User, 2026-12-14: 'yes, approve the proposal'. (1) A script reads the
> files relative to its working folder. (2) When stdin has no folders key, the
> script uses ["."] and reads only its working folder. (3) Under the old engine,
> which runs each script in the root and in each candidate folder and ignores
> projects, each script then does what it does today, folder by folder. (4) One
> plan, with no catalog split; no change to cli/VERSION by hand (the release
> workflow writes it). (5) With the new engine the working folder is the root,
> and folders is always present.

> D8: User, 2026-12-14: 'a, your recommendation', after the answer that the tool
> scripts of repo/tools/<tool>/scripts/ are bash (all 30 start with
> #!/usr/bin/env bash; only the tasks are Python since B30). Each script that
> reads folders copies the jq_ helper of repo/tools/node/scripts/detect:22-29:
> the jq of PATH, else mise x jq@latest -- jq. The engine changes nothing for
> this.

> D13: User, 2026-12-14: 'accept all nine'. (1) Each script builds its JSON
> output with jq_(--args), so a " or a \ in a folder name is escaped; git
> ls-files -z gives no folder name with a line break to the engine list (the
> engine refuses one). (2) When git ls-files fails, the engine keeps the warning
> of today and passes folders: ["."], so each script reads the root only. (3)
> apko, melange and docker keep the search of today: the candidates at depth 0
> or 1 (the root and one level down), not the 4 levels of D2; they are not
> project tools. (4) With no folders key, apko, melange and docker keep find
> -maxdepth 2 from the working folder, so nothing changes under the old engine.
> (5) pnpm: result mismatch when any candidate has aube-workspace.yaml, else
> match when a candidate has pnpm-workspace.yaml; its projects are the folders
> with pnpm-workspace.yaml. A mismatch tool counts in the D5 (2) union and in
> the D4 warnings only when it is selected. (6) kotlin, android, java: Gradle
> files with the plugin text but no settings.gradle(.kts) in any candidate give
> match with no projects; the tool is still offered, and the tasks need a
> settings file for a run folder (build_root). (7) A declared project deeper
> than 4 levels or below testdata/fixtures/**fixtures** is an accepted edge
> case: check gives the link warning for it, and detect adds no link for it. (8)
> The nesting rule of reader members stays as today (core/projects.go:51-58,
> :80-84): a reader member inside a listed project is not offered. (9) A new
> engine with an old cache clone is accepted, with no guard; the docs say: when
> check warns about each link after an engine update, run bootstrap sync (it
> fetches the clone).

> D15: User, 2026-12-14: '1a and 2a, your recommendations'. (1) Gap 1 (a): this
> repository tracks repo/tools/aube/files/aube-workspace.yaml and
> repo/tools/pnpm/files/pnpm-workspace.yaml, so detect here offers aube and pnpm
> with those folders and exits 1. This is accepted: no exclude list. K1 accepts
> exit 0 or 1 for detect; check must exit 0. (2) Gap 2 (a): when the root name
> (repo_name, else the basename of the root) is already the name of a project in
> another folder, the root gets the name root. When root is also in use, detect
> gives one warning that names the conflict, offers no root project, and tells
> the user to run bootstrap config set projects.<name>.folder . (with <name> a
> free name of their choice). In this repository [projects.bootstrap] has folder
> cli, so the root (the Go module of e2e/) is offered as root, with the link go.

> D16: (3) Under an old engine (no folders key), kotlin, android and java keep
> find -maxdepth 2 from the working folder, as apko, melange and docker do (D7
> (2), D13 (4)). With the new engine, the search one level below a Gradle build
> root reads the folders list, not find. (4) U6 also owns e2e/repo/config/ (its
> cases run check, which changes with D4).

> D17: Rulings review round 3, gaps 1 and 3-6 (fixed without a question). (1)
> D15 (1) is corrected by D13 (5): this repository also tracks
> repo/tools/aube/files/aube-workspace.yaml, so pnpm gives mismatch here; pnpm
> is not selected here, so it counts nothing. detect here offers aube with the
> folder repo/tools/aube/files and exits 1; K1 stays as written. (3) D13 (1) is
> corrected: the engine does not refuse a folder name with a line break.
> projects.Folders (cli/internal/projects/projects.go:167-185) splits git
> ls-files -z on NUL, the stdin JSON carries the name escaped, and jq_escapes
> it in the output. No new refusal. (4) D13 (8) wins over D5 (2): a folder that
> is a reader member of a workspace root that repo.toml declares or that this
> run offers is not offered as its own project, also when a script reports it in
> projects; it links through the reader as today. This agrees with D4 (3) (a
> member is covered by its workspace root) and with helpers.project_folders,
> which replaces a member with its workspace root. (5) D15 (2) 'in use' means
> the name of a project that repo.toml declares or that this run proposes for
> another folder. The other folder keeps its name; the root gets root, then the
> D15 (2) warning. (6) This plan also requires
> docs/plans/2026-12-13-engine-agnostic-catalog, because its U3 also owns
> docs/design/cli.md, docs/design/tools.md and CLAUDE.md. The priority becomes
> 50 (10 + 40), so the two plans never run at the same time.

> D19: User, 2026-12-14: 'accept all seven'. Rulings review round 4. (1) U3: in
> the TestReaders pnpm case the root has pnpm-workspace.yaml, so the root is
> offered; apps/web is not offered as its own project and links through the
> reader (D17 (4)). (2) node has no reader of its own: for the D4 coverage and
> the links, node uses the workspace reader of the selected package manager
> (pnpm or aube), as its tasks do (repo/tools/node/tasks/setup-deps-node.py:34).
> A member of such a workspace root is covered for node, and links to node
> through that reader. (3) A run folder of kotlin, android and java (D4 (2),
> (3)) also includes the Gradle build root of a declared folder and the android/
> folder of a declared Flutter project, as helpers.project_folders maps them
> (repo/tools/mise/tasks/helpers.py:1020-1027). The Gradle scripts skip each
> folder inside a Flutter project, as skip_flutter does
> (docs/sync/tools/android.md:24). (4) The fix text of the D15 (2) warning is:
> bootstrap config set repo.projects.<name>.folder . (a key starts with its file
> segment, docs/design/cli.md:1008-1009). (5) A folder name with a line break:
> the scripts read the folders list line by line, so they never examine such a
> folder. This is an accepted edge case; no change. (6) The 4-level limit of D2
> applies to the Gradle build root only; the search for build files one level
> below it reads the full folders list, as the tasks do. (7) The decisions doc
> of U5 also records D15 (2), D17 (4) and D18.

> D20: User, 2026-12-14: 'yes, approve both generic forms'. This replaces the
> engine parts of D19 (2) and (3), which named tool knowledge in the engine
> (CLAUDE.md: the engine knows no tool except mise and git). (a) Gap 3: the
> stdin JSON of each detect script gets one more key, declared: the folders of
> the declared projects of the tool ([tools.<tool>].projects mapped through
> repo.toml), [] when none; check and detect both pass it. A script can report a
> declared folder in projects when that folder maps to a folder that the script
> found: the Gradle scripts (kotlin, android, java) report a declared module
> folder whose build root they found, and a declared Flutter project whose
> android/ folder they found. The engine only compares folder names. The Gradle
> scripts still skip each folder inside a Flutter project (D19 (3), second
> sentence). With no declared key (old engine), a script uses []. (b) Gap 2: for
> coverage and links, the engine uses each reader that ran in this run, not only
> the reader of the tool. A reported folder is covered (D4 (3)) when it is a
> member of a reader workspace whose root is a declared project of the tool. A
> declared project has no link warning (D4 (2)) when it is the root of a reader
> workspace with a member that the tool reports. detect links a tool to an
> offered or declared workspace root by the same rule. The engine names no tool
> for this; it runs the readers of the selected tools as today.

## Edits

1. **The 14 scripts that read `folders`** — node, python, rust, go, flutter,
   swift, kotlin, android, java, pnpm, aube, apko, melange and docker:
   - Replace `cat > /dev/null` with a read of stdin, and read `folders` with a
     copy of the `jq_` helper of `node/scripts/detect` (D8). With no `folders`
     key, use `["."]` (D7).
   - Filter the list with the D2 rules: at most 4 levels below the root, no
     path part `testdata`, `fixtures` or `__fixtures__`, no folder inside a
     `.xcodeproj` or `.xcworkspace` bundle. Read each file relative to the
     working folder, with the folder as a prefix (`.` gives no prefix).
   - The 11 project tools (node, python, rust, go, flutter, swift, kotlin,
     android, java, pnpm, aube) report `projects` per D3. Keep the D32 checks.
     `result` is `match` when the list is not empty, and for pnpm `mismatch`
     as today; never `none` with a project (D5 (5)).
   - apko, melange and docker give no `projects`. Their `result` keeps the
     search of today, over the filtered candidates where today they use
     `find -maxdepth 2` from the working folder; their evidence paths are
     relative to the root.
   - Each evidence path is relative to the root (D1).
   - Build the output JSON with `jq_` (`--args`), so each path is escaped
     (D13 (1)). apko, melange and docker read the candidates at depth 0 or 1,
     and with no `folders` key keep `find -maxdepth 2` (D13 (3), (4)). pnpm
     and the Gradle tools follow D13 (5) and (6). With no `folders` key,
     kotlin, android and java keep `find -maxdepth 2`; with `folders`, the
     search one level below a build root reads that list (D16 (3)). The
     Gradle scripts skip each folder inside a Flutter project, and report a
     folder of the `declared` key that maps to a build root or a Flutter
     `android/` folder that they found (D20 (a)).
2. **The 9 scripts that read the root only** — claude, cloudflare, doppler,
   firebase, fnox, gcloud, github, gitlab, pulumi: no change of logic and no
   `projects`. Correct the comment of lines 2-3, which says that the engine
   runs the script in the root and in each project folder: the engine runs it
   one time, in the root.
3. **Each script** — the comment of lines 2-3 tells the new contract in one or
   two lines: one run in the root, `folders` in stdin, `projects` in the
   output, the fallback `["."]` of an old engine. The `emit()` function prints
   `projects` as a JSON list of strings when the script has projects.

## Verification

- `mise x -- mise run code:format --all` (the unit gate) and
  `mise x -- mise run code:lint --all` (ShellCheck) pass on the 23 scripts.
- For each project tool, run the script by hand in a scratch git repository
  with a root project and a project two levels down, once with `folders` in
  stdin and once without it (the old engine), and compare the output with D1
  and D3.

## Guardrails

- Touch only the 23 owned scripts. The e2e cases are U3's; the engine is
  U1's.
- A folder name can hold a space: quote each path, and read the list with
  `jq_ -r '.folders[]'` into an array with `while IFS= read -r`.
- Keep `#!/usr/bin/env bash` and `set -euo pipefail` as each script has it.
- Delete with `rm`, never `git rm`.

## Commit

`feat: the detect scripts report their project folders`
