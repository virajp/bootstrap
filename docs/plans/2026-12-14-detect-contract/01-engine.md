# U1 — The engine runs each detect script one time in the root

- **Read first:** every file you edit, top to bottom, before you edit it:
  `cli/internal/core/detect.go`, `cli/internal/core/projects.go`,
  `cli/internal/projects/projects.go`, `cli/internal/projects/readers.go`,
  `cli/internal/repo/projects.go`, `cli/internal/scripts/scripts.go`,
  `cli/internal/cli/select.go` (detect), and their tests.
- **Lazy-load:** `docs/design/cli.md` ("The projects of `detect`", "The JSON
  contract"), `cli/internal/core/state.go:217-262` (the script input),
  `cli/internal/source/notools_test.go` (`TestEngineNamesNoTool`).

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

> D6: User, 2026-12-14: 'a, your recommendation'. This plan requires
> docs/plans/2026-12-13-engine-agnostic-engine, so its priority is 40 (10 + 30).
> It runs after the engine plan and builds on its changed core/detect.go and
> scripts runner; it does not wait for the engine release or for
> docs/plans/2026-12-13-engine-agnostic-catalog.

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

The line numbers are from 2026-12-14, before the engine-agnostic-engine plan
(D6) changed `cli/`. Find each function by its name.

1. **`cli/internal/scripts/scripts.go`** — the detect input gets the key
   `folders` (the list of `projects.Candidates`, the same list the readers
   get, `cli/internal/projects/readers.go:38-45`). Reuse the field the readers
   use; do not add a second form. The detect job runs one time, in the root
   (`Dir` empty). When `git ls-files` fails, keep the warning of today and
   pass `["."]` (D13 (2)).
2. **`cli/internal/core/detect.go`** — the result struct (`:17-21`) gets
   `Projects []string` (JSON key `projects`). `Result` (`:197-222`) refuses
   with code 2, with a message that names the tool and the path, the outputs
   of D5 (5): `none` with a non-empty `projects`; a `root_only` tool with a
   non-empty `projects`; a path that is absolute, has a `..` part, is not
   clean (`path.Clean` differs), or is not in the `folders` list of the run.
3. **`cli/internal/core/projects.go`** — remove the walk of `:88-121` (the
   depth loop, the `languages` filter of `:89-94`, `matchIn` and `runIn` for
   detect), the root rule of `:128-138` that offers the root only when nothing
   is found, and the promotion of `:169-185`. Build the offered projects per
   D5 (2)-(4): the union of the `projects` lists of the selected and the
   offered tools, plus the reader members as today (`:62-86`, with their nesting
   rule,
   D13 (8)); a `mismatch` tool counts only when it is selected (D13 (5)); skip a
   folder
   that `repo.toml` already declares (keep its missing links); name each new
   project with the rule of today (`:140-156`; the root gets `repo_name`, else
   the basename of the root; when that name is in use for another folder, the
   root gets `root`; when `root` is in use too, one warning names the conflict
   and the `bootstrap config set repo.projects.<name>.folder .` fix, and no root
   project is offered, D15 (2)). `links()` (`:296-342`): each project links to
   each tool that reported its folder, plus the reader members as today; no
   `RootLinks`; a `root_only` tool gets no link, as today.
4. **`cli/internal/projects/projects.go`** — remove what no caller uses after
   edit 3: `MaxDepth`, `Depth`, `InFolder`, `RootLinks`, and `Inside` when no
   caller is left. `Folders` and `Candidates` stay.
5. **`cli/internal/repo/projects.go`** — `projectLinks` (`:53-146`) per D4:
   run the detect script of each selected tool with a detect script and a
   non-empty projects list one time, in the root, with `folders`; give the
   link warning of today (`:142`, the same text) for a listed project whose
   folder is not in the script's `projects` and is not a reader member of the
   tool; give the uncovered warning of D4 (3) with its exact text. A script
   that fails or prints an output that edit 2 refuses is code 2, as today.
   Put the `declared` key in the stdin of each script, in check and in
   detect (D20 (a)). Coverage and links use each reader that ran, not only
   the reader of the tool (D20 (b)); the engine names no tool for this.
6. **`cli/internal/cli/select.go`** — the JSON shape of `detect --json`
   (`detectJSON`, `:85-89`) stays; only its content follows the new rules.
   Change the code only if an edit above needs it.
7. **Tests in `cli/`** — change or replace `TestDetectProjects`,
   `TestDetectRootProject`, `TestDetectNoRootProject`,
   `TestDetectReaderFails` (`core/projects_test.go`), `TestInFolder`,
   `TestInside` (`projects/projects_test.go`), `TestProjectLinks` and
   `TestProjectLinksReaderFails` (`repo/projects_test.go`), `TestInputJSON`
   and `TestRun` (`scripts/scripts_test.go`) and `TestDetectJSON`
   (`cli/writejson_test.go`), so they examine the new rules. Add unit cases
   for: the root beside another project; a project inside a project of
   another tool; each code 2 output of edit 2; the uncovered warning and its
   absence for a tool with no projects list; a reader member covered through
   its declared workspace root.

## Verification

- `mise x -- mise run code:format --all` (the unit gate).
- `cd cli && mise x -- go vet ./... && mise x -- go test ./...` passes.
- `TestEngineNamesNoTool` passes: no new string literal names a tool or a
  category.
- `grep -rn 'MaxDepth\|RootLinks\|InFolder' cli/internal` finds nothing.

## Guardrails

- Touch nothing outside `cli/`. The e2e cases are U3's; the detect scripts
  are U2's.
- Name no tool, no category and no manifest name in the engine (CLAUDE.md,
  "The engine is a platform").
- Do not edit `cli/VERSION`.
- Delete with `rm`, never `git rm`.

## Commit

`feat: detect runs each detect script one time in the root`
