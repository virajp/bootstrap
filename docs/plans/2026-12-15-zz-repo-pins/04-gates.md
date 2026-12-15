# U4 — Gates

## Ruling

> The fixed gates unit: it runs the generators of this plan, then the wave and
> plan gate lines, and reports each result. It bumps no version.

## Edits

1. In `cli/`: `UPDATE_GOLDEN=1 mise x -- go test ./internal/source
   ./internal/misegen`, and keep the result. The
   new script and the new table of `repo/tools/mise/tools.toml` explain a
   changed
   line of the `mise` tool. Each other changed line is a QUESTION.
2. Run the plan gate lines of `index.json`. Correct each expectation in an owned
   test file that the new script makes false, for example a list of the check
   scripts. A failure with another cause is a QUESTION.

## Verification

- Each wave and plan gate line of `index.json` passes.

## Guardrails

- Change no shipped file below `repo/` and no engine code: report the failure.
- Do not edit `cli/VERSION`.

## Commit

`test: update the expectations for the mise check script`
