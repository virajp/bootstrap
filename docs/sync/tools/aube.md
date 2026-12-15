# The `aube` tool

aube, the package manager of a repository that selects it. A repository with a
`package.json` selects this tool or the [`pnpm`](pnpm.md) tool, not both.

| Property     | Value                                                                                     |
| ------------ | ----------------------------------------------------------------------------------------- |
| Root only    | No                                                                                        |
| Depends      | `node`                                                                                    |
| Parent       | `node`. `bootstrap replace tool <old> <new>` changes a tool for another with that parent. |
| Default envs | dev, ci                                                                                   |
| Seeds        | `aube-workspace.yaml`, only with a `package.json`                                         |

## When the tool is relevant

- The repository has `aube-lock.yaml` or `aube-workspace.yaml`.
- The user selects aube as the package manager of the repository.

`bootstrap detect` runs the detect script of the tool one time, in the root
(see "Scripts"). It reports each candidate folder with an `aube-workspace.yaml`
as a project of the tool.

## What the tool ships

| Path in the repository                          | Kind      | Use                                                                            |
| ----------------------------------------------- | --------- | ------------------------------------------------------------------------------ |
| `aube-workspace.yaml`                           | Seed      | The aube settings. The sync writes it only with a `package.json` (`requires`). |
| `.config/mise/conf.d/aube/mise.<env>.toml`      | Generated | The mise config of this tool.                                                  |
| `.config/mise/tasks/_scripts/workspace_aube.py` | Library   | The workspace reader: the members of each `aube-workspace.yaml`.               |

The seed has the same strict settings as the seed of the `pnpm` tool:
`strictDepBuilds`, a minimum release age of 24 hours, `blockExoticSubdeps`,
`trustPolicy: no-downgrade` and `verifyDepsBeforeRun: error`.

## The workspace reader

The library `_scripts/workspace_aube.py` gives the workspace roots of the tool
and their members, from the native manifest. The key `workspace_reader` of the
tool names its `[tasks]` key. A workspace root is a candidate folder with an
`aube-workspace.yaml`. Its members are the folders that the `packages` list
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
| `aube`    | `latest` | dev, ci      |

The tool also sets the shell alias `npx = "aubx"`.

## Tasks

None. `setup:deps:40-node` and `code:lint:91-node` of the
[`node`](node.md) tool run aube in each run folder when this tool is selected.
The gate checks the lockfile with `aube install --frozen-lockfile --dry-run`.

## Scripts

The sync and the CLI run the scripts of the tool from the clone, and never
copy them.

| Script                 | Kind    | Use                                                                                                                                                                      |
| ---------------------- | ------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `scripts/detect`       | detect  | `match` with an `aube-workspace.yaml` in a candidate folder, else `none`. Its `projects` are those folders.                                                              |
| `scripts/migrate-pnpm` | migrate | For `bootstrap replace tool pnpm aube`. It renames `pnpm-workspace.yaml` to `aube-workspace.yaml`, and converts `pnpm-lock.yaml` to `aube-lock.yaml` with `aube import`. |

`bootstrap replace tool <old> <new>` works only between two tools with the same
parent, and
only in a work tree without changes that are not committed. `aube import` reads
`pnpm-lock.yaml` at lockfile version 9 only. For an older version, run a current
`pnpm install` one time first.

## Contributions

| Tool     | Shared file | Items                                                               |
| -------- | ----------- | ------------------------------------------------------------------- |
| `claude` | `CLAUDE.md` | The dependency line `aube` (`[contributes.claude.claude_md.deps]`). |

The `claude` tool writes each line into the bootstrap section of
`CLAUDE.md`, only when the repository selects `claude`. See
[`claude-tool.md`](claude-tool.md).

## Values

Only `env`. No questions. The keys of the values file are in
[`docs/design/bootstrap-config.md`](../../design/bootstrap-config.md).

## Files the repository supplies

| File                                 | Used by                                                                                                                       |
| ------------------------------------ | ----------------------------------------------------------------------------------------------------------------------------- |
| `package.json`                       | `setup:deps:40-node` and `code:lint:91-node`. A folder without it is not a run folder.                                        |
| `aube-lock.yaml` or `pnpm-lock.yaml` | `setup:deps:40-node`: the install in each run folder uses its versions. `code:lint:91-node` checks it against `package.json`. |

aube writes a new project to `aube-lock.yaml`. It keeps an existing
`pnpm-lock.yaml` and updates it in place, at lockfile version 9 only. An older
version stops with `ERR_AUBE_UNSUPPORTED_PNPM_LOCKFILE_VERSION`. To convert it,
run `pnpm install` one time with a current pnpm.

## Settings outside the repository

The repository needs no user-level aube config. `aube-workspace.yaml` holds the
important settings, and the aube defaults supply the others. Two items are not
in the seed:

- A login for a private registry. Keep it outside the repository. Do not commit
  a token.
- An exclusion from the release age. If the repository needs a new release of
  its own package, add the scope to the workspace file.

## Adapt to the repository

1. For the first adoption, if the repository has a `pnpm-workspace.yaml`,
   rename it to `aube-workspace.yaml` before
   "Step 5: Run bootstrap migrate" of [`index.md`](../index.md). If both files
   exist, `aube-workspace.yaml` wins, so the seed can replace the settings of
   the repository without a message.
2. To move an adopted repository from pnpm to aube, run
   `bootstrap replace tool pnpm aube`. Its migrate script moves the workspace
   file and the lockfile.
3. Keep an existing `pnpm-lock.yaml` when the user does not want the
   conversion. Do not create `aube-lock.yaml` next to it.
4. Do not use pnpm and aube on the same `node_modules`. The package manager that
   installs last controls the top-level links, so run `aube install` after the
   move.
5. Tell the user that `aube run` and `aube exec` differ from pnpm: they install
   automatically when the state is stale, unless `verifyDepsBeforeRun` says
   otherwise.
6. Add each package with a build script to `allowBuilds`, or run
   `aube approve-builds`.

## Migration

- Remove aube and pnpm from the repository-owned mise files.
- Replace `pnpm` with `aube` in the scripts and the CI jobs of the repository.
