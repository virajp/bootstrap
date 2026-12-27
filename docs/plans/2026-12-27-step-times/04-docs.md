# U4 — Docs

- **Read first:** "The output of a run" of `docs/design/cli.md`, "The entry
  tasks" and "The output" of `docs/design/mac.md`, the section `mise` of
  `docs/setup/tools.md`, and "Task output" and "Tests" of `CLAUDE.md`.

## Ruling

> D9: docs/plans/2026-12-27-project-packs, which changes cli/internal/cli/ and
> docs/design/, and docs/plans/2026-12-27-tui-screen-tests, which changes
> docs/design/cli.md and CLAUDE.md. Two plans that own the same path do not
> run at the same time.

The docs state the results of D1 to D8 of `index.json`.

## Edits

1. **`docs/design/cli.md`** — "The last line": the time, its format, the
   commands that show it, and that it shows only on a terminal and never with
   `--json`.
2. **`docs/design/mac.md`** — "The entry tasks": the time of each step of
   `updateall` and the total. "The output": the last line, with a pointer to
   `cli.md`.
3. **`docs/setup/tools.md`** — the section `mise`: the times of `updateall`, and
   that the wait for a password is part of a time.
4. **`CLAUDE.md`** — rule 7 of "Task output" (the last header of `updateall`),
   rule 5 of it (the
   exception: `updateall` prints the time line of a step after its `mise run`),
   the list of the functions of the Mac library (`took`), and the new cases of
   `e2e/mac` and `e2e/repo/sync` in "Tests". Do not edit the bootstrap section.
5. Run `vwf:docs-sync` over the delta of the run, and correct each passage that
   it names in these files. Return a QUESTION for a passage in another file.

## Verification

- `mise x -- mise run code:lint --all` and `mise x -- mise run code:format
  --all` are green.

## Commit

`docs: the times of updateall and of the sync`
