# The `github` tool

GitHub: the `gh` CLI, actionlint, pinact, and the issue and pull request
templates.

| Property     | Value                                                                                                           |
| ------------ | --------------------------------------------------------------------------------------------------------------- |
| Root only    | No                                                                                                              |
| Depends      | None                                                                                                            |
| Parent       | None                                                                                                            |
| Default envs | dev, ci                                                                                                         |
| Seeds        | `.claude/skills/github-actions/references/local.md`, only with `claude` skills and a `.github/workflows` folder |

## When the tool is relevant

- The `origin` remote of the repository is on GitHub.
- The repository has `.github/`.

`bootstrap detect` runs the detect script of the tool (see "Scripts").

Select `github` or `gitlab`, not both. The `pr` merge model needs the CLI of
the forge.

## What the tool ships

| Path in the repository                                    | Kind      | Use                                                                                                                         |
| --------------------------------------------------------- | --------- | --------------------------------------------------------------------------------------------------------------------------- |
| `.github/ISSUE_TEMPLATE/bug_report.yml`                   | Synced    | The bug report form.                                                                                                        |
| `.github/ISSUE_TEMPLATE/feature_request.yml`              | Synced    | The feature request form.                                                                                                   |
| `.github/ISSUE_TEMPLATE/config.yml`                       | Template  | The issue template config.                                                                                                  |
| `.github/pull_request_template.md`                        | Synced    | The pull request template.                                                                                                  |
| `.config/mise/tasks/code/lint/07-pinact.py`               | Synced    | The task `code:lint:07-pinact`.                                                                                             |
| `.config/mise/tasks/setup/deps/70-pinact.py`              | Synced    | The task `setup:deps:70-pinact`.                                                                                            |
| `.config/mise/conf.d/github/mise.<env>.toml`              | Generated | The mise config of this tool.                                                                                               |
| `.claude/skills/github-actions/SKILL.md`                  | Template  | The Claude Code skill `github-actions`. Only with `claude` skills and a `.github/workflows` folder.                         |
| `.claude/skills/github-actions/references/conventions.md` | Synced    | The conventions of the skill `github-actions`. Only with `claude` skills and a `.github/workflows` folder.                  |
| `.claude/skills/github-actions/references/local.md`       | Seed      | The own rules of the repository for the skill `github-actions`. Only with `claude` skills and a `.github/workflows` folder. |

`config.yml` has the contact links only when the values file has `repo_url`.

The skill files have the condition `claude.skills`: the sync writes them only
when the repository selects the `claude` tool and its value `skills` is `true`
(the default). They also have `requires = [".github/workflows"]`: a repository
with no workflow gets no skill. `SKILL.md` names `references/conventions.md` and
`references/local.md`. See [`claude-tool.md`](claude-tool.md).

## mise tools

| mise tool    | Version  | Environments | Note                                            |
| ------------ | -------- | ------------ | ----------------------------------------------- |
| `gh`         | `latest` | dev, ci      | Issues, pull requests, and the `pr` merge model |
| `actionlint` | `latest` | dev, ci      | The workflow linter                             |
| `pinact`     | `latest` | dev, ci      | The commit SHA pins of the GitHub Actions       |

## Tasks

| Task                   | Use                                                                                                                               |
| ---------------------- | --------------------------------------------------------------------------------------------------------------------------------- |
| `code:lint:07-pinact`  | Run `pinact run --fix=false --no-api` on the workflows and the `action.yml` files. It fails when an action has no commit SHA pin. |
| `setup:deps:70-pinact` | Only with `--upgrade`: run `pinact run --update --min-age <min_age>`, which pins each action and upgrades it.                     |

`code:lint` runs the gate, and `setup` runs `setup:deps:70-pinact`. The
`git:merge:<branch>` tasks of the `git` tool use `gh` under the `pr`
landing, also to find an open pull request. `git:worktree:delete`,
`git:worktree:clean`, `git:land:close` and `git:land:finish` use it to find a
merged or an open pull request; without it, a merged request is no proof.

- A pin is a commit SHA with the version in a comment, for example
  `actions/checkout@<sha> # v4.2.2`. A tag can move to another commit, but a
  SHA cannot. The pins are an exception to the rule that only the
  dependencies that ship are pinned, because a CI job can hold secrets.
- `code:lint:07-pinact` is offline (`--no-api`): it examines only that each
  `uses:` has a 40-character SHA. It needs no token. Its files are
  `.github/workflows/*.yml`, `.github/workflows/*.yaml`, and each
  `action.yml` and `action.yaml`, from `gate_files`. Without pinact in the
  mise config, the gate prints nothing and exits 0; a declared but missing
  pinact fails it. `--fix` changes nothing, because a pin needs the GitHub
  API: run `mise run setup --upgrade`.
- A plain `setup` does nothing in `setup:deps:70-pinact`. With `--upgrade`, it
  pins and upgrades the actions of `.github/workflows/` and of each
  `action.yml` and `action.yaml` that git lists. It skips a release that is
  newer than
  `min_age` days. `--update` can also move an action to a new major version,
  for example from `v4` to `v7`: read the release notes of each major change
  in the diff before you commit it.
- The GitHub API needs a token. The task gets `GITHUB_TOKEN` from the
  user-level fnox config of the Mac side: it runs
  `fnox -c ~/.config/fnox/config.toml -P pinact exec -- mise x -- pinact …`.
  Thus only pinact gets the token. The profile `pinact` gives the read-only
  token of the Keychain item `global/GITHUB_API_TOKEN` (see the `fnox`
  section of [`docs/setup/tools.md`](../../setup/tools.md)). The task does not
  use `gh auth token`, because that token can write. Without fnox, or without
  the profile, the task prints a warning and the setup continues. A missing
  Keychain item stops the task with the error of fnox. See
  [`docs/design/fnox.md`](../../design/fnox.md) ("The exception of the user
  token").

## Scripts

| Script           | Kind   | Use                                            |
| ---------------- | ------ | ---------------------------------------------- |
| `scripts/detect` | detect | `match` with a `.github/` folder, else `none`. |

The sync runs the scripts from the clone of `bootstrap`, and never copies
them. See [`docs/design/tools.md`](../../design/tools.md).

## Contributions

| Tool         | Shared file                      | Items                                                                                                        |
| ------------ | -------------------------------- | ------------------------------------------------------------------------------------------------------------ |
| `pre-commit` | `.config/pre-commit-config.yaml` | The local hook block `actionlint`. It runs `mise x -- actionlint` on `.github/workflows/*.yml` and `*.yaml`. |
| `vscode`     | `.vscode/extensions.json`        | `github.vscode-github-actions`.                                                                              |
| `claude`     | `CLAUDE.md`                      | The gate line of `code:lint:07-pinact` (`[contributes.claude.claude_md.gates]`).                             |

The `claude` tool writes the line into the bootstrap section of `CLAUDE.md`,
only when the repository selects `claude`. See
[`claude-tool.md`](claude-tool.md).

## Values

| Key       | Default | Use                                                                                                                                                                                              |
| --------- | ------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `min_age` | `7`     | The cooldown of `setup:deps:70-pinact --upgrade`, in days: a newer release of an action is skipped. `0` turns it off. Another value than a whole number of 0 or more stops the task with code 2. |

No questions. The template reads the top-level key `repo_url`.
See [`docs/design/bootstrap-config.md`](../../design/bootstrap-config.md).

## Files the repository supplies

None.

## Adapt to the repository

1. Set `repo_url` in the values file to the GitHub web URL of the repository
   ("Step 6: Write the other values and sync again" of
   [`index.md`](../index.md)).

## Migration

`github` replaces these files, if they exist:
`.github/ISSUE_TEMPLATE/bug_report.yml`, `feature_request.yml`, `config.yml`,
and `.github/pull_request_template.md`.

1. Before the first sync, compare them with the shared files. Tell the user
   about each repository-specific change, for example an extra contact link.
2. Remove `gh`, `actionlint` and `pinact` from the repository-owned mise
   files.
3. Run `mise run setup --upgrade` to pin each action to a commit SHA. Until
   then, `code:lint:07-pinact` fails on each action with a tag. For a
   repository that already selects `github`, `bootstrap migrate` runs the
   tool step `repo/tools/github/migrations/2.py` (version 2). It asks about
   each file with a tag: the pins need the network and a token. When
   `bootstrap migrate` exits 6, paste its prompt into an AI app.
4. An own copy of the skill `github-actions`: the next sync writes `SKILL.md`
   and `references/conventions.md` over it. Move the own rules to
   `references/local.md`. The other files of the folder stay.
