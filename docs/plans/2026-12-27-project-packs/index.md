# Plan — The packs of each project, and their names (2026-12-27)

## Goal

After this plan, `bootstrap` records the packs of each project in `repo.toml`,
so vwf can read the labels of these packs. The plan also closes the four small
gaps of `docs/plans/2026-12-23-stack-knowledge-content`, so that folder has no
open gap.

It also gives each stack pack a name by one convention,
`<tool>[-<type>] (<tech>)`, and adds seven packs, so each project of the
repositories of the user has a pack (D16 to D19).

**The reversal.** The rule "The values file keeps no record of a pack" is no
longer true on the repo side (D1). It stays true for the Mac.

**After the landing.** vwf can use `--project` only with a released engine: an
older engine refuses the flag, and refuses the new key as an unknown key. The
release is a later step of the user (D23).

## Facts the survey established

The survey ran on 2026-12-27, at `96dff6c`.

**The gaps.** G1 to G4 are the edits of U1. G5 is U2, U3 and U5.

**The engine.**

- `cli/internal/schema/schema.go:92` has the keys `projects`, `projects.*` and
  `projects.*.folder`. `projectRules` (line 325) examines the tables.
- `config set` and `unset` of `repo.toml` examine the new text with
  `schema.CheckRepo`, with no catalog (`writeValues` in
  `cli/internal/cli/values.go`).
- Both `check` and the sync call `resolve()` of
  `cli/internal/repo/resolve.go`. A command that changes the selection runs a
  dry run of the sync on a temporary values folder, before it writes.
- `PlanResult.layout` (`cli/internal/core/plan.go`) makes that folder. It
  copies `repo.toml`, `tools.toml` and `releases.toml`, but **not**
  `packs.toml`. Without a copy, D5 refuses each recorded own pack in the dry
  run.
- `selection.ReadOwn` reads the own packs: `Packs` has the valid ones, `Bad`
  the others, and `Err` the parse error. Today a sync does not read the file.
- `Item{Kind: AddPack}` and `planner.addPack` are in `plan.go`.
  `PlanResult.addProjects` is the model for a change of `repo.toml`: a failed
  sync puts the file back.
- `kindWord`, `parse`, `allowed`, `flagUsage` and the help text of the flags are
  in `cli/internal/cli/cli.go`. `itemOf` is in `select.go`.
- The messages of `projectInUse` (`values.go`) and `unsetPack`
  (`ownpacks.go`) are the models for D6.

**The packs.** `repo/packs.toml` has 61 stack packs and `base`. A pack name has
no space (`NameOK` in `cli/internal/source/check.go`), and no code reads the
label
`title`. The scan of 24 repositories on 2026-12-27 found seven stacks with no
pack:
`cli` of `bootstrap` (Go), `claude-status` (Rust, and a Zola site),
`docker-images` (Python, apko images, GitLab CI), and `service` of `95octane`
(Effect `HttpApi`). No repository has a `.config/bootstrap/packs.toml`.

**The docs.** These passages are untrue after the plan:

- `docs/design/cli.md`: lines 733, 740 (the flags) and 809, the table of the
  commands (139), the table of the flags (166), the JSON section (1309), and the
  lists of code 2 (2678, 2740, 2921).
- `docs/design/packs.md`: lines 19 and 146.
- `docs/design/bootstrap-config.md`: lines 144, 216 and 493 to 519.
- `docs/sync/vwf.md`: lines 520, 546 and 575 to 600.
- `docs/sync/packs/base.md:14`, `docs/sync/packs/stack-packs.md:106`,
  `docs/sync/stackgen.md:273`, `docs/sync/index.md:466`.
- `README.md`: lines 24 and 106.
- `CLAUDE.md`: the test cases of `e2e/repo/config` and `e2e/repo/selection`.
- `docs/memory/gaps/2026-12-23-claude-plugins-retire-stackgen-parked.md:56`.

The passages of the Mac stay true: `docs/design/mac.md:314` and `docs/setup/`.

**The commit types** are in `.config/git-conventional-commits.yaml`, with no
scope.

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

- An edit of claude-plugins, and a release of the engine.
- A `remove pack` command (D7).
- The packs `flutter (desktop)`, `flutter (site)` and a pack for a Dart command
  line
  tool.
- The record of the packs in the consumer repositories, after the release.
- A change of `repo/examples/`: the key `packs` is optional, and an example
  names no
  stack.
- The backlog items B29 and B26: each gets its own plan.

## Parked

none

## Launch

This folder is already committed and pushed on the branch it was planned on, so
the run's worktree, cut from the integration branch, can see it.

Run in a fresh context:

/vwf:execute docs/plans/2026-12-27-project-packs

or let the queue pick the oldest plan whose parents are all satisfied:

/vwf:execute next

or run every plan that can start, each in its own session:

/vwf:execute all
