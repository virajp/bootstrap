# Plan — Refuse a zz-repo pin of what bootstrap ships (2026-12-15)

## Goal

A repository cannot replace a tool, an `[env]` key or a `[settings]` key of
bootstrap in its own folder `.config/mise/conf.d/zz-repo/`, when it can set the
same value in `.config/bootstrap/` (D12). The sync and
`bootstrap check` stop with code 2 and name the fix: `[overrides.mise*]` of
`tools.toml`, or `bootstrap add tool <tool>`. This plan finishes B33.

**Changed rule:** `docs/design/mise.md` says that a value in `zz-repo` wins over
the value of each tool. mise still works so, but bootstrap now refuses a value
that a tool ships.

## Facts the survey established

**The load order.** mise loads `conf.d/zz-repo/` last, so a pin there also wins
over an override of `tools.toml`, with no message. This is for
`mise.<env>.toml`: the `mise.<env>.toml` files of bootstrap and
`.config/mise.toml` win over `zz-repo/mise.toml`. Tested: `node`, `core:node`
and `nodejs` in `zz-repo` each replace the shipped `node`.

**The check scripts.** The engine runs `scripts/check` of each selected tool
from
the clone, in the root of the repository, with `{tool, values, repo}` on stdin
(`cli/internal/repo/scripts.go`). Each line on stdout with exit 2 becomes
`check script of <tool>: <line>`. The sync runs them before a write
(`cli/internal/repo/repo.go`, `s.checks`), and `bootstrap check` in its stage
`scripts`, which it skips with a warning when there is no clone. The `mise` tool
is a required member of `base` and has only `scripts/derive` today. The models
are `repo/tools/python/scripts/check` and `repo/tools/fnox/scripts/check`.

**No engine change.** A prototype ran with the released engine 6.9.0 in
`bootstrap check`, in a dry run, and in a dry run that fetched its own clone.

**The consumers.** Of the 12 adopted repositories on this Mac, two have a
refused
key: `virajp/docker-images` (`apko`, `cosign`, `crane` and `melange`, in both
files) and `virajp/linter` (`npm.package_manager` in `mise.dev.toml`). The
prototype gave no line for five other repositories.

**The override check.** An override at a path that no selected tool has stops
the
sync (`docs/design/mise.md`, "The overrides").

**Commit convention:** `feat`, `fix`, `perf`, `refactor`, `revert`, `test`,
`ops`, `docs`, `merge`, `wip`; no scopes.

## Unit contract

Every unit prompt carries, in order: its ruling quoted from this plan, its
owned paths plus "touch nothing outside this list", the facts section, the
plan's shared files, and the return block below. A unit never bumps a version,
never runs a generator, never edits a doc, never adds a dependency the plan
does not list, never commits. U3 edits the docs, and U4 runs the generators. A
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

- The moves of `virajp/linter` and `virajp/docker-images` (D3).
- A rule for other mise files of a repository, and for the personal
  `mise.local.toml`, also in `zz-repo`.
- `[shell_alias]` and `[tasks]`: the tasks have M75 of the plan before.
- The Mac side, `zz-macos` (D4).

## Parked

None.

## Launch

Run in a fresh context:

/vwf:execute docs/plans/2026-12-15-zz-repo-pins

or let the queue pick it, by priority:

/vwf:execute next

or run every runnable plan, highest priority first:

/vwf:execute all
