# U5 — Docs

- **Read first:** "Tests" of `CLAUDE.md`, and "The files of `cli/`" and "The
  TUI" of `docs/design/cli.md`.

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

## Edits

1. **`docs/design/cli.md`** — "The files of `cli/`": the golden screens, their
   folder, the mark ¶, the command that writes them again, and that a changed
   screen changes its golden in the same commit.
2. **`CLAUDE.md`**, "Tests", the item of `test:10-go` — one sentence: the
   screens of the TUI have golden files, with a pointer to that section. Do not
   edit the bootstrap section.
3. Run `vwf:docs-sync` over the delta of the run, and correct each passage that
   it names in the two files. Return a QUESTION for a passage in another file.

## Verification

- `mise x -- mise run code:lint --all` and `mise x -- mise run code:format
  --all` are green.

## Commit

`docs: the golden screens of the tui`
