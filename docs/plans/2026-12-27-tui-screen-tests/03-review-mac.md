# U3 — The review, Apply and the Mac TUI

- **Read first:** `cli/internal/tui/screens_test.go`, `review.go`, `tui.go`, and
  "The TUI" of `docs/design/cli.md`.
- **Lazy-load:** `cli/internal/core/plan.go` and `detect.go`,
  `docs/design/mac.md`.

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

**`cli/internal/tui/screens_review_test.go`** — the screens:

- **`review-`**: the dialog "Planning ...", a review with an added pack, an
  added tool, a removed tool, a warning and more files than the short list
  shows, the same review after `f`, a review with a target that is not
  committed, the consent "Write ... changes?", the form for a missing answer of
  Apply, and a plan that fails.
- **`applied-`**: a sync that passes with its line "Next", and a failed sync
  that put the values file back. After the failed sync and a key, the change
  list is still there.
- **`mac-`**: the start screen of `mac tui`, the details of a tool with its
  kind, the Detected tab with a package of no tool, and a review that removes a
  tool with the note of its kind.
- **`review-small`**: the screen of a terminal that becomes smaller than 100
  × 25. A terminal that is too small at the start has no golden: the test
  examines
  code 2 and the message.

## Verification

- In `cli/`: `mise x -- go test ./internal/tui/ -count=2` is green.
- A second `UPDATE_GOLDEN=1` run changes no file.
- `grep -rlE "/var/|/tmp/|/private/" cli/internal/tui/testdata` finds nothing.
- `mise x -- mise run code:format --all` is green.

## Guardrails

- Do not touch `screens_test.go` or a file that ships. When the helper cannot do
  a screen, write a helper function in your own file, with the prefix `review`.
- Run no sync and no command of the Mac.
- Do not edit a doc.

## Commit

`test: compare the screens of the review, apply and the mac tui`
