# The `claude` tool

The AI tools: the bootstrap section at the top of `CLAUDE.md`, the Claude Code
skills of the selected tools in `.claude/skills/`, and `setup:ai`, which writes
the language servers of the selected tools into the Claude Code plugin
`bootstrap-lsp` of the repository,
installs the listed Claude Code plugins, uninstalls the project plugins that it
installed and that left the list, and updates the plugins with `--upgrade`. The
stack pack `plugin-claude-code` adds it; else select it with `[tools.claude]`.

| Property     | Value |
| ------------ | ----- |
| Root only    | No    |
| Depends      | None  |
| Parent       | None  |
| Default envs | dev   |
| Seeds        | None  |

## When the tool is relevant

- The user uses Claude Code in the repository, for example the repository has
  `CLAUDE.md` or `.claude/`.

`bootstrap detect` runs the detect script of the tool (see "Scripts"). It
finds `CLAUDE.md` and `.claude/` at the root.

`setup:ai` skips in a submodule.

## What the tool ships

| Path in the repository                                    | Kind                  | Use                                                                                                 |
| --------------------------------------------------------- | --------------------- | --------------------------------------------------------------------------------------------------- |
| `CLAUDE.md`                                               | Shared                | The bootstrap section at the top of the file. See below.                                            |
| `.config/mise/tasks/setup/ai.py`                          | Synced                | The task `setup:ai`.                                                                                |
| `.claude/skills/bootstrap-lsp/.claude-plugin/plugin.json` | Written by `setup:ai` | The Claude Code plugin with the language servers. The sync does not write it. Commit it. See below. |

### The bootstrap section of `CLAUDE.md`

`CLAUDE.md` is a shared file. The sync renders the spec
`files/CLAUDE.md.merge.toml` with the values of this tool, then writes one
section between two comment lines that start with `bootstrap:start` and
`bootstrap:end`. A new section goes at the top of the file, after the shared
header. The sync writes the section again on each sync: a change between the
markers is lost. Write the own rules of the repository
after the `bootstrap:end` line: they stay. The section has no heading, so it
can stay above the first heading of the file. It has three parts, each with a
bold label:

- **Tasks**: run a task with `mise run`, the aggregate tasks
  (`code:precommit` only when the repository selects `pre-commit`), the number
  prefix of a part, `bootstrap add tool` to add a tool, the `mise x --` prefix
  and the form of an own task.
- **Dependencies**: install and upgrade with `mise run setup`, a range in the
  manifest and the exact version in the lockfile, ask the user before a new
  dependency, and a lockfile merge conflict. Then one line for each key of
  `claude_md.deps`, in key order.
- **Gates**: one line for each key of `claude_md.gates` (key: the gate task),
  in key order. Without a gate line, the sync does not write this part.

The section ships when the repository selects `claude`. The value `skills`
does not stop it.

### The skills

Each tool that owns a skill ships its folder `.claude/skills/<skill>/`:
`SKILL.md` (a template), `references/conventions.md` (synced) and the seed
`references/local.md`, for the own rules of the repository. `SKILL.md` names
the two references. Each skill entry has the condition `claude.skills`, so the
sync writes it only when the repository selects `claude` and `skills` is `true`
(the default). An entry can have more conditions: an optional skill needs its
name in `skills` of its tool (`node`, `android` or `swift`), for example
`effect` in `skills` of `[tools.node]`, and the reference file of a service
needs the service in `services` of `cloudflare`, `gcloud` or `firebase`.

| Skill             | Owner tool        |
| ----------------- | ----------------- |
| `typescript`      | `node`            |
| `pnpm`            | `pnpm`            |
| `kotlin`          | `kotlin`          |
| `gradle`          | `java`            |
| `swift`           | `swift`           |
| `swiftui`         | `swift`           |
| `android`         | `android`         |
| `compose`         | `android`         |
| `flutter`         | `flutter`         |
| `effect`          | `node`            |
| `astro`           | `node`            |
| `html`            | `node`            |
| `hono`            | `node`            |
| `react`           | `node`            |
| `refine`          | `node`            |
| `tailwindcss`     | `node`            |
| `stylex`          | `node`            |
| `plain-css`       | `node`            |
| `turbo`           | `node`            |
| `npm-registry`    | `node`            |
| `cloudflare`      | `cloudflare`      |
| `gcloud`          | `gcloud`          |
| `firebase`        | `firebase`        |
| `pulumi`          | `pulumi`          |
| `fnox`            | `fnox`            |
| `github-actions`  | `github`          |
| `audit-store`     | `audit-store`     |
| `container-image` | `container-image` |
| `oidc`            | `oidc`            |
| `otel-lgtm`       | `otel-lgtm`       |
| `postgres`        | `postgres`        |
| `temporal`        | `temporal`        |

When a tool leaves the selection, or after `skills = false`, the sync removes
the synced files of its skill. The seed `references/local.md` stays, in a
folder with no `SKILL.md`. You can delete that folder.

### The LSP plugin

`setup:ai` writes the language servers of the selected tools into
`.claude/skills/bootstrap-lsp/.claude-plugin/plugin.json`. Claude Code loads
that folder as the plugin `bootstrap-lsp@skills-dir`, with no install step. The
servers are the `data.servers` of `bootstrap lsp --json`. The folder is a
plugin, not a skill.

- Git tracks the file. After `setup:ai` writes or deletes it, commit the change.
- `setup:ai` owns the whole file: a change by hand is lost at its next run.
- When the selected tools have no server, `setup:ai` deletes the file, and its
  two folders when they are empty.
- `skills = false` does not stop the plugin, and `[tools.claude]` has no value
  for it. To stop it, set the plugin to `false` in the settings of Claude Code,
  for example in `.claude/settings.json`:

  ```json
  {
    "enabledPlugins": {
      "bootstrap-lsp@skills-dir": false
    }
  }
  ```

- When two plugins claim one file extension, Claude Code uses only the first
  one. Thus a repository needs no second plugin for the same language.

The plugin has these limits, which come from Claude Code:

- The user must trust the folder of the repository.
- The session must start in the folder that holds `.claude/skills/`.
- The desktop app in a worktree loads the plugin of the main checkout.
- A cloud session starts no language server.

`bootstrap remove tool claude` deletes the plugin: see "Scripts".

## mise tools

None.

## Tasks

| Task       | Use                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               |
| ---------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `setup:ai` | Write the LSP plugin of the repository. Install the listed plugins that are missing, then uninstall the project-scope plugins that it installed and that left the list. With `--upgrade`, also update the marketplaces and the listed plugins. `setup` runs it in each run, and passes `--upgrade` only with `setup --upgrade`. If `claude` is not installed, it writes only the LSP plugin. It skips in a git submodule. A failed step fails the task, and the other steps still run. See below. |

First, `setup:ai` writes the LSP plugin (see "The LSP plugin"), also when
`claude` is not installed:

- It writes the file only when its content differs, and prints a line only when
  it writes or deletes the file.
- With no `bootstrap` (no `BOOTSTRAP_BIN`, and mise does not find it), for
  example in CI, it prints one warning and skips the plugin. The old file stays,
  and the skip is not a failure.
- When `bootstrap lsp --json` fails or gives an answer that is not valid, or
  when the write fails, the old file stays. After such a failure, or a failed
  deletion, the next steps still run, and the task exits 1 at its end. A later
  stop with its own code keeps that code.

Then, without `claude`, the task prints a warning and stops. With `claude`, it
installs the listed plugins. `setup:ai` names no listed plugin. It reads the
installed plugins once, at the start, then does these steps in this sequence:

1. It reads `[tools.claude.plugins.user]`, `[tools.claude.plugins.project]` and
   the record `tools.claude.plugins.installed` with `bootstrap config get`:
   the values of `.config/bootstrap/tools.toml`, with the entries that other
   selected tools contribute, for example `vwf@virajp-plugins` of the
   `virajp-plugins` tool. A failed read stops the task with the code of
   `bootstrap config get`: code 2 without an engine that answers, for example
   one older than 4.0.0, and code 2 with no catalog (no `--clone`, no
   `BOOTSTRAP_CLONE` and no cache clone; `get` never fetches).
2. It reads the installed plugins with `claude plugin list --json`. If that
   command fails, or writes no JSON list, the task stops with code 1 and
   changes no plugin and no record. Then it drops from the record each
   recorded plugin that is no longer installed at project scope.
3. It installs each listed plugin that is missing at its scope. If no scope has
   the marketplace of the plugin, it first adds the marketplace from the value,
   at the same scope. Each listed project plugin that is installed, before or
   now, goes in the record. A plugin goes in the record only after its install
   succeeds.
4. It uninstalls each recorded plugin that is no longer in
   `[tools.claude.plugins.project]`:
   `claude plugin uninstall --scope project --prune -y`, which also removes the
   dependencies that only it needed. A failed uninstall keeps the plugin in the
   record, so the next run tries again. A plugin that is not in the record, for
   example one installed by hand, and a plugin at user scope, are never
   uninstalled.
5. With `--upgrade` only, it updates the marketplaces
   (`claude plugin marketplace update`), then each listed plugin that is
   installed, at its scope, one by one. `claude` has no command that updates
   all plugins.
6. When the record changed, it writes it with
   `bootstrap config set tools.claude.plugins.installed '<JSON list>'`. A failed
   write is a failed step. The next run corrects the record from the installed
   plugins.

A plain run with nothing to change changes nothing.

A plugin at project scope of a different repository does not count for this
repository.

## Scripts

The sync runs the scripts of the tool from the clone, and never copies them.

| Script                 | Kind    | Use                                                             |
| ---------------------- | ------- | --------------------------------------------------------------- |
| `scripts/detect`       | detect  | `match` with a `CLAUDE.md` or a `.claude/`, else `none`.        |
| `migrations/remove.py` | removal | Delete the LSP plugin when a removal drops the tool. See below. |

The removal script deletes only
`.claude/skills/bootstrap-lsp/.claude-plugin/plugin.json`, with no question,
also when git ignores `.claude/`. Each other file of the folder stays. It finds
the file by the text `Synced from bootstrap` in its description. A `plugin.json`
without that text is a file of the user: `bootstrap remove tool claude` exits 6
with the item `claude-lsp-plugin`. The review of the TUI shows that item, and
Apply is off while it is open: `k` keeps the file, or the user changes the file
by hand and presses `r`. See [The migration
scripts](../../design/cli.md#the-migration-scripts).

## Contributions

None. Other tools contribute to this tool in `[contributes.claude]`, and each
tool file lists them:

- Plugin entries, for example `virajp-plugins`.
- The lines of the `CLAUDE.md` section: `[contributes.claude.claude_md.deps]`
  (key: the tool, value: one line) and `[contributes.claude.claude_md.gates]`
  (key: the gate task, value: one line), for example `kotlin` and `dprint`.

## Values

The keys of `[tools.claude]` in `.config/bootstrap/tools.toml`:

| Key                              | Use                                                                                                                                    |
| -------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------- |
| `env`                            | The environments of the tool.                                                                                                          |
| `skills`                         | `true` (the default) ships the skills of the selected tools. `false` stops all of them, not the `CLAUDE.md` section or the LSP plugin. |
| `[tools.claude.claude_md.deps]`  | The dependency lines of the `CLAUDE.md` section. Empty by default; the selected tools contribute them.                                 |
| `[tools.claude.claude_md.gates]` | The gate lines of the `CLAUDE.md` section. Empty by default; the selected tools contribute them.                                       |
| `[tools.claude.plugins.user]`    | The plugins that `setup:ai` installs at user scope.                                                                                    |
| `[tools.claude.plugins.project]` | The plugins that `setup:ai` installs at project scope.                                                                                 |
| `plugins.installed`              | The record of `setup:ai`: the project plugins that it installed. Not by hand.                                                          |

Each key of the two plugin tables is a plugin, `<name>@<marketplace>`. Its value
is the source of the
marketplace for `claude plugin marketplace add`: a GitHub repository, a URL or
a path. Both tables are `[defaults]` of the tool, empty by default, so
`bootstrap config set` accepts them. Both tables are optional, and they can be
empty:

```toml
[tools.claude.plugins.user]
"taste-skill@taste-skill" = "Leonxlnx/taste-skill"

[tools.claude.plugins.project]
```

`plugins.installed` is a list of `<name>@<marketplace>`, empty by default.
`setup:ai` writes it: each project plugin that it installed, or that it found
installed while listed. It uninstalls a recorded plugin that leaves
`[tools.claude.plugins.project]`. Do not edit it by hand.

The sync does not use the plugin keys. `setup:ai` reads them with
`bootstrap config get tools.claude.plugins.<key>` when it runs, so a table has
the entries that other selected tools contribute too. No questions. The rules of
the keys are in
[`docs/design/bootstrap-config.md`](../../design/bootstrap-config.md).

## Files the repository supplies

| File        | Used by                                           |
| ----------- | ------------------------------------------------- |
| `CLAUDE.md` | The sync. It keeps each line outside the section. |

## Adapt to the repository

1. If the user installs Claude Code plugins for this repository by hand, ask
   the user whether to list them in `[tools.claude.plugins.user]` or
   `[tools.claude.plugins.project]`.

## Migration

`bootstrap migrate` runs the tool step
`repo/tools/claude/migrations/2.py`, which brings an older form of this tool
to version 2. It deletes the old stackgen skills and the old `npm-normalize.sh`
hook with the bootstrap header or a manifest row, and asks about each other
copy. When `bootstrap migrate` exits 6, paste its prompt into an AI app. See
[The migration scripts](../../design/cli.md#the-migration-scripts).

- The next sync adds the bootstrap section at the top of
  `CLAUDE.md` and the skills of the selected tools. A repository with
  stackgen copies in `.claude/skills/` deletes them first.

- The tool no longer ships graphify and mempalace. The format step 4 deletes
  their files.
- The format step 4 deletes an old `conf.d/ai/` with the bootstrap header, and
  asks about a copy without it.
- The format step 2 moves the old top-level `[claude.plugins.*]` tables into
  `[tools.claude.plugins.*]`.
- The tables are in `.config/bootstrap/tools.toml`, and `setup:ai` needs
  `bootstrap` 4.0.0 or newer.
- `setup:ai` no longer runs
  `pnpx @virajp.dev/claude-plugins@latest --all`. Add the `virajp-plugins`
  tool for the vwf plugin. `setup:ai` no longer updates the plugins on each
  run: run `mise run setup:ai --upgrade`, or `mise run setup --upgrade`.
