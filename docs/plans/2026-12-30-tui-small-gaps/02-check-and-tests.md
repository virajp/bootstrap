# U2 — The check screen and the five core tests

- **Read first:** `findingLines` of `cli/internal/tui/check.go`; `checkFailed`
  of `cli/internal/tui/screens_run_test.go`; `configFixture` and
  `TestPlanConfigProblems` of `cli/internal/core/config_test.go`; "The files of
  `cli/`" of `docs/design/cli.md` for the update of a golden file.

## Ruling

> D4: It shows the message alone, for each finding. The path of a finding
> always comes from its message (findingPath of cli/internal/repo/repo.go), so
> no information goes. The field path of the JSON does not change. This
> reverses the form <path>: <message> of D24 of the plan
> 2026-12-29-tui-complete.

> D5: Five rows in the table of TestPlanConfigProblems. The code of the rules
> does not change.

## Edits

1. **`cli/internal/tui/check.go`** — `findingLines` shows the message alone.
   Correct its comment.
2. **`cli/internal/tui/screens_run_test.go`** — the finding of `checkFailed`
   with a path gets a message that names the file, as a real one does:
   `hue of hobb in .config/bootstrap/tools.toml is not a text`. Write
   `check-failed.golden` and `check-with-changes.golden` again, which both show
   `checkFailed`. The path shows one time.
3. **`cli/internal/core/config_test.go`** — add the default `ratio = 0.5` to the
   tool `m` of `configFixture`, and five rows to `TestPlanConfigProblems`:

   | Name                                    | Edit                                                        | Message                                                                                    |
   | --------------------------------------- | ----------------------------------------------------------- | ------------------------------------------------------------------------------------------ |
   | no JSON                                 | `tools.m.items` = `"x"`, with `[tools.m]`                   | `tools.m.items needs a JSON value`                                                         |
   | no number                               | `tools.m.ratio` = `"x"`, with `[tools.m]`                   | `tools.m.ratio needs a number, not x`                                                      |
   | a file and no key                       | `set(RepoValues, "x")`, with no path                        | `repo is not a key of the values: it names a file and no key`                              |
   | a path that is too long for an own pack | the path `pack`, `acme`, `m` of `OwnPacks`, an empty object | `packs.acme.m is not a key of the values: a key of the own packs is packs or packs.<name>` |
   | a `packs.toml` that does not parse      | the pack `acme`, with a `packs.toml` of the line `[pack`    | `cannot read .config/bootstrap/packs.toml: `                                               |

## Verification

- `mise x -- go -C cli test ./internal/core/ ./internal/tui/` is green, except a
  failure in a file that U1 owns.
- `grep -c 'bootstrap/tools.toml'
  cli/internal/tui/testdata/screens/check-failed.golden`
  gives 2: one line for the warning and one line for the finding.
- `mise x -- mise run code:lint --all` is green.

## Guardrails

- Do not change `cli/internal/repo/` or `cli/internal/core/config.go`.
- Do not change another golden file.

## Commit

`fix: the check screen shows the path of a finding one time`
