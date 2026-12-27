# U7 — The project list of the TUI

- **Read first:** `cli/internal/tui/packs.go`, `packs_test.go`, `tools.go` (the
  modals), `review.go` and `tui.go`.
- **Lazy-load:** the commit of U3, `docs/design/cli.md` (the section of the
  TUI).

## Ruling

> D10: The user ruled: "Show a project list". On the repo side, the select of
> a pack on the Packs screen opens a window with each project of repo.toml, by
> name with its folder. The user marks one or more. Enter takes the marked
> projects, does nothing with none marked, and puts the pack into the change
> list with them. Esc closes the window with no change. With exactly one
> project, no window opens: the pack gets that project, and the change shows
> its name. With no project, a window shows the command that adds one,
> bootstrap config set repo.projects.<name>.folder <folder>, and the pack is
> not added. The review screen shows the note of the record. The text "Same
> as:" on the repo side shows the command with --project <name> for each
> marked project of a pack in the change list. No other mark gets the text.
> The undo of a pack that is only in the change list removes its record too. A
> deselect of a pack in the file removes its tools as today, and changes no
> record, as remove tool does (D7). A pack whose members are all selected
> already gets its record only with the CLI, because its select key is a
> deselect. The Mac TUI does not change.

## Edits

Write each test first, and see it fail.

1. **`cli/internal/tui/packs.go`** — the select of a pack asks for the projects
   per D10, and gives them to `core.Item.Projects`.
2. **The window** — use the modal of the package, with its keys and its style.
   Add no other form of window. The list scrolls when it is higher than the
   terminal.
3. **`cli/internal/tui/review.go`** — the record of the pack in the review.
4. **`cli/internal/tui/tools.go`** (`cliOf`) and the "Same as:" line of
   `packs.go` — the command with `--project` (D10).
5. **Tests** — with the helper `packsModel` of `packs_test.go`: two projects
   with one and with two marks, Enter with no mark, Esc, one project, no
   project, the undo of a pack of the change list, the text "Same as:", and
   the Mac side with no window and no `--project`.

## Verification

- In `cli/`: `mise x -- go test ./internal/tui/ ./internal/cli/` is green.
- `mise x -- mise run code:format --all` is green.

## Guardrails

- Add no dependency and no `teatest`.
- Do not edit a doc.

## Commit

`feat: ask for the projects of a pack in the tui`
