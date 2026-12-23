# U5 — Docs

- **Read first:** each owned file that a `DOCS FALSIFIED:` line names, and
  `docs/memory/decisions/2026-11-28-tool-skills-are-bootstraps.md`.

## Ruling

> D8: No file of repo/ or macos/ uses the new forms in this plan, save the
> header comments of the two packs files. The user approved: the engine lands
> first, then the release of bootstrap by hand, then
> docs/plans/2026-12-23-skill-tools-samples. An engine of today stops each sync
> with code 2 on a member value.

> D11: The record
> docs/memory/decisions/2026-12-23-bootstrap-owns-stack-knowledge.md holds the
> rulings of the user of 2026-12-22 and 2026-12-23 in the section Rulings of the
> user of index.md, and names the two reversals of
> docs/memory/decisions/2026-11-28-tool-skills-are-bootstraps.md: the other
> stack knowledge no longer stays in stackgen, and ux-gate goes to vwf. It also
> names the reversal or change of B1 to B4, B9 and B11 and of the split of the
> stack knowledge in
> docs/memory/decisions/2026-11-14-bootstrap-plugins-split.md. It also says that
> the content rule D5 of
> docs/memory/decisions/2026-11-28-tool-skills-are-bootstraps.md is replaced by
> the stricter rule.

## Edits

1. **`docs/memory/decisions/2026-12-23-bootstrap-owns-stack-knowledge.md`** —
   the
   record of D11, in the form of the other records of that folder.
2. **`docs/design/tools.md`** — `when` as a list, the item test and the `{name}`
   (the `[files]` and `[tasks]` tables, `each`), and `[choices]` for a list.
   In "Skills", replace the content rule with rule 3 of the user and point to
   the
   new record.
3. **`docs/design/packs.md`** — labels, member values, what `add pack` does with
   them, the own packs, and the sentence that each side has one packs file.
4. **`docs/design/bootstrap-config.md`** — `packs.toml` in the table of the
   files
   and its keys, and the sync flag of `[projects.*]`.
5. **`docs/design/cli.md`** — `add pack`, `config`, `check`, `catalog` and
   `describe`.
6. **`docs/design/repo.md`** — the order of `when` and `each`.
7. **`docs/sync/vwf.md`** — only the facts that changed: `catalog` gives labels
   and values, `describe` gives the own packs, and the key `packs.<name>` of
   `config`. The new way of work of vwf comes in plan 3.
8. **`CLAUDE.md`** — the values of `config` and the new e2e cases. Do not edit
   its
   bootstrap section.
9. **`repo/packs.toml`, `macos/packs.toml`** — only the header comments.
10. **`docs/memory/decisions/2026-11-14-bootstrap-plugins-split.md`** (the owner
    of
    the stack knowledge, B1 to B4, B9 and B11),
    **`docs/memory/decisions/2026-11-28-tool-skills-are-bootstraps.md`** and
    **`docs/memory/gaps/2026-11-28-stackgen-tool-knowledge-moves-parked.md`** —
    one line at each replaced ruling (the other stack knowledge, `ux-gate`, D5)
    that points to the new record. Plan 3 closes the gap record.
11. Run `vwf:docs-sync` over the range, and fix each passage that it names.

## Verification

- `mise x -- mise run code:lint --all` and `mise x -- mise run code:format
  --all`
  are green.
- Each `DOCS FALSIFIED:` line of the units has an edit.

## Commit

`docs: pack values, own packs and the owner of the stack knowledge`
