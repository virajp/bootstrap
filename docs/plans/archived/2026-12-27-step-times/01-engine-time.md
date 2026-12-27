# U1 — The time in the last line of the sync

- **Read first:** `cli/internal/report/report.go`, `func Run`, `func run` and
  `func sync` of `cli/internal/cli/cli.go`, `cli/internal/cli/spinner.go`.
- **Lazy-load:** `e2e/mac/pick_test.go` (`macTerm`), `e2e/internal/repocase/`,
  `e2e/repo/commands/worktree_origin_test.go`.

## Ruling

> D1: The user ruled: the steps of updateall, and not the lines of mise
> bootstrap. Each step of updateall shows its time after it ends, and the end
> of updateall shows the total. bootstrap sync and bootstrap mac sync show the
> time of the whole command in their last line. No other line gets a time: not
> the clone line, not a list line, and not a line of BOOTSTRAP_VERBOSE=1. The
> output of mise, Homebrew and the other tools goes directly to the terminal,
> as before.

> D2: Only on a terminal. The engine shows it when a.progress is true: stderr
> is a terminal, and the command has no --json. updateall shows it when
> sys.stdout.isatty() is true. In each other case the output has the same
> bytes as before. There is no setting, no flag and no variable. NO_COLOR does
> not remove a time.

> D3: sync and mac sync, also with --dry-run, and also with a last line that
> reports a failure. A sync that runs the migrate first (need is true in func
> sync of cli.go) shows no time, because the migrate can ask questions. add,
> remove, replace, detect --add, migrate, check, mac check and the TUI show no
> time.

> D4: internal/report gets the variable Since of type time.Time, beside
> CloneShown, with the zero value for no time. Summary adds the text "
> (<time>)" at the end of its line when Since is not zero. func Run of cli.go
> keeps the start time of the command in the app. func sync sets Since to that
> start time immediately before the first call of run after the branch of
> need, when D2 and D3 permit it, and sets it to the zero value when it
> returns. The time thus includes the fetch of the clone and the plan.

> D5: Below 60 seconds: 12.4s, with one digit after the point. Below 60
> minutes: 3m 41s. Else: 1h 2m. Each form drops the rest and never rounds up,
> so 59.96 seconds is 59.9s. The Go function is Took of internal/report, and
> the Python function is took of macos/tools/mise/tasks/helpers.py. Both have
> tests with the same values: 0, 0.04, 12.46, 59.96, 60, 221.9, 3599.9, 3600
> and 3725 seconds, which give 0.0s, 0.0s, 12.4s, 59.9s, 1m 0s, 3m 41s, 59m
> 59s, 1h 0m and 1h 2m.

## Edits

1. **`cli/internal/report/took.go`** — `Took`, with its table test in
   `took_test.go`.
2. **`cli/internal/report/report.go`** — `Since` and `Summary`. A test in
   `report_test.go`: with the zero value the line is as before, else it ends
   with a time, for a success and for a failure.
3. **`cli/internal/cli/cli.go`** — the start time, and `Since` in `func sync`.
4. **`e2e/mac/time_test.go`** and **`e2e/repo/sync/time_test.go`** — a sync and
   a dry run under `script -q /dev/null` end with a time. The same sync without
   a terminal shows no time, and neither does a `check` with a terminal. On the
   Mac side, `mac add tool` with a terminal shows no time. Each case is skipped
   with one line when `script` is not on PATH.

## Verification

- In `cli/`: `mise x -- go test ./internal/report/ ./internal/cli/` is green.
- `mise x -- go test ./e2e/mac/ ./e2e/repo/sync/` is green.
- `mise x -- mise run code:format --all` is green.

## Guardrails

- Change no expected output of an existing test.
- Do not touch `e2e/mac/commands_test.go`: U2 owns it.
- Do not edit a doc.

## Commit

`feat: show the time of a sync in its last line`
