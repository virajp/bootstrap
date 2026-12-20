# The `gitleaks` tool

gitleaks: the secret scanner, and `code:sec:10-gitleaks`. A
required member of the `base` pack. `bootstrap remove tool <tool…>` refuses it.

| Property     | Value                   |
| ------------ | ----------------------- |
| Root only    | No                      |
| Depends      | `_security_base`        |
| Parent       | None                    |
| Default envs | dev, ci                 |
| Seeds        | `.config/gitleaks.toml` |

## When the tool is relevant

Always. The `base` pack adds this tool, and the sync writes an empty
`[tools.gitleaks]` table for it. The table gives values.

## What the tool ships

| Path in the repository                         | Kind           | Use                              |
| ---------------------------------------------- | -------------- | -------------------------------- |
| `.config/gitleaks.toml`                        | Seed, template | The gitleaks rules.              |
| `.config/mise/tasks/code/sec/10-gitleaks.py`   | Synced         | The task `code:sec:10-gitleaks`. |
| `.config/mise/conf.d/gitleaks/mise.<env>.toml` | Generated      | The mise config of this tool.    |

## mise tools

| mise tool  | Version  | Environments | Note           |
| ---------- | -------- | ------------ | -------------- |
| `gitleaks` | `latest` | dev, ci      | Secret scanner |

## Tasks

| Task                   | Use                                                                                                              |
| ---------------------- | ---------------------------------------------------------------------------------------------------------------- |
| `code:sec:10-gitleaks` | Scan the files that git knows for secrets. `--staged` scans only the staged changes. `--debug` adds `--verbose`. |

`code:sec` of the `mise` tool runs this task.

## Scripts

None.

## Contributions

| Tool     | Shared file | Items                                                                             |
| -------- | ----------- | --------------------------------------------------------------------------------- |
| `claude` | `CLAUDE.md` | The gate line of `code:sec:10-gitleaks` (`[contributes.claude.claude_md.gates]`). |

The `claude` tool writes each line into the bootstrap section of
`CLAUDE.md`, only when the repository selects `claude`. See
[`claude-tool.md`](claude-tool.md).

The `sec` hook of `_security_base` runs `code:sec`, which runs this
task.

## Values

Only `env`. No questions.

## Files the repository supplies

None.

## Adapt to the repository

1. Examine an existing `.config/gitleaks.toml`. A seed keeps an existing
   file. Without `[extend] useDefault = true`, gitleaks uses only the rules of
   the file. Tell the user.

## Migration

- Remove `gitleaks` from the mise files of the repository.
- Remove an old `gitleaks` hook. The tool step of `pre-commit` of
  `bootstrap migrate` asks about it.
