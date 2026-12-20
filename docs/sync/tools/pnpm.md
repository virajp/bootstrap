# The `pnpm` tool

pnpm, the package manager of a repository that selects it. A repository with a
`package.json` selects this tool or the [`aube`](aube.md) tool, not both.

| Property     | Value                                                                                                                   |
| ------------ | ----------------------------------------------------------------------------------------------------------------------- |
| Root only    | No                                                                                                                      |
| Depends      | `node`                                                                                                                  |
| Parent       | `node`. `bootstrap replace tool <old> <new>` changes a tool for another with that parent.                               |
| Default envs | dev, ci                                                                                                                 |
| Seeds        | `pnpm-workspace.yaml`, only with a `package.json`, `.claude/skills/pnpm/references/local.md`, only with `claude` skills |

## When the tool is relevant

- The repository has `pnpm-lock.yaml` or `pnpm-workspace.yaml`, and the user
  does not want to move to aube.
- The user selects pnpm as the package manager of the repository.

`bootstrap detect` runs the detect script of the tool one time, in the root
(see "Scripts"). It reports each candidate folder with a `pnpm-workspace.yaml`
as a project of the tool.

## What the tool ships

| Path in the repository                          | Kind      | Use                                                                              |
| ----------------------------------------------- | --------- | -------------------------------------------------------------------------------- |
| `pnpm-workspace.yaml`                           | Seed      | The pnpm settings. The sync writes it only with a `package.json` (`requires`).   |
| `.config/mise/conf.d/pnpm/mise.<env>.toml`      | Generated | The mise config of this tool.                                                    |
| `.claude/skills/pnpm/SKILL.md`                  | Template  | The Claude Code skill `pnpm`. Only with `claude` skills.                         |
| `.claude/skills/pnpm/references/conventions.md` | Synced    | The conventions of the skill `pnpm`. Only with `claude` skills.                  |
| `.claude/skills/pnpm/references/local.md`       | Seed      | The own rules of the repository for the skill `pnpm`. Only with `claude` skills. |
| `.config/mise/tasks/_scripts/workspace_pnpm.py` | Library   | The workspace reader: the members of each `pnpm-workspace.yaml`.                 |

The skill files have `when = "claude.skills"`: the sync writes them only
when the repository selects the `claude` tool and its value `skills` is
`true` (the default). `SKILL.md` names `references/conventions.md` and
`references/local.md`. See [`claude-tool.md`](claude-tool.md).

The seed has strict settings: `strictDepBuilds`, a minimum release age of 24
hours, `blockExoticSubdeps`, `trustPolicy: no-downgrade` and
`verifyDepsBeforeRun: error`.

## The workspace reader

The library `_scripts/workspace_pnpm.py` gives the workspace roots of the tool
and their members, from the native manifest. The key `workspace_reader` of the
tool names its `[tasks]` key. A workspace root is a candidate folder with a
`pnpm-workspace.yaml`. Its members are the folders that the `packages` list
names and that have a `package.json` in the git file list. A pattern that starts
with `!` removes the folders that it names. The reader reads the YAML with `mise
x -- yq -o json`.

The library writes no manifest. `setup:deps:40-node` and `code:lint:91-node`
of the `node` tool use it through `helpers.project_folders` when this tool is
selected: each member of a workspace runs in its workspace root.
`bootstrap detect` and `bootstrap check` run it from the clone for the links
of the projects. The contract of a reader is in
[`docs/design/tools.md`](../../design/tools.md) ("Workspace readers").

## mise tools

| mise tool | Version  | Environments |
| --------- | -------- | ------------ |
| `pnpm`    | `latest` | dev, ci      |

The tool also sets the shell alias `npx = "pnpm exec"`: `npx <bin>` runs the
locked bin of the repository, and does not fetch a package.

## Tasks

None. `setup:deps:40-node` and `code:lint:91-node` of the
[`node`](node.md) tool run pnpm in each run folder when this tool is selected.
The gate checks the lockfile with `pnpm install --frozen-lockfile
--lockfile-only`.

## Scripts

The sync and the CLI run the scripts of the tool from the clone, and never
copy them.

| Script                 | Kind    | Use                                                                                                                                                                                                                  |
| ---------------------- | ------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `scripts/detect`       | detect  | `match` with a `pnpm-workspace.yaml` in a candidate folder; its `projects` are those folders. `mismatch` with an `aube-workspace.yaml` in a candidate folder, because then aube is the package manager. Else `none`. |
| `scripts/migrate-aube` | migrate | For `bootstrap replace tool aube pnpm`. It renames `aube-workspace.yaml` to `pnpm-workspace.yaml`, and writes a new `pnpm-lock.yaml` in place of `aube-lock.yaml`. Examine the diff of the new lockfile.             |

`bootstrap replace tool <old> <new>` works only between two tools with the same
parent, and only in a work tree without changes that are not committed.

## Contributions

| Tool     | Shared file | Items                                                               |
| -------- | ----------- | ------------------------------------------------------------------- |
| `claude` | `CLAUDE.md` | The dependency line `pnpm` (`[contributes.claude.claude_md.deps]`). |

The `claude` tool writes each line into the bootstrap section of
`CLAUDE.md`, only when the repository selects `claude`. See
[`claude-tool.md`](claude-tool.md).

## Values

Only `env`. No questions. The keys of the values file are in
[`docs/design/bootstrap-config.md`](../../design/bootstrap-config.md).

## Files the repository supplies

| File             | Used by                                                                                                                       |
| ---------------- | ----------------------------------------------------------------------------------------------------------------------------- |
| `package.json`   | `setup:deps:40-node` and `code:lint:91-node`. A folder without it is not a run folder.                                        |
| `pnpm-lock.yaml` | `setup:deps:40-node`: the install in each run folder uses its versions. `code:lint:91-node` checks it against `package.json`. |

## Settings outside the repository

The repository needs no user-level pnpm config. `pnpm-workspace.yaml` holds the
important settings, and the pnpm defaults supply the others. Two items are not
in the seed:

- A login for a private registry. pnpm reads it from `~/.npmrc` or from the
  `auth.ini` of its global config folder. Do not commit a token.
- An exclusion from the release age. If the repository needs a new release of
  its own package, add the scope to `minimumReleaseAgeExclude`.

## Adapt to the repository

1. If the repository has a `pnpm-workspace.yaml`, the seed keeps it. Compare
   it with the seed, and tell the user about the strict settings that it does
   not have.
2. Move the pnpm settings of `.npmrc` to `pnpm-workspace.yaml`, except the
   auth and registry settings. pnpm 11 reads only those from `.npmrc`.
3. If the repository uses npm or yarn, tell the user. The task uses pnpm.
4. Add each package with a build script to `allowBuilds`.
5. To move an adopted repository from aube to pnpm, run
   `bootstrap replace tool aube pnpm`.

## Migration

- Remove pnpm from the repository-owned mise files.
- If the old files pin a different version, tell the user. For example, a
  repository pins pnpm `12`. The format step 4 of `bootstrap migrate` asks
  about the pin.
- The tool step of `mise` deletes the old `setup/pnpm/*` tasks.
- The tool step of `claude` deletes the old stackgen copy of
  `.claude/skills/pnpm/`, or asks about it.
