# Packs design

This document describes the packs model of both sides of `bootstrap`. A pack is
outside `tools.toml`, so it has its own document.

See also: [tools.md](tools.md), [repo.md](repo.md), [mac.md](mac.md) and
[mise.md](mise.md). The exit code of each
rule that stops the sync is in
[cli.md](cli.md#the-exit-codes).

A pack is a named group of members, and a shortcut of `add pack`. It names its
members, and it can give them values. The config, the tasks and
the files are in the tools that the pack adds. A tool adds only the tools that
it
needs, with its `depends`. If several packs share config, tasks or files, they
are in one tool that each of these packs names as a member, or in a common
tool `_<name>`.

`bootstrap add pack <pack> --project <name>` (or `bootstrap mac add pack
<pack>`) writes a `[tools.<name>]` table for each
member and the values of the pack, and the sync selects only the tools of these
tables. Thus a later change of a pack other than `base` reaches no values file.

On the repo side, the command also records the pack on each named project: see
[The packs of a project](#the-packs-of-a-project). The Mac has no projects, so
`macos.toml` keeps no record of a pack.

## The packs files

Each side has one packs file. It is not in a tool folder, so the sync does not
copy
it. The file must exist. Else the sync stops with code 3:
`base is not a bootstrap pack (named in <side>/packs.toml)`. A file with no
`[pack.base]` is no error: see [The `base` pack](#the-base-pack).

| Side    | Packs file         | Tools            | Values file                    |
| ------- | ------------------ | ---------------- | ------------------------------ |
| `repo`  | `repo/packs.toml`  | `repo/tools/*/`  | `.config/bootstrap/tools.toml` |
| `macos` | `macos/packs.toml` | `macos/tools/*/` | `macos.toml`                   |

Each pack is a `[pack.<name>]` table:

```toml
# macos/packs.toml
[pack.iwork]
description = "The iWork apps: Keynote, Numbers and Pages."
keynote = {}
numbers = {}
pages = {}
```

- Each key of the table is a member, except the reserved keys `description` and
  `labels`. Each member is a default: `add pack` adds it. The member form is
  `<tool> = {}`, or a table with values: see
  [The values of a member](#the-values-of-a-member). In `[pack.base]` only, a
  tool can
  also be `<tool> = { required = true }`.
- A member is a tool folder, or a nested pack with the prefix `pack:`, in
  quotes, for example `"pack:iwork" = {}`. `add pack` expands it in turn.
- A tool can be in several packs, or in no pack.
- `description` is the text of the pack, a string, for example
  `description = "The AI tools."`. A string at another key stops the sync. A
  pack has no `summary`.
- `labels` is a table of facts about the pack for a reader of the catalog. The
  engine does not interpret it: it gives the table as it is in `catalog` and
  `describe`.
- A `description` that is not a string, and a `labels` that is not a table, stop
  the sync with code 2.
- Each member is on one line.
- `required = true` marks a tool that each consumer must have. `required` is a
  boolean: another type stops the sync with code 2. `required = true` is valid
  only for a tool of `base`, not for a nested pack. Else the sync stops.
  `bootstrap remove tool <tool…>` refuses a required tool.
- The repo sync order is the required members of `base` in the order of the
  packs file, then the tools of the `[tools.*]` tables in name order, each
  dependency before its tool. The Mac side sorts the tools by name in each
  stage.
- The TOML plugin of dprint sorts keys, so the root `dprint.jsonc` excludes
  `repo/packs.toml` and `macos/packs.toml`. Keep the order by hand.
- The old keys stop the sync: `depends`, `required`, `tools` or `default` with
  a list as a pack key (not as a member key), and a member with the prefix
  `p:`. The key `default` in a member is the old form, and it stops the sync. A
  member that is not a table or is not on one line also stops the sync.
- A member that is not a tool folder or a pack stops the sync. The
  message names the pack.
- A pack name must not be the name of a tool folder. The sync stops for a
  duplicate.
- A pack must not include itself, directly or through other packs. The sync
  stops for a loop, and it shows the packs of the loop, for example
  `a -> b -> a`.
- Each sync examines every `[pack.*]` table. Thus a problem shows before a
  consumer adds that pack.

## The values of a member

A member can give values to its tool:

```toml
[pack.site]
labels = { kind = "web" }
x = { parts = [ "web" ] }
```

- A value is a string, a boolean, an integer or a list of strings.
- The key is a key of `[defaults]`, a question or a `{ from }` choice of the
  tool, and it has no dot. The value has the type of the default, or it is a
  string when the key has no default. It obeys the `[choices]` of the tool.
- `env`, `files` and `projects` are not values that a pack can give.
- A member of `base` and a nested pack take no value.

Each other form stops the sync with code 2.

`add pack` writes the values of each member that it selects, and of each member
that is already selected. A member that it leaves out gets no value. A nested
pack gives its values too, after the pack that names it.

- **A list:** `add pack` adds each missing item at the end of the list of the
  values file, and removes no item. A value of the file that is not a list stops
  the command with code 2.
- **Another value:** `add pack` writes it only when the file has no value for
  the key. A different value of the file stays, with a warning.
- **Two packs with different values for one key:** the first pack wins, with a
  warning. Lists have no such conflict.
- **An `--answer` for the key** wins, and the pack gives no value.
- **An override of the key** (`[overrides.tools.<tool>]`, or the overrides file
  of the Mac) stays: `add pack` writes the value, and warns that the override
  wins.

## The packs of a project

Each project of a repository has the list `packs` in its `[projects.<name>]`
table of `repo.toml`. It names the packs of the project, so a reader, for
example vwf, finds their labels. `add pack --project <name>` writes it, and
`--project` is mandatory on the repo side, also in a repository with one
project. `migrate` adds the pack `base` with no project and no record.

- A pack of the whole repository, for example `ci-github-actions` or
  `workspace-pnpm`, goes on the project of the root (`folder = "."`).
- Only a pack that the command names gets a record, not a nested pack.
- The record selects no tool and gives no value.
- Each recorded name must be a pack: see
  [bootstrap-config.md](bootstrap-config.md#the-packs-of-a-project).
- When a change renames or removes a pack of `repo/packs.toml`, the same change
  must have a migration step that corrects the `packs` lists. Else the next sync
  of each repository that records the pack stops with code 2. See
  [cli.md](cli.md#add-a-step).

## The own packs of a repository

A repository can have its own packs in `.config/bootstrap/packs.toml`, in the
same `[pack.<name>]` form. The Mac has no own packs. The commands
`bootstrap config set|unset packs.<name>` write the file (see
[cli.md](cli.md#config)), and so does the tab Config of the TUI, with the same
rules (see [cli.md](cli.md#the-tab-config)).

These rules differ from the packs file of a side:

- The name `base` and the key `required` are not permitted.
- A name is one word with no control character, no space and no `/`, and with no
  `.` at its start. It is not the name of a tool.
- A member can be on more than one line.
- `pack:<name>` names an own pack first, then a pack of the catalog. Inside an
  own pack of the same name, it names the pack of the catalog. A pack of the
  catalog never names an own pack.

An own pack with the name of a pack of the catalog wins, with a warning.
`config set` refuses such a name, so only an edit by hand or a new pack of the
catalog makes one.

`add pack`, `config`, `describe`, `check` and the TUI read the file. A sync, and
each command that plans a sync, reads it only when a project records a pack that
the catalog does not have. Then a table `[pack.<name>]` in the file is
sufficient, also one that is not valid, and a file that does not parse stops the
command with code 2.

- An own pack that is not valid is left out with a warning, and so is an own
  pack that names it. `add pack` of such a pack stops with code 2.
- For `check`, a loop of own packs is an error (code 2), and each other problem
  is a warning. With no clone, `check` examines only the form, the names and the
  loops.
- `config set` and `add pack` refuse a loop with code 2.
- With a file that is not valid TOML, `config` stops with code 2 for a key of
  the own packs, and so does `add pack` for a name that is not in the catalog.
  So does each command that reads the file for a recorded pack, as above.
  Each other reader gives a warning and continues without the own packs.
- `config unset packs.<name>` stops with code 2 while a project records the
  pack, and names the projects. When the catalog has a pack of that name, the
  unset is permitted.

## The questions

The packs files hold only the relationships. The questions of a value are in
the `[questions]` tables of the tools: `bootstrap migrate` and `bootstrap add`
ask
them. See [cli.md](cli.md#the-questions). The questions of a
selection, for example which pack a repository needs, are in
`docs/sync/packs/base.md`, `docs/sync/packs/stack-packs.md` and
`docs/sync/tools/<tool>.md`. The adopting AI
asks them, and it does not ask a question that the prompt of the user already
answers.

## The values file holds tools

The values file (`tools.toml` of `.config/bootstrap/` on the repo side,
`macos.toml` on the Mac) has one `[tools.<name>]` table for each tool that the
user selected, and for each required member of `base`, so that a user can write
values in it. A dependency needs no table. The file has no `[packs.<name>]`
table: that is an old form. See
[bootstrap-config.md](bootstrap-config.md#old-forms). An example of the repo
side:

```toml
format = 4

[tools.dprint]

[tools.github]
env = [ "dev" ]
```

| Rule                               | `repo`                        | `macos`              |
| ---------------------------------- | ----------------------------- | -------------------- |
| `env` of a `[tools.<name>]` entry  | The environments of the tool. | It stops the sync.   |
| Each other key of `[tools.<name>]` | A value of the tool.          | A value of the tool. |

The values are in [bootstrap-config.md](bootstrap-config.md#toolsfolderkey) and
in [mac.md](mac.md#macostoml).

A tool is selected when it has a table, when a selected tool needs it
(`depends`), or when it is a required member of `base`. On each sync, the
front-end reads its packs file. It adds the required members of `base`, then
the tools of `[tools.*]`. Then it resolves the dependencies of each tool. The
sync writes an empty table for each required member of `base` that has none.
See [cli.md](cli.md#the-tables-of-the-required-members).

## Environments

Only the repo side has environments. A pack has no environments. Each tool gets
the `env` of its `[tools.<name>]` table, else its own `default_envs`. Each
dependency gets the environments of the tool that needs it. `[shell_alias]` is
only in `dev`. See
[mise.md](mise.md#the-environments-of-a-mise-tool).

## The `base` pack

`base` is a pack, not a tool. Its name is a frame name of the engine (see
[cli.md](cli.md#the-engine-knows-features-not-tools)). Only `bootstrap`
changes the tools of the `base` pack, in the packs file. A side with no pack
`base` raises no error: the engine selects no pack automatically, the TUI
shows no locked row, and no member can be required.

- A new values file gets a table for each member of `base`, when the side has
  the pack: `migrate` adds `base` as `add pack base` does. A later `migrate`
  does not add a removed
  member
  again.
- The required members of `base` are selected also without a table, and
  `bootstrap remove tool <tool…>` cannot remove them. The other members of
  `base` are plain tables, and the user can remove them.
- On the repo side, an `env` in the table of a required tool can only add
  environments, and the sync examines it.
- The `mise` tool of each side has `required = true`, because it ships the
  entry of the sync. The sync does not name these tools.

<!-- dprint-ignore -->
```toml
# repo/packs.toml
[pack.base]
description = "The tools of each repository: ..."
mise = { required = true }
git = { required = true }
pre-commit = { required = true }
dprint = { required = true }
linter = { required = true }
gitleaks = { required = true }
grype = { required = true }
osv-scanner = { required = true }
python = { required = true }
vscode = {}
```

In a submodule member, the repo side skips a `root_only` tool of a pack. See
[repo.md](repo.md#root_only).

The Mac `base` pack is in `macos/packs.toml`. Its required members are `mise`,
`homebrew`, the shells, `git`, `ssh`, `cli`, `python`, `uv`, `pre-commit` and
the other tools of each Mac. `visual-studio-code` is a member that a Mac can
remove.

### Common tools

A pack can have a common tool. It holds the items that all the other tools of
the pack use, for example an orchestrator task and its hook. The name of a
common tool starts with `_`, for example `_security_base`.

A common tool is not a member of the pack. It is in the `depends` of each
member tool. For example, `gitleaks`, `grype` and `osv-scanner` each have
`depends = [ "_security_base" ]`.

- Each `[tools.<member>]` entry brings the common tool, with the environments
  of the member tools that need it.
- The values file does not select it, and it has `selectable = false`, so
  `add pack` writes no table for it. A `[tools.<name>]` table for it gives
  values.
- The sync adds a dependency before the tool that needs it. Thus the tool order
  of the `base` pack is `... linter _security_base gitleaks grype
  osv-scanner`.
  Of these four tools, only `_security_base` contributes a hook.

### The tools of the repo `base` pack

| Tool             | Files and config                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          |
| ---------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `mise`           | `.config/mise.toml`, the `zz-repo` seeds, the libraries `helpers.py`, `gate_files.py`, `checks.py`, `placeholder.py` and `worktrees_page.py`, the template `.config/bootstrap/config-files.toml`, each orchestrator `_default.py`, the `check` hook, which runs `code:check`, the test dispatchers `test`, `test:e2e` and `test:golden`, `setup:configs`, `code:lint:60-bootstrap`, `setup:mise`, `git:worktree:setup`, `git:worktree:list`, the `init` task, the `setup`, `precommit` and `worktrees` aliases, the `os` settings of each environment, and the six settings of `.config/mise.toml` in `[mise.settings]`. The mise tools `jq` and `yq` (dev, ci), and `github:virajp/bootstrap` (dev). The derive script: the member aliases. The check script: the keys of `zz-repo` that bootstrap ships |
| `git`            | `.gitignore` (shared), `.gitattributes`, `git-conventional-commits.yaml`, `.config/wt.toml`, `_scripts/merge.py`, `_scripts/worktree_checks.py`, `_scripts/land.py`, `git:pull`, `git:merge:main` and `git:merge:develop` (each with its core branch), `git:worktree:create`, `git:worktree:delete`, `git:worktree:update`, `git:worktree:clean`, `git:land:open`, `git:land:close`, `git:land:abandon`, `git:land:finish`, `code:git-config`. The hooks `git-config`, `no-commit-to-branch` and `conventional-commits`. The mise tool `worktrunk`. The derive and check scripts of the branch model                                                                                                                                                                                                      |
| `pre-commit`     | `.config/pre-commit-config.yaml` (shared), `setup:precommit`, `code:precommit`, the mise tool `pre-commit`, `PRE_COMMIT_HOME`, the `precommit` alias. The file-check hooks from `pre-commit/pre-commit-hooks`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |
| `dprint`         | `dprint.jsonc` (shared), the mise tool `dprint`, `code:format:05-dprint`, `setup:dprint`, the `format` hook, the `[formatter]` of the sync                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |
| `linter`         | The mise tools `npm:@virajp.dev/linter` and `shellcheck`, `code:lint:05-linter`, `code:lint:06-shellcheck`, `setup:linter`, the `lint` hook                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               |
| `vscode`         | `.vscode/settings.json` (shared), `.vscode/extensions.json` (shared), `setup:vscode`, the `code` alias. Root only                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         |
| `gitleaks`       | The mise tool `gitleaks`, `.config/gitleaks.toml` (a seed), `code:sec:10-gitleaks`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| `grype`          | The mise tool `grype`, `.config/grype.yaml` (a seed), `code:sec:20-grype`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| `_security_base` | The `sec` hook, which runs `code:sec`. The `mise` tool ships `code:sec`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   |
| `osv-scanner`    | The mise tool `osv-scanner`, `.config/osv-scanner.toml` (a seed), `code:sec:30-osv-scanner`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               |
| `python`         | The mise tools `python` and `uv`, and the Python of each task: no task header names `python`, so each task runs on the Python of the repository. See [`tools/python.md`](../sync/tools/python.md)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         |

Each hook is a contribution of the tool that owns its task. Thus a removed tool
also removes its hook, and no hook calls a task that is missing.

### Changes to other tools

- `claude` has `root_only = false`. `setup:ai` skips in a git submodule.

## The stack packs

A stack pack adds the tools and the values of one stack. Its `labels` hold the
facts of the stack. A stack pack holds no other text: the knowledge is in the
skills of its tools.

`repo/packs.toml` has 68 stack packs. 61 of them replace the bundles of stackgen
(`stackgen-v9.0.0`), and 7 have no bundle: `go-cli-bubbletea`, `rust-cli`,
`python-cli`, `static-site-zola`, `typescript-service-effect`,
`container-apko` and `ci-gitlab`. The table of the bundles in
[`docs/sync/stackgen.md`](../sync/stackgen.md) gives the pack of each bundle.
The bundle `bun` has no pack of its own, because `bootstrap` has no `bun` tool:
`workspace-pnpm` replaces it. Packs with
equal members stay separate packs, for example `client-site-astro` and
`static-site-astro`, because their labels differ, and the labels tell a reader
of the catalog which stack it is.

Each name follows one convention, `<tool>[-<type>] (<tech>)`, for example
`go-cli (bubbletea)`, `rust-cli` and `static-site (zola)`:

- This shown name is the label `title`. The name of the pack is the shown name
  with ` (` changed to `-` and `)` removed: `go-cli (bubbletea)` is
  `go-cli-bubbletea`. A pack name cannot have a space.
- `<tool>` is the language, the tool or the purpose. `<type>` is the kind of
  program: `cli`, `library`, `service`, `worker`, `webapp`, `app`, `agent` or
  `site`. `<tech>` is the framework, the product or the target that makes the
  pack different. A pack with no such thing has no parentheses.
- Each part is lower case with hyphens.
- The convention is not for `base`, the Mac packs and the own packs of a
  repository. `TestPackNames` refuses a stack pack that does not follow it.

The other rules:

- The labels are `title`, `axis`, `kind`, `platforms`, `artifact`, `default`
  and `os`. A pack has only the labels that apply to it.
- A member value of a stack pack is an item of `skills` (`node`, `android`,
  `swift`), an item of `services` (`cloudflare`, `gcloud`, `firebase`) or the
  answer `datastore` of `audit-store`.
- A repository with `aube` leaves out the member `pnpm`, for example
  `bootstrap add pack typescript-library-effect --exclude pnpm --project
  <name>`.
- The stack packs share the file
  [`docs/sync/packs/stack-packs.md`](../sync/packs/stack-packs.md), which has
  the members and the labels of each pack.

## The Flutter packs

The stack pack `flutter-mobile` (`flutter (mobile)`) is for a phone, tablet or
car app. The packs of the table are a plan, not in `repo/packs.toml`, and their
tools are not decided.

| Pack                | Use                                    |
| ------------------- | -------------------------------------- |
| `flutter (desktop)` | Develop an app for a desktop computer. |
| `flutter (site)`    | Develop a site.                        |

## Generated folders

- There is no generated folder `.config/mise/conf.d/_base`. Each tool of the
  pack
  gets its own folder `.config/mise/conf.d/<tool>/`. The consumer does not edit
  these
  folders. See [mise.md](mise.md#zz-repo-and-zz-macos) for the folder of the
  owner.
