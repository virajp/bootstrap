# U3 — Docs

- **Read first:** `index.md` of this folder, and the `DOCS FALSIFIED:` lines
  of U1.
- **Lazy-load:** `${CLAUDE_PLUGIN_ROOT}/skills/docs-sync/SKILL.md`.

## Ruling

> The fixed docs unit: it runs `/vwf:docs-sync` over the branch delta and
> applies its findings, every `DOCS FALSIFIED:` line of U1, and the list of
> the docs below.

## Edits

1. Run `/vwf:docs-sync` over the branch delta and apply its findings inside
   the owned paths.
2. **`docs/setup/tools.md`** — the sections of `homebrew`, `mas` and `mise`:
   the inventory script and the kinds; the format passage of `brew:`,
   `brew-cask:` and `mas:` keys; the prune passage of `upgrade:brew`
   (`:961-964`).
3. **`docs/design/cli.md`, `docs/design/tools.md`** — name `homebrew` and
   `mas` as the tools that ship an inventory script today, if the engine
   folder left that open.
4. **`CLAUDE.md`** — only if docs-sync finds a passage.

## Verification

- `mise x -- mise run code:format --all` and `mise x -- mise run code:lint
  --all` are green.

## Guardrails

- Edit only docs.

## Commit

`docs: the Mac backend tools ship their inventory scripts and kinds`
