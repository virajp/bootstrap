# U10 — Docs

- **Read first:** each owned file that a `DOCS FALSIFIED:` line names.

## Ruling

> D10: No. The plan lands text and values, no runnable code. The wave review of
> the run examines the text against D1.

> D11: The handoff prompt of D9 takes its content, so U10 moves
> docs/memory/gaps/2026-11-28-stackgen-tool-knowledge-moves-parked.md to the
> same name with -resolved.md, as the folder does for a closed record, with a
> line that names the prompt, and changes the path in
> docs/memory/decisions/2026-11-28-tool-skills-are-bootstraps.md.

## Edits

1. **`docs/sync/tools/`** — each tool that wave 1 changed: skills, values,
   questions.
2. **`docs/sync/packs/stack-packs.md`** — the table of all the packs.
3. **`docs/sync/index.md`** — the new file `stackgen.md` and each changed list.
4. **`docs/design/tools.md`** — the table of the skills.
   **`docs/design/packs.md`** —
   the stack packs.
5. **`docs/setup/tools.md`** — the three Mac skills, when a sentence changed.
6. **`docs/memory/gaps/2026-11-28-stackgen-tool-knowledge-moves-parked.md`** —
   D11.
7. **`CLAUDE.md`** — the new prompt and the new test cases. Do not edit its
   bootstrap section.
8. Run `vwf:docs-sync` over the range, and fix each passage that it names.

## Verification

- `mise x -- mise run code:lint --all` and `mise x -- mise run code:format
  --all`
  are green.

## Commit

`docs: the lean skills and the stack packs`
