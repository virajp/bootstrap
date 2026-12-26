# The `audit-store` tool

The rules for an audit store in D1 or PostgreSQL. The tool gives rules, not an
install.

| Property     | Value                                                                       |
| ------------ | --------------------------------------------------------------------------- |
| Root only    | No                                                                          |
| Depends      | None                                                                        |
| Parent       | None                                                                        |
| Default envs | dev                                                                         |
| Seeds        | `.claude/skills/audit-store/references/local.md`, only with `claude` skills |

## When the tool is relevant

- The product keeps audit records in Cloudflare D1 or in PostgreSQL.

The tool has no detect script, so `bootstrap detect` never offers it. Ask the
user.

## What the tool ships

| Path in the repository                                 | Kind     | Use                                                                                     |
| ------------------------------------------------------ | -------- | --------------------------------------------------------------------------------------- |
| `.claude/skills/audit-store/SKILL.md`                  | Template | The Claude Code skill `audit-store`. Only with `claude` skills.                         |
| `.claude/skills/audit-store/references/conventions.md` | Synced   | The conventions of the skill `audit-store`. Only with `claude` skills.                  |
| `.claude/skills/audit-store/references/local.md`       | Seed     | The own rules of the repository for the skill `audit-store`. Only with `claude` skills. |

The tool is of the category `skills`: a tool that is only a Claude Code skill.
The skill files have `when = "claude.skills"`: the sync writes them only when
the repository selects the `claude` tool and its value `skills` is `true` (the
default). `SKILL.md` has the part of the datastore of `datastore` only, and
names `references/conventions.md` and
`references/local.md`. See [`claude-tool.md`](claude-tool.md).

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

- An own copy of the skill `audit-store`: the next sync writes `SKILL.md` and
  `references/conventions.md` over it. Move the own rules to
  `references/local.md`. The other files of the folder stay.
