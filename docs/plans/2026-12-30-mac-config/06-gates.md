# U6 — Gates

- **Read first:** nothing.

## Ruling

> D18: teams, the default. No technical reason forces solo.

## Edits

none

## Verification

- `mise x -- mise run code:lint --all` is green.
- `mise x -- mise run code:precommit --all` is green, and changes no golden
  file.
- `mise x -- mise run test` is green.

## Guardrails

- This unit owns no file, because the plan has no generated file that another
  unit does not own.

## Commit

none
