# U7 — Gates

- **Read first:** `cli/internal/source/toml_test.go`.

## Ruling

> D26: No engine change and no release: the level is NONE. No migration step
> and no new version of the git tool, because no key, file or task goes away.

> D28: teams, the default. The units of wave 1 have disjoint paths.

> D29: This plan runs first. It gets into the requires list of that plan,
> whose priority becomes 40. The planner writes both edits when it lands this
> folder. No unit edits these two files.

## Edits

1. **`cli/internal/source/testdata/toml-yq.golden`** — generate it again in
   `cli/`:
   `UPDATE_GOLDEN=1 mise x -- go test ./internal/source/ -run
   TestTOMLMatchesYq`.

## Verification

- `mise x -- mise run code:lint --all` and `mise x -- mise run code:precommit
  --all` are green.
- `env CLAUDE_PLUGINS_CLONE=$HOME/Projects/github.com/virajp/claude-plugins mise
  x -- mise run test` is green.
- `git diff --stat` shows no file but the golden. With no change of the golden,
  the
  unit ends with no commit.

## Commit

`test: write the TOML golden again`
