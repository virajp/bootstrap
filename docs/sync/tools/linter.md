# The `linter` tool

The house linter and ShellCheck, `code:lint:05-linter`,
`code:lint:06-shellcheck` and `setup:linter`.
A required member of the `base` pack. `bootstrap remove tool <tool…>` refuses
it.

| Property     | Value   |
| ------------ | ------- |
| Root only    | No      |
| Depends      | `node`  |
| Parent       | None    |
| Default envs | dev, ci |
| Seeds        | None    |

## When the tool is relevant

Always. The `base` pack adds this tool, and the sync writes an empty
`[tools.linter]` table for it. The table gives values.

## What the tool ships

| Path in the repository                          | Kind      | Use                                 |
| ----------------------------------------------- | --------- | ----------------------------------- |
| `.config/mise/tasks/code/lint/05-linter.py`     | Synced    | The task `code:lint:05-linter`.     |
| `.config/mise/tasks/code/lint/06-shellcheck.py` | Synced    | The task `code:lint:06-shellcheck`. |
| `.config/mise/tasks/setup/linter.py`            | Synced    | The task `setup:linter`.            |
| `.config/mise/conf.d/linter/mise.<env>.toml`    | Generated | The mise config of this tool.       |

The `mise` tool ships the orchestrator `code:lint`.

## mise tools

| mise tool                | Version  | Environments | Note                                                                        |
| ------------------------ | -------- | ------------ | --------------------------------------------------------------------------- |
| `npm:@virajp.dev/linter` | `latest` | dev, ci      | Linter. Needs node. `minimum_release_age = "0h"` and `allow_low_downloads`. |
| `shellcheck`             | `latest` | dev, ci      | Shell linter                                                                |

## Tasks

| Task                      | Use                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          |
| ------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `code:lint:05-linter`     | Run the linter on the files of `gate_files`: the given files, else with `--all` every file, else the uncommitted files. Its `# FILES` header names the file types of `@virajp.dev/linter` 2.1.0 and the paths that a gate never lints. The task runs the linter with `--no-ignore`, so the ignores of the linter config have no effect and `gate_files` is the only list. `--fix` applies the fixes. When the mise config does not declare the linter, it prints nothing. When the linter is declared but missing, it fails. |
| `code:lint:06-shellcheck` | Run ShellCheck on the shell files of `gate_files`: `*.sh`, `*.bash` and each file whose `#!` names `sh`, `bash`, `dash` or `ksh`, but not a template (`*.tmpl`) or a file whose `#!` names another shell, for example zsh. Only warnings and errors fail. When the mise config does not declare ShellCheck, it prints nothing. When ShellCheck is declared but missing, it fails.                                                                                                                                            |
| `setup:linter`            | Write the linter config files, if they are missing.                                                                                                                                                                                                                                                                                                                                                                                                                                                                          |

`code:lint` of the `mise` tool runs `code:lint:05-linter` first, then
`code:lint:06-shellcheck`, then the other `code:lint:NN-<name>` tasks. The
file sets of the gates are in
[`mise.md`](mise.md#the-file-sets-of-the-gates).

## Scripts

None.

## Contributions

| Tool         | Shared file                      | Items                                                                                                           |
| ------------ | -------------------------------- | --------------------------------------------------------------------------------------------------------------- |
| `pre-commit` | `.config/pre-commit-config.yaml` | The hook block `lint`, which calls `code:lint --fix` with the files of the commit.                              |
| `vscode`     | `.vscode/extensions.json`        | `dbaeumer.vscode-eslint`, `foxundermoon.shell-format`.                                                          |
| `claude`     | `CLAUDE.md`                      | The gate lines of `code:lint:05-linter` and `code:lint:06-shellcheck` (`[contributes.claude.claude_md.gates]`). |

The `claude` tool writes each line into the bootstrap section of
`CLAUDE.md`, only when the repository selects `claude`. See
[`claude-tool.md`](claude-tool.md).

## Values

Only `env`. No questions.

## Files the repository supplies

None.

## Adapt to the repository

1. Move each linter step of the repository to a task `code:lint:NN-<name>`.

## Migration

`bootstrap migrate` runs the tool step
`repo/tools/linter/migrations/2.py`, which brings an older form of this tool
to version 2. It changes the old package name `@askviraj/linter` to
`@virajp.dev/linter`, and deletes an own pin of the old package. When `bootstrap
migrate` exits 6, paste its prompt into an AI app. See
[The migration scripts](../../design/cli.md#the-migration-scripts).

- Remove `npm:@virajp.dev/linter`, the old `npm:@askviraj/linter` and
  `shellcheck` from the mise files of the repository.
- Replace the old package name `@askviraj/linter` with `@virajp.dev/linter`
  in `eslint.config.mjs` and `.config/linter.yaml`.
- ShellCheck is now its own gate, `code:lint:06-shellcheck`. Move the
  `ignores` of `.config/linter.yaml` into `code_files.excludes` of
  `[tools.mise]`. The format step 4 asks about the `ignores`.
