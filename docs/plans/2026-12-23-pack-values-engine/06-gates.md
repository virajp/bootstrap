# U6 — Gates

- **Read first:** `cli/internal/source/toml_test.go`.

## Ruling

The gates unit owns the generated golden file.

## Edits

1. **`cli/internal/source/testdata/toml-yq.golden`** — generate it again in
   `cli/`:
   `UPDATE_GOLDEN=1 mise x -- go test ./internal/source/ -run
   TestTOMLMatchesYq`.

## Verification

- `mise x -- mise run code:precommit --all` is green.
- `env CLAUDE_PLUGINS_CLONE=$HOME/Projects/github.com/virajp/claude-plugins mise
  x -- mise run test`
  is green.
- `git diff --stat` shows no file but the golden. With no change of the golden,
  the unit ends with no commit.

## Commit

`test: write the TOML golden again`
