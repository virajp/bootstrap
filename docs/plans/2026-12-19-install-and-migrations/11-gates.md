# U11 — Gates

- **Read first:** `index.json` `gates` of this folder.

## Ruling

The plan runs no generator. A golden file below `testdata/` is a test file
of the unit that owns it: that unit updates it with the update flag of its
own test, as part of its test-first work. That is not a generator in the
sense of the unit contract of `index.md`. No
unit bumps a version: `release_levels` records `bootstrap` `MAJOR`, which
`/vwf:execute` writes at landing. D35: "cli/VERSION does not change in this
plan."

## Edits

None. This unit runs the gates over the finished tree and reports.

## Verification

- `mise x -- mise run code:format --all` exits 0.
- `mise x -- mise run code:lint --all` exits 0.
- `cd cli && mise x -- go vet ./...` and `mise x -- go vet ./...` at the root
  exit 0.
- `mise x -- go test ./e2e/migrations/` exits 0 (S1 to S6).
- `rg -n 'mise\.bootstrap\.packages|brew\.taps|mise_env\.[a-z]+\.tools|\[kinds'
  cli repo macos --glob '!**/testdata/**' --glob '!**/migrations/**'` finds
  only the refusal messages of the engine.
- `test ! -e cli/internal/oldform && test ! -e docs/sync/migrate.md`.
- `git diff --stat <branch base>..HEAD -- cli/VERSION` is empty.

## Guardrails

- Change no file. A red line is a finding for the unit that owns the file.

## Commit

None: this unit makes no commit.
