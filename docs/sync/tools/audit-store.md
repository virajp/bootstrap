# The `audit-store` tool

The rules for an audit store in D1 or PostgreSQL. The tool gives rules, not an
install.

| Property     | Value |
| ------------ | ----- |
| Root only    | No    |
| Depends      | None  |
| Parent       | None  |
| Default envs | dev   |
| Seeds        | None  |

## When the tool is relevant

- The product keeps audit records in Cloudflare D1 or in PostgreSQL.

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

The keys of `[tools.audit-store]` in `.config/bootstrap/tools.toml`:

| Key         | Use                                                                                                              |
| ----------- | ---------------------------------------------------------------------------------------------------------------- |
| `env`       | The environments of the tool.                                                                                    |
| `datastore` | The answer of the one question, "Which datastore holds the audit records?": `d1` or `postgres`. It is necessary. |

Without an answer, `bootstrap sync` and `bootstrap check` stop with code 2. The
keys of the values file are in
[`docs/design/bootstrap-config.md`](../../design/bootstrap-config.md).

## Files the repository supplies

None.

## Adapt to the repository

1. Ask the user which datastore holds the audit records, and give the answer
   with `--answer audit-store.datastore=<d1|postgres>`.

## Migration

None.
