# U5 — Gates

- **Read first:** `index.json` `gates`.

## Ruling

> The fixed gates unit: it runs the one generator of this plan, the golden
> file `cli/internal/source/testdata/toml-yq.golden`, then the full wave gate
> and the plan gate lines, and reports each result. It bumps no version.

## Edits

1. **`cli/internal/source/testdata/toml-yq.golden`** — in `cli/`, run
   `UPDATE_GOLDEN=1 mise x -- go test ./internal/source`. Keep only the lines
   of the four `tools.toml` files of U1 and of the fixture files of U2;
   report any other changed line as a QUESTION.
2. Run each wave gate and plan gate line of `index.json`, and report each
   result.

## Verification

- `mise x -- mise run code:lint --all` is green.
- `env CLAUDE_PLUGINS_CLONE=$HOME/Projects/github.com/virajp/claude-plugins mise
  x -- mise run test`
  is green.

## Guardrails

- Bump no version. Edit no file but the golden. If a gate fails, report it as
  a QUESTION.

## Commit

`test: run the gates of the declared task keys` — the orchestrator makes no
commit when the unit changed nothing.
