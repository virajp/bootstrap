# Plan — Golden screens of the TUI (2026-12-27)

## Goal

After this plan, tests compare each main screen of `bootstrap tui` and
`bootstrap mac tui` with a stored file, with its text and its colors, at 100
× 25.
A change of a screen that nobody wanted then fails a test. The plan finishes the
backlog item B29.

## Facts the survey established

The survey ran on 2026-12-27, at `d4629e1`.

- The TUI is `cli/internal/tui` (Bubble Tea v2). `View()` renders at least 100 ×
  25 (`screenW`, `screenH` in `layout.go`). The colors of `style.go` go into
  `View().Content` in full: `TERM`, `NO_COLOR` and `COLORTERM` do not change
  them. A trial with `TERM=dumb NO_COLOR=1` and with `TERM=xterm-256color` gave
  the same codes.
- In that trial, only the temporary path of the header changed between two runs.
  `Options.Home` shows a path below it with `~`.
- `packsModel`, `dirtyRepo`, `press` and `gitIn` of the tests of the package are
  models for the helper. `checkStart` opens the dialog "Not committed" when the
  repository has a change that is not committed. It skips the values files.
- `Update` with `WindowSizeMsg` gives the command `load`, whose message is
  `loadedMsg`. Then each command of a key is a tick, `tea.Quit`, or the start of
  a detection, a plan or Apply. In a form, a key can also give the blink of the
  cursor.
- `startPlan` in `review.go` calls `planOf`, which calls `core.Plan`. The next
  step is the function `then` of `planMsg`. A real plan needs a clone that is a
  git repository, and its messages hold a commit and a temporary path (D5).
- `detectMsg` needs the current `m.detSeq`. `afterApply` takes an `appliedMsg`
  with its `applyCmd` (`code`, `putBack`, `err`, `p`), and opens the values
  again after a sync that passes.
- A test can fill each field of `core.PlanResult` and `core.Detection` that a
  screen reads. The fields that are not exported have no effect on a screen of
  this plan. Without `reporter`, an accepted Mac package adds no tool of its
  package manager, and the tests of core examine that addition.
- A terminal that is too small at the start gives `m.err` with code 2 and
  `tea.Quit`, and no screen. A terminal that becomes smaller later gives the
  screen of `smallLines`.
- The pre-commit hooks `trailing-whitespace` and `end-of-file-fixer` examine
  `.golden` files.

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

- A test of `core.Plan`, `core.Apply` or `core.DetectState`: their own tests and
  `e2e/` have them.
- A test in a real terminal, and a size other than 100 × 25, except the small
  terminal.
- A change of a screen, also of one with a defect (D6).
- The backlog item B26: it gets its own plan.

## Parked

none

## Launch

This folder is already committed and pushed on the branch it was planned on, so
the run's worktree, cut from the integration branch, can see it.

Run in a fresh context:

/vwf:execute docs/plans/2026-12-27-tui-screen-tests

or let the queue pick the oldest plan whose parents are all satisfied:

/vwf:execute next

or run every plan that can start, each in its own session:

/vwf:execute all
