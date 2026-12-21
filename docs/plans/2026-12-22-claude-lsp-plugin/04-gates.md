# U4 — Gates

- **Read first:** `gates` in the `index.json` of this folder.

## Ruling

The plan runs no generator, and no unit bumps a version.

- **D13** Who writes the golden files of cli/ that hold a hash or a text of
  tools.toml? "U1, with the update flag of the test, for example
  `UPDATE_GOLDEN=1 go test ./internal/source` in cli/. No other file of cli/
  changes." Rejected: A stale hash in toml-yq.golden.

## Edits

None. This unit runs the gates over the finished tree and reports.

## Verification

- `mise x -- mise run code:format --all` exits 0.
- `mise x -- mise run code:lint --all` exits 0.
- `git diff --name-only <branch base>..HEAD -- cli/` lists only files below a
  `testdata/` folder.

## Guardrails

- Change no file. A red line is a finding for the unit that owns the file.

## Commit

None: this unit makes no commit.
