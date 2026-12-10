# U3 — The default-<feature> scripts of the Mac sync

- **Read first:** `cli/internal/source/inventory.go` (`ScriptNames`,
  `MigratePrefix`, `scriptOK`, about :20-40), `cli/internal/scripts/scripts.go`
  (the names, `Runner.Run`, `one`, `failed`, `Restart`, about :28-355),
  `cli/internal/macos/scripts.go` (`after`, about :94-121) and
  `cli/internal/macos/macos.go` (`state.run`, about :240-440, and
  `firstSetup`, about :455-495), top to bottom, before editing.
- **Lazy-load:** `cli/internal/values/merge.go` (`Result.Picks` of U1),
  `cli/internal/report/report.go` (`Warn`, `Error`, `Summary`),
  `cli/internal/fail/`, `e2e/mac/sync_test.go` (the after-script cases),
  `e2e/mac/helpers_test.go`, `docs/design/mac.md` (:289, the exit codes).

## Ruling

> D4: values.Result gets a field Picks []Pick, with Pick { Owner, Key, From,
> Tool string }: Owner is the tool of the [choices] entry, Key the dotted
> choice key, From the from path, Tool the pick ("" for none).

> D6: A tool can have a script scripts/default-<feature>, where <feature> is
> the last segment of the key of a { from } choice (default-ssh-agent for
> "defaults.features.ssh-agent"). The Mac sync runs the script of the picked
> tool of each such choice at each sync that is not a dry run, after the
> after scripts of stage all. It runs with the input of an after script. The
> script must be idempotent. scripts/default and the categories are not in
> this plan. User, 2026-12-09: 'it's better to run at each sync'; 'defer the
> categories'.

> D7: Its stdout is empty or one JSON object with the optional keys warnings
> (a list of strings), errors (a list of strings) and restart (a string). A
> warning prints as a warning (yellow), an error as an error (red). A script
> never stops the sync: an exit code that is not 0, or stdout that is not such
> an object, is one error line that names the script, plus its stderr lines.
> After all steps, the sync exits 1 when a script gave an error. User,
> 2026-12-09: 'if these scripts are running after install and/or files
> changes then they must only generate warning or error but never stop the
> sync'; 'both text color as well as exit 1 after all steps'.

> D8: A sync with a script error records bootstrap_commit. User, 2026-12-09:
> '1, record the commit after a script error'.

> D9: Exit 4 wins. The restart lines and the error lines print; the sync
> returns fail.Terminal and, as today for a restart, records no
> bootstrap_commit. User, 2026-12-09: '1, exit 4 wins'.

> D11: No Go file of cli/ names a tool or a feature.

> D15 (f) The feature scripts run one after another, in the order of
> Result.Picks. (g) The macos state keeps the picks in a new field (picks
> []values.Pick), set where toolValues keeps the merged values.

> D18 (c): A feature-script error does not undo an apply: U3 marks the result
> of a feature-script error in report.Result (one new bool field), and
> core.Apply restores the values file only when the code is not OK and not
> Terminal and a failed result is not a feature-script result.

> D19 (h): A feature-script error is a report.Result with Kind "script" and
> Path "scripts/default-<feature> of <tool>" and the new bool field; it
> appears in the --json outcomes as any result, with no change to plandata.go.
> (i) U3 adds default-<feature> to the message of inventory.go:445 and
> updates its pin in cli/internal/selection/form_test.go:126.

## Edits

1. **`cli/internal/source/inventory.go`** — add the prefix `DefaultPrefix =
   "default-"`. `scriptOK` accepts `default-<name>` when `<name>` is a valid
   key segment: `[a-z0-9][a-z0-9-]*`. Plain `default` stays refused (the
   categories are parked).
2. **`cli/internal/scripts/scripts.go`** — add `func (r Runner) Feature(res
   Result) (warnings, errors []string, restart string)`. It never returns a
   problem: not run gives nothing; an exit code that is not 0 gives the error
   `<shown path> failed with exit code <n>` plus one error for each stderr
   line; stdout that is empty gives nothing; stdout that is not a JSON object
   with only the keys `warnings` and `errors` (lists of strings) and
   `restart` (a string) gives the error `<shown path> did not print a valid
   result: <reason>`. Stderr of a script with exit 0 goes to stderr of the
   sync, as for an after script.
3. **`cli/internal/macos/scripts.go`** — add `func (s *state) features()
   (restart []string, errs int)`: for each `Pick` of `s.res.Picks` with a
   `Tool` that is selected, the job `default-<last segment of Key>` of that
   tool, with the input of an after script (`s.jobs` with `s.toolVals`); run
   them one after another, in the order of the picks (a runner with `Jobs:
   1`, or one `Run` for each job) (D15 f). `s.res` is a
   `*selection.Resolved`: keep the picks in a new state field `picks
   []values.Pick`, set in `toolValues` (about :533-557) beside the merged
   values (D15 g). Print each warning with `s.r.Warn("<tool>: <text>")`
   and each error with `s.r.Error("<tool>: <text>")`; gather the restart
   reasons as `<tool>: <reason>`. A tool with no such script runs nothing.
4. **`cli/internal/macos/macos.go`** — in `state.run`, after `s.after("all")`
   and its error return, call `s.features()`. Join its restart reasons to
   the ones of the after scripts. Then: with a restart, print the lines and
   `restartLine`, and return `fail.Terminal` (D9; no `recordCommit`, as
   today). Else record the commit as today; then, when `errs > 0`, call
   `s.r.Summary(1)` and return `fail.Other` (D7, D8). A dry run and
   `firstSetup` run no feature script.
5. **`cli/internal/report/report.go`** — one new bool field of `Result`
   that marks a feature-script error; the result has Kind `script` and Path
   `scripts/default-<feature> of <tool>` (D19 h). **`inventory.go:445`** —
   add `default-<feature>` to the list of the scripts of a tool in the
   message, and update its pin in `cli/internal/selection/form_test.go:126`
   (D19 i). **`cli/internal/core/apply.go`**
   (about :111-117) — restore the values file only when a failed result is
   not a feature-script result; with only feature-script errors, keep the
   values and return the code (D18 c). Test it in
   `cli/internal/macos/feature_test.go` or in a new
   `cli/internal/core/applyfeature_test.go` (add the file to the report).
6. **Tests.** `cli/internal/source/defaultscript_test.go` (new): `scriptOK`
   for `default-ssh-agent`, `default-x1`, `default`, `default-`,
   `default-Bad`. `cli/internal/scripts/feature_test.go` (new): `Feature` for
   empty stdout, warnings and errors, a restart, exit 3, bad JSON, an unknown
   key. `cli/internal/macos/feature_test.go` (new) if a unit test fits.
   `e2e/mac/featurescripts_test.go` (new, a new `Test` function): a scratch
   catalog with a `{ from }` choice and a picked fixture tool whose
   `scripts/default-<feature>` prints (a) a warning: exit 0, the yellow line,
   `bootstrap_commit` set; (b) an error: exit 1, the red line, the files
   synced, `bootstrap_commit` set; (c) exit 5 with stderr: exit 1, the error
   lines; (d) an error and a restart: exit 4, both lines, no new
   `bootstrap_commit`; (e) `--dry-run`: the script does not run (it writes a
   marker file; the file is missing). A tool that is not the pick does not
   run its script.

## Verification

- In `cli/`: `mise x -- go test ./internal/source/ ./internal/scripts/
  ./internal/macos/` is green, `TestEngineNamesNoTool` included.
- `mise x -- go test ./e2e/mac/` is green.

## Guardrails

- Do not touch `cli/internal/values/`, `cli/internal/misegen/` or
  `cli/internal/cli/`. Read `Result.Picks`; if U1 named it otherwise, report
  a QUESTION, do not rename it.
- Do not change the stop rules of the check and after scripts: they keep
  code 2.
- Do not edit `e2e/mac/mac_test.go`, `e2e/mac/helpers_test.go` or
  `macos/fixtures/` (S1).
- Delete with `rm`, never `git rm`.

## Commit

`feat: run the default-<feature> script of each pick in the Mac sync`
