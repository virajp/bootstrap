# U2 — The times of updateall

- **Read first:** `macos/tools/mise/tasks/updateall.py`,
  `macos/tools/mise/tasks/helpers.py`, `caseUpdateallMigrate` and
  `caseUpdateallBrewFails` of `e2e/mac/commands_test.go`.
- **Lazy-load:** "Task scripts" and "Task output" of `CLAUDE.md`, the section
  `mise` of `docs/setup/tools.md`.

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

> D5: Below 60 seconds: 12.4s, with one digit after the point. Below 60
> minutes: 3m 41s. Else: 1h 2m. Each form drops the rest and never rounds up,
> so 59.96 seconds is 59.9s. The Go function is Took of internal/report, and
> the Python function is took of macos/tools/mise/tasks/helpers.py. Both have
> tests with the same values: 0, 0.04, 12.46, 59.96, 60, 221.9, 3599.9, 3600
> and 3725 seconds, which give 0.0s, 0.0s, 12.4s, 59.9s, 1m 0s, 3m 41s, 59m
> 59s, 1h 0m and 1h 2m.

> D6: A step is each title of print_header or print_subheader in updateall.py
> that a command follows, and each mise task that updateall runs with no title
> of its own. Its line comes directly after its last command: print_success
> with "<name> (<time>)". The name is the title without " ...", or the name of
> the task, for example upgrade:brew. The render of the Mac tools is the step
> "Rendering the Mac tools". The migrate is the step "Migrating the Mac
> setup". Under "Applying macOS system settings", upgrade:power is a step of
> its own. A task that does not exist prints only its skip line. Without a
> terminal, no success line prints.

> D7: When updateall continues after the error (exit 1 of updateall:configs,
> upgrade:brew or upgrade:vscode, and the warning of a failed migrate), "
> (<time>)" goes at the end of that error or warning line, and no success line
> prints. When the error stops updateall, no time shows.

> D8: The title is "Setup complete! (<time> total)" on a terminal, else "Setup
> complete!". A run that exits 1 at the end prints no last line, as before.
> The time of a step and the total include the time that updateall waits for a
> password or an answer. The clock is time.monotonic().

## Edits

1. **`macos/tools/mise/tasks/helpers.py`** — `took`.
2. **`macos/tools/mise/tasks/updateall.py`** — the times of the steps and the
   total. The order of the steps, their commands and the exit codes stay.
3. **`e2e/mac/commands_test.go`**, with its row in `mac_test.go` — a case with a
   fake mise, with and without a
   terminal:
   - On a terminal, each step that ran has one line with its name and a time, a
     task that does not exist has none, and the end has the total.
   - With exit 1 of `upgrade:brew`, its error line has the time, and no success
     line names it.
   - Without a terminal, no line has a time.
   - `took` gives the values of D5.

## Verification

- `mise x -- go test ./e2e/mac/` is green.
- `UV_PYTHON=3.11 mise x -- go test ./e2e/mac/ -count=1` is green.
- `mise x -- mise run code:format --all` is green.

## Guardrails

- Run no `updateall` and no `mise bootstrap` on this Mac: only the test cases.
- Use the standard library only.
- Give each new test function the prefix `caseUpdateall`, and start the name of
  its
  row in `mac_test.go` with `updateall:`.
- Do not edit a doc.

## Commit

`feat: show the time of each step of updateall`
