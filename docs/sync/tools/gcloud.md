# The `gcloud` tool

The Google Cloud CLI and the skill `gcloud`, for a repository that deploys to
Google Cloud.

| Property     | Value                                                                  |
| ------------ | ---------------------------------------------------------------------- |
| Root only    | No                                                                     |
| Depends      | `python`                                                               |
| Parent       | None                                                                   |
| Default envs | dev, ci                                                                |
| Seeds        | `.claude/skills/gcloud/references/local.md`, only with `claude` skills |

## When the tool is relevant

- The repository deploys to Google Cloud.
- A script, a task or a CI workflow calls `gcloud`.
- The repository selects `pulumi` with the Google Cloud provider.

`bootstrap detect` runs the detect script of the tool (see "Scripts"). It
finds `.gcloudignore` and `cloudbuild.yaml` at the root. It does not find
`app.yaml`, because many tools use that name.

## What the tool ships

| Path in the repository                            | Kind      | Use                                                                                                                         |
| ------------------------------------------------- | --------- | --------------------------------------------------------------------------------------------------------------------------- |
| `.config/mise/conf.d/gcloud/mise.<env>.toml`      | Generated | The mise config of this tool.                                                                                               |
| `.claude/skills/gcloud/SKILL.md`                  | Template  | The Claude Code skill `gcloud`, with one line for each service of `services`. Only with `claude` skills.                    |
| `.claude/skills/gcloud/references/conventions.md` | Synced    | The conventions of the skill. Only with `claude` skills.                                                                    |
| `.claude/skills/gcloud/references/<service>.md`   | Synced    | The rules of one service, one file for each service of `services`. Only with `claude` skills and the service in `services`. |
| `.claude/skills/gcloud/references/local.md`       | Seed      | The own rules of the repository for the skill. Only with `claude` skills.                                                   |

The skill files have the condition `claude.skills`: the sync writes them only
when the repository selects the `claude` tool and its value `skills` is `true`
(the default). The reference file of a service also has the condition
`gcloud.services:<service>`. The line of each selected service in `SKILL.md`
names its reference file and the address of its documentation. See
[`claude-tool.md`](claude-tool.md).

## mise tools

| mise tool | Version  | Environments |
| --------- | -------- | ------------ |
| `gcloud`  | `latest` | dev, ci      |

The tool sets `CLOUDSDK_PYTHON` to the Python of the `python` tool
(`{{ tools.python.path }}/bin/python`, with `tools = true`): the pin of the
repository, else the latest Python of mise. Without it, gcloud uses the system
`python3` and fails.

## Tasks

None.

## Scripts

The sync runs the scripts of the tool from the clone, and never copies them.

| Script           | Kind   | Use                                                                 |
| ---------------- | ------ | ------------------------------------------------------------------- |
| `scripts/detect` | detect | `match` with a `.gcloudignore` or a `cloudbuild.yaml`, else `none`. |

## Contributions

None.

## Values

The keys of `[tools.gcloud]` in `.config/bootstrap/tools.toml`:

| Key        | Use                                                                                                                                        |
| ---------- | ------------------------------------------------------------------------------------------------------------------------------------------ |
| `env`      | The environments of the tool.                                                                                                              |
| `services` | A list of the Google Cloud services that the repository uses. The skill has one line and one reference file for each. The default is `[]`. |

The choices of `services` are `cloud-run`, `cloud-sql` and `gke`.

No questions. See
[`docs/design/bootstrap-config.md`](../../design/bootstrap-config.md).

## Files the repository supplies

None.

## Adapt to the repository

1. If the repository sets its own `CLOUDSDK_PYTHON`, tell the user. This tool
   sets it.
2. Find the Google Cloud services that the repository uses, for example a
   Cloud Run service or a Cloud SQL instance. Show them, and ask the user which
   services to write in `services`. The packs of Google Cloud add them: see
   [`packs/stack-packs.md`](../packs/stack-packs.md).
3. The skill says to add no pipeline in Cloud Build or Cloud Deploy. If the
   repository has a `cloudbuild.yaml`, tell the user, and write the exception
   in `.claude/skills/gcloud/references/local.md` when the user keeps it.

## Migration

- Remove `gcloud` from the repository-owned mise files.
- The tool step of `mise` of `bootstrap migrate` deletes `CLOUDSDK_PYTHON`
  from an own `.config/mise.toml`: this tool sets it.
- An own copy of the skill `gcloud`: the next sync writes `SKILL.md` and
  `references/conventions.md` over it, and `references/<service>.md` for each
  service of `services`. Move the own rules to `references/local.md`. The other
  files of the folder stay.
