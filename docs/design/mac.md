# The Mac side

This document describes the Mac side of the sync: `bootstrap mac <command>` and
the front-end `internal/macos` of the engine. The front-end renders the selected
tools of `macos/tools/` into `$HOME`. It installs nothing: `updateall` runs
`upgrade:brew` and `mise bootstrap`. Only the first setup of a Mac, which
`mac migrate` runs, runs the `before` scripts and `mise bootstrap` once. This
document holds the rules that only the Mac has: the place of `macos.toml`, the
entry tasks, `macos.toml`, the Brewfile, the first setup and exit 4, the place
of mise and the symlink resolve.

See also: [cli.md](cli.md) for the command line, the shared
rules and the other exit codes, [packs.md](packs.md), [tools.md](tools.md) and
[mise.md](mise.md).

## The place of `macos.toml`

`macos.toml` has one fixed place on a Mac:
`$XDG_CONFIG_HOME/bootstrap/macos.toml`, or
`~/.config/bootstrap/macos.toml` when `XDG_CONFIG_HOME` is not set. The engine
config file `config.toml` is in the same folder. Each `mac` command uses this
path from any folder, `mac migrate` too. Thus a `mac migrate` in a different
folder, for example in a clone of a project, never writes a second
`macos.toml`.

The folder needs no git repository. A clean real run creates the folder when
it is not there.

A Mac where a sync finished (it has a manifest) and with no `macos.toml` at
this place stops each `mac sync` and `mac migrate` with code 2:
`a sync finished on this Mac, but <path> does not exist - move your macos.toml
to <folder>, then run bootstrap mac migrate`. Without this stop, the run selects
only
the members of `base`, and the stale rule removes the files of each other
tool. The key `config_repo` puts `macos.toml` in git: the sync links
`~/.config/bootstrap/` into the config repo. See [The config
repo](#the-config-repo).

The engine sets `BOOTSTRAP_VALUES` to a temporary folder for the plan of a
change, as on the repo side. Thus the dry run of a plan reads the planned
`macos.toml`. A user does not set this variable.

Old forms: the flag `--repo-path`, the variable `MACOS_SETUP_REPO_PATH`, the
setting `mac.repo_path` and the answer `config_path` of `[tools.mise]` are
gone. The format step 2 of `mac migrate` moves the answer `config_path` to the
key `backup`, the old name of `config_repo`. The format step 4 renames that key.
The format step 3 gives an item for each other old form. See
[The format steps](#the-format-steps).

## The entry tasks

The Mac tool `mise` ships the tasks into `~/.config/mise/tasks/`, and the mise
tool `github:virajp/bootstrap`. Each task is a Python uv script with a `.py`
name, and mise removes `.py` from the task name. The tasks need uv and a
Python of 3.11 or later (`python="3"`; the Mac `python` tool gives the
latest), so the Mac `mise` tool depends on `python` and `uv` (see
[The first setup and exit 4](#the-first-setup-and-exit-4)). `updateall:configs`
is standalone:
it imports no library.

| Task                                                               | Job                                                                                                           |
| ------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------- |
| `updateall:configs`                                                | Runs `bootstrap mac sync` with its flags, or `bootstrap mac migrate` with `--migrate`.                        |
| `updateall`                                                        | Upgrades the machine. It runs `updateall:configs --migrate`, then `updateall:configs`, then `mise bootstrap`. |
| `upgrade:macos:download`, `upgrade:macos:upgrade`, `upgrade:power` | The upgrade tasks of macOS and of the power profile.                                                          |

The alias `updateall` runs `mise run updateall` from any folder.

```shell
mise run updateall:configs                # render the configs
mise run updateall:configs --migrate      # run bootstrap mac migrate in place of the sync
mise run updateall:configs --dry-run      # show the changes, write nothing
mise run updateall:configs --no-bootstrap # skip the before scripts and the mise bootstrap of a first setup
mise run updateall:configs --verbose      # list each file
```

| Flag             | Effect                                                                                                                 |
| ---------------- | ---------------------------------------------------------------------------------------------------------------------- |
| `--migrate`      | Runs `bootstrap mac migrate` in place of the sync, with the other flags.                                               |
| `--dry-run`      | Shows the changes. Writes nothing.                                                                                     |
| `--no-bootstrap` | Skips the `before` scripts and the `mise bootstrap` of a first setup.                                                  |
| `--verbose`      | Lists each file, also an unchanged one. Sets `BOOTSTRAP_VERBOSE=1`, and the task does not pass the flag to the engine. |
| `-h`, `--help`   | Shows the usage.                                                                                                       |

`updateall:configs` does these steps:

1. It parses the flags from its arguments, so the task works the same under
   `mise run` and directly, with uv on PATH. An unknown flag stops the task
   with code 2.
2. It stops a nested run with code 2.
3. It does the cleanup of the old Mac cache. See below.
4. Without `BOOTSTRAP_BIN`, it upgrades the engine. It prints
   `Upgrading the bootstrap engine ...` and runs
   `mise upgrade --yes --inactive github:virajp/bootstrap`, also with
   `--dry-run`. `--inactive` upgrades the engine also where no mise config
   requests it. The upgrade removes the old version, so the task finds the
   engine again with `mise which bootstrap`. A failed upgrade, for example
   offline, prints a warning, and the sync runs with the installed engine:
   the [version check](cli.md#the-version-check) still stops a sync that
   needs a newer one. Without mise on PATH, it warns and skips the upgrade.
5. It runs `bootstrap mac sync` with the flags, or `$BOOTSTRAP_BIN mac sync`.
   With `--migrate`, it runs `mac migrate` in place of `mac sync`.
   The exit code of the engine, exit 4 too, is the exit code of the task.

The old Mac cache `${XDG_CACHE_HOME:-~/.cache}/macos-setup/` is gone. The task
moves its old list `generated.txt` to `macos-generated.tsv` when the new cache
has no manifest, then removes the old folder. It keeps the old folder when the
old Mac sync still runs, or when the list cannot move. A failure here does not
fail the sync.

In a terminal, `updateall` first runs `updateall:configs --migrate`, before each
task that can write `macos.toml`. The migrate asks for the consent before it
writes, so a sync still runs no migration step (see
[`migrate` before `sync`](cli.md#migrate-before-sync)). On exit 4 or 6,
`updateall` stops with that code. Another failure gives a warning, and the sync
that follows stops when a step is pending. Without a terminal, `updateall` does
not run the migrate.

Then `updateall` runs `updateall:configs`. On exit 4, it prints a
message and stops at once with exit 4. On exit 1 (the sync reported errors,
for example of a `default-<feature>` script), it prints an error line, runs its
other upgrade steps, and exits 1 at the end. On another code that is not 0, it
stops with that code. An exit 1 of `upgrade:brew` or `upgrade:vscode` (for
example, a package that does not install) has the same effect: the later steps
run, and `updateall`
exits 1 at the end.

When stdout is a terminal, `updateall` shows the time of each step and the
total, in the format of the [last line](cli.md#the-output-of-a-run) of a sync:

- After the last command of a step, a success line shows the name of the step
  and its time, for example `✅ upgrade:brew (3m 41s)`. The name is the title of
  the step, or the name of its task.
- When `updateall` continues after an error of a step, the time is at the end of
  the error line or the warning line. That step has no success line. An error
  that stops `updateall` shows no time.
- The end is `Setup complete! (<time> total)`. A run that exits 1 at the end
  does not show it.

A time includes the wait for a password or an answer. Without a terminal, no
time and no success line of a step shows.

A new Mac has no mise and no clone. The script `macos/setup` of bootstrap
prepares it:

```text
curl -fsSL https://raw.githubusercontent.com/virajp/bootstrap/main/macos/setup | CONFIG_REPO=<owner>/<repo> sh
```

1. It installs Homebrew (with the Xcode Command Line Tools and git) and the
   standalone mise, each only when it is missing.
2. It reads the config repo from `CONFIG_REPO`, else it asks for it.
   The clone goes to `${PROJECTS_DIR:-~/Projects}/github.com/<owner>/<repo>`.
3. When gh has no login, it runs `gh auth login` through `mise x`. It clones
   the private repository with the token of gh for that one clone, and sets
   the remote to the ssh URL. The token is not written to the clone.
4. When the clone has `dotfiles/.config/bootstrap/macos.toml`, it links
   `~/.config/bootstrap` to that folder and runs `bootstrap mac migrate`. The
   file already names the config repo: in `config_repo`, or at format 3 in
   `backup`, which `bootstrap mac migrate` renames. Else it runs
   `bootstrap mac migrate --config-repo <clone>`, which writes a new
   `macos.toml` and asks the questions in the terminal. It stops with code 2
   when `~/.config/bootstrap` exists and is not that link.
5. It runs the engine with `mise x github:virajp/bootstrap@latest --`, so no
   mise config is written before the first setup makes the link
   `~/.config/mise` into the config repo.
6. On exit 4 of the first setup, it tells the owner to open a new terminal and
   run `mise run updateall`, then parks the old terminal.

After that, the Mac tool `mise` keeps `bootstrap` as a mise tool, and the
version check applies. A Mac with configs of its own, or with the old
`dotfiles/` links, is not a new Mac: [the adoption
prompt](../setup/index.md) handles it.

## mise

mise must be the standalone install of `curl https://mise.run | sh`, at
`~/.local/bin/mise`, so that `mise self-update` manages it. The path and the
install command are `path` and `install_hint` of `[runner]` of the Mac `mise`
tool (see [tools.md](tools.md#the-mise-keys)). A catalog where no tool declares
`path` has no mise check. The engine
resolves the command on `PATH` with the base name of `path` (`mise`) through
each symlink. When there is no such command, or its real path does not end with
`path` after `~` (`/.local/bin/mise`; the engine does not expand `~` to
`$HOME`), for example a Homebrew copy, the run stops with code 2 with
``<name> must be installed with `<install_hint>` at <path>, not from a
package manager (found: <real path>)``, or `(found: no <name> on PATH)`. This
check runs after the front-end opens the catalog of the clone (the
`tools.toml` of each Mac tool), because `[runner]` is in it.

`BOOTSTRAP_CLONE` must be a folder with `cli/` and `macos/tools/`. The
command line sets it. See
[cli.md](cli.md#the-cache-and-the-clone).

## `macos.toml`

`macos.toml` is the values file of the Mac side. It is at the fixed place of
[The place of `macos.toml`](#the-place-of-macostoml).
`macos/examples/macos.toml`
is the sample. Its
overrides file is `macos.overrides.toml` next to it. See
[cli.md](cli.md#the-values-of-a-tool).

| Key                           | Meaning                                                                                                                                                                                                                   |
| ----------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `config_repo`                 | A string, not empty. The config repo. `~` at the start is `$HOME`. See [The config repo](#the-config-repo).                                                                                                               |
| `format`                      | The integer `4`, the form of the file. A lower value, or no key `format`, is an old form: run `bootstrap mac migrate`.                                                                                                    |
| `bootstrap_commit`            | A string. The commit of the last clean run that changed a file. The sync writes it. See [cli.md](cli.md#bootstrap_commit).                                                                                                |
| `[tools.<name>]`              | A table. It selects the tool, and each key is a value of the tool. See [cli.md](cli.md#the-values-of-a-tool).                                                                                                             |
| `[install."<key>"]`           | An own install entry of the user, with `via` = `mise`, `formula`, `cask` or `mas`. It wins over the entry of a selected tool with the same key and the same `via`. See [The Brewfile](#the-brewfile).                     |
| `[overrides.install."<key>"]` | It changes the properties of an entry of a selected tool. Its `via` is fixed. See [bootstrap-config.md](bootstrap-config.md#overridesinstallkey-and-overridesinstall_envenvkey).                                          |
| `[overrides.mise.<path>]`     | It changes the generated mise config, not an install entry. See [mise.md](mise.md#the-overrides).                                                                                                                         |
| `[migrations].keep`           | A list of item ids of the migration steps that the user answered: a step asks them no more. See [bootstrap-config.md](bootstrap-config.md#migrationskeep).                                                                |
| `[mise.*]`                    | The own mise config of the user. It goes to `conf.d/<own folder>/mise.toml`: `own_folder` of `[runner]`. Without `own_folder`, a `[mise.*]` table stops the sync. See [mise.md](mise.md#the-own-config-of-a-values-file). |

These stop the sync:

- Any other top-level key.
- `tools = [...]`, the old format.
- `env` in a `[tools.<name>]` table: the Mac side has no environments.
- A `format` above `4`.
- `[install_env]`, `[overrides.install_env]` and `[overrides.mise_env]`: the
  Mac side has no environments.
- Any other key of `[overrides]`.
- An own `[install."<key>"]` with no `via`, or with a `via` that no selected
  tool declares in `[installers.<via>]`.
- The old tables `[mise.tools]` and `packages` and `brew` of `[mise.bootstrap]`,
  and the old override paths `[overrides.mise.tools]` and `packages` of
  `[overrides.mise.bootstrap]`. The message names the `[install]` form.
- A `[tools.<name>]` that is not a table, a `[mise]` that is not a table, a
  `bootstrap_commit` that is not a string, and a `config_repo` that is not a
  string or is empty.
- The key `backup`, the old name of `config_repo`:
  `backup in macos.toml has the new name config_repo - rename the key`.
- An old form (a `format` below `4`, or no key `format`), and a tool step that
  did not run. The sync stops with code 2 and writes nothing, also with
  `--dry-run`, and the hint is "run bootstrap mac migrate, then bootstrap mac
  sync". See [The format steps](#the-format-steps).

Without `macos.toml`, the selection is only the required members of the pack
`base` and their `depends`. A clean real run creates a missing file with a
header comment, `format = 4`, a table for each required member of `base`, and
the `bootstrap_commit` line.

### The format steps

`bootstrap mac migrate` runs the format steps of `macos/migrations/` of the
clone, then the tool steps of the selected tools, as on the repo side (see
[cli.md](cli.md#the-migration-scripts)). The Mac side has its own format
numbers. The steps run in place in `$HOME`: before the run, the engine saves the
values folder and each path that a step names in its `# PATHS` header, and puts
all of them back after a failure, a stop with code 6 or a signal. A real run
with no terminal and no `--yes` stops with code 2 before any step. Run
`bootstrap mac migrate`. When it exits 6, paste the prompt that it prints into
an AI app. On a Mac with a manifest, a person can also do the migration in
`bootstrap mac tui` (see [cli.md](cli.md#the-migration-of-the-tui)).

| Step                    | Input                             | Output                                                                                                                                                                            |
| ----------------------- | --------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `macos/migrations/2.py` | `macos.toml` with no key `format` | `format = 2`: a table for each tool of the old packs (`macos/migrations/packs-v2/macos.toml`), the table of the old entry tool into `[tools.mise]`, and `config_path` to `backup` |
| `macos/migrations/3.py` | `macos.toml` with `format = 2`    | `format = 3`: the old install tables of `macos.toml` in the own `[install]`, and the old Mac files and keys                                                                       |
| `macos/migrations/4.py` | `macos.toml` with `format = 3`    | `format = 4`: the key `backup` with its new name `config_repo`                                                                                                                    |

The engine runs each step from the format of the file to the newest. For a
file at format 2, 3 or 4, it runs that step again first: a clean file finishes
it with no change. Each step is idempotent, and writes its format number last.

Step 3 moves `[mise.tools]` and the `packages` table of `[mise.bootstrap]` to
the own `[install]` table, with the `via` of each key (`mise`, `formula`,
`cask` or `mas`), the old override paths to `[overrides.install]`, and each own
tap of the `brew.taps` table of `[mise.bootstrap]` to the `tap_url` property of
its entries. It also does the Mac part of the old items, for example the old
cache folders, the old place of `macos.toml` and the old git keys of the
forges: the deterministic part as code, each decision as an item.

Step 4 renames the top-level key `backup` to `config_repo`:

- A key that is one plain line gets only the new name, so the value, the
  comments and the order of the file stay. For each other form, the step sets
  the new key and deletes the old one. The value stays, and a comment on the
  lines of the old key can go.
- With both keys and the same value, the old key goes. With two values, the step
  gives the item `config-repo-both`: the user writes the folder in `config_repo`
  and deletes `backup`. A keep of the item keeps `config_repo`, and the step
  then removes `backup`.
- With no key `backup`, only the format changes.
- The step does not change the manifest. See [The manifest](#the-manifest).

After the steps, when the run moved `macos.toml` from a format below 3, or makes
a new `macos.toml`, `mac migrate` runs the package scan of `mac detect` (the
`inventory` script of each tool). Each installed entry of a catalog tool offers
that tool: on a terminal the user accepts or declines each offer, and with
`--yes` each offered tool is selected. Each other installed entry, and each
entry of a declined tool, goes into the own `[install]` of `macos.toml`. Thus
the first cleanup of `upgrade:brew` removes nothing that the Mac has now. A dry
run runs no scan. A failed scan writes nothing, and the run exits 2.

## The Brewfile

Each tool lists its packages in `[install."<key>"]`, with `via` = `mise`,
`formula`, `cask` or `mas`. The `homebrew` tool declares `formula` and `cask`
in `[installers.<via>]`, and the `mas` tool declares `mas`. mise installs the
`via = "mise"` entries; Homebrew installs the other entries. An own entry of
`macos.toml` wins over the entry of a selected tool with the same key and the
same `via`; an entry with the same key and another `via` is another entry, and
both stay.

The `homebrew` tool renders one Brewfile, `~/.config/brewfile`, from
`.install.formula`, `.install.cask` and `.install.mas`:

- `cask_args appdir: "~/Applications", adopt: true`.
- One `tap` line for each tap that a key with two slashes names, for example
  `virajp/tap` of `virajp/tap/claude-status`, sorted and once, with
  `trusted: true`. A `tap_url` property of an entry gives a URL that is not the
  default.
- One `brew` line for each formula, and one `cask` line for each cask, with
  `args: { appdir: ... }` when the entry has `appdir`, and `trusted: true`
  when the entry has `trusted = true`.
- One `mas` line for each App Store entry: its `name` (else the key) and its
  id. A `mas` key that is not all digits stops the render.

Each group is sorted by key. The template writes each key, `tap_url`, `appdir`
and `name` as a single-quoted Ruby string, so Ruby does no interpolation. A
`version` property has no effect on a Homebrew entry.

`upgrade:brew` runs `brew update`, then `brew bundle install --upgrade` and
`brew bundle cleanup --force --formula --cask --tap` with the Brewfile. With
`signed_in = "no"` of the `mas` tool (no Apple ID in the App Store), the
Brewfile has no `mas` line, and `upgrade:brew` prints one warning line. The
cleanup uninstalls each formula, cask and tap that the Brewfile does not list.
It keeps each App Store app that the Brewfile does not list. The cleanup also
resets the trust store of Homebrew to the trust that
the Brewfile declares: a user trusts an app of their own with `trusted = true`
on its own `[install]` entry of `macos.toml`. With `--no-cleanup`, the task
installs and upgrades, prints one warning, and runs no cleanup. `updateall`
gives `--no-cleanup` when `updateall:configs` exits 1. When the install fails,
the task prints an error line, runs no cleanup and exits with the code of brew.

The `homebrew` tool also ships a `check` script, which stops each sync with
code 2 when `/opt/homebrew/bin/brew` is not an executable file, and names the
official installer of Homebrew, and a `before` script for the first setup (see
[The first setup and exit 4](#the-first-setup-and-exit-4)).

## The selection

The selected tools are the required members of the pack `base`, each
`[tools.<name>]`, then the `depends` of each, transitively. The values file
keeps no record of a pack: `mac add pack` writes the tables of its members
and the values that the pack gives (see
[packs.md](packs.md#the-values-of-a-member)).

- The pack `base` is fixed by name. Its member `mise` has
  `required = true`, because each Mac needs the entry tasks. The sync writes
  an empty table for each required member that has none. See
  [cli.md](cli.md#the-tables-of-the-required-members).
- A tool that `macos/` does not have stops the sync. A name with
  whitespace or a `/`, or a name that starts with a dot, is such a name.
- The sync examines each `tools.toml` of `macos/tools/`, selected or not. It
  examines each `[pack.*]` table too.
- A Mac `tools.toml` accepts the catalog keys `description`, `summary`,
  `category` and `selectable`, with the rules of
  [tools.md](tools.md#the-catalog-keys). `summary` and `category` are
  necessary: a tool without one of them stops the sync with code 2. Its
  `category` names an id of `macos/categories.toml`. `hosts` is for repo tools
  only, and it stops the
  sync with `hosts is for repo tools only`.
- `mac add tool` and `mac replace tool` refuse a named tool with
  `selectable = false`, and `mac check` shows a warning for it. See
  [cli.md](cli.md#named-tools-that-a-command-refuses).
- The tools are sorted by name in each stage. See [packs.md](packs.md).

## The template context

| Value      | Content                                                   |
| ---------- | --------------------------------------------------------- |
| `.config`  | The values of the tool of the template.                   |
| `.all`     | The values of each selected tool, by name.                |
| `.tools`   | The names of the selected tools.                          |
| `.env`     | `HOME` and `USER`.                                        |
| `.cli_dir` | The absolute path of the `cli/` folder of the clone copy. |

A TOML, JSON or YAML template of a Mac tool encodes a string value with
`data.ToJSON`, and a merge spec with `data.ToTOMLInline`, for example
`name = <% .config.name | data.ToJSON %>`. Its value comes from
`[tools.<name>]` of `macos.toml`, and a string with a quote and a newline can
add tables or keys to the rendered target.

Two Mac sources do not follow this rule, each from its old copy:

| Source                                                              | Value                                            |
| ------------------------------------------------------------------- | ------------------------------------------------ |
| `macos/tools/1password/files/.config/1Password/ssh/agent.toml.tmpl` | The quoted value of `ssh_vault`.                 |
| `macos/tools/claude/files/.claude/settings.json.merge.toml`         | The quoted paths in `MISE_TRUSTED_CONFIG_PATHS`. |

## The run order

1. The front-end examines its flags and the clone, and finds the place of
   `macos.toml`.
2. It reads `macos.toml` and each `tools.toml`, examines mise (see
   [mise](#mise)), and resolves the selection.
3. It merges the values of the tools, with the derive scripts. A question of a
   selected tool without an answer stops the run with code 2. An optional
   question can have no answer. A question of a group needs no answer, but its
   group needs one answer that is not empty, else the run stops with code 2.
   The message names the question or the group, and the hint is
   `run bootstrap mac migrate`. The merge applies the pick rule of each
   `{ from }` choice: a missing or a wrong pick stops the run with code 2,
   except with the hidden flag `--no-pick-check` of a write command (see
   [cli.md](cli.md#the-values-of-a-tool)). The front-end keeps the picks for
   step 8.
4. It runs the check scripts.
5. It examines `[install]`, `[overrides.install]` and `[overrides.mise]`, makes
   the `.install` of the templates, and generates the mise config of each tool
   and of `macos.toml` into a work folder.
6. It makes the file plan: each file of a selected tool, relative to `$HOME`
   (or to the config repo with `root = "config-repo"`), with the `.config/mise/`
   files first and the generated mise files first of
   all.
7. It makes the links of the config repo (see [The config
   repo](#the-config-repo)), then writes each file of the plan in one pass, and
   applies the stale rule.
8. It writes the manifest, runs the `after` scripts, then runs the
   `default-<feature>` script of the picked tool of each `{ from }` choice, one
   after another, in the order of the picks. Then it sets `bootstrap_commit`.
   It runs no `mise bootstrap`. A feature script never stops the run: each of
   its warnings prints as a warning, and each of its errors as an error, with
   the tool name. See [tools.md](tools.md#the-from-choices).
9. After all steps, the run exits 4 when an `after` or a `default-<feature>`
   script asked for a restart, else 1 when a `default-<feature>` script gave an
   error, else 0. A script error does not keep the old `bootstrap_commit`: the
   files, the packages and the links are in sync with the commit, and the next
   sync runs the script again. A restart sets no `bootstrap_commit`.

The write of one file is in
[cli.md](cli.md#the-write-of-one-target). A file takes this
order: the real path of its target, the seed gate, `requires`, the unblock of a
folder path, the `dir_perm` of its folder, then the render or the copy, the
parse check, the merge and the compare.

`requires` holds paths relative to `$HOME`, or to the config repo for a
`root = "config-repo"` entry. An owned file with an entry that is
not there is not handled, so the stale rule removes a listed copy with the
header. A seed and a shared file stay as they are.

The `ssh` tool gives each file below `.ssh/` `dir_perm = "700"`, so `~/.ssh` has
mode 700. The check uses the path in the home folder, not the real path of a
linked file.

## The first setup and exit 4

The first setup installs what `mise bootstrap` and the entry tasks need on a
new Mac: Homebrew, the shells, mise, `uv` and Python. A Mac needs it when no
sync finished on it: the cache has no manifest `macos-generated.tsv`. The
manifest is per Mac, so a second Mac with a clone of the config repo also
needs it.

`bootstrap mac migrate` runs no sync. It writes `macos.toml`, and on a Mac with
no manifest it runs the first setup in place of the sync:

1. It renders the tools of the init stage. The init stage holds each selected
   tool with `stage = "init"` and, transitively, each tool in their
   `depends`. `bash`, `zsh` and `fish` have `stage = "init"` and
   `depends = ["homebrew", "mise"]`. `homebrew` depends on `fnox`, and `mise`
   depends on `cli`, `python` and `uv`.
2. A failure of a file ends the run with no manifest. `Apply` puts back
   `macos.toml`.
3. It writes the manifest with the rows of the init stage.
4. It runs the `before` script of each init-stage tool, one at a time, in the
   order of the `after` scripts, with the input of an `after` script and the
   output on the terminal. The `before` script of `homebrew` runs
   `brew bundle install` with the Brewfile. A script that fails ends the run
   with code 1. In the init render, `.install` holds the entries of the
   init-stage tools and their `depends`, and the own entries of `macos.toml`.
5. It runs `mise bootstrap --yes` from `$HOME`, unless `--no-bootstrap` is set.
   The command is `bootstrap` of `[runner]` of the Mac `mise` tool. Without
   `bootstrap`, the first setup has no `before` step and no such step, as with
   `--no-bootstrap`. In
   its first argument, a `~/` or relative path
   starts at `$HOME`, an absolute path is used as it is, and any other name
   is found on `PATH`. A failure of this step ends the run with code 1.
6. It runs the `after` script of each init-stage tool, prints the reasons of a
   script that asks for a restart, and prints
   `the first setup is done: open a new terminal, then run: bootstrap mac sync`.
   It stops with **exit 4**, because the login shell and `PATH` changed.

With `--no-bootstrap`, the first setup ends after step 3 with exit 0, and runs
no `before` script. A dry run and a `mac sync` never run a `before` script. The
first
setup sets no `bootstrap_commit`. On a Mac with a manifest, `mac migrate`
writes only `macos.toml`. After each `mac migrate` that ends with exit 0, it
prints `Next: run bootstrap mac sync`.

`bootstrap mac sync` writes each selected tool in one pass, and never runs
`mise bootstrap`. On a Mac with no manifest, it first prints the warning
`no sync finished on this Mac yet: run bootstrap mac migrate first, so that
mise bootstrap installs the tools of the init stage`, then it writes the files.
`mac sync` runs no migration step: with an old form of `macos.toml` or a tool
step that did not run, it stops with code 2 and the hint "run bootstrap mac
migrate, then bootstrap mac sync". In a terminal only, a question of a selected
tool without an answer makes `mac sync` run `mac migrate` first, with no
consent, to ask it (see
[cli.md](cli.md#migrate-before-sync)).

**Exit 4** is not a failure of a file: the rest needs a new terminal. A sync
also stops with exit 4 when an `after` script or a `default-<feature>` script
asks for a restart, before it sets `bootstrap_commit`. Exit 4 wins over the
exit 1 of an error of a `default-<feature>` script: the error lines and the
restart lines print. Open a new terminal, then run the command again.
`updateall` also stops with exit 4, and it names `mise run updateall`.

A dry run runs no `mise bootstrap`, no `after` script and no
`default-<feature>` script, and never stops with exit 4.

The other exit codes are in [cli.md](cli.md#the-exit-codes).

## The output

The list, the last line and verbose are in
[cli.md](cli.md#the-output-of-a-run). These rules are only for
the Mac:

- The first line is `↻ bootstrap <short commit> · <n> tools`. With an empty
  commit, it reads `↻ bootstrap an unknown commit · <n> tools`.
- The `mise bootstrap` of a first setup prints `▸ Running mise bootstrap --yes`
  before it and `✔ mise bootstrap done` after a success. The output of mise
  stays as it is. With a `bootstrap` of `[runner]`, the step line names the
  whole command, and the other lines name its arguments before the first one
  that starts with `-`.
- The run has one last line. A return of exit 4 has no last line. On a
  terminal, the last line of `mac sync` ends with the time of the command. See
  "The last line" in [cli.md](cli.md#the-output-of-a-run).
- `FAILED: <list>` stays by default, before the last line.
- `log` of the entry task is an info line, and `log_error` is an error line.
  With the style rule on, they show the glyphs `·` and `✗`. Otherwise they have
  the prefixes `[INFO] ` and `[ERROR] `.

## The failures

A failed file stops no other file. After a failure:

- The stale rule still runs. A target that failed but is still
  planned stays handled, so its existing copy stays. A tool whose mise config
  cannot generate keeps its existing `conf.d/<tool>/mise.toml` in the same way.
- The manifest keeps its old content.
- `bootstrap_commit` stays. A first setup with a failure runs no
  `mise bootstrap`.

## Symlinks

The Mac side resolves each target through each symlink, of the file or of a
parent folder, to its real path. The compare, the temp file, the `mv` and a
stale removal all act on that real path. Thus the link stays and its source
changes. Use this to keep your files in your own repository: link them into
`$HOME`, and the sync writes through the links.

A link whose source is missing is written as a new file at the source path, with
its parent folders. A seed or a shared file behind such a link counts as
missing. A symlink loop fails that target.

The repo side never follows a link, because a link can point outside the
repository. This difference is on purpose.

## The config repo

The config repo is a git clone of the user, for example the private
`macos-setup` clone. The key `config_repo` of `macos.toml` names it. The clone
holds the synced files below `<config_repo>/dotfiles/`, with the same paths as
in `$HOME`. The sync links the targets into the clone, and then writes through
the links (see [Symlinks](#symlinks)). bootstrap never commits: the user
examines the clone with git and commits the changes. Without `config_repo`, the
sync writes real files and makes no link.

To change the key, use an edit by hand,
`bootstrap mac config set config_repo <path>` (see [cli.md](cli.md#mac-config))
or the tab Config of `bootstrap mac tui`. A change moves no file and no link,
and examines no folder. The links of `$HOME` into the old folder then stop the
next sync, with code 2 before any change. The sync names each link: replace it
by hand. The link that holds `macos.toml` must point to the new folder, and the
new folder must have the file. The sync makes each other link again when it is
gone. A removal of the key keeps the links.

A `[files]` entry with `root = "config-repo"` (see
[tools.md](tools.md#the-files-table)) writes its target as a real file at
`<config_repo>/<target>`, at the root of the clone, not below `dotfiles/`. The
link rule ignores it: it gets no link from `$HOME`. A dry run and `mac check`
show its path in the clone: `~/...` when the clone is below `$HOME`, else the
absolute path. Without `config_repo`, the sync skips the entry as a skipped
target, with the line
`skip file  @config-repo/<target> (no config_repo in macos.toml)`. bootstrap
never commits these files: the user commits them in the clone, as the changes
below `dotfiles/`.

The link rule picks the level of each link:

1. Link a folder when no selected tool declares a runtime file in it.
2. Else do not link the folder. Link each child that holds a synced file: a
   child folder with the same rule, and a child file as a file.
3. `~` and `~/.config` are never linked, so their children are linked one by
   one. `~/.config/bootstrap/` is a folder link, so `macos.toml` is in the
   config repo.

A runtime file is a file that the program of a tool writes, which must not go
into git, for example `.config/fish/fish_variables`. A runtime path can also be
a folder where other programs write their own items, for example
`.claude/skills` of the `claude` tool: the folder is never linked, so the sync
links each synced item in it one by one, and each other item stays a real item
in `$HOME`. The key `runtime` of the
`tools.toml` of a Mac tool names them: a list of paths relative to `$HOME`,
with no `~`, no `..` and no `/` at the start or the end.

The engine makes the links itself, also the link `~/.config/mise`. It writes
no `[mise.dotfiles]` entry for them: mise reads its entries from
`~/.config/mise`, and it refuses an entry whose source is missing. The own
`[mise.dotfiles]` entries of the user in `macos.toml` stay with mise.

Each run with `config_repo` (`mac sync`, and the first setup of `mac migrate`)
does these steps before it writes a file:

1. It stops with code 2 when the clone is not a folder.
2. It makes the list of links from the targets of the plan, the generated
   mise files and `macos.toml` (when its folder is below `$HOME`).
3. It examines each link. The run stops with code 2 before any change when one
   link has a conflict, and each conflict has one error line with the fix
   `fix it by hand, then run the sync again`.
4. It does the steps of the safe cases, then makes each missing link. A folder
   link with no folder in the clone gets an empty folder there.

| State of the target in `$HOME`                                                      | Action                                                    |
| ----------------------------------------------------------------------------------- | --------------------------------------------------------- |
| The link to its place in the clone                                                  | none                                                      |
| Nothing                                                                             | the link                                                  |
| A real file or folder, and the clone has nothing there                              | move it into the clone, then the link                     |
| A real file with the same bytes as the clone                                        | remove the real file, then the link                       |
| A link that resolves to its place in the clone (for example a link of an old level) | remove that link, then the link                           |
| A real folder, and the clone has a folder there                                     | the same rules for each item of the folder, then the link |
| A real file that differs from the clone                                             | conflict                                                  |
| A link to a different place                                                         | conflict                                                  |
| A file and a folder at the same place                                               | conflict                                                  |
| A folder above the link is a link (the rule now splits that folder)                 | conflict: replace the link with a folder                  |

A dry run examines the links, stops on a conflict, and shows
`would move <path> into the config repo <clone path>` and
`would link <path> to <clone path>`. It changes nothing, so the render of the
dry run compares the targets at their place of today. A real run shows
`moved <path> into the config repo` and `linked <path> to <clone path>`.

A link stays when its tool is no longer selected: the files in the clone belong
to the user. bootstrap never commits and never runs git in the clone.

Keep the main checkout of the config repo on its default branch. Do not
create a branch in it and do not switch it. `$HOME` links into this checkout,
so a `git switch` changes the live files of the Mac at once, for example
`~/.config/mise`, `~/.config/git` and `~/.ssh/config.identity`. A branch with
an old or a broken file can then stop git and ssh. Make each change in a git
worktree with its own branch (`git:worktree:create`, else `git worktree add`),
commit it there, land it with `git:merge:<branch>` in the worktree (the task
merges in the main checkout), then remove the worktree with
`git:worktree:delete`. The skill `git-workflow` of the `git` tool follows this
rule: it makes each change in a worktree, not in the main checkout.

## The manifest

The manifest is `macos-generated.tsv` of the cache. It is outside the clone, so
`git clean` does not remove it. Its shape and the stale rule are in
[cli.md](cli.md#the-manifest-and-the-stale-rule).

Each owned target of a selected tool, each generated mise file, and each item
that bootstrap added to a shared file has one row. The row of a target in the
config repo (`root = "config-repo"`) has the path `@config-repo/<target>`. The
sync reads an old row `@backup/<target>` as that path, and writes the new form.
The file `conf.d/<own folder>/mise.toml` has the tool `<own folder>`
(`own_folder` of `[runner]`). A clean run writes the manifest after the stale
rule. The first setup writes the rows of the init stage before its
`mise bootstrap`. A dry run prints the stale files and writes no manifest. The
stale rule examines the rows of each tool, also of a tool that is not selected.

## Where the Mac side writes

- `$HOME`, and the sources that its symlinks point to.
- The config repo: the moves and the empty folders of the links, below
  `<config_repo>/dotfiles/`, and the targets of the `root = "config-repo"`
  entries, at the root of the clone.
- The cache: the clone, the lock and `macos-generated.tsv`.
- `macos.toml`: `bootstrap_commit`, the tables of the required members of
  `base`, and the writes of `mac migrate`, `mac add`, `mac remove`,
  `mac replace`, `mac detect --add`, `mac config set` and `mac config unset`.
- Temp folders, which it removes on exit.

`mise bootstrap` writes where mise writes.
