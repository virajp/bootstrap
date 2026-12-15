# Plan — Detect runs each script one time in the root, and the scripts report their projects (2026-12-14)

## Goal

After this folder lands, `bootstrap detect` and `bootstrap check` run each
detect script one time, in the root, with the candidate folders in stdin. Each
script reports the folders that are projects of its tool. The engine walks no
folder, has no depth limit and no category filter. `check` warns about a
project folder that no run folder of its tool covers, and `detect` offers the
root as a project beside other projects.

This plan takes the open gap G2 of `docs/plans/2026-12-13-project-tasks`
(`gaps_of`): D33 of that plan moved the new detect contract, the D12 (6)
uncovered-folder warning and the D32 root-beside rule here. The user: "Detect
is done by scripts so it will be applied at tool level and not in the engine";
"engine must always run in the root folder and the script can decide whether
or not it needs to probe child folder".

**Reversals (confirmed in D33 of the project-tasks plan):** the root is no
longer offered only when no other project is found
(`docs/design/cli.md:884-885`); the 4-level walk of the `languages` category
goes away (`cli/internal/core/projects.go:88-121`); the `RootLinks` category
rule goes away (`cli/internal/projects/projects.go:43`). U5 writes the
decisions doc `docs/memory/decisions/2026-12-14-detect-contract.md`.

**Requires:** `docs/plans/2026-12-13-engine-agnostic-engine` (D6), which also
changes `cli/internal/core/detect.go` and the script runner. It also requires
`docs/plans/2026-12-13-engine-agnostic-catalog` (D17 (6)), which also owns
`docs/design/cli.md`, `docs/design/tools.md` and `CLAUDE.md`. Priority 50.

## Facts the survey established

The survey ran on 2026-12-14, before the engine-agnostic-engine plan (D6)
changed `cli/`. Find each function by its name.

**The engine today.** `core.DetectState` (`cli/internal/core/detect.go:93`)
runs a root pass (`:165-192`): each detect script of the clone, in the root,
with the stdin `{tool, values, repo: {root, name, members}}`
(`core/state.go:225-262`, `scripts/scripts.go:57-93`). The script prints one
JSON object `{result, evidence, message}` (`detect.go:17-21`); `Result`
(`:197-222`) refuses another `result` with code 2. Then `detectProjects`
(`core/projects.go:32-187`) runs the reader members (`:62-86`), and a walk
(`:88-121`): depth 1 to 4 (`projects.MaxDepth`), only the tools of the
category `languages` (`:89-94`), in each candidate folder not inside a found
project; a match counts only with evidence in the folder itself
(`projects.InFolder`, `projects/projects.go:147-155`). The root is offered only
when nothing is found (`:128-138`). An unselected tool that matches only in a
project folder becomes a `match` (`:169-185`). `links()` (`:296-342`) links the
root only for the categories `languages` and `package-managers`
(`projects.RootLinks`, `projects.go:43`). Candidate folders:
`projects.Folders` (`:165-185`, `git ls-files`, skip `.git`, `.config`,
`node_modules`, `vendor`); the readers get `folders` =
`projects.Candidates` (`readers.go:38-45`). `--add` writes `repo.toml`
`[projects.<n>]` (`core/plan.go:668-693`) and `[tools.<t>].projects`
(`:323-344`). The JSON of `detect --json`: `detectJSON`
(`cli/select.go:85-89`). check: the stage `project-links`
(`repo/projects.go:53-146`) runs detect in each linked project folder; its one
warning is at `:142`; a warning has code 0 (`repo/repo.go:602-630`). The Mac
side runs no detect script (`detect.go:96-104`).

**The scripts today.** 23 bash scripts `repo/tools/<tool>/scripts/detect`;
each discards stdin (`cat > /dev/null`, line 8) and prints one JSON object
through `emit()` (lines 11-20). Only pnpm prints `mismatch`. Root only:
aube, claude, cloudflare, doppler, firebase, flutter, fnox, gcloud, github,
gitlab, go, node, pnpm, pulumi, python, rust, swift. `find -maxdepth 2`:
android, apko, docker, java, kotlin, melange. D32 content checks: node
(`:35-44`, with `jq_` at `:22-29`), python (`:26-27`), rust (`:25-26`),
flutter (`:25`). Categories: languages (android, flutter, go, java, kotlin,
node, python, rust, swift), package-managers (aube, pnpm), containers (apko,
docker with `root_only`, melange), cloud, secrets, forge, editor-ai.

**The tasks.** `helpers.project_folders`
(`repo/tools/mise/tasks/helpers.py:988-1071`)
uses the declared projects, else a fallback walk (`:1054-1063`): 4 levels
(`_MAX_DEPTH`, `:849`), no `testdata`, `fixtures`, `__fixtures__`
(`_FIXTURE_PARTS`, `:850`), no folder inside `.xcodeproj` or `.xcworkspace`
(`:851`). `build_root` (`:931`) gives the Gradle build root.

**Tests.** e2e: `e2e/repo/detect/detect_test.go` (`TestProjects` `:213`, the
cases `:214`-`:268`), `readers_test.go` (`TestReaders` `:25`),
`selection_test.go`. Unit: `core/projects_test.go`
(`TestDetectProjects` `:160`, `TestDetectReaderFails` `:221`,
`TestDetectRootProject` `:241`, `TestDetectNoRootProject` `:280`),
`projects/projects_test.go` (`TestInFolder` `:69`, `TestInside` `:79`,
`TestFolders` `:87`), `repo/projects_test.go` (`TestProjectLinks` `:116`,
`TestProjectLinksReaderFails` `:149`), `scripts/scripts_test.go`
(`TestInputJSON` `:24`, `TestRun` `:37`), `cli/writejson_test.go`
(`TestDetectJSON` `:275`).

**Docs that tell the contract of today.** `docs/design/cli.md:790-794`,
`:857-931`, `:1157-1167`, `:1490`, `:1504-1516`, `:1528-1530`, `:2134-2137`,
`:2390-2391`; `docs/design/tools.md:311-318`, `:504-517`;
`docs/design/bootstrap-config.md:486-490`, `:591-595`;
`docs/design/repo.md:215-216`, `:578-581`; `docs/sync/index.md:383-384`,
`:720-721`; `docs/sync/vwf.md:40`, `:69-70`; CLAUDE.md "Tests" (the detect
cases); `docs/sync/tools/<tool>.md` (the detect prose and the `scripts/detect`
row of each of the 23 tools, for example `android.md:22`, `:189`;
`node.md:19`, `:145`; `go.md:19`, `:135`).

**Gates.** `code:format`, `code:lint` (ShellCheck lints the bash scripts),
`code:precommit`, `test` (`test:10-go`, `test/50-local`, `test:60-python`).
The commit convention: `.config/git-conventional-commits.yaml` (feat, fix,
perf, refactor, revert, test, ops, docs, merge, wip).

## Unit contract

Every unit prompt carries, in order: its ruling quoted from this plan, its
owned paths plus "touch nothing outside this list", the facts section, the
plan's shared files, and the return block below. A unit never bumps a version,
never runs a generator, never edits a doc, never adds a dependency the plan
does not list, never commits. A unit deletes with plain `rm`, never `git rm` —
it stages nothing. A unit never writes a lock file with Write, Edit, `sed` or a
script.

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
unit cannot settle inside its scope; the unit never proceeds on an assumption.

A unit completes every edit that does not depend on an answer, never builds on
a part an answer can change, then returns all its open questions in one block.

## Out of scope

- The workspace readers: they stay as they are (D33 of the project-tasks
  plan).
- The D32 content checks of the detect scripts: they landed with the
  project-tasks plan and stay.
- The Mac side: `bootstrap mac detect` runs no detect script, and gets none.
- The tool scripts in Python: they stay bash (D2, D8; the B30 parked gap).

## Parked

None new. The copies of `jq_` and of the folder filter in the bash detect
scripts belong to the open parked gap
`docs/memory/gaps/2026-11-18-engine-scripts-python-parked.md` (B30).

## Launch

This folder is already committed and pushed on the branch it was planned on, so
the run's worktree — cut from the integration branch — can see it.

Run in a fresh context — a fresh session, or a runner that `all` dispatches —
whichever kind the plan is:

/vwf:execute docs/plans/2026-12-14-detect-contract

or let the queue pick it, by priority:

/vwf:execute next

or run every runnable plan, highest priority first:

/vwf:execute all
