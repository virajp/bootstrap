# U6 — Docs

- **Read first:** `docs/design/tools.md`, `docs/design/cli.md`,
  `docs/design/mac.md`, `docs/design/mise.md`, the sections the edits name.
- **Lazy-load:** the vwf `docs-sync` skill
  (`/Users/virajpatel/Projects/github.com/virajp/claude-plugins/.dev-marketplace/plugins/vwf/skills/docs-sync/SKILL.md`),
  `docs/design/bootstrap-config.md`, `CLAUDE.md` ("Tests").

## Ruling

> D1 to D11 of `index.json`: the pick rule, the dotted choice keys, the
> question of mac detect --add, the Picks API, the string-to-table override,
> the default-<feature> scripts and their output, bootstrap_commit after a
> script error, exit 4 over exit 1, the rendered contributions, and no
> domain name in the engine.

## Edits

1. Run `/vwf:docs-sync` over the branch delta and apply its findings, plus
   each `DOCS FALSIFIED:` line of U1 to U4.
2. **`docs/design/tools.md`** — the `[choices]` row and rules (about
   :630-665): the `{ from = "<path>" }` form, the dotted key, the pick rule
   for 0, 1 and 2 or more candidates, the two code 2 messages (D1, D2). The
   `[contributes.<tool>]` rules: a string can be a template, with `.config`,
   `.env` and `.packages` of its own tool (D10). The scripts of a
   tool: `default-<feature>`, when it runs, its input and its output (D19 a; D6,
   D7).
3. **`docs/design/cli.md`** — "The values of a tool": the two passes of the
   merge and the pick rule; the questions of `mac detect --add` and the line
   with `--yes` (D3); the exit codes: a feature script error gives 1 after
   all steps, and 4 wins (D7, D9).
   "The JSON contract": the outcome kind `script` of a feature-script error
   (D19 h).
4. **`docs/design/mac.md`** — the order of the sync steps: the feature
   scripts after the after scripts; `bootstrap_commit` after a script error
   (D8); "The run order" (about :249) and "The first setup and exit 4"
   (about :289).
5. **`docs/design/mise.md`** — the overrides: the string-to-table rule at
   `bootstrap.packages.<key>` and `tools.<name>` (D5).
6. **`docs/design/bootstrap-config.md`** — only if a values key or its check
   changed (a pick at a dotted path below `[tools.<tool>]`).
7. **`CLAUDE.md`** — "Tests": the new e2e/mac cases (picks, the override
   table, the feature scripts, the rendered contributions), one short clause
   each, in the style of the section. **`README.md`** — only a passage that
   the change falsifies, if docs-sync finds one.

## Verification

- `mise x -- mise run code:format --all` and `mise x -- mise run code:lint
  --all` are green.
- `grep -n 'from = ' docs/design/tools.md` and `grep -n 'default-<feature>'
  docs/design/tools.md docs/design/mac.md` find the new rules.

## Guardrails

- Edit only the owned docs. `docs/setup/` and `docs/sync/` change in the
  catalog folder `2026-12-09-mac-adoption-catalog`, not here.
- Write in the style of the docs (ASD-STE100).

## Commit

`docs: the picks, the feature scripts and the rendered contributions`
