# U7 — Docs

- **Read first:** each owned file that a `DOCS FALSIFIED:` line names.

## Ruling

> D12: The user examines the three skills effect, flutter and cloudflare with d1
> first. After the landing, the session shows the user the three rendered skills
> and corrects them until the user accepts them; each correction lands as an own
> change. Then the session writes
> docs/memory/decisions/2026-12-23-lean-skill-samples.md with the line Accepted:
> yes and the remarks that plan 3 must follow. Plan 3 stops without that line.

## Edits

1. **`docs/sync/tools/`** — a file for each of the six tools, and the changes to
   `node.md`, `cloudflare.md` and `flutter.md`. In `cloudflare.md`, say that
   a project with a wrangler config needs `cf migrate` before `cf build` or
   `cf deploy`.
2. **`docs/sync/packs/`** — one file for the stack packs, `stack-packs.md`, with
   one table: pack, members, labels. Change the rule "one file for each pack" to
   this in `CLAUDE.md` and `docs/sync/index.md`: `base` has its own file, and
   the
   stack packs share one.
3. **`docs/sync/index.md`** — the lists of the files, and the sentence that
   `base`
   is the one pack.
4. **`docs/design/tools.md`** — the skill table, the category, and the limits of
   D9.
   **`docs/design/packs.md`** — the stack packs. **`docs/design/mise.md`** — the
   port `p:<id>:deploy` now has a tool that ships it.
5. **`CLAUDE.md`** — the new e2e cases. Do not edit its bootstrap section.
6. Run `vwf:docs-sync` over the range, and fix each passage that it names.

## Verification

- `mise x -- mise run code:lint --all` and `mise x -- mise run code:format
  --all`
  are green.

## Commit

`docs: the skill tools, the stack packs and the project tasks`
