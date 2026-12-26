# The `container-image` tool

The rules for container images. The tool gives rules, not an install.

| Property     | Value                                                                           |
| ------------ | ------------------------------------------------------------------------------- |
| Root only    | No                                                                              |
| Depends      | None                                                                            |
| Parent       | None                                                                            |
| Default envs | dev                                                                             |
| Seeds        | `.claude/skills/container-image/references/local.md`, only with `claude` skills |

## When the tool is relevant

- The repository builds a container image.

The tool has no detect script, so `bootstrap detect` never offers it. Ask the
user.

## What the tool ships

| Path in the repository                                     | Kind     | Use                                                                                         |
| ---------------------------------------------------------- | -------- | ------------------------------------------------------------------------------------------- |
| `.claude/skills/container-image/SKILL.md`                  | Template | The Claude Code skill `container-image`. Only with `claude` skills.                         |
| `.claude/skills/container-image/references/conventions.md` | Synced   | The conventions of the skill `container-image`. Only with `claude` skills.                  |
| `.claude/skills/container-image/references/local.md`       | Seed     | The own rules of the repository for the skill `container-image`. Only with `claude` skills. |

The tool is of the category `skills`: a tool that is only a Claude Code skill.
The skill files have `when = "claude.skills"`: the sync writes them only when
the repository selects the `claude` tool and its value `skills` is `true` (the
default). `SKILL.md` names `references/conventions.md` and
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

Only `env`. No questions. See
[`docs/design/bootstrap-config.md`](../../design/bootstrap-config.md).

## Files the repository supplies

None.

## Adapt to the repository

None.

## Migration

- An own copy of the skill `container-image`: the next sync writes `SKILL.md`
  and `references/conventions.md` over it. Move the own rules to
  `references/local.md`. The other files of the folder stay.
