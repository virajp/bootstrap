# Plan — The three small gaps of the TUI plan (2026-12-30)

## Goal

The three small gaps that `docs/plans/2026-12-29-tui-complete` left open are
closed:

- **G1:** five rules of the config edits get a case in the core tests.
- **G2:** the check screen shows the path of a finding one time.
- **G5:** the command line can give a value that starts with `-`, and the TUI
  shows that command.

One ruling reverses: the form `<path>: <message>` of the check screen (D24 of
`2026-12-29-tui-complete`), by D4.

## Facts the survey established

All facts are of `main` at `4b5f050`. Paths are below `cli/internal/`.

- **Parser.** `parse` of `cli/cli.go` reads the flags and the names of each
  command, except the hidden `toml`. A word that starts with `-` is a flag, and
  `--` gives `<command> has no flag --`. `Run` looks for a literal `--json` in
  all arguments before `parse` runs.
- **Text of a value.** `CommandText` of `core/effect.go` skips each text that
  starts with `-`, and tries JSON with a space before it. `commandsOf` of
  `tui/toolkeys.go` is its one caller.
- **Findings.** `observe` of `repo/repo.go` is the one place that makes a
  finding, with the path of `findingPath(msg)`: the values file that the message
  names. The Mac makes no finding.
- **Trial.** The five cases of D5 ran in a scratch copy. Each gave the message
  that `02-check-and-tests.md` names, with the default `ratio = 0.5` in the
  fixture, and all other core tests passed.
- A test of the Mac side must set `BOOTSTRAP_CACHE` or `XDG_CACHE_HOME` to a
  temporary folder. `HOME` alone is not enough.

## Out of scope

- A `Same as:` line for an own pack or a tool whose name starts with `-`. No
  catalog name has that form.
- A release. A person cuts it later.
- `core.PlanResult.Dirty()`, which has no caller, and the overwrite of an edit
  that a removal script makes in a values file. The run before reported both.

## Parked

none
