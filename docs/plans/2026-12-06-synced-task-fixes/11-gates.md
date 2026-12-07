# U11 — Gates

- **Read first:** this plan's `index.json` (`gates`).

## Ruling

The plan names no generator. The synced copies below `.config/mise/tasks/`
are written by the self-sync after landing (A1), never in the run.

## Edits

1. None. Run the full wave gate and report its result:
   `mise x -- mise run code:lint --all`.

## Verification

- `mise x -- mise run code:lint --all` passes.
- `mise x -- mise run code:format --all` passes.

## Guardrails

- Do not bump a version and do not run `mise run setup:configs`.
- Do not edit a file.

## Commit

None: the unit changes no file.
