# U11 — Gates

## Ruling

> The fixed gates unit: it runs the generators of this plan, then the wave and
> plan gate lines, and reports each result. It bumps no version.

## Edits

1. In `cli/`: `UPDATE_GOLDEN=1 mise x -- go test ./internal/source
   ./internal/misegen`,
   and keep the result. A changed line that no `tools.toml` change of this plan
   explains is a QUESTION.
2. Run the plan gate lines of `index.json`. Correct each expectation in an owned
   test file that a change of this plan makes false, for example the list of the
   hooks, of the gate lines or of the synced files. A failure with another cause
   is a QUESTION.

## Verification

- Each wave and plan gate line of `index.json` passes.

## Guardrails

- Change no shipped file below `repo/` and no engine code: report the failure.
- Do not edit `cli/VERSION`.

## Commit

`test: update the golden files and the expectations for code:check`
