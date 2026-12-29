# Plan — The TUI does each job of the CLI (2026-12-29)

## Goal

A person can do each job of `bootstrap` in the TUI (`bootstrap tui` and
`bootstrap mac tui`), except a first adoption and the commands for agents. The
request was to close seven gaps:

1. A sync with an empty change list.
2. `migrate` in the TUI, which today stops at the start with code 2.
3. `check` in the TUI.
4. An editor for the values of `config set` and `config unset`.
5. `add pack --exclude`.
6. The record of a pack that is already complete on a project.
7. A removal that needs a decision (exit code 6).

Three standing decisions reverse:

- "Show and stop" for a stopped plan (D3 of `2026-12-28-tui-parity`): D5.
- The read-only right pane of the tab Packs (2026-11-13): D7.
- The stop of `tui` when `migrate` has a change to make: D18.

The screens are in the artifact "Bootstrap TUI Screens", section 11,
<https://claude.ai/artifact/QGqhhDrKesC3N2Kz7x1nr5>. A run does not need it:
when
the artifact and a ruling differ, the ruling wins.

## Facts the survey established

All facts are of `main` at `a97f2a0`. Paths are below `cli/internal/`.

- **Imports.** `tui` can import `core` and never `cli`. `core` imports neither.
- **Process state.** `core.Plan`, the check and the sync change the environment
  and package variables (`repo.Moving`, `macos.PlannedManifest`). Two of them
  never run at the same time.
- **Start.** `cli/init.go`: `tui`, `runTUI` (terminal, clone,
  `core.MigrateNeeded`, code 2). `tui/tui.go`: `load` calls `core.Open`, which
  refuses an old format; `checkStart` (`readonly.go`) opens the read-only
  dialog. `m.state` is nil before the load, and `newForm`, `addPick`,
  `groupFilled` and `answerOf` of `form.go` dereference it.
- **Tabs.** `tabNames` in `tui.go`; the indexes `toolsTab`, `packsTab` and
  `detectedTab` are constants in `tools.go`, `packs.go` and `detected.go`. Keys:
  `mainKey`, `keysFor`, `refused`.
- **Review.** `review.go`: `openReview` returns at `changes() == 0`, the only
  block of an empty sync. `core.Plan` and `core.Apply` work with an empty list.
  `startPlan` ignores each key while the dialog `Planning ...` shows.
  `decisionLines` shows the open items and no instruction. `afterApply` shows
  the result; `Synced` false means "Apply stopped before the sync".
- **Mac migrate.** `core.Apply` runs no sync for `MacMigrate && !FirstSetup` and
  returns an empty `ApplyResult`.
- **Config.** The rules are private to `cli/values.go` (`splitKey`, `keyOf`,
  `toolKey`, `valueText`, `configSet`, `configUnset`, `projectInUse`,
  `writeValues`, `needsSync`, `rank`) and `cli/ownpacks.go` (`setPack`,
  `unsetPack`, `packInUse`). They use `schema.Repo`, `schema.Releases`,
  `schema.CheckRepo`, `CheckReleases`, `CheckTools`, `CheckToolsShape`,
  `CheckProjects`, `tomledit`, `yqedit` and `selection.ReadOwn`.
- **Plan and repo.toml.** `addProjects`, `recordPack`, `repoValues` and
  `content`
  of `core/plan.go` edit `repo.toml` in `p.Changes`. `layout` copies
  `repo.toml`,
  `releases.toml` and `packs.toml` to the temporary values. `tmpState` gives a
  `State` of them.
- **Packs.** `core.Item.Exclude` works: exactly one pack; an unknown or a
  required member, and a member that another new member needs, are code 2. The
  TUI ignores it in `cliOf`, `packSelects`, `packStatus` and `packMark`. An
  `AddPack` item that only adds a record works in `core`
  (`core_test.go`), and the review shows it.
- **Keep.** `_keep()` of `repo/migrations/_migrate.py` reads `[migrations] keep`
  of the file below `BOOTSTRAP_VALUES`. `runner.env` of `migrate/run.go` builds
  the environment of a script. `core.KeepOnlySkip` is used by the CLI only
  (`cli/init.go`).
- **Forms.** Each field is a text input; `ctrl+n` and `ctrl+p` move through
  candidates. No field has a type.
- **Catalog.** `source/check.go` refuses an unknown top-level key of a
  `tools.toml`, so a new catalog key stops the released engine 7.1.1.
- **Tests.** 75 golden files in `tui/testdata/screens/`. In `cli/`,
  `UPDATE_GOLDEN=1 go test ./internal/tui` writes them. `TestScreenFiles` needs
  each golden name as a literal in a test. 64 of them have the tab line or the
  key line. `TestEngineNamesNoTool` and `TestEngineNamesNoGitValue` examine the
  string literals of the engine.
- **Docs that become false.** `docs/design/cli.md`: the command table, "The
  TUI",
  the decision of a stopped plan, the environment of a script. `README.md`,
  `docs/design/packs.md`, `docs/design/bootstrap-config.md`,
  `docs/design/mac.md`, `docs/setup/index.md`, `docs/sync/index.md`,
  `docs/sync/tools/mise.md`, `docs/sync/tools/claude-tool.md`, `CLAUDE.md`.

## Unit contract

Every unit prompt carries, in order: its ruling quoted from this plan, its owned
paths plus "touch nothing outside this list", the facts section, the plan's
shared files, and the return block below. A unit never bumps a version, never
runs a generator, never edits a doc, never adds a dependency the plan does not
list, never commits. A unit deletes with plain `rm`, never `git rm`. A unit
never
writes a lock file by hand.

`UPDATE_GOLDEN=1 go test` is not a generator for this rule: a TUI unit writes
its
golden files with it and reads each changed file.

A unit returns exactly this block and nothing else:

    CHANGED: <path> — <one line>            (one per file)
    DECIDED: <what> — <why>                 (choices made inside scope, or none)
    DOCS FALSIFIED: <path> — <passage>      (reported, never edited; or none)
    QUESTION Q<n>: <the question, readable alone>
    OPTIONS Q<n>: <option 1, the recommendation> — <consequence> | <option 2> — <consequence>
    WHY Q<n>: <path:line or plan section> — <why the plan does not decide it>

A block with no question carries the one line `QUESTION: none`. A question is a
point the plan does not decide and the unit cannot settle inside its scope. The
unit never proceeds on an assumption. It completes every edit that does not
depend on an answer, then returns all its open questions in one block. The names
of unexported functions, the split into files and the layout inside a dialog are
in the scope of a unit.

## Out of scope

- A first adoption in the TUI: the user ruled "Adopted only".
- Screens for `contract`, `describe`, `lsp`, `settings` and `--json`: they are
  for agents and scripts.
- A command `bootstrap mac config` and a tab Config on the Mac.
- The rule that Apply stops on a changed target that is not committed. After one
  Apply, a commit can be necessary before the next one, as today.
- An editor for `[overrides]`.

## Parked

none

## Launch

This folder is already committed and pushed on the branch it was planned on, so
the run's worktree — cut from the integration branch — can see it.

Run in a fresh context — a fresh session, or a session that `all` starts:

/vwf:execute docs/plans/2026-12-29-tui-complete

or let the queue pick the oldest plan whose parents are all satisfied:

/vwf:execute next

or run every plan that can start, each in its own session:

/vwf:execute all
