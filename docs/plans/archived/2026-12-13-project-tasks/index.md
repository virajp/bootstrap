# Plan — The tasks use the declared projects, and the engine uses the readers (2026-12-13)

## Goal

Each language task takes its folders from the declared projects of its tool
and the workspace readers of plan 1 (`2026-12-12-workspace-readers`), with the
root as the fallback. All setup, gate and test tasks follow one set of rules
(the two parked consistency records). `setup` runs `setup:ai` in each run and
`code:sec` last. `detect` and `check` run the readers, and the Go reader goes
away. This plan finishes B21.

**Reversal:** the chain of five plans of 2026-12-12 became two (D1). The two
parked records `docs/memory/gaps/2026-12-12-*-consistency-parked.md` are
planned here.

## Facts the survey established

**The language tasks** (22 task files and the library `xcode.py`,
`repo/tools/{node,python,flutter,swift,kotlin,android,go,rust}/tasks/`):
node and python look at the root only (`setup-deps-node.py:24`,
`setup-deps-python.py:22`); go and rust search with `git ls-files` at any
depth (`setup-deps-go.py:40`, `setup-deps-rust.py:41`); flutter uses
`os.walk` (`setup-deps-flutter.py:56`); swift uses `glob`; kotlin and android
use the root `gradlew` and `settings.gradle`, android also `android/`
(`code-lint-android.py:105-136`); kotlin skips the `android/` of a Flutter
project (`setup-deps-kotlin.py:149-153`). The dart gates look at the root
`pubspec.yaml` (`code-lint-dart.py:37-40`).

**--upgrade today:** node, python, swift within the ranges; go minor and
patch; rust `cargo upgrade --incompatible` (`setup-deps-rust.py:99`); flutter
a clean then `pub upgrade --major-versions` (`setup-deps-flutter.py:82-118`);
android nothing. **audit:** `setup-deps-node.py:72-90`,
`setup-deps-go.py:94-`, keys at `repo/tools/node/tools.toml:10-14` and
`repo/tools/go/tools.toml:3-15`; no local consumer sets it.

**setup** (`repo/tools/mise/tasks/setup.py.tmpl`): `setup:mise`,
`setup:secrets`, `setup:deps`, `setup:external:update` (upgrade),
`setup:dprint` (upgrade), `setup:precommit`, `setup:vscode`, `setup:ai`
(upgrade only), then the members. `code:sec` is not run.
`setup-ai.py:209-211` updates only with `--upgrade`.

**Declared projects in the local consumers:** bootstrap 1 project, 0 tool
lists; claude-plugins 4/0; claude-status 2/0; linter 1/2; four others 0/0.

**The engine:** the Go reader `cli/internal/projects/projects.go:208-383`;
its callers `core/projects.go:29-310` (detect) and `repo/projects.go:20-139`
(check); `Folders` at `projects.go:170`. Script names
`cli/internal/source/inventory.go:25-45` (`migrate-<old tool>` is for a
replaced tool). The runner `cli/internal/scripts/scripts.go` (bash after
`mise x -- env -0`, no `MISE_ENV`). The top-level keys of a manifest:
`cli/internal/source/manifest.go:218-276`, the side checks in
`cli/internal/source/check.go`.

**Tests:** no e2e test runs a language task today (only
`e2e/repo/files/claude_test.go` names one). `test:60-python` lists its
packages at `.config/mise/tasks/test/60-python.py:30`.

**Tool facts (docs examined 2026-12-12):** uv `tree --outdated`; swift
`package update --dry-run`; pnpm `--frozen-lockfile`; dart
`pub get --enforce-lockfile`; cargo `--locked`. Quotes in D5 and D10.

**Commit convention:** `feat`, `fix`, `perf`, `refactor`, `revert`, `test`,
`ops`, `docs`, `merge`, `wip`; no scopes.

## Unit contract

Every unit prompt carries, in order: its ruling quoted from this plan, its
owned paths plus "touch nothing outside this list", the facts section, the
plan's shared files, and the return block below. A unit never bumps a version,
never runs a generator, never edits a doc, never adds a dependency the plan
does not list, never commits. A unit deletes with plain `rm`, never `git rm` —
it stages nothing. A unit never writes a lock file with Write, Edit, `sed` or a
script: a lock file changes only as the output of the CLI that owns it.

A unit returns exactly this block and nothing else — no file contents, no diff:

    CHANGED: <path> — <one line>            (one per file)
    DECIDED: <what> — <why>                 (choices made inside scope, or none)
    DOCS FALSIFIED: <path> — <passage>      (reported, never edited; or none)
    QUESTION Q<n>: <the question, readable alone>
    OPTIONS Q<n>: <option 1, the recommendation> — <consequence> | <option 2> — <consequence> [| <option 3> | <option 4>]
    WHY Q<n>: <path:line or plan section> — <why the plan does not decide it>

A block with no question carries the one line `QUESTION: none`. A unit
completes every edit that does not depend on an answer, then returns all its
open questions in one block. Its edits stay uncommitted in the worktree.

## Out of scope

- A Gradle task for the java tool.
- A rename of the number prefixes (D9 10).

## Parked

None.

## Launch

Run in a fresh context:

/vwf:execute docs/plans/2026-12-13-project-tasks

or let the queue pick it, by priority:

/vwf:execute next

or run every runnable plan, highest priority first:

/vwf:execute all
