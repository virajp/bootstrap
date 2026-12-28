# U1 — Engine: the picks and the result of Apply

- **Read first:** `cli/internal/core/answers.go`, `plan.go` (`Plan`,
  `writePicks`), `apply.go`; `cli/internal/cli/init.go` (`finish`) and
  `select.go` (`askPicks`, `pickLines`).

## Ruling

> D1: The user ruled: "Ask and change". Apply asks for each missing or wrong
> pick, as the CLI does, and e on the tool that owns the { from } choices
> changes a pick at any time.

> D10: The TUI follows the CLI. A pick that the overrides file sets gets no
> question: the warning of the plan shows. A missing or wrong pick with 2 or
> more candidates gets a field in a form with the title Apply · <owner> needs
> <n> picks. The field starts empty. Under the label of a wrong pick, the form
> says <tool> is not one of the tools that give <from>. An empty answer means
> no pick. A wrong pick with an empty answer, or with fewer than 2 candidates,
> is cleared. Apply asks the picks one time, after the questions, and plans
> again; it never asks the same pick again in that Apply. Each enter apply in
> the review starts a new Apply, so a pick that is still missing is asked
> again after a no to Write <n changes>?. Cancel stops Apply, keeps the change
> list and goes to the main screen, as for a question. The review shows one
> line under Warnings for each pick that needs an answer and that the
> overrides file does not set: the line of D14 for a pick with no tool; for a
> wrong pick, <key> of <owner> is <tool>, which is not one of the tools that
> give <from>, and then Apply asks for a new pick or, with fewer than 2
> candidates, Apply clears it. Apply is still permitted.

> D13: A new function of internal/core, PicksOf(sd Side, l List, o Options),
> gives each pick of the selection after the list, also a pick that is set,
> the picks that the overrides file sets, and for each pick if a layer sets it
> or the merge took its one candidate. It uses the merge of writePicks, and
> runs no removal script, no migrate script and no dry run of the sync. The
> rules which picks to ask, which to clear and the text of the line of a
> missing pick move from internal/cli to exported functions of internal/core,
> and the CLI uses them, with the same behaviour as today except D14.

> D14: There is no bootstrap mac config, so on the Mac the line is: <key> of
> <owner> has no pick - set <last> = "<candidate>" in the table
> [tools.<owner>.<path>] of <values file>, or press e on <owner> in bootstrap
> mac tui (the candidates are <list>). <candidate> is the first candidate,
> <last> the last part of the dotted key and <path> the parts before it:
> chromium in [tools.mise.defaults.features]. With a key of one part, the
> table is [tools.<owner>]. On the repo side the line stays as today. With
> --json, both are warnings as today. Two more hints name a config command
> that is not for the Mac: the refusal of sync --answer
> (cli/internal/cli/cli.go) and the pending question with --json
> (cli/internal/cli/plandata.go). On the Mac, with the placeholders of today,
> they say use: add <key> = <value> to [tools.<tool>] of <values file>, and
> add each to its [tools.<tool>] table of <values file>, or give it with
> --answer <tool>.<key>=<value>. On the repo side they stay as today.

> D15: Apply returns one struct, ApplyResult: Code, Synced (the sync or the
> first setup ran), Feature (the code is not 0 or 4, and only feature scripts
> gave errors, so the changes stay), PutBack (the absolute path of each file
> that went back, sorted, empty when none), Outcomes and Err. A failed restore
> after the sync gives Synced true, an empty PutBack and Err. When a step
> before the sync fails and its changes cannot go back, Err holds both
> problems, the second as cannot put <file> back, and Synced is false. When
> Synced is false, PutBack is always empty, and the CLI prints no Put back
> line, as today. The CLI prints one line Put back <file> as it was before the
> command for each path of PutBack. After a migration of the repo side,
> PutBack holds the values folder only, as the line of today. PutBack has each
> path that Apply wrote, moved or deleted before the sync, also through a
> removal script, and the edited file when the sync changed it. A new file
> that goes away again is in it too, with the same line.

> D20: All six open gaps of 2026-12-27-tui-screen-tests and all three of
> 2026-12-27-project-packs. G1 of tui-screen-tests closes with no change:
> TestScreenHelper is harmless and examines rulings of that plan. Its G3
> closes with D4 to D9, G4 with U5, G7 with D16, G8 with U7 and G9 with D19.
> Of project-packs, G1 closes with D15, G2 with U2 and G3 with U7. The parked
> record 2026-12-09-tui-defaults-screen closes with D1.

## Edits

1. **`cli/internal/core/`** — add `PicksOf` (D13), and move to exported
   functions: the filter of the picks that the overrides file sets, the split of
   the picks into the ones to ask and the ones to clear (D10), and the line of a
   missing pick (D13, D14).
2. **`cli/internal/cli/select.go`, `init.go`** — use these functions. The
   questions and the order of `finish` stay as they are.
3. **`cli/internal/core/apply.go`** — return `ApplyResult` (D15). Replace
   `RestoredFile` with the paths of `PutBack`. Change the two callers:
   `cli/internal/cli/init.go`, and `cli/internal/tui/review.go` with no change
   of its screens; U4 changes these.
4. **Tests** — `cli/internal/core`: `PicksOf` with a set, a missing, a wrong and
   an overridden pick; each state of `ApplyResult`, with a failed sync after a
   change of `repo.toml` only and of both files. `cli/internal/cli` and
   `e2e/mac/pick_test.go`: the line and the two hints of D14, on both sides. An
   e2e case or a unit test of the CLI: `Put back` names `repo.toml` when only
   that file changed.

## Verification

- In `cli/`: `mise x -- go test ./...` is green.
- `mise x -- go test ./e2e/mac/ ./e2e/repo/detect/` is green.
- `grep -rn RestoredFile cli` prints nothing.
- `mise x -- mise run code:format --all` and `mise x -- mise run code:lint
  --all` are green.

## Guardrails

- Touch no path outside `owns`. Edit no document: report it as DOCS FALSIFIED.
- No Go file of the engine names a tool (`TestEngineNamesNoTool`).
- Delete with `rm`, never `git rm`.

## Commit

`feat: the engine tells the tui its picks and the result of an apply`
