# U5 — Docs

- **Read first:** the vwf `docs-sync` skill; `docs/design/cli.md:790-794`,
  `:857-931`, `:1157-1167`, `:1490-1530`, `:2134-2137`, `:2390-2391`;
  `docs/design/tools.md:311-318`, `:504-517`;
  `docs/design/bootstrap-config.md:486-490`, `:591-595`;
  `docs/design/repo.md:215-216`, `:578-581`; `docs/sync/index.md:383-384`,
  `:720-721`; `docs/sync/vwf.md:40`, `:69-70`; `docs/sync/migrate.md` (the
  last item, M73); CLAUDE.md "Tests" (the detect cases); each
  `docs/sync/tools/<tool>.md` passage on `bootstrap detect` and its
  `scripts/detect` row (the list is in the facts of `index.md`).
- **Lazy-load:** `docs/memory/decisions/2026-12-13-project-tasks.md` (the form
  of a decisions doc, and its G2 passage at `:144-150`).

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

> D4: User, 2026-12-14: 'yes, approve the proposal'. (1) check runs the detect
> script of each selected tool one time, in the root, with folders; this
> replaces the run in each project folder. Both warnings below need a projects
> list, so check runs the script only for a selected tool with a detect script
> and a non-empty [tools.<tool>].projects list (a root_only tool has no list).
> (2) The link warning, as today: a project of [tools.<tool>].projects whose
> folder is not in the projects list of the script and is not a member of a
> reader workspace of the tool; the text of today stays. (3) The uncovered
> warning, new (D12 (6) of the project-tasks plan): a folder in the projects
> list of the script that no run folder of the tool covers. A run folder is the
> folder of a declared project of the tool, or a reader workspace root of the
> tool that holds the folder as a member and is itself the folder of a declared
> project of the tool. The text: 'the detect script of <tool> reports the
> project folder <folder>, but no project of [tools.<tool>].projects in
> <tools file> covers it - run bootstrap detect --add' ('<folder>' is 'the root'
> for '.'). (4) The uncovered warning applies only when the tool has a non-empty
> projects list. (5) Both are warnings (code 0), as the link warning today. A
> script that fails, or prints an output that D5 (5) refuses, stays code 2.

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

> D10: Stated at the gate, approved 2026-12-14. docs/sync/migrate.md gets a new
> item M74: detect offers the root beside other projects and a project in a
> folder of another project, and check warns about a project folder that no
> declared project covers; the fix is bootstrap detect --add. A contract change
> needs a migrate.md item (memory rule 'Migrations needed').

> D11: Stated at the gate, approved 2026-12-14. execution teams (the edit units
> and the wave reviewer can send messages to each other); model opus for each
> unit. Release level MINOR for bootstrap: new detect and check behaviour,
> nothing breaks for users. consent.merge true, end_all_run false. After
> landing: A1 the self-sync, A2 the archive of
> docs/plans/2026-12-13-project-tasks (its last gap G2 moves to this plan
> through gaps_of), A3 the archive of this folder only when it has no open gap.

> D12: Stated after the gate, from the folder template (the two fixed final
> units: docs, then gates, each in its own wave after the review). The gate
> showed the docs unit in wave 2 and no gates unit; the folder puts Docs U5 in
> wave 4 and Gates U6 in wave 5. U6 also owns the test expectations outside
> e2e/repo/detect/ that the new detect output changes (e2e/repo/selection/,
> e2e/repo/migrate/, e2e/repo/sync/); a break in another file is a QUESTION.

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

> D18: User, 2026-12-14: 'a, your recommendation'. Round 3, gap 2. Today detect
> runs every script in each project folder, so a tool with no project concept
> can have a link (for example pulumi -> devops in 95octane/devops, claude ->
> common, service, web, worker and console in 95octane/backend). After this
> plan, check gives the D4 (2) link warning (code 0) for each such link, as for
> any stale link; check adds no exception. Item M74 (D10) also tells the user:
> remove the projects list of each tool with no project concept (the tools that
> D3 gives no projects: apko, melange, docker, cloudflare, firebase, gcloud,
> pulumi, doppler, fnox, github, gitlab, claude), with bootstrap config unset
> tools.<tool>.projects; such a tool is a root tool.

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

1. Run `/vwf:docs-sync` over the branch delta, and apply its findings, each
   `DOCS FALSIFIED:` line of U1, U2 and U3, and the passages listed under
   **Read first**.
2. **`docs/design/cli.md`** — "The projects of `detect`" tells the new
   contract: one run in the root with `folders`, the `projects` key, the code
   2 outputs, the root beside other projects (and the name `root` when the
   root name is in use, D15 (2)), the links, no walk, no depth, no
   category rule; the `check` stage `project-links` and its two warnings
   (D4).
3. **`docs/design/tools.md`** — a section on the detect script contract: the
   stdin keys (`folders` included), the output keys (`projects` included),
   the D2 filter as the rule of the catalog scripts, the old-engine fallback
   (D7).
4. **`docs/sync/migrate.md`** — the new item M74 (D10), with the removal of
   the projects list of each tool with no project concept (D18).
5. **`docs/sync/tools/<tool>.md`** — the detect passage of each of the 23
   tools that the new script changes.
6. **`CLAUDE.md`** — only the own text below `bootstrap:end`: the detect
   cases of "Tests".
7. **`docs/memory/decisions/2026-12-14-detect-contract.md`** — the new
   decisions doc: the reversals of the Goal, D1-D8, D13, D15 (2), D17 (4),
   D18 and D19, and their
   rejected alternatives.
8. **`docs/design/cli.md`** ("The config file" or the check output) — the
   note of D13 (9): when check warns about each link after an engine update,
   run `bootstrap sync`.

## Verification

- `mise x -- mise run code:format --all` and
  `mise x -- mise run code:lint --all` pass.
- `grep -rn 'only when no project\|4 levels\|languages category' docs/design`
  finds no passage that the new contract falsifies.

## Guardrails

- Do not edit the synced bootstrap section at the top of `CLAUDE.md` (above
  `bootstrap:end`).
- Write in ASD-STE100, as the docs of this repository do.

## Commit

`docs: the detect contract`
