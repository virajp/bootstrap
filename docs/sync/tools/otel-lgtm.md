# The `otel-lgtm` tool

The rules for OpenTelemetry with the Grafana LGTM stack. The tool gives rules,
not an install.

| Property     | Value |
| ------------ | ----- |
| Root only    | No    |
| Depends      | None  |
| Parent       | None  |
| Default envs | dev   |
| Seeds        | None  |

## When the tool is relevant

- The repository sends its telemetry with OpenTelemetry to the Grafana LGTM
  stack.

The tool has no detect script, so `bootstrap detect` never offers it. Ask the
user.

## What the tool ships

Nothing now. The tool is of the category `skills`: a tool that is only a Claude
Code skill. Its skill is not in `bootstrap` yet, so the sync writes no file for
it.

## mise tools

None.

## Tasks

None.

## Scripts

None.

## Contributions

None.

## Values

Only `env`. No questions. See
[`docs/design/bootstrap-config.md`](../../design/bootstrap-config.md).

## Files the repository supplies

None.

## Adapt to the repository

None.

## Migration

None.
