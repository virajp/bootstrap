# U1 — The helper, and the screens of the Tools tab

- **Read first:** `cli/internal/tui/tui.go`, `tools.go`, `review.go`,
  `modal.go`, `packs_test.go`, `readonly_test.go`, and "The TUI" of
  `docs/design/cli.md`.
- **Lazy-load:** the other files of the package, `docs/design/tools.md` for the
  keys of a `tools.toml`.

## Ruling

> D1: The user ruled: "Text and colors". A golden file holds the exact
> View().Content of the model, with its color codes, so cat in a terminal
> shows the screen in color. Each line ends with the mark ¶ after its last
> code, because the trailing-whitespace hook removes spaces at the end of a
> line. The lines are the parts of the content between its line breaks, so a
> content that ends with a line break gives a last line with only the mark.
> The file ends with one line break. A failed comparison prints the name of
> the file, the first line that differs, that line of both screens in quoted
> form (%q), and the command that writes the files again. When one screen has
> more lines, the first extra line differs from "no line". When the file is
> missing, the test fails with its name and the same command.

> D2: One file for each screen:
> cli/internal/tui/testdata/screens/<name>.golden. The prefix of the name is
> tools-, packs-, detected-, form-, main-, review-, applied- or mac-.
> UPDATE_GOLDEN=1 go test ./internal/tui writes them, as in the other tests of
> the engine. A person or an agent reads each new file before the commit.
> UPDATE_GOLDEN deletes no file. A test fails for each file of the folder
> whose name without .golden is not equal to a string literal of a
> screens_*_test.go file, so each case gives its name as one full literal, and
> an unused file goes by hand.

> D3: A small catalog that the helper writes into a temporary folder:
> categories, packs and tools of the test alone, never repo/ or macos/ of this
> repository. So a change of the real catalog changes no golden. Its names are
> of no real tool. The folder has fixed names below it, h/repo, h/clone and
> h/mac, and Options.Home is h, so the header shows ~/repo. The helper sets
> the variable HOME to h with t.Setenv, because core reads it on the Mac side,
> so no case uses t.Parallel. Side.Pwd is h/repo on the repo side and h on the
> Mac side, so each path of a review is relative. The helper sets source.GOOS
> to darwin and puts it back at the end, so the text of a tool that is not
> available is the same on each host. A case can give the helper a map of a
> path to a text, for the catalog, the values files and the repository. An
> entry replaces a file of the helper with the same path, and the helper
> writes each file before the one commit, so the dialog "Not committed" opens
> only for a case that changes a file later. No screen holds a temporary path,
> a commit or a time.

> D4: It makes the model with newModel, sends tea.WindowSizeMsg of 100 by 25,
> runs the load command, and then sends each key to Update, as Bubble Tea
> does. The helper runs the load command, and the plan command when a case
> asks for it. It drops each other command: the tick, the blink of the cursor
> of a form, a detection, Apply and tea.Quit. A case can examine that a key
> gave a command. So tick stays 0. It uses no tea.Program and no teatest, and
> it adds no dependency.

> D5: From the test. The tests of core and of e2e/ run the real ones. The
> Model gets one new field, plan, with the signature of planOf; newModel sets
> it to planOf, and startPlan calls it. A test sets it to a function that
> gives a prepared core.PlanResult or an error. The result of a detection is a
> detectMsg with a prepared core.Detection and the current detSeq, and the
> result of Apply is an appliedMsg. This field is the one change of the code
> that ships, and the TUI does the same as before.

> D6: The unit compares each new screen with "The TUI" of docs/design/cli.md.
> When a screen does not agree, or has an obvious defect, the unit stores no
> golden for it and returns a QUESTION with two answers: the screen is
> correct, so store it, or it is a defect, so the plan records a gap for a
> later plan and the screen gets no golden. This plan corrects no screen.

## Edits

1. **`cli/internal/tui/tui.go` and `review.go`** — the field `plan` of D5.
2. **`cli/internal/tui/screens_test.go`** — the helper:
   - The catalog and the values of the repo side and of the Mac side (D3), with
     a map of more files for a case. The repository is a git repository with one
     commit.
   - A function that makes the model and gives it the size, and one that sends
     keys by name, with the Enter, Esc, arrow, Tab and text keys.
   - The comparison with a golden file (D1, D2).
   - The test of an unused golden file (D2).
   - One test of the comparison: a changed character and a changed color each
     give a difference.
3. **`cli/internal/tui/screens_tools_test.go`** — the screens:
   - The start screen, with a selected tool, a dependency, a required tool
     `[=]`, a tool that is not available `[·]` and one that is not selected.
   - The right pane with its cursor, and the details of a tool.
   - A tool in the change list, `[+]` and `[-]`.
   - The search with results, and with no result.
   - The dialog of a removal with dependencies, and its blocked variant.
   - The alternatives of one parent, and the dialog of a replacement.
   - The dialog of a locked tool.

## Verification

- In `cli/`: `mise x -- go test ./internal/tui/ -count=2` is green, and
  `NO_COLOR=1 TERM=dumb mise x -- go test ./internal/tui/ -count=1` is green.
- A second `UPDATE_GOLDEN=1` run changes no file.
- `grep -rlE "/var/|/tmp/|/private/" cli/internal/tui/testdata` finds nothing.
- `mise x -- mise run code:format --all` is green.

## Guardrails

- Add no dependency. Change no other line of the code that ships.
- `TestEngineNamesNoTool` stays green.
- Do not edit a doc.

## Commit

`test: compare the screens of the tools tab with golden files`
