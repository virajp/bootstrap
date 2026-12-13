# U4 — Gates

- **Read first:** `index.json` `gates`.

## Ruling

> The fixed gates unit: it runs the one generator of this plan, the golden
> file `cli/internal/source/testdata/toml-yq.golden`, then the full wave
> gate and the plan gate lines, and reports each result. It bumps no
> version.

## Edits

1. **`cli/internal/source/testdata/toml-yq.golden`** — the golden hashes each
   TOML file of `repo/` and `macos/` (`cli/internal/source/toml_test.go`),
   and U1 changes `macos/tools/homebrew/tools.toml`,
   `macos/tools/mas/tools.toml` and `macos/tools/mise/tools.toml`: in `cli/`,
   run `UPDATE_GOLDEN=1 mise x -- go test ./internal/source -run
   TestTOMLMatchesYq`, and keep the result. Report each changed line that is
   not the line of one of those three files as a QUESTION.
2. Run each wave gate and plan gate line of `index.json`, and report each
   result.

## Verification

- `mise x -- mise run code:lint --all` is green.
- `env CLAUDE_PLUGINS_CLONE=$HOME/Projects/github.com/virajp/claude-plugins
  mise x -- mise run test` is green.

## Guardrails

- Bump no version. Edit no file but the golden. If a gate fails, report it
  as a QUESTION.

## Commit

`test: regenerate the TOML golden for the kinds of the Mac backends`
