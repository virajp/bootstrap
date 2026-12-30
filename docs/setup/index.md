# Adopt bootstrap on a Mac, or bring a Mac up to date

These instructions are for an AI agent that works with the owner of a Mac. Do
the steps in sequence to make the Mac get its tools and its config from
`bootstrap` (`https://github.com/virajp/bootstrap.git`). The contract of the
Mac sync is in [`docs/design/mac.md`](../design/mac.md).

This file is a prompt. The owner can use it directly, for example: "Read
`docs/setup/index.md` of bootstrap and do its steps on this Mac." Use it for the
first adoption, and also later, to bring the Mac up to date.

## Two ways to use bootstrap

A Mac uses `bootstrap` in two ways, in this sequence:

1. **Adoption and update, by an AI agent.** The agent selects the tools with the
   owner, and runs `bootstrap mac migrate`. That command writes the values file
   `macos.toml`. It does not sync. On a Mac where no sync finished, it does the
   first setup: it writes the shells, Homebrew and mise, installs the
   Brewfile, and runs `mise bootstrap --yes`. Then the owner runs
   `bootstrap mac sync`.
2. **Sync, each time after that, by a task.** `mise run updateall:configs` runs
   `bootstrap mac sync`. It renders the selected tools into `$HOME`, and
   installs nothing. `updateall` runs it, then installs and upgrades the tools
   with mise, and the Homebrew packages with `upgrade:brew`. It needs no
   agent.

## Files in this folder

| File                                         | Use                                                                          |
| -------------------------------------------- | ---------------------------------------------------------------------------- |
| `index.md`                                   | This file: the first adoption, and the update.                               |
| [`migrate-dotfiles.md`](migrate-dotfiles.md) | The move of a Mac from the old symlink model of `dotfiles/` to `macos.toml`. |
| [`tools.md`](tools.md)                       | The reference of the Mac tools and the packs.                                |

Each rule of the sync has one place in `docs/design/`:

- [`docs/design/mac.md`](../design/mac.md): the keys of `macos.toml`, the
  selection, the first setup, exit 4 and the symlink rule.
- [`docs/design/cli.md`](../design/cli.md): the commands of the
  CLI `bootstrap` and the exit codes.
- [`docs/design/packs.md`](../design/packs.md): the packs.
- [`docs/design/tools.md`](../design/tools.md): the keys of a `tools.toml`.
- [`docs/design/mise.md`](../design/mise.md): `[install]`,
  `[overrides.install.*]`, `[overrides.mise.*]` and `[mise.*]` of
  `macos.toml`.

## The CLI `bootstrap`

Run the CLI through mise. Before the first sync, the Mac does not have it on
`PATH`:

```text
mise x github:virajp/bootstrap@latest -- bootstrap <command>
```

A Mac sync before 2.0.2 wrote `version_prefix = "cli-v"` in
`~/.config/mise/conf.d/mise/mise.toml`. With that line, mise does not find the
release. Remove the line, then run the command. The next Mac sync writes the
file again without the line. If the setting `minimum_release_age` of mise
hides the release, use the version of `cli/VERSION` in place of `latest`.

In this file, `bootstrap` is short for this command. The CLI gets its own clone
of `bootstrap` in `~/.cache/bootstrap/`. This file uses these commands:

| Command                                         | Use                                                                                                                                                                                                  |
| ----------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `bootstrap mac questions [tool…] --json`        | Prints a JSON envelope whose `data` lists the questions of the tools, with the proposal and the answer of each. Without a tool, it uses the selected tools.                                          |
| `bootstrap mac migrate`                         | Writes `~/.config/bootstrap/macos.toml` with the members of `base`, or runs the migration steps of an old form, asks the questions. `--config-repo <clone>` sets the config repo.                    |
| `bootstrap mac add pack <pack> [--exclude <m>]` | Writes a `[tools.<name>]` table for each member of the pack that is not selected, or only as a dependency, and the values that the pack gives, also into the table of a selected member, then syncs. |
| `bootstrap mac add tool <tool…>`                | Writes a `[tools.<name>]` table for each named tool, then syncs. A new dependency gets no table.                                                                                                     |
| `bootstrap mac remove tool <tool…>`             | Removes the tables of the named tools, and each dependency with no table that no other tool needs, then syncs. It names each other tool that no tool needs any more.                                 |
| `bootstrap mac sync`                            | Syncs the Mac. The task `updateall:configs` runs it.                                                                                                                                                 |

`bootstrap mac migrate` takes no tool names. Each `mac` command uses the fixed
file `~/.config/bootstrap/macos.toml` (below `$XDG_CONFIG_HOME` when it is
set), from any folder. The key `config_repo` names the clone: the sync links the
synced files into `<clone>/dotfiles/`, and writes the targets of the
`root = "config-repo"` entries as real files at the root of the clone, so the
owner commits them in the clone. See [mac.md](../design/mac.md#the-config-repo).

An agent has no terminal for a prompt of the CLI. Thus give each answer with
`--answer <tool>.<key>=<value>`, also an empty answer with
`--answer <tool>.<key>=`, and give `--yes` after the owner agrees with
the change list. Without `--yes`, a command that writes stops with exit 2
(`changes need --yes`).

`bootstrap mac migrate` never opens the TUI. Do not run `bootstrap mac tui`: it
is for a person. `bootstrap mac sync` runs no migration step: when `macos.toml`
has an old format, or a migration step of a tool did not run, the sync stops
with code 2, writes nothing, and gives the hint
`run bootstrap mac migrate, then bootstrap mac sync`. In a terminal only, a
question of a selected tool without an answer makes `bootstrap mac sync` run
`bootstrap mac migrate` first, with no consent, to ask it.

When a sync stops with code 2 on a key of a `tools.toml` that the engine does
not know (for example `install` or `installers`), the installed engine is
older than the clone. Run `mise upgrade github:virajp/bootstrap`, then run the
command again.

## Rules

- Each decision of the owner is one question. Ask one question at a time. Before
  you ask, find each value that you can, and show it as the proposal.
- Do not create a branch in the clone, and do not switch it off its default
  branch: `$HOME` links into it, so a switch changes the live files of the
  Mac. Make each change in a git worktree with its own branch. See
  [mac.md](../design/mac.md#the-config-repo).
- Do not delete `dotfiles/`, and do not remove a symlink. The sync keeps a link
  and writes through it to its source.
- Do not edit a file that the sync writes. That file has the header
  `Synced from bootstrap`, and the next sync replaces it. Put each change in
  `macos.toml`.
- Let `bootstrap mac migrate`, `bootstrap mac add` and `bootstrap mac remove`
  write the `[tools.<name>]` tables and the answers. Write by hand only
  `[overrides.install.*]`, `[overrides.mise.*]` and `[mise.*]`. Write by hand,
  or with `bootstrap mac config set`, `[install]` and a value of a tool that is
  not a question: a feature pick in `[tools.mise.defaults.features]`,
  `<forge>_match` and `<forge>_agent` of `[tools.git]`, and `build` of
  `[tools.bitwarden]`. `macos.toml` keeps no record of a pack: do not write a
  `[packs.<name>]` table.
- The owner runs each command that runs `mise bootstrap` or `brew` in a
  terminal, and
  types the password: `bootstrap mac migrate --yes` of a first setup, and
  `mise run updateall`. `mise bootstrap` writes files outside `$HOME` (for
  example `/etc/shells` and `/etc/pam.d/sudo_local`) and changes the login
  shell, and these steps need `sudo`. Each other step that needs `sudo` or a
  password is also a command or a Finder step for the owner. Do not run it
  yourself. You ask the questions, write `macos.toml`, and examine the
  result.
- Do not write a secret in `macos.toml`. It holds names, public keys and paths,
  and the owner commits it.
- A command that writes stops when a file that it changes has changes that are
  not committed. Commit them first, or ask the owner.

## Requirements

Examine each item, in this sequence. If an item fails, tell the owner, and stop.

1. The machine is a Mac. Command: `uname -s`. Pass: the output is `Darwin`.
2. mise is the standalone install at `~/.local/bin/mise`. Command:
   `readlink -f "$(command -v mise)"`. Pass: the output ends with
   `/.local/bin/mise`. For any other path, for example a Homebrew copy, the sync
   stops. The install command is `curl https://mise.run | sh`.

   On a used Mac, Homebrew can have mise too. Command:
   `brew list --formula mise`. When it exits 0, bootstrap does not remove that
   copy, because it removes nothing that it did not install. Ask the owner to
   run `curl https://mise.run | sh` when `~/.local/bin/mise` is missing. When
   `~/.local/bin/mise --version` works, ask the owner to run
   `brew uninstall mise` in a terminal, before the first sync command. Then
   do this item again.
3. `gh` has a login. Command: `mise x gh@latest -- gh auth status`. Pass:
   exit 0. If it fails, ask the owner to run
   `mise x gh@latest -- gh auth login`.
4. The owner has a clone of a private `macos-setup` repository. Ask for its path
   (for example `~/Projects/github.com/<owner>/macos-setup`). The clone must be
   a git repository. Command:
   `mise x gh@latest -- gh repo view <owner>/<repo> --json visibility --jq
   .visibility`,
   in the clone. Pass: the output is `PRIVATE`. `macos.toml` holds personal
   values, so a public repository fails this item. To make it private, ask the
   owner, then run
   `mise x gh@latest -- gh repo edit <owner>/<repo> --visibility private
   --accept-visibility-change-consequences`.
5. Homebrew is installed at `/opt/homebrew/bin/brew`. Command:
   `test -x /opt/homebrew/bin/brew`. Pass: exit 0. Homebrew installs the
   formulas, casks and App Store apps of the tools, so the check script of the
   tool `homebrew` stops each sync with code 2 when `brew` is missing. Ask the
   owner to run the official installer in a terminal:
   `/bin/bash -c "$(curl -fsSL
   https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"`.
6. The machine can reach `https://github.com/virajp/bootstrap.git`. Clone it
   into a temporary folder, and keep the folder until the end. The steps below
   read the packs and the tools from this clone. Pass: `git clone` exits 0.

   ```bash
   tmp=$(mktemp -d)
   git clone --quiet --filter=blob:none https://github.com/virajp/bootstrap.git "$tmp"
   ```

A new Mac with no mise and no clone cannot pass these items. Tell the owner to
run the script `macos/setup` of bootstrap in a terminal, then stop. See
[mac.md](../design/mac.md#the-entry-tasks) for its steps:

```text
curl -fsSL https://raw.githubusercontent.com/virajp/bootstrap/main/macos/setup | CONFIG_REPO=<owner>/<repo> sh
```

## Which path

Examine the Mac. Do the first path that agrees:

| The Mac                                                                                 | Path                                                                                                  |
| --------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------- |
| `~/.config/mise` is a link into a `dotfiles/` folder, and the clone has no `macos.toml` | The old model. Do [`migrate-dotfiles.md`](migrate-dotfiles.md) first. Come back if it says so.        |
| The clone has `macos.toml` at its root (the old place)                                  | Move it to `~/.config/bootstrap/macos.toml` (make the folder when it is missing), then do the update. |
| `~/.config/bootstrap/macos.toml` does not exist                                         | [First adoption](#first-adoption).                                                                    |
| `~/.config/bootstrap/macos.toml` exists                                                 | [Update](#update-to-a-newer-bootstrap_commit).                                                        |

Commands: `readlink ~/.config/mise`, `test -f <path of the clone>/macos.toml`
and `test -f ~/.config/bootstrap/macos.toml`.

## First adoption

Do each command of these steps in the clone.

### Step 1: Select the packs and the tools

Read `"$tmp"/macos/packs.toml` and `"$tmp"/docs/setup/tools.md`.

`bootstrap mac migrate` writes a table for each member of the pack `base`. Show
its members to the owner. A required member cannot go away. Ask whether the
owner wants each member that is not required, for example
`visual-studio-code`.

For each other pack, in the order of the file, show its description and the
description of each member. Each member is a default: `mac add pack` adds
each one. Ask these two questions, one at a time:

1. Do you want this pack?
2. Which members of this pack do you not want? Step 5 gives each of them as
   `--exclude <member>`.

Then ask whether the owner wants a tool of `tools.md` that is not in a pack of
the list. The sync adds the `depends` of each tool. Show the tools that this
adds.

Pass: the owner agrees with the full list of the packs and the tools.

### Step 2: Ask the questions

Get the questions of `base`, then of the tools of step 1. In the second
command, name each tool of step 1 and each member of each pack of step 1 that
the owner did not leave out:

```text
bootstrap mac questions --json
bootstrap mac questions <tool…> --json
```

Each command prints one JSON envelope, and `data` is the list of the rows.
Each row has `tool`, `key`, `question`, `proposal`, `source`, `candidates`,
`answer`, `group`, `note` and `optional`. An `answer` of `""` means no
answer, and the row is answered. For each row with no answer, do these items:

1. If `candidates` has 2 or more items, show the `label` of each candidate,
   in their order, and ask the owner to select one or to type another value.
   Give the `value` of the selected candidate, in full. Else, if `source` is
   `detect`, show `proposal` as the proposal. If `source` is `example`, show
   it only as the form of the answer. Do not use it as an answer.
2. Ask the `question`. Show the `note`, when it is not empty, under the
   question.
3. The owner can leave a row with `optional` = `true` empty. Give it as
   `--answer <tool>.<key>=`.
4. The rows with the same `tool` and a `group` that is not empty need at
   least one answer that is not empty. Give each empty answer of the group as
   `--answer <tool>.<key>=`.

Pass: each other row has an answer that is not empty.

The rows of `git` are one set for each forge (`github`, `gitlab`). Ask them in
this order:

1. Which forges the owner uses: GitHub, GitLab, or both. A forge is selected
   when its email is set, and at least one forge is necessary. For GitLab,
   `glab` must have a login before the questions, because the detect of
   `gitlab_email` reads the commit email of the account with `glab api user`.
   Command: `mise x glab@latest -- glab auth status`. Pass: exit 0. If it
   fails, ask the owner to run `mise x glab@latest -- glab auth login`. The
   detect of `github_email` reads the account with `gh api user` (the `gh`
   login of the preflight). Show each detected email to the owner, and use it
   only after a yes.
2. For each selected forge: `<forge>_email`, then `<forge>_auth_key`, the
   public key that logs in to the forge, then `<forge>_signing_key`, the
   public key that signs the commits. The two keys are often the same key. A
   key is the full public key line, for example of `ssh-add -L`. Do not ask
   for a private key: no tool writes one. An empty signing key turns off the
   signing of that forge. The detect of each key question lists the keys of
   the SSH agents and of `~/.ssh/*.pub` as candidates, the keys that the
   forge knows first: show their labels, not the key lines.
3. For a forge that the owner does not use, give its three rows empty, for
   example `--answer git.gitlab_email= --answer git.gitlab_auth_key=
   --answer git.gitlab_signing_key=`. With `--yes`, each optional question
   needs a key, also an empty one, else the command stops with code 2.
4. Two values of each selected forge are not questions, and have a default:
   `<forge>_match`, the rule that selects the identity of the forge (`remote`:
   the URL of a remote; `folder`: a folder below
   `<projects_dir>/<forge>.com/`; `both`, the default), and `<forge>_agent`,
   the tool that gives the SSH agent of the forge (`""`, the default, is the
   `ssh-agent` pick of step 6). Ask whether the owner wants another value.
   Write it in `[tools.git]` of `macos.toml` in step 6.

When the keys are known, offer to add each key to its forge. Run the command
only after the owner approves it:

```text
mise x gh@latest -- gh ssh-key add <file> --title <title> --type authentication
mise x gh@latest -- gh ssh-key add <file> --title <title> --type signing
mise x glab@latest -- glab ssh-key add <file> --title <title> --usage-type auth
mise x glab@latest -- glab ssh-key add <file> --title <title> --usage-type signing
```

`<file>` holds the public key line. For one key that logs in and signs on
GitLab, use `--usage-type auth_and_signing`. If `gh` refuses for a missing
scope, ask the owner to run
`mise x gh@latest -- gh auth refresh -s admin:public_key,admin:ssh_signing_key`.

### Step 3: Do a dry run of `bootstrap mac migrate`

Give one `--answer` for each answer of step 2 of a tool of `base`:

```text
bootstrap mac migrate --config-repo <clone> --answer <tool>.<key>=<value> … --dry-run
```

`<clone>` is the path of the clone of requirement 4. The change list shows each
file that the run moves into the clone, and each link. A conflict stops the
command with code 2 and names the file: a file of `$HOME` that differs from the
file in the clone, or a link to a different place. Show it to the owner, and
let the owner fix it. Do not delete or move the file yourself.

A tool in `depends` can add a question that step 2 did not show. Then the
command names it: `the question <tool>.<key> has no answer`. For a group, the
command names the group: `the group <tool>.<group> has no answer`, with the
hint `give at least one with --answer <tool>.<key>=<value>: <key>, <key>`. Ask
that question, or the questions of that group, as in step 2, add each
`--answer`, and run the command again.

Read the change list with the owner. If it replaces a file that the owner wants
to keep, stop, and ask the owner where to put that content (see "Rules").

Pass: exit 0, and the last line has `Dry run:`. A dry run never stops with
exit 4.

### Step 4: Do the real run of `bootstrap mac migrate`

Ask the owner whether to write the changes. Then the same command runs with
`--yes` in place of `--dry-run`:

```text
bootstrap mac migrate --config-repo <clone> --answer <tool>.<key>=<value> … --yes
```

On a Mac where no sync finished, the command does the first setup: it runs
the `before` script of `homebrew`, which installs the Brewfile with
`brew bundle install`, and `mise bootstrap`, which needs `sudo`. Thus give the
owner the full command, and
ask the owner to run it in a terminal (see [Rules](#rules)). On a Mac with a
manifest, the command writes only `macos.toml`, and you can run it.

After a first setup, exit 4 is usual: the first setup installed the Brewfile,
the shells and mise, and the login shell changed. Ask the owner to open a new
terminal. Other exit codes are in [Exit codes](#exit-codes). Your shell does
not get the new `PATH`, so run this in your shell:

```bash
export PATH="$HOME/.local/share/mise/shims:$HOME/.local/bin:$PATH"
```

Then sync the Mac:

```text
bootstrap mac sync
```

The first setup wrote the task `updateall:configs` into the mise config, so
`mise run updateall:configs` also works. bootstrap never commits: ask the owner
to examine the clone with `git status` and to commit the files. Then ask the
owner to run `mise run updateall` in a terminal, which installs the tools of
the sync.

Pass: `bootstrap mac sync` exits 0, and `bootstrap_commit` of `macos.toml` is
not empty. A failed run does not set it.

#### The package scan

The real run of `bootstrap mac migrate` scans the installed Homebrew packages
and App Store apps. It does so when it writes a new `macos.toml`, or moves the
file from a format below 3. It runs the `inventory` scripts of `homebrew` and
`mas`. Each installed entry of a tool that is not selected offers that tool.
Each other installed entry, also each leaf formula that no formula needs now,
goes into the own `[install]` of `macos.toml`. Thus the first cleanup of
`upgrade:brew` uninstalls nothing that the Mac has now. With `--yes`, the
command selects each offered tool. On a terminal, it asks one question for each
offered tool, and a declined tool gives its entries to the own `[install]`.
Before the real run, tell the owner about this scan. After it, show the owner
the own `[install]` entries: to uninstall a package, the owner removes its
entry, and the next `upgrade:brew` uninstalls it.

### Step 5: Add the packs and the tools

Do each command with `--dry-run` first, read the change list with the owner,
then run it again with `--yes` in place of `--dry-run`. Give the answers of
step 2 of the tools that the command adds:

```text
bootstrap mac add pack <pack> --exclude <member> … --answer <tool>.<key>=<value> … --dry-run
bootstrap mac add tool <tool…> --answer <tool>.<key>=<value> … --dry-run
bootstrap mac remove tool <tool…> --dry-run
```

Run `mac add pack` one time for each pack of step 1: `--exclude` needs exactly
one pack name. Run `mac add tool` for the other tools of step 1, and
`mac remove tool` for each member of `base` that the owner does not want.

Pass: each command exits 0.

### Step 6: Write the other tables

Add these tables to `macos.toml` when the owner needs them.
`bootstrap mac config set` writes a key of `[tools.<name>]` and an
`[install."<key>"]` entry. Write each other table by hand:

| Table                            | Write                                                                                                    |
| -------------------------------- | -------------------------------------------------------------------------------------------------------- |
| `[tools.mise.defaults.features]` | The feature picks `chromium` and `ssh-agent`, when two or more selected tools give a feature. See below. |
| `[tools.git]`                    | `<forge>_match` and `<forge>_agent`, when the owner wants another value than the default (see step 2).   |
| `[overrides.install."<key>"]`    | `appdir = "/Applications"` for each cask that the owner adopts. See below.                               |
| `[install."<key>"]`              | An own package of the owner, with its `via`, if any. `bootstrap mac migrate` writes the installed ones.  |
| `[overrides.mise.<path>]`        | Another different default of a tool, if the owner asks for it. It cannot add a key.                      |
| `[mise.*]`                       | The own mise config of the owner, if any. It goes to `conf.d/zz-macos/mise.toml`.                        |

**The feature picks.** A Chromium browser gives the feature `chromium`, and
`1password` and `bitwarden` give `ssh-agent`. With two or more selected tools
that give a feature and no pick, the sync stops with code 2 and names the
candidates. Ask the owner which tool to pick: `chromium` gives
`CHROME_EXECUTABLE`, and `ssh-agent` gives the agent of `Host *` of
`~/.ssh/config` and of each forge with no `<forge>_agent`. Write the pick:

```toml
[tools.mise.defaults.features]
chromium = "google-chrome"
ssh-agent = "1password"
```

**The SSH agent.** For each selected tool that gives `ssh-agent` and that a
forge or the pick uses, ask the owner to turn on its agent in the app:
1Password, Settings > Developer > Use the SSH agent; Bitwarden, Settings > App
settings > Enable SSH agent. With the agent off, the sync of the pick gives an
error and exits 1.

**The apps in `/Applications`.** Homebrew installs each cask into
`~/Applications`, and the Mac App Store installs into `/Applications`. A used
Mac can already have an app of a selected tool in `/Applications`. Find them
with these commands, and with `brew info --cask <cask>`, which names the app of
a cask:

```text
ls /Applications
brew list --cask
mas list
```

For each app of a selected `cask` or `mas` entry that is in `/Applications`,
ask the owner one question: adopt or migrate.

- Adopt: the app stays in `/Applications`. For a cask, write its `appdir`:

  ```toml
  [overrides.install."google-chrome"]
  appdir = "/Applications"
  ```

  An app of the Mac App Store can only be adopted. It keeps its `mas`
  entry. For Bitwarden from the Mac App Store, write `build = "app-store"`
  in `[tools.bitwarden]`.
- Migrate: the next `upgrade:brew` installs the app into `~/Applications`
  from the Brewfile.
  When `brew list --cask` shows the cask, give the owner
  `brew uninstall --cask <cask>` to run in a terminal before
  `mise run updateall`. The data of the app in `~/Library` stays. When the
  owner installed the app by hand, the owner removes the old copy in Finder
  (drag it from `/Applications` to the Trash) after `mise run updateall`.

Do not write a value for `bootstrap_commit`, or a key that
[`docs/design/mac.md`](../design/mac.md) does not give. Show the file to the
owner, then run `mise run updateall:configs`. Then ask the owner to run
`mise run updateall` in a terminal, which installs the packages with
`upgrade:brew` and writes `/etc/shells`.

Pass: `mise x yq@latest -- yq -p toml '.' macos.toml` exits 0, and the sync
exits 0.

### Step 7: Commit `macos.toml`

Show `git status --short` of the clone to the owner. Commit `macos.toml` in the
clone as `ops: sync bootstrap`. Ask the owner before you push.

Pass: `git status --short -- macos.toml` shows nothing.

## Update to a newer `bootstrap_commit`

Do each command of these items in the clone.

1. Do the requirements. Then read `bootstrap_commit` of `macos.toml`. If it is
   empty, no sync completed: do step 1 to step 7 of the first adoption.
2. Find what changed. Command:

   ```text
   git -C "$tmp" log --oneline <commit>..main -- macos cli docs/setup
   ```

   Pass: the command exits 0. If it prints nothing, tell the owner that the
   tools are up to date. Then ask whether to do a sync, and go to item 5.
3. For each new tool, and each new member of a pack, ask whether the owner
   wants it. `macos.toml` keeps no record of a pack, so a new member of a pack
   comes only with `mac add tool` or `mac add pack`. Put each new tool that the
   owner wants on the list of tools.
4. Get the questions, as in step 2 of the first adoption. Name the new tools of
   item 3 in the second command. Ask each question with no answer. If the
   command stops with `run bootstrap mac migrate`, `macos.toml` has an old form
   or a tool step did not run. Then go to item 5: the dry run names each
   question with no answer.
5. Do a dry run: `bootstrap mac migrate --answer … --dry-run`. It runs the
   migration steps: the format steps of `macos/migrations/` (for example a
   file without `format = 4`), then the step of each selected tool with an
   older version. Read the change list with the owner. Pass: exit 0.

   When the real run moves the file from a format below 3, it then scans the
   installed Homebrew packages and App Store apps (see
   [The package scan](#the-package-scan)). A dry run runs no scan.

   When a step needs a decision of the owner, the command exits 6 and prints a
   prompt. Paste the prompt into an AI app, or do its steps: it names each
   question, the file and the key, and the command to run again. Then run the
   dry run again. See [`docs/design/cli.md`](../design/cli.md) ("The migration
   scripts").
6. Ask the owner whether to write the changes. Then do the real run: the same
   command with `--yes` in place of `--dry-run`. Pass: exit 0. `mac migrate`
   does not sync, so then run `bootstrap mac sync`. Pass: exit 0. Then add the
   new tools of item 3 with
   `bootstrap mac add tool <tool…> --answer … --dry-run`, and the same command
   with `--yes`. Ask about the SSH agent and the apps in `/Applications` as in
   step 6 of the first adoption. Then ask the owner to run
   `mise run updateall` in a terminal, which installs the packages and needs
   `sudo`.
7. Each sync with a new commit changes `macos.toml`. On a Mac that
   [`migrate-dotfiles.md`](migrate-dotfiles.md) moved, the links stay, so each
   sync also writes through them into `dotfiles/` of the clone. The sync also
   writes the targets of the `root = "config-repo"` entries at the root of the
   clone: the output of the sync shows their paths in the clone. Show `git
   status --short` of the clone to the owner. Commit `macos.toml`, `dotfiles` if
   the clone has that folder, and each of these targets, in the clone as `ops:
   sync bootstrap`. Ask the owner before you push. Pass: `git status --short --
   macos.toml dotfiles <target…>` shows nothing.

## Exit codes

| Code | Cause                                                                                                               | Action                                                                                                                                                                                                                    |
| ---- | ------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 0    | Done, or nothing to change.                                                                                         | Continue.                                                                                                                                                                                                                 |
| 1    | Another failure, for example a file error, or an SSH agent that is off (the error of a `default-ssh-agent` script). | Read the lines on stderr. For an agent that is off, ask the owner to turn it on in the app (step 6).                                                                                                                      |
| 2    | A usage error, or a config that breaks a rule.                                                                      | Read the message. Correct `macos.toml`, or tell the `bootstrap` owner about a bad tool. For `run bootstrap mac migrate`, do the update. For an unknown key of a `tools.toml`, run `mise upgrade github:virajp/bootstrap`. |
| 3    | A tool or a pack that `macos/` does not have.                                                                       | Correct the `[tools.*]` tables, or the names of the command.                                                                                                                                                              |
| 4    | A new terminal is necessary: after the first setup, or when a script asks for it.                                   | Open a new terminal, then run the next command that the message names.                                                                                                                                                    |
| 5    | The clone or the fetch failed.                                                                                      | Examine the network and the access.                                                                                                                                                                                       |
| 6    | A migration step of `bootstrap mac migrate` needs a decision of the owner.                                          | Paste the prompt that the command printed into an AI app, or do its steps. Then run the command again.                                                                                                                    |

A failure of one file does not stop the other files. After a failure, the
manifest and `bootstrap_commit` stay as they are. A first setup with a failure
runs no `mise bootstrap`.
