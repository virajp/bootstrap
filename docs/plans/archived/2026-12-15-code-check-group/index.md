# Plan — A code:check group: a lint gate and a type-check gate for each language (2026-12-15)

## Goal

Each language that bootstrap supports has a lint gate and a type-check gate. The
new group `code:check` runs the type checks, beside `code:format` and
`code:lint`. The three groups follow the same rules: the same default file set,
the same include and exclude lists, and one warning with exit 0 when no file is
examined. The migration prompts tell an agent how to resolve a conflict between
a
shipped task and a task of the repository. This plan finishes B31.

**Reversal:** `CLAUDE.md` says that bootstrap does not ship a `code:check` group
(the ruling of 2026-10-23). The user reversed it in B31.

**Changed rule:** "a task that does not apply prints nothing" gets an exception
for the three dispatchers (D5).

## Facts the survey established

**No engine change.** `dispatches`, `ports` and `part_pattern` are catalog keys
(`repo/tools/mise/tools.toml:15-32`, `:140-166`), and
`cli/internal/source/taskkeys.go` reads them. On 2026-12-15, the released engine
6.9.0 synced a scratch consumer from a clone with
`[tasks."code/check/_default.py"]`,
the port `code:check`, `[defaults.code_files.check]` and a
`[tools.mise.code_files.check]` of the consumer: `config-files.toml` got the
table
`[check]` with the value.

**The dispatchers:** `repo/tools/mise/tasks/code-lint.py.tmpl` and
`code-format.py.tmpl` run `helpers.own_tasks(<group>)` and stop at the first
failure. `code.py` runs format, lint, sec. Each gate prints its `print_header`
only after it has a file (seen in each `code-lint-*.py` and `code-format-*.py`).

**The hooks:** `dprint` ships `format`, `linter` ships `lint`, `_security_base`
ships `sec`. `merge.py` runs each hook with `--all-files`. No CI workflow runs a
`code:*` task.

**The gates of today:** pyrefly is the only pure type check
(`repo/tools/python/tasks/code-lint-pyrefly.py`). `golangci-lint` reports
compile
errors as `typecheck`, which its docs say "cannot be disabled". `dart analyze`
has the severities error, warning and info. Rust has only the lockfile gate
`92-cargo`. The Rust of mise has the profile `default`, with clippy.

**Scratch tests of 2026-12-15:** see D8 and D14. With `code/check.py` and
`code/check/_default.py` in one repository, `mise run code:check` runs
`_default.py`, and mise lists the other as `code:check.py`, with no error.

**The moved name** `code:lint:50-pyrefly` is in `repo/tools/python/` (U3),
`e2e/repo/config/config_test.go`, `e2e/repo/files/helpers_test.go`,
`e2e/repo/langtasks/python_test.go` (U3), a golden of `cli/internal/source`
(U11), `docs/design/`, `docs/sync/` and `CLAUDE.md` (U10). The sync deletes the
old file in a consumer by itself (`cli/internal/manifest/manifest.go`, `Stale`).

**The consumers with their own `code:check`:** `95octane/backend`
(`pnpm run --recursive check` after a build of `packages/common`),
`95octane/devops` (`tsc --noEmit` in `pulumi/`, called by its `p:devops:up`) and
`virajp/linter` (`pnpm exec tsc --noEmit`). Plan folders of the backend name
`code:check`.

**Commit convention:** `feat`, `fix`, `perf`, `refactor`, `revert`, `test`,
`ops`, `docs`, `merge`, `wip`; no scopes.

## Unit contract

Every unit prompt carries, in order: its ruling quoted from this plan, its
owned paths plus "touch nothing outside this list", the facts section, the
plan's shared files, and the return block below. A unit never bumps a version,
never runs a generator, never edits a doc, never adds a dependency the plan
does not list, never commits. U10 edits the docs, and U11 runs the generators. A
unit deletes with plain `rm`, never `git rm` — it stages nothing. A unit never
writes a lock file with Write, Edit, `sed` or a script: a lock file changes only
as the output of the CLI that owns it.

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

- A compile gate for Java without Kotlin: the `java` tool ships no Gradle task.
- The moves of `95octane/backend`, `95octane/devops` and `virajp/linter`: each
  moves in its own repository, with M75 (D12).
- `code:sec`: its file set does not change.
- An engine check that finds a conflict of task names (D12).

## Parked

None.

## Launch

Run in a fresh context:

/vwf:execute docs/plans/2026-12-15-code-check-group

or let the queue pick it, by priority:

/vwf:execute next

or run every runnable plan, highest priority first:

/vwf:execute all
