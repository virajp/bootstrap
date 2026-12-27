# U6 — Gates

- **Read first:** `cli/internal/source/toml_test.go`.

## Ruling

The gates unit owns the generated golden file (S1).

## Edits

1. **`cli/internal/source/testdata/toml-yq.golden`** — generate it again, in
   `cli/`:

   ```text
   UPDATE_GOLDEN=1 mise x -- go test ./internal/source/ -run TestTOMLMatchesYq
   ```

   The golden holds the hash of the parsed values. U8 changes the values of
   `repo/packs.toml`, so the line of that file changes, and no other line. If
   another line changes, return a QUESTION: a unit changed a value.

## Verification

- `mise x -- mise run code:lint --all` is green.
- `mise x -- mise run code:precommit --all` is green.
- `mise x -- mise run test` is green.

## Commit

`test: write the TOML golden again`
