# The `pulumi` tool

Pulumi and the skill `pulumi`. A repository that deploys to Google Cloud also
selects `gcloud`.

| Property     | Value                                                                  |
| ------------ | ---------------------------------------------------------------------- |
| Root only    | No                                                                     |
| Depends      | None                                                                   |
| Parent       | None                                                                   |
| Default envs | dev                                                                    |
| Seeds        | `.claude/skills/pulumi/references/local.md`, only with `claude` skills |

## When the tool is relevant

- The repository has `Pulumi.yaml` or `Pulumi.yml`.

`bootstrap detect` runs the detect script of the tool (see "Scripts").

## What the tool ships

| Path in the repository                            | Kind      | Use                                                                                |
| ------------------------------------------------- | --------- | ---------------------------------------------------------------------------------- |
| `.config/mise/conf.d/pulumi/mise.dev.toml`        | Generated | The mise config of this tool.                                                      |
| `.claude/skills/pulumi/SKILL.md`                  | Template  | The Claude Code skill `pulumi`. Only with `claude` skills.                         |
| `.claude/skills/pulumi/references/conventions.md` | Synced    | The conventions of the skill `pulumi`. Only with `claude` skills.                  |
| `.claude/skills/pulumi/references/local.md`       | Seed      | The own rules of the repository for the skill `pulumi`. Only with `claude` skills. |

The skill files have the condition `claude.skills`: the sync writes them only
when the repository selects the `claude` tool and its value `skills` is `true`
(the default). `SKILL.md` names `references/conventions.md` and
`references/local.md`. See [`claude-tool.md`](claude-tool.md).

## mise tools

| mise tool | Version  | Environments |
| --------- | -------- | ------------ |
| `pulumi`  | `latest` | dev          |

## Tasks

None.

## Scripts

| Script           | Kind   | Use                                                                  |
| ---------------- | ------ | -------------------------------------------------------------------- |
| `scripts/detect` | detect | `match` with `Pulumi.yaml` or `Pulumi.yml` at the root, else `none`. |

The sync runs the scripts from the clone of `bootstrap`, and never copies them.
See [`docs/design/tools.md`](../../design/tools.md).

## Contributions

None.

## Values

Only `env`. No questions. See
[`docs/design/bootstrap-config.md`](../../design/bootstrap-config.md).

## Files the repository supplies

None.

## Adapt to the repository

1. If the Pulumi program uses the Google Cloud provider, also select
   `gcloud`.
2. If CI runs Pulumi, tell the user. The mise tool `pulumi` allows only dev.
3. The skill names one stack for each environment: `development`, `staging` and
   `production`. If the repository has other stacks, write them in
   `.claude/skills/pulumi/references/local.md`.

## Migration

- Remove `pulumi` from the repository-owned mise files.
- An own copy of the skill `pulumi`: the next sync writes `SKILL.md` and
  `references/conventions.md` over it. Move the own rules to
  `references/local.md`. The other files of the folder stay.
