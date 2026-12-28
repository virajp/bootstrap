# Plan — The TUI does what the CLI does (2026-12-28)

## Goal

After this plan, `bootstrap tui` and `bootstrap mac tui` give the same result as
the CLI for the default picks, the detected projects and Apply, and a dependency
that no tool needs does not stay in silence. The plan closes the open gaps of
`2026-12-27-tui-screen-tests` and `2026-12-27-project-packs`.

It has one reversal (D5): today `remove tool` deletes the table of a dependency
that no other tool needs. After this plan, only a tool that the command names
loses its table.

## Facts the survey established

The survey read the code on 2026-12-28, at `014152d`. It ran no TUI.

- **Picks.** `PlanResult.Picks` holds the picks that need an answer, and
  `Overridden` the ones of the overrides file. The TUI reads neither. `finish`,
  `askPicks`, `asksPick` and `pickLines` are private to `cli/internal/cli`. An
  empty answer to a missing pick leaves it in `Picks`. `CheckPicks` refuses an
  answer whose owner or tool left the selection. Only `macos/tools/mise` has `{
  from }` choices now: `defaults.features.chromium` and
  `defaults.features.ssh-agent`.
- **Apply.** `core.Apply` returns the code, a boolean, the outcomes and an
  error. An error that is not nil means that no sync ran, except a failed
  restore. Only `macos/scripts.go` sets `Feature: true` on a failed outcome.
  `RestoredFile` names `tools.toml` also when only `repo.toml` went back.
- **Stopped plan.** A removal script that exits 6 gives a plan with `Items`.
  `Apply` then writes the changes and runs no sync, with code 0. The CLI stops
  before Apply with code 6. Only `repo/tools/claude` has a removal script.
- **Projects.** `Detection.Projects`, `Links` and `Warnings` are for the repo
  side only. The TUI reads none of them. `Plan` writes a link of a tool that is
  not selected as a new table, and `schema.CheckProjects` refuses a link to a
  project that does not exist.
- **Dependencies.** `planner.add` writes the same empty table for a named tool
  and for a dependency. The sync installs a dependency with no table through
  `depends`. On the repo side, 5 tools that other tools need are not required:
  `android`, `claude`, `java`, `kotlin` and `node`; on the Mac 3: `1password`,
  `claude` and `claude-cli`.
- **Screens.** The goldens are in `cli/internal/tui/testdata/screens/`.
  `TestScreenFiles` fails for a golden that no `screens_*_test.go` file names.
  The fakes of `m.plan` have the signature of `planOf`.
- **Test cache.** `-timeout` is a cacheable flag of `go test`, and its value is
  a part of the cache key: a trial with 30m, 30m and 20m gave a run, a cached
  result and a run.

## Unit contract

Every unit prompt carries, in order: its ruling quoted from this plan, its
owned paths plus "touch nothing outside this list", the facts section, the
plan's shared files, and the return block below. A unit never bumps a version,
never runs a generator, never edits a doc, never adds a dependency the plan
does not list, never commits. A unit deletes with plain `rm`, never `git rm` —
it stages nothing. A unit never writes a lock file — the file a package
manager or a toolchain manager writes to pin what it resolved — with Write,
Edit, `sed` or a script: a lock file changes only as the output of the CLI
that owns it, the command the stack's package-manager conventions name, and
the unit keeps what that CLI wrote. A unit whose manifest change moves a lock
file lists that lock file in its `owns` beside the manifest.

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
unit cannot settle inside its scope; the unit never proceeds on an
assumption. A `GAP:`, `GAPS:` or `UNRESOLVED:` line from a folder written
before this rule is read as a question with no options, and the orchestrator
writes the options itself.

A unit completes every edit that does not depend on an answer, never builds on
a part an answer can change, then returns all its open questions in one block.
Its edits stay uncommitted in the worktree. The orchestrator asks the user,
records each answer in `decisions`, and resumes the unit with the question ids
and answers; the resumed unit applies them and returns the whole block again
(the execute skill's `references/questions.md`).

## Out of scope

- An editor for the values of `config`, `add pack --exclude`, the record of a
  complete pack on a project, a sync with an empty change list, and `migrate`
  and `check` in the TUI: the user asked only for the picks, the projects and
  the open gaps.
- A command `bootstrap mac config`: D14 corrects the line that names it.
- The keep answer of a stopped removal in the TUI (D3).
- A pack on a project that the same change list adds: Apply the project first.
- A migration step that deletes the old tables of dependencies: no file shows
  which ones the user selected (D5).

## Parked

none

## Launch

This folder is already committed and pushed on the branch it was planned on, so
the run's worktree, cut from the integration branch, can see it.

Run in a fresh context:

/vwf:execute docs/plans/2026-12-28-tui-parity

or let the queue pick the oldest plan whose parents are all satisfied:

/vwf:execute next

or run every plan that can start, each in its own session:

/vwf:execute all
