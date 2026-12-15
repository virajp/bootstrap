DECISION 2026-12-14 ★4 | repo:bootstrap, cli/internal/core,
cli/internal/projects, cli/internal/repo, cli/internal/scripts,
repo/tools/*/scripts/detect | detect and check run each detect script one time,
in the root, with the candidate folders and the declared folders of the tool;
each script reports the project folders of its tool; the engine walks no
folder; detect offers the root beside other projects; check warns about a
reported folder that no declared project covers | alt rejected: one JSON line
for each folder, a second projects script, a git call in each script, Python
detect scripts, the engine nesting rule, the promotion of a folder-only match,
an engine that maps a Gradle build root, a Flutter android/ folder or the
package manager of node

# The detect scripts report the projects, and the engine walks no folder

The user ruled this during the planning and the run of
`docs/plans/2026-12-14-detect-contract` (its decisions D1 to D21 and its gap
G1). It takes the gap G2 of `docs/plans/2026-12-13-project-tasks` (see
`2026-12-13-project-tasks.md`, "Moved to a new plan"). The user: "Detect is
done by scripts so it will be applied at tool level and not in the engine";
"engine must always run in the root folder and the script can decide whether
or not it needs to probe child folder".

## The reversals

- The root is no longer offered only when no other project is found: when a
  script reports `.`, detect offers the root beside the other projects (D32 of
  the project-tasks plan, D5 3).
- The 4-level walk of the engine over the tools of the category `languages`
  goes away, with `projects.MaxDepth`, `projects.InFolder` and the promotion of
  a tool that matches only in a project folder (D5 5).
- The `RootLinks` rule goes away: the root no longer links only to the tools of
  the categories `languages` and `package-managers` (D5 4).

## The contract of a detect script

- The output keeps `result`, `evidence` and `message`, and gets `projects`: the
  folders that are projects of the tool, POSIX paths relative to the root, `.`
  for the root (D1). Each evidence path is relative to the root. `result` stays
  the decision for the tool itself. A script with no project concept omits
  `projects` or gives `[]`. An old engine ignores the key. Rejected: one JSON
  line for each folder with its own result; a second script `scripts/projects`.
- The engine puts the candidate folders in stdin as `folders`: `.` and each
  folder of `git ls-files -z --cached --others --exclude-standard`, without
  `.git`, `.config`, `node_modules` and `vendor`, sorted, the list that the
  workspace readers get (D2). The engine reads git one time. When git fails, it
  keeps its warning and passes `["."]` (D13 2). Rejected: each script runs git
  itself; Python detect scripts (they reverse the parked gap B30).
- stdin also has `declared`: the folders of the declared projects of the tool,
  `[]` when none (D20 a). Thus a script can report a declared folder that maps
  to a folder that it found, and the engine only compares folder names.
- A script that reports projects filters the candidates with the rules of the
  task fallback: at most 4 levels, no part `testdata`, `fixtures` or
  `__fixtures__`, no folder inside a `.xcodeproj` or `.xcworkspace` bundle
  (D2). A declared project deeper than 4 levels or below a fixture folder is
  an accepted edge case: check gives the link warning for it (D13 7).
- The scripts stay bash. Each script that reads `folders` reads stdin with
  the `jq` of `PATH`, else `mise x jq@latest -- jq` (D8). They write the output
  with `jq --args`, so a
  `"` or a `\` in a folder name is escaped (D13 1). The engine does not refuse
  a folder name with a line break (D17 3).
- The scripts read `folders`, `declared` and their own file lists
  NUL-separated, so a folder name with a line break stays one entry (G1). This
  replaces the premise of D19 (5), which said that the scripts read the list
  line by line and never examine such a folder: the review showed that a split
  name such as `x\n..` let a script read outside the root. Fixed as a security
  finding.
- The engine stops with code 2 for `none` with a non-empty `projects`, for a
  `root_only` tool with a non-empty `projects`, and for a folder that is
  absolute, has a `..` part, is not clean, or is not in `folders` (D5 5).
  Rejected: the engine promotes `none` with projects to `match`.

## The scripts of the catalog

- node, python, rust, go, flutter, swift report each candidate with their
  manifest, with the content checks of D32 of the project-tasks plan (D3).
  pnpm and aube report each candidate with their workspace file. pnpm gives
  `mismatch` when a candidate has `aube-workspace.yaml`; a `mismatch` tool
  counts for the projects and the warnings only when it is selected (D13 5).
- kotlin, android and java report a Gradle build root (a folder with a
  settings file, at most 4 levels down) whose build files have the plugin text
  of the tool; the search for build files one level below the build root reads
  the full list (D3, D19 6). A Gradle module is not a project. Gradle files
  with no settings file give `match` with no projects (D13 6). They skip each
  folder inside a Flutter project (D19 3), and report a declared module folder
  whose build root they found, and a declared Flutter project whose `android/`
  folder they found (D20 a).
- When they report a declared folder that maps to a build root, the kotlin,
  android and java scripts leave that build root out of `projects`, as
  `helpers.project_folders` maps the folder (D21). Thus check gives no warning
  of either kind for a declared module. Rejected: keep the uncovered warning
  for the build root; leave the case untested.
- apko, melange and docker keep the search of today, the candidates at depth 0
  and 1, and report no projects (D3, D13 3). cloudflare, firebase, gcloud,
  pulumi, doppler, fnox, github, gitlab and claude read the root only, and
  report no projects.
- An older engine gives no `folders`: each script then reads `["."]`, its
  working folder, and does what it did before, folder by folder (D7). apko,
  melange, docker and the Gradle scripts keep `find -maxdepth 2` from the
  working folder (D13 4, D16 3). One plan, with no split of the engine and the
  catalog. Rejected: an engine plan, a release, then a catalog plan.

## detect

- detect runs every detect script of the clone one time, in the root (D5 1).
  The offered projects are the union of the `projects` of the selected and the
  offered tools; a folder that `repo.toml` declares gets only its missing links
  (D5 2). The engine has no nesting rule across tools: a `package.json` in
  `api/web/` is a project also when `api/` is a Go project (D3). Rejected: the
  engine nesting rule of today.
- A member of a workspace whose root `repo.toml` declares, or that this run
  offers, is not a project of its own, also when a script reports it; it links
  through the reader (D17 4, which wins over D5 2). The nesting rule of the
  reader members stays (D13 8).
- The root name: `repo_name`, else the basename of the root. When a project in
  another folder (declared, or proposed in this run) has that name, the root
  gets the name `root`. When `root` is also in use, detect offers no root
  project and gives one warning with the fix
  `bootstrap config set repo.projects.<name>.folder .` (D15 2, D17 5, D19 4).
  Rejected: always a warning; the root wins the name and the other project is
  renamed.
- A project links to each tool that reports its folder, and reader members
  link as before (D5 4). For the links and the coverage, the engine uses each
  reader that ran, not only the reader of the tool: a workspace root links to a
  tool that reports a member of it (D20 b). Rejected: the engine maps the
  package manager of node (the first form of D19 2).
- This repository tracks `aube-workspace.yaml` and `pnpm-workspace.yaml` below
  `repo/tools/`, so detect here offers aube and exits 1. Accepted, with no
  exclude list (D15 1, D17 1).

## check

- The stage `project-links` runs the detect script of each selected tool that
  is not `root_only`, with a detect script and a non-empty `projects` list, one
  time, in the root (D4 1).
- The link warning stays: a project of the list whose folder the script does
  not report and that no reader workspace passes (D4 2).
- The uncovered warning is new: a reported folder that no run folder of the
  tool covers, a declared folder or a reader workspace root that is a declared
  folder of the tool and holds the folder (D4 3, D20 b). It applies only to a
  tool with a non-empty list (D4 4). Rejected: the warning also for a tool with
  no list.
- Both are warnings, code 0. A script that fails, or a `projects` list that the
  contract refuses, is code 2 (D4 5).
- A tool with no project concept that had a link (detect ran each script in
  each project folder before) now gets the link warning; check adds no
  exception, and item M74 tells the user to remove its list (D18). Rejected:
  no link warning for a script with no `projects` key.
- A new engine with an old clone gets no guard: when check warns about each
  link after an update of the engine, run `bootstrap sync` (D13 9).

## The plan

- The plan requires the engine-agnostic engine and catalog plans, priority 50
  (D6, D17 6). One review unit (D9). Item M74 of `docs/sync/migrate.md` (D10).
  Release level MINOR (D11).
