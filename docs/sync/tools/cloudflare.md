# The `cloudflare` tool

The Cloudflare CLI (`npm:cf`), the skill `cloudflare` and the task
`p:<project>:deploy`.

| Property     | Value                                                                      |
| ------------ | -------------------------------------------------------------------------- |
| Root only    | No                                                                         |
| Depends      | `node`                                                                     |
| Parent       | None                                                                       |
| Default envs | dev, ci                                                                    |
| Seeds        | `.claude/skills/cloudflare/references/local.md`, only with `claude` skills |

## When the tool is relevant

- The repository has `cloudflare.config.ts`, `wrangler.toml`, `wrangler.json` or
  `wrangler.jsonc`.
- The repository deploys to Cloudflare Workers or Pages.

`bootstrap detect` runs the detect script of the tool (see "Scripts").

## What the tool ships

| Path in the repository                                | Kind      | Use                                                                                                                                                                                   |
| ----------------------------------------------------- | --------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `.config/mise/conf.d/cloudflare/mise.<env>.toml`      | Generated | The mise config of this tool.                                                                                                                                                         |
| `.config/mise/tasks/p/<project>/deploy.py`            | Template  | The task `p:<project>:deploy`, one for each project of `deploy`.                                                                                                                      |
| `.config/mise/tasks/_scripts/cloudflare.py`           | Library   | The steps of the deploy tasks.                                                                                                                                                        |
| `.claude/skills/cloudflare/SKILL.md`                  | Template  | The Claude Code skill `cloudflare`, with one line for each service of `services` that names its reference file, its documentation URL and its Context7 id. Only with `claude` skills. |
| `.claude/skills/cloudflare/references/conventions.md` | Synced    | The conventions of the skill. Only with `claude` skills.                                                                                                                              |
| `.claude/skills/cloudflare/references/<service>.md`   | Synced    | The rules of one service, one file for each service of `services`. Only with `claude` skills and the service in `services`.                                                           |
| `.claude/skills/cloudflare/references/local.md`       | Seed      | The own rules of the repository for the skill. Only with `claude` skills.                                                                                                             |

The skill files have the condition `claude.skills`: the sync writes them only
when the repository selects the `claude` tool and its value `skills` is `true`
(the default). The reference file of a service also has the condition
`cloudflare.services:<service>`. Each choice of `services` has a reference
file, and the line of each selected service in `SKILL.md` names it and the
documentation of the service. See
[`claude-tool.md`](claude-tool.md).

## mise tools

| mise tool | Version  | Environments | Note                              |
| --------- | -------- | ------------ | --------------------------------- |
| `npm:cf`  | `latest` | dev, ci      | The `workerd` build is permitted. |

## Tasks

| Task                                             | Use                                                                           |
| ------------------------------------------------ | ----------------------------------------------------------------------------- |
| `p:<project>:deploy [--mode <mode>] [--dry-run]` | Run `cf deploy` in the folder of the project. Only for a project of `deploy`. |

- `cf` reads only `cloudflare.config.ts`. A project with a wrangler config needs
  `cf migrate` before `cf build` or `cf deploy`. Without `cloudflare.config.ts`
  in the folder of the project, the task prints an error that names `cf migrate`
  and exits 1. It does not call `cf`.
- The task sets `NODE_ENV=production` for `cf`, also when the mise config sets
  another value.
- `--mode` and `--dry-run` go to `cf` unchanged. A mode is a mode of
  `cloudflare.config.ts`: `bootstrap` has no list of modes.
- `cf` builds the project and reports a missing credential. The task exits with
  the code of `cf`.
- The task does not apply the migrations of D1.

## Scripts

| Script           | Kind   | Use                                                                                                                                                                                                                                                                                                                                                                                                                                                   |
| ---------------- | ------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `scripts/detect` | detect | `match` with `cloudflare.config.ts`, `wrangler.toml`, `wrangler.json` or `wrangler.jsonc` at the root, else `none`.                                                                                                                                                                                                                                                                                                                                   |
| `scripts/check`  | check  | It examines `deploy`. Each of these stops the sync with code 2: a name that is not a `[projects.<name>]` of `repo.toml`, and an own task of the repository at `.config/mise/tasks/p/<project>/deploy.py`, `deploy`, `deploy/_default.py` or `deploy/_default` (a file with no bootstrap header). An engine that cannot answer `bootstrap config get repo.projects` also stops it. It does not examine a task in a `[tasks]` table of the mise config. |

The sync runs the scripts from the clone of `bootstrap`, and never copies them.
See [`docs/design/tools.md`](../../design/tools.md).

## Contributions

None.

## Values

The keys of `[tools.cloudflare]` in `.config/bootstrap/tools.toml`:

| Key        | Use                                                                                                                                      |
| ---------- | ---------------------------------------------------------------------------------------------------------------------------------------- |
| `env`      | The environments of the tool.                                                                                                            |
| `services` | A list of the Cloudflare services that the repository uses. The skill has one line and one reference file for each. The default is `[]`. |
| `deploy`   | A list of the names of `[projects.<name>]` that get the task `p:<project>:deploy`. The default is `[]`.                                  |

The choices of `services` are `agents`, `ai-gateway`, `ai-search`,
`analytics-engine`, `browser-rendering`, `containers`, `d1`, `durable-objects`,
`email-service`, `hyperdrive`, `images`, `kv`, `pipelines`, `queues`, `r2`,
`realtime`, `secrets-store`, `vectorize`, `workers-ai`, `workers-ssr`,
`workers-static-assets`, `workflows` and `zero-trust-access`.

No questions. See
[`docs/design/bootstrap-config.md`](../../design/bootstrap-config.md).

## Files the repository supplies

| File                   | Used by                                                                                              |
| ---------------------- | ---------------------------------------------------------------------------------------------------- |
| `cloudflare.config.ts` | `cf`, and `p:<project>:deploy` in the folder of the project. `bootstrap` ships no Cloudflare config. |

## Adapt to the repository

1. If a script or a task calls `wrangler`, tell the user. `npm:cf` replaces
   it.
2. Find the services in the Cloudflare config of the repository, for example a
   D1 binding. Show them, and ask the user which services to write in
   `services`. The pack `cloudflare-d1` adds the service `d1`: see
   [`packs/stack-packs.md`](../packs/stack-packs.md).
3. Ask the user which projects get the task `p:<project>:deploy`. Each one needs
   a `[projects.<name>]` table in `repo.toml`. When the repository has an own
   task `p:<project>:deploy`, the user removes it first, or keeps it and leaves
   the project off `deploy`.
4. If a project has a wrangler config and no `cloudflare.config.ts`, tell the
   user to run `cf migrate` in the folder of the project, before `cf build`,
   `cf deploy` or `p:<project>:deploy`.

## Migration

- Remove `npm:cf` from the repository-owned mise files.
- Remove `npm:wrangler`. It is deprecated, and `npm:cf` replaces it.
- An own copy of the skill `cloudflare`: the next sync writes `SKILL.md` and
  `references/conventions.md` over it, and `references/<service>.md` for each
  service of `services`. Move the own rules to
  `references/local.md`. The other files of the folder stay.
