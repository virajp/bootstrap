# The `node` tool

Node. A repository with a `package.json` also selects one package manager: the
[`pnpm`](pnpm.md) tool or the [`aube`](aube.md) tool.

| Property     | Value                                                                                                                                                                                               |
| ------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Root only    | No                                                                                                                                                                                                  |
| Depends      | None                                                                                                                                                                                                |
| Parent       | None                                                                                                                                                                                                |
| Default envs | dev, ci                                                                                                                                                                                             |
| Seeds        | `.claude/skills/typescript/references/local.md`, only with `claude` skills and a `tsconfig.json`. `.claude/skills/<skill>/references/local.md` for each item of `skills`, only with `claude` skills |

## When the tool is relevant

- The repository has `package.json`.
- The core language of the repository is JavaScript or TypeScript.

`bootstrap detect` runs the detect script of the tool one time, in the root.
It reads the candidate folders of the repository (down to 4 levels below the
root, without a part `testdata`, `fixtures` or `__fixtures__`). It gives `match`
when a folder has a `package.json`, and
reports each such folder as a project of the tool. A `package.json` that only
lists workspaces is not a project (see "Scripts").

The `linter`, `cloudflare` and `firebase` tools have `node` in their
`depends`. A repository that uses Node only as a development tool does not
need to list `node`, and it needs no package manager. A TypeScript repository
lists `[tools.node]`, which then goes to each environment of its
`default_envs` that the repository selects. The environments of a dependency
are in [`docs/design/mise.md`](../../design/mise.md).

## What the tool ships

| Path in the repository                                | Kind      | Use                                                                                                           |
| ----------------------------------------------------- | --------- | ------------------------------------------------------------------------------------------------------------- |
| `.config/mise/tasks/setup/deps/40-node.py`            | Synced    | The task `setup:deps:40-node`. Only with a `package.json` (`requires_found`).                                 |
| `.config/mise/tasks/code/check/80-tsc.py`             | Synced    | The gate `code:check:80-tsc`. Only with a `tsconfig.json` (`requires_found`).                                 |
| `.config/mise/tasks/code/lint/91-node.py`             | Synced    | The gate `code:lint:91-node`. Only with a `package.json` (`requires_found`).                                  |
| `.config/mise/tasks/p/<project>/icons.py`             | Template  | The task `p:<project>:icons`, one for each project of `icons`.                                                |
| `.config/mise/tasks/_scripts/icons.py`                | Library   | The steps of the icons tasks.                                                                                 |
| `.config/mise/conf.d/node/mise.<env>.toml`            | Generated | The mise config of this tool.                                                                                 |
| `.claude/skills/typescript/SKILL.md`                  | Template  | The Claude Code skill `typescript`. Only with `claude` skills and a `tsconfig.json`.                          |
| `.claude/skills/typescript/references/conventions.md` | Synced    | The conventions of the skill `typescript`. Only with `claude` skills and a `tsconfig.json`.                   |
| `.claude/skills/typescript/references/local.md`       | Seed      | The own rules of the repository for the skill `typescript`. Only with `claude` skills and a `tsconfig.json`.  |
| `.claude/skills/<skill>/SKILL.md`                     | Template  | The Claude Code skill `<skill>`, one for each item of `skills`. Only with `claude` skills.                    |
| `.claude/skills/<skill>/references/conventions.md`    | Synced    | The conventions of the skill `<skill>`. Only with `claude` skills and `<skill>` in `skills`.                  |
| `.claude/skills/astro/references/head.md`             | Synced    | The rules of the head of a page, for the skill `astro`. Only with `claude` skills and `astro` in `skills`.    |
| `.claude/skills/<skill>/references/local.md`          | Seed      | The own rules of the repository for the skill `<skill>`. Only with `claude` skills and `<skill>` in `skills`. |

The skill files have the condition `claude.skills`: the sync writes them only
when the repository selects the `claude` tool and its value `skills` is
`true` (the default). `node` is active in each repository as a dependency of
`linter`, so each skill has one more condition:

- `typescript` has `requires_found = ["tsconfig.json"]`, as
  `code:check:80-tsc`. A repository with no TypeScript gets no skill.
- Each other skill has the condition `node.skills:<skill>`. The repository
  selects it with its name in `skills` of `[tools.node]`, for example
  `skills = ["effect"]`. The choices are `astro`, `effect`, `hono`, `html`,
  `npm-registry`, `plain-css`, `react`, `refine`, `stylex`, `tailwindcss` and
  `turbo`.

Each `SKILL.md` names its `references/conventions.md` and
`references/local.md`. See [`claude-tool.md`](claude-tool.md).

## mise tools

| mise tool                        | Version  | Environments | Note                                                                                              |
| -------------------------------- | -------- | ------------ | ------------------------------------------------------------------------------------------------- |
| `node`                           | `lts`    | dev, ci      |                                                                                                   |
| `npm:typescript`                 | `latest` | dev, ci      | For `code:check:80-tsc` and the language server. Only with a `package.json` or a `tsconfig.json`. |
| `npm:typescript-language-server` | `latest` | dev          | The language server. Only with a `package.json` or a `tsconfig.json`.                             |

The two npm pins have `requires_found = ["package.json", "tsconfig.json"]`: the
sync writes them only when it finds one of the two files. `npm:typescript` is in
`[install]`, because the gate also runs in ci. The pin of the server is in
`[install_env.dev]`, so it does not stop `node` in ci. Thus node alone, for
example as a dependency of the `linter` tool, gets no server and no pins. If the
repository adds its first `package.json` or `tsconfig.json` later, run
`mise run setup:configs` again.

The tool declares the language server `typescript-lsp`
(`typescript-language-server --stdio`, for `.ts`, `.tsx`, `.mts`, `.cts`,
`.js`, `.jsx`, `.mjs` and `.cjs`), from the `npm:typescript-language-server`
pin, so it is listed only with a `package.json` or a `tsconfig.json`. The
language server is in [`docs/design/tools.md`](../../design/tools.md) ("The
`[lsp]` table"). `bootstrap lsp` lists it, and `code:lsp:check` of the `mise`
tool tests that it resolves.

The tool also sets:

- `npm.package_manager = "aube"` and `node.compile = false`. This is the
  installer of the `npm:` mise tools. It is not the package manager of the
  repository.
- `node_modules/.bin` in the `PATH`.

## Tasks

| Task                 | Use                                                                                                                                                      |
| -------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `setup:deps:40-node` | Install from the lockfile in each run folder, then report the outdated dependencies. `--upgrade` upgrades them inside the ranges of each `package.json`. |
| `code:check:80-tsc`  | The type check: `tsc --noEmit` in each folder with a `tsconfig.json` that holds a file of the list. No `--fix`.                                          |
| `code:lint:91-node`  | The lockfile gate: each `pnpm-lock.yaml` or `aube-lock.yaml` must agree with its `package.json`. No `--fix`.                                             |
| `p:<project>:icons`  | Write the icons of the project from its `public/brand/favicon.svg`. Only for a project of `icons`.                                                       |

`setup:deps:40-node` and `code:lint:91-node` find the package manager from
`.config/mise/conf.d/`:

| Selection                   | Result                                                                          |
| --------------------------- | ------------------------------------------------------------------------------- |
| No run folder               | The tasks print nothing and exit 0.                                             |
| `pnpm`                      | The tasks run pnpm.                                                             |
| `aube`                      | The tasks run aube.                                                             |
| `pnpm` and `aube`           | `setup:deps:40-node` stops with a message, and the setup stops. The gate skips. |
| None, with a `package.json` | `setup:deps:40-node` stops with a message, and the setup stops. The gate skips. |

The run folders of these two tasks come from `helpers.project_folders("node",
("package.json",), "workspace_<package manager>")`: the declared projects of
`[tools.node]`, else each folder with a `package.json` down to 4 levels (the
fallback). The reader of the package manager ([`pnpm`](pnpm.md) or
[`aube`](aube.md)) replaces each member of a workspace with its workspace root,
so a workspace installs one time. A declared project with no `package.json`
gives one warning, and the task skips it. When the mise config declares the
package manager and mise cannot find it, the task stops with code 1.

`setup:deps:40-node` prints one header, "Installing the Node dependencies ..."
(with `--upgrade`, "Upgrading the Node dependencies ..."), and one subheader
"in <folder> ..." for each run folder (the root is "the root"). In each run
folder it runs `install --frozen-lockfile`, or with `--upgrade`
`update --recursive --no-save`. A failed command prints one error line with the
command, the folder and the exit code, and the task exits with that code. The
task never runs a self-update, because mise installs the package manager.

`--upgrade` moves the lockfile to the newest versions inside the ranges of each
`package.json`, and it does not change a range. A package in
`update.ignoreDeps` of the workspace file stays at its locked version.

The outdated report runs in each run, after the install of each run folder,
under the subheader "Checking for outdated Node dependencies in <folder> ...":
`outdated --recursive --long`. It exits 1 when a dependency is outdated, so a
code that is not 0 prints one warning line with the command and its code. The
report never stops the task. The task does no audit:
`code:sec:30-osv-scanner` of the `mise` tool scans `pnpm-lock.yaml` and
`aube-lock.yaml`, and `setup` runs `code:sec` as its last step.

`code:lint:91-node` is a gate of a module. Its `# FILES` header names
`package.json`, `pnpm-lock.yaml` and `aube-lock.yaml`. It maps each file of its
list with `helpers.project_of` to the nearest run folder of the node tool, and
runs the check one time in each of these folders:

| Package manager | Check                                            |
| --------------- | ------------------------------------------------ |
| `pnpm`          | `pnpm install --frozen-lockfile --lockfile-only` |
| `aube`          | `aube install --frozen-lockfile --dry-run`       |

The check writes no lockfile and no `node_modules`, and fails when the lockfile
does not agree with its `package.json`. aube refuses `--lockfile-only` with
`--frozen-lockfile`, so it uses `--dry-run`. The gate has no fix: with `--fix`,
it prints one info line that tells you to run `mise run setup --upgrade`. With
`--debug`, each file outside each run folder gives the stderr line
`drop <file>: outside each run folder`. The check can need the network.

`code:check:80-tsc` checks the types, also in a repository with no package
manager:

- The run folders are the folders with a `tsconfig.json` in the git file list,
  at any depth, without a part `testdata`, `fixtures`, `__fixtures__` or
  `node_modules`. The gate does not read `[tools.node].projects`.
- Its `# FILES` header takes the TypeScript and JavaScript files, `package.json`
  and `tsconfig*.json`. Each file selects the nearest run folder that holds it,
  and the gate runs one time in each selected folder, under the header "Checking
  the types with tsc ...". With `--debug`, each file outside each run folder
  gives the stderr line `drop <file>: outside each run folder`.
- A change of a package does not select the packages that use it. `--all` (also
  the merge) checks each run folder.
- `tsc` is `node_modules/.bin/tsc` of the folder, else of its nearest parent
  folder up to the root, else the `npm:typescript` of mise.
- `tsconfig.json` decides which files `tsc` reads, also the test files.
- The command is `tsc --noEmit`. When `tsc --showConfig` gives a `references`
  list that is not empty, it is `tsc --build --noEmit`, because plain `tsc`
  does not check the referenced projects. TypeScript before 5.6 refuses these
  two flags together: the gate then fails and names the version that it needs.
  `--build` writes `.tsbuildinfo` files, which the `.gitignore` of the `git`
  tool ignores.
- The install comes first: when the nearest `package.json` at or above the
  folder has `dependencies` or `devDependencies`, and no folder from there up
  to the root has `node_modules`, the gate prints one error line that names the
  folder of that `package.json` and `mise run setup`, and exits 1. A
  `package.json` that is not valid JSON gives one error line and exit 1.
- A project that needs a build first, for example the types of a shared
  package, needs an own part with a lower number, for example
  `code/check/10-<name>.py`.

`p:<project>:icons` reads `public/brand/favicon.svg` of the project folder and
writes these files into its `public/` folder:

| File                   | Contents                                                                            |
| ---------------------- | ----------------------------------------------------------------------------------- |
| `favicon.ico`          | The images of 16, 32 and 48 pixels.                                                 |
| `apple-touch-icon.png` | 180 pixels, with square corners: `rx` and `ry` of each `<rect>` are 0 in the image. |
| `icon-192.png`         | 192 pixels.                                                                         |
| `icon-512.png`         | 512 pixels.                                                                         |

- The task renders with `npx --yes sharp-cli@6` of the `node` tool, so it needs
  no package manager of the repository. The first run downloads the package and
  needs the network. Run the task on a developer machine only, on an own SVG
  file.
- With no `public/brand/favicon.svg`, the task stops with code 1. When
  `sharp-cli` fails, the task exits with its code and changes no icon.

## Scripts

The sync runs the scripts of the tool from the clone, and never copies them.

| Script           | Kind   | Use                                                                                                                                                                                                                                                                                                                                                                                                                                              |
| ---------------- | ------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `scripts/detect` | detect | `match` with a `package.json` in a candidate folder, else `none`. Its `projects` are the folders with such a `package.json`. A `package.json` that only lists workspaces gives `none`: it has a `workspaces` field, or a `pnpm-workspace.yaml` or an `aube-workspace.yaml` is next to it, and it has none of the fields `main`, `module`, `exports`, `bin` and `types`.                                                                          |
| `scripts/check`  | check  | It examines `icons`. Each of these stops the sync with code 2: a name that is not a `[projects.<name>]` of `repo.toml`, and an own task of the repository at `.config/mise/tasks/p/<project>/icons.py`, `icons`, `icons/_default.py` or `icons/_default` (a file with no bootstrap header). An engine that cannot answer `bootstrap config get repo.projects` also stops it. It does not examine a task in a `[tasks]` table of the mise config. |

## Contributions

| Tool     | Shared file               | Items                                                                                                                                                                       |
| -------- | ------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `claude` | `CLAUDE.md`               | The dependency line `node` (`[contributes.claude.claude_md.deps]`) and the gate lines `code:check:80-tsc` and `code:lint:91-node` (`[contributes.claude.claude_md.gates]`). |
| `vscode` | `.vscode/extensions.json` | `christian-kohler.npm-intellisense`, `meganrogge.template-string-converter`.                                                                                                |
| `dprint` | `dprint.jsonc`            | The blocks `typescript`, `markup` and `tailwindcss`, and the plugins `@dprint/typescript`, `dprint-plugin-markup` and `dprint-plugin-tailwindcss`.                          |

## Values

The keys of `[tools.node]` in `.config/bootstrap/tools.toml`:

| Key        | Use                                                                                                    |
| ---------- | ------------------------------------------------------------------------------------------------------ |
| `env`      | The environments of the tool.                                                                          |
| `projects` | The run folders of `setup:deps:40-node` and `code:lint:91-node` (see "Tasks").                         |
| `skills`   | A list of the optional skills of the tool (see "What the tool ships"). The default is `[]`.            |
| `icons`    | A list of the names of `[projects.<name>]` that get the task `p:<project>:icons`. The default is `[]`. |

No questions. The keys of the values file are in
[`docs/design/bootstrap-config.md`](../../design/bootstrap-config.md). The value
`audit` is gone: the format
step 4 of `bootstrap migrate` removes it.

## Files the repository supplies

| File                       | Used by                                                                                |
| -------------------------- | -------------------------------------------------------------------------------------- |
| `package.json`             | `setup:deps:40-node` and `code:lint:91-node`. A folder without it is not a run folder. |
| `tsconfig.json`            | `code:check:80-tsc`. A folder with it is a run folder of the gate.                     |
| `public/brand/favicon.svg` | `p:<project>:icons`, in the folder of each project of `icons`.                         |

## Adapt to the repository

1. If the repository has a `package.json`, ask the user which package manager
   the repository uses. Select `pnpm` or `aube` in
   "Step 1: Select the tools and the packs" of [`index.md`](../index.md). A
   `pnpm-lock.yaml` is not a decision: aube can also use that file.
2. If the repository uses `typescript` or `tsx`, keep them as `devDependencies`
   in `package.json`, because each package can need its own version, and other
   packages need `typescript` as a peer. The gate uses that `tsc`. The pin
   `npm:typescript` of this tool is for the language server, and for the gate in
   a folder with no `tsc` in `node_modules`.
3. `code:check:80-tsc` runs `tsc --noEmit`, and not a `check` script of
   `package.json`. If such a script does more, tell the user.
4. If a `package.json` has the package of a choice of `skills`, for example
   `effect`, `astro`, `hono`, `react` or `tailwindcss`, ask the user whether to
   add the skill to `skills`. The stack packs also do this: see
   [`packs/stack-packs.md`](../packs/stack-packs.md).
5. If a project has `public/brand/favicon.svg`, ask the user whether to add the
   project to `icons`. When the repository has an own task `p:<project>:icons`,
   the user removes it first, or keeps it and leaves the project off the list.

## Migration

`bootstrap migrate` runs the tool step
`repo/tools/node/migrations/2.py`, which brings an older form of this tool
to version 2. It asks which package manager a repository with a `package.json`
selects, when it selects neither `pnpm` nor `aube`. When `bootstrap migrate`
exits 6, paste its prompt into an AI app. See
[The migration scripts](../../design/cli.md#the-migration-scripts).

- Remove node from the repository-owned mise files.
- If a repository-owned mise file has `npm:typescript` or `npm:tsx`, move it to
  `devDependencies` in `package.json`. Then make sure that the scripts that
  call it still find it. Also remove a repository-owned
  `npm:typescript-language-server`: with a `package.json` or a
  `tsconfig.json`, this tool pins both.
- If the old files pin a different version, tell the user. For example, a
  repository pins node `26`. The format step 4 asks about the pin.
- Do the "Migration" items of the package manager that the repository selects.
- The tool step of `claude` deletes the old stackgen copy of
  `.claude/skills/typescript/`, or asks about it.
- An own copy of a skill of `skills`, for example `effect`: the next sync with
  the skill in `skills` writes `SKILL.md` and `references/conventions.md` over
  it. Move the own rules
  to `references/local.md`. The other files of the folder stay.
- An own type check of the repository, for example `code:check` with `tsc`:
  `code:check:80-tsc` replaces it. The tool step of `mise` asks about it.
