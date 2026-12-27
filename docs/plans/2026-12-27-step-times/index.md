# Plan — Times of the updateall steps and of the sync (2026-12-27)

## Goal

After this plan, a user sees on a terminal how long each step of `updateall`
took, and how long the whole run of `updateall`, `bootstrap sync` and `bootstrap
mac sync` took. The plan finishes the backlog item B26.

## Facts the survey established

The survey ran on 2026-12-27, at `b9b7d69`.

- `bootstrap mac sync` runs no `mise bootstrap`: only the first setup of a Mac,
  which `bootstrap mac migrate` does, runs it.
  The daily calls of mise and Homebrew are in
  `macos/tools/mise/tasks/updateall.py`. This makes the sample and the pipe of
  the backlog item out of date (D1).
- The last line of a run is `Summary` of `cli/internal/report/report.go`. The
  two front-ends call it.
- `func sync` of `cli/internal/cli/cli.go` runs the front-end one time with
  `--dry-run`, and else one time for the plan with its output discarded and one
  time for the write. `check` and `Apply` call the front-ends from other
  functions.
- While a spinner shows, `a.stderr` is a `spinWriter` and not a file, so a
  front-end cannot see the terminal. `a.progress` is set before (D2).
- `CloneShown` of `internal/report` is the model for a variable that the command
  line sets for the front-ends.
- `updateall.py` already uses `isatty` for its migrate. `mise run` gives a task
  the terminal.
- `caseUpdateallMigrate` of `e2e/mac/commands_test.go` runs `updateall.py` with
  a fake mise under `script -q /dev/null`, and `macTerm` of `pick_test.go` runs
  the engine in the same way. `caseUpdateallBrewFails` runs each later step.
- The entry task `updateall:configs` runs the engine with the terminal of its
  own process, so the last line of the sync shows its time there too.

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

- A time on the lines of `mise bootstrap`, of Homebrew or of another tool (D1).
- A time in `setup`, `code`, `test` or another task of `repo/tools/`.
- A setting that turns the times on or off (D2).
- A release: the user decides it.

## Parked

none

## Launch

This folder is already committed and pushed on the branch it was planned on, so
the run's worktree, cut from the integration branch, can see it.

Run in a fresh context:

/vwf:execute docs/plans/2026-12-27-step-times

or let the queue pick the oldest plan whose parents are all satisfied:

/vwf:execute next

or run every plan that can start, each in its own session:

/vwf:execute all
