# U6 — Gates

- **Read first:** nothing.

## Ruling

The gates unit runs the gates of the plan. It owns no file, because this plan
has
no generated file that another unit does not own.

## Edits

none

## Verification

- `mise x -- mise run code:lint --all` is green.
- `mise x -- mise run code:precommit --all` is green, and changes no golden
  file.
- `mise x -- mise run test` is green.

## Commit

none
