# U4 — TUI: the review, the picks at Apply and the result

- **Read first:** `cli/internal/tui/review.go`, `form.go`, `tui.go`,
  `screens_test.go`, `screens_review_test.go`, and "The TUI" of
  `docs/design/cli.md`.

## Ruling

> D1: The user ruled: "Ask and change". Apply asks for each missing or wrong
> pick, as the CLI does, and e on the tool that owns the { from } choices
> changes a pick at any time.

> D3: The user ruled: "Show and stop". When PlanResult.Stopped() is true, the
> review shows each open item and the CLI command to run, Apply is off, and
> the change list stays. It shows a command only for an item whose tool the
> files select, because the command refuses each other tool. After the
> commands, the review says Then open the TUI again, because the TUI reads the
> values only at its start and after Apply.

> D9: It is a removed tool as each other: Effect.Removed and the dropped tools
> of Plan hold it, so its removal script runs, its version record and its
> overrides go, its seeds are listed, and the change list shows remove <tool>
> (a dependency that no tool needs). The remove dialog of the TUI lists it as
> today. A dependency with selectable = false is dropped too, with its removal
> script, but no dialog and no change list names it, as today. Only a tool
> that is selected in the files and not after the last item of the list is a
> removed tool. A tool that one item adds and a later item drops only leaves
> the list: no removal script, no line and no open item (D3). When a later
> item names it or needs it again, no removal script runs for it. A dependency
> that a later item needs again has no line that says that it leaves: the
> review compares each item with the Effect of the whole list. A tool that one
> item removes by its name and a later item names again shows both lines and
> starts with an empty table, as today.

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

> D11: e works on a selected tool that has questions, { from } choices, or
> both. For a tool with { from } choices, a dialog Reading the picks ... with
> the spinner runs core.PicksOf in the background; esc cancels it. The form
> then has the fields of the questions, then one field for each pick that has
> 2 or more candidates or is wrong, and that the overrides file does not set.
> The label is Which tool is the default for <key>?, the field starts with the
> pick of now, and ctrl+n and ctrl+p move through the candidates. The text
> must be a candidate, else Accept refuses the field with the text Give one
> of: <candidates>. For a wrong pick with no candidate, the form says under
> the label No selected tool gives <from>, and Accept refuses a text with
> Leave it empty. An empty text is accepted only when no layer sets the pick
> without the change list, or when that pick is wrong (so it takes back a pick
> of the list), because a cleared pick stops the next sync: a wrong pick is
> then cleared, and a pick with no tool stays as it is. When no field is left,
> a dialog says No pick to change: a pick needs 2 or more selected tools, and
> the overrides file must not set it. When PicksOf gives an error, a dialog
> shows it, and after a key the form opens with the questions alone, or no
> form when the tool has none. Read-only mode refuses e as today.

> D12: In List.Picks, one entry for each owner and key; a new answer replaces
> the old one, and an answer that equals the pick that a layer sets without
> the change list removes the entry. A layer is the values file or one below
> it. A pick that the merge takes only because it has one candidate is not
> set, so an answer that names it stays on the list and is written. So an
> unchanged field writes nothing. When no pick and no answer of the tool then
> differs from the file, the tool also leaves m.edits, so it is no change. The
> same is true when a pick leaves the list with its tool. A pick that e
> changed counts as one change of its tool in changes(), together with its
> answers (m.edits). A pick that Apply asked or cleared is no change of its
> own, and it lives for that Apply only: when Apply ends with no write (a
> Cancel, a no, or a failure that keeps the list), it leaves List.Picks, an
> entry of e that it replaced comes back, and the next Apply asks or clears
> again. After a no, the review shows the plan from before the questions of
> the picks; after a Cancel or a failure, the main screen shows, as today.
> When the plan after the answers fails, its error dialog shows over the
> review with the plan from before the questions of the picks. When the plan
> after the answers finds a file that is not committed, the review shows that
> plan with its Not committed lines, so the user sees why Apply stops; the
> asked picks leave List.Picks as after a no. When an item leaves or enters
> the list, each pick goes whose owner is not selected, or that names a tool
> that is not selected. A pick that e cleared names no tool, so it stays while
> its owner is selected. The review shows a pick of the list under Answers as
> <key> = <tool>, or <key> has no pick.

> D13: A new function of internal/core, PicksOf(sd Side, l List, o Options),
> gives each pick of the selection after the list, also a pick that is set,
> the picks that the overrides file sets, and for each pick if a layer sets it
> or the merge took its one candidate. It uses the merge of writePicks, and
> runs no removal script, no migrate script and no dry run of the sync. The
> rules which picks to ask, which to clear and the text of the line of a
> missing pick move from internal/cli to exported functions of internal/core,
> and the CLI uses them, with the same behaviour as today except D14.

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

> D16: Four failures, and the success as today. (1) Synced false: the error
> lines, then Apply stopped before the sync. <n changes are kept>. (2) Synced
> true, no Err, Feature false and a code that is not 0 or 4: the exit code
> line, one line for each path of PutBack, also none, then The sync failed. <n
> changes are kept>. as today. (3) Synced true and Err set: the error lines,
> then The sync failed, and a file did not go back. <n changes are kept>. With
> code 4, the success of today also shows one line for each failed outcome.
> (4) Feature true, only on the Mac: the exit code line, one line <mark>
> <path>: <message> for each failed outcome, with the mark of an error line,
> then Your changes are written, but a script failed. Press any key to go
> back. In case 4 the TUI reads the values again and clears the change list,
> as after a success. Each result line of a failure ends with Press any key to
> go back., as today. An error of tea.Exec before Apply ends is case 1. When
> Apply ended and only the restore of the terminal failed, the TUI shows the
> result of Apply, with the error as its first line.

> D20: All six open gaps of 2026-12-27-tui-screen-tests and all three of
> 2026-12-27-project-packs. G1 of tui-screen-tests closes with no change:
> TestScreenHelper is harmless and examines rulings of that plan. Its G3
> closes with D4 to D9, G4 with U5, G7 with D16, G8 with U7 and G9 with D19.
> Of project-packs, G1 closes with D15, G2 with U2 and G3 with U7. The parked
> record 2026-12-09-tui-defaults-screen closes with D1.

> D22: teams, the default. U3, U4 and U5 run one after the other, because each
> one edits Go files of the unit before it, and a file that is half written
> stops each test of the package.

> D23: Each new or changed screen of U4 and U5 has a golden file, written with
> UPDATE_GOLDEN=1 go test ./internal/tui in cli/, and the unit reads each
> changed file before it returns. A golden changes only when a ruling of this
> plan changes its screen. The names of tools in a test are not real tools.
> The key texts, colors and widths follow the screens that exist.

## Edits

1. **`form.go`** — a field for a pick beside the field for a question: a label,
   the candidates, the check of D11 at Accept. The behaviour of a question field
   does not change.
2. **`review.go`, `apply`** — the picks of D10 after the questions. The mark
   that the picks were asked lives for one Apply (D10).
3. **`review.go`, `reviewBody`** — the lines of the missing picks (D10), the
   picks of the list (D12), and for a stopped plan (D3) a section `Decision` in
   place of `Files`: the text of each item, and the command of each `RemoveTool`
   and `Replace` item of the list, from `cliOf`, after the words `Run in the
   terminal:`. A stopped plan has no `enter apply` in the key line, and `enter`
   does nothing. A plan that stops after the questions of Apply shows the same
   review.
4. **`review.go`, `changeLines`** — a removed dependency shows under an item
   only when the Effect of the whole list also removes it (D9), with a test of
   `remove` then `add`.
5. **`review.go`, `afterApply`** — the cases of D16, with `ApplyResult`.
6. **`tui.go`, `form.go`** — `List.Picks` in the change list, and its pruning
   (D12).
7. **Tests and goldens** — one screen for each new state: the form of a pick,
   the review with a missing pick, the review of a stopped plan, and the cases
   1, 3 and 4 of D16. A test that an empty answer does not ask again.

## Verification

- In `cli/`: `mise x -- go test ./internal/tui/` is green with no
  `UPDATE_GOLDEN`.
- `git diff --stat` shows no changed golden outside the states of this unit.
- `mise x -- mise run code:format --all` and `mise x -- mise run code:lint
  --all` are green.

## Guardrails

- Touch no path outside `owns`. Edit no document: report it as DOCS FALSIFIED.
- No Go file of the engine names a tool (`TestEngineNamesNoTool`).
- Delete with `rm`, never `git rm`.
- `internal/tui` never imports `internal/cli`.
- `e` and the Detected tab are U5.

## Commit

`feat: the tui asks the default picks and shows the true result of an apply`
