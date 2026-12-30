# The Mac tools

This file is the reference of the Mac tools of `bootstrap`. An AI agent reads
it to select the tools of a Mac (see [`index.md`](index.md)).

## How a tool works

Each tool is a folder `macos/tools/<tool>/` with a `tools.toml`. Its `[files]`
table gives each target below `$HOME` and its source in `files/`. An entry with
`root = "config-repo"` gives a target below the config repo, the key
`config_repo` of `macos.toml`, instead. Its `[tasks]` table gives each task
below `~/.config/mise/tasks/` and its source in `tasks/`. A tool can also have
scripts in `scripts/`. The sync runs a script, and never copies it. The schema
of `tools.toml` is in [`docs/design/tools.md`](../design/tools.md). The rules of
the Mac sync are in [`docs/design/mac.md`](../design/mac.md).

`bootstrap mac sync` renders the selected tools into `$HOME`, and the
`root = "config-repo"` targets into the config repo. It installs nothing. The
task `mise run updateall:configs` of the tool `mise` runs that command, and
`updateall` then runs `mise bootstrap` and `upgrade:brew`. Only the first setup
of a Mac, which `bootstrap mac migrate` does, runs the `before` script of
`homebrew` and `mise bootstrap` itself.

`macos.toml`, at the fixed place `~/.config/bootstrap/macos.toml`, selects
the tools:

- `format = 4`: the form of the file.
- `config_repo`: the config repo, for example the private `macos-setup` clone.
- `bootstrap_commit`: the commit of the last clean run that changed a file.
  The sync writes it.
- `[tools.<name>]`: a table. It adds the tool. A table for a required tool of
  the pack `base` only gives values.
- `[mise.*]`: the own mise config of the owner. It goes to
  `~/.config/mise/conf.d/zz-macos/mise.toml`.

`macos.toml` keeps no record of a pack. The sync also adds the required members
of the pack `base` and each tool in `depends`, transitively.
`bootstrap mac add tool <tool…>`, `bootstrap mac add pack <pack…>`,
`bootstrap mac remove tool <tool…>`, `bootstrap mac replace tool <old> <new>`
and `bootstrap mac detect --add` change the `[tools.<name>]` tables.
`bootstrap mac detect --add` also adds an installed package that no tool has to
the own `[install]` table of `macos.toml`. `bootstrap mac config set` and
`bootstrap mac config unset` change `config_repo`, one key of a tool or one own
package: see [`docs/design/cli.md`](../design/cli.md#mac-config).

A key of `[tools.<name>]` sets a value of that tool. It answers a question of
the tool, or it replaces a key of `[defaults]` of its `tools.toml`. A key of
`[choices]` permits only the values of its list: another value stops the sync
with code 2.

A browser tool installs the stable channel of its browser. To use another
channel, set `channel` in its table, for example:

```toml
[tools.firefox]
channel = "developer-edition"
```

The sync then renders the cask `firefox@developer-edition`. The
section of each browser below gives its channels. `bootstrap mac detect --add`
finds an installed channel cask, and writes its `channel`. When the stable
cask is installed too, the stable channel wins. When two other channels are
installed, the first one in the order of `[choices]` wins.

A tool can give a feature of the tool `mise`: `chromium` (a Chromium browser)
or `ssh-agent` (an SSH agent). It adds a table
`[contributes.mise.features.<feature>.<tool>]`. The tool `mise` owns the pick
of each feature, `[tools.mise.defaults.features]` of `macos.toml`:

```toml
[tools.mise.defaults.features]
chromium = "brave-browser"
ssh-agent = "1password"
```

With no selected tool that gives a feature, the pick is `""`. With one, the
sync picks it. With two or more and no pick, the sync stops with code 2 and
names the candidates. A pick that is not a candidate also stops the sync with
code 2. When the pick is a tool with a script `default-<feature>`, the sync
runs that script at each sync (see [`1password`](#1password) and
[`bitwarden`](#bitwarden)).

Each Chromium browser tool gives `chromium`: its `executable` is the
executable of its app, for its channel. The folder is the `appdir` of the cask
entry, with the `[overrides.install."<key>"]` of `macos.toml`, else
`${HOME}/Applications`. Firefox and Zen do not give it. The shell files of the
tool `mise` export `CHROME_EXECUTABLE` as the `executable` of the `chromium`
pick. With no pick, they do not set the variable.

`1password` and `bitwarden` give `ssh-agent`: its `socket` is the agent socket,
and its `sign_program` is the program that signs a git commit with that agent.
`ssh-keygen -Y sign` gets the agent only from `SSH_AUTH_SOCK`, so each agent
gives its own `sign_program`. The tools `git` and `ssh` read the pick (see
[`git`](#git) and [`ssh`](#ssh)).

The `[install."<key>"]` table of a `tools.toml` lists the packages of the
tool. The key is the native name, and `via` says which program installs it:

```toml
[install."bat"]
via = "formula" # a Homebrew formula

[install."visual-studio-code"]
via = "cask" # a Homebrew cask; appdir = "/Applications" changes its folder

[install."1352778147"]
name = "Bitwarden"
via = "mas" # a Mac App Store app: the key is its id, name is its name

[install.usage]
version = "latest"
via = "mise" # a dev tool that mise installs
```

Homebrew installs each `formula`, `cask` and `mas` entry from one Brewfile,
`~/.config/brewfile`, which the tool `homebrew` renders. `upgrade:brew`
installs and upgrades them, and uninstalls each formula, cask and tap that the
Brewfile does not list (see [`homebrew`](#homebrew)). mise installs each
`mise` entry. A formula or cask key with two slashes names its tap, for
example `virajp/tap/claude-status`. An entry with `trusted = true` gets
`trusted: true` in the Brewfile. The own `[install]` table of `macos.toml` adds
the packages of the owner in the same form, and an own entry wins over an
entry of a tool with the same key and the same `via`.
`[overrides.install."<key>"]` of `macos.toml` changes a property of an entry of
a selected tool, for example `appdir`. It cannot change `via`.

`homebrew` declares the installers `formula` and `cask` in
`[installers.<via>]`, and `mas` declares `mas`. `via = "mise"` needs no
declaration. `bootstrap mac detect` finds the installed packages with the
`inventory` scripts of `homebrew` (the `formula` and `cask` entries) and `mas`
(the `mas` entries). The installers give the kind of each Mac tool: a `formula`
entry is a `Homebrew formula` (rank 1), a `mise` entry is a `mise tool`
(rank 1), a `cask` entry is a `Homebrew cask` (rank 2), and a `mas` entry is an
`App Store app` (rank 2). A rank of 2 wins. Each tool with a `mas` entry
depends on `mas`. A tool holds one
app or one package. The exceptions are `fonts` (the Nerd Fonts casks), `zsh`
(zsh and zinit) and `mise` (`usage`, `github:virajp/bootstrap` and
`ca-certificates`). The shells load the drop-in files of `~/.config/bash/`,
`~/.config/zsh/` and `~/.config/fish/conf.d/` in the order of their names. A
tool adds its own drop-in, for example `01a-homebrew.zsh` of `homebrew` and
`01b-mise.zsh` of `mise`.

A tool with no structural change since its creation has no `version` key: it
is version 1. A tool with structural changes, for example a renamed value key
or a removed file, has a top-level `version = N` and one script
`migrations/<N>.py`, which brings any older form of the tool to version `N`.
`bootstrap mac migrate` runs the format steps of `macos/migrations/` first,
then the step of each selected tool whose recorded version is lower. The
manifest of the Mac records the version of each tool. A new tool gets its
version with no step. A step that needs a decision of the owner exits 6, and
the command prints a prompt for an AI app. See
[`docs/design/cli.md`](../design/cli.md) ("The migration scripts").

Each task of a Mac tool is a Python uv script with a `.py` name, and mise
removes `.py` from the task name. Each task has
`# MISE tools={uv="latest", python="3"}` and `requires-python = ">=3.11"`,
and the Mac config of the tool
`mise` sets `task.run_auto_install = false`, so `mise` depends on `python` and
`uv`. A task that uses a function of the library `helpers.py` of the tool
`mise` (the print functions of the Mac tasks, `took`, `task_exists` and
`run_task_if_exists`) imports it with this preamble:

```python
sys.dont_write_bytecode = True
sys.path.insert(0, os.path.expanduser("~/.config/mise/tasks/_scripts"))
import helpers  # noqa: E402
```

`func:claude`, `func:code` and `keychain:delete` use no function of the
library, so they do not import it. `updateall:configs` imports no library, so
it runs before the first sync writes `helpers.py`. It runs under `mise run` and
directly, with uv on PATH.

Each section below gives these items for one tool:

- **Packs:** the packs that hold the tool, or none. `(required)` marks a
  member of `base` that each Mac must have.
- **Stage:** `migrate` for a tool with `stage = "init"`, a tool of the init
  stage: the first setup of `bootstrap mac migrate` writes and installs it. A
  tool without this item has no stage of its own. See
  [`docs/design/mac.md`](../design/mac.md).
- **Depends:** the tools that the sync adds with this tool.
- **Files:** each target, and its mode. `copy` is copied on each run.
  `template` is rendered on each run. `seed` is written only when it is
  missing. `merge` adds the items of a merge spec (`files/<name>.merge.toml`)
  to the live file, and the other items of the live file stay. The keys
  `format`, `perm`, `dir_perm`, `when` and `root` of the `[files]` table
  follow. `<config_repo>/` starts the target of a `root = "config-repo"` entry:
  a real file in the config repo, the key `config_repo` of `macos.toml`.
- **Tasks:** each task file below `~/.config/mise/tasks/`. `library` marks a
  library, on any path, which is not a task.
- **Scripts:** the scripts in `scripts/` of the tool. The sync runs them, and
  does not copy them. The exceptions are `inventory`, which
  `bootstrap mac detect` runs, and `before`, which only the first setup of
  `bootstrap mac migrate` runs.
- **Contributes to `<tool>`:** the keys that the tool adds to the values of
  the tool `<tool>` (`[contributes.<tool>]`), for example `extensions` of
  `visual-studio-code`, or its line of `skill.lines`, a line of the skill of
  `<tool>`. The section has one item for each tool.
- **Defaults:** the keys of `[defaults]`. A key of `[tools.<name>]` in
  `macos.toml` replaces it.
- **Choices:** the keys of `[choices]`, each with its permitted values. `""`
  is the default.
- **Install:** the `[install."<key>"]` entries of `tools.toml`: each key,
  with its `via` and its other properties.
- **Mise sections:** the `[mise.*]` tables of `tools.toml`. They become
  `~/.config/mise/conf.d/<tool>/mise.toml`, which the sync generates.
- **Installers:** the `[installers.<via>]` tables of `tools.toml`: the
  `kind` of the Mac tools with an entry of that `via`, its `rank`, and its
  `note`, the line of the TUI for a removed tool of the kind. The TUI shows
  the kind of each Mac tool, else `config only`. See
  [`docs/design/tools.md`](../design/tools.md).
- **Version:** the top-level `version` of `tools.toml`, for a tool with a
  structural history. `migrations/<N>.py` of the tool brings an older form
  to version `N` (see [How a tool works](#how-a-tool-works)).
- **Runtime:** the `runtime` paths of `tools.toml`: the files and folders
  below `$HOME` that the program of the tool writes. They must not go into
  git, so the config repo does not link a folder that holds one: it links the
  synced items of that folder one by one. See
  [`docs/design/mac.md`](../design/mac.md#the-config-repo).
- **Skill `<skill>`:** the Claude Code skill that the tool owns, in short: its
  rules, and where the sync writes it. Each `[files]` entry of the skill has
  `when = "claude.skills"`. See
  [`docs/design/tools.md`](../design/tools.md#skills).
- **Question `<key>`:** a value that the owner of the Mac gives, with a link to
  the `tools.toml` that holds its `[questions.<key>]` table. The text of the
  question is only in that table. `bootstrap mac questions` shows it. The
  section has one item for each question.

## The packs

`macos/packs.toml` holds the 11 packs. Each member of a pack is a default:
`bootstrap mac add pack <pack>` writes a table for each one, and the values that
the pack gives.
`bootstrap mac migrate` adds the pack `base` to a new `macos.toml`. A tool can
be
in more than one pack, or in no pack. Only a member of `base` can be required.

| Pack             | Required members                                                                                                                                                                                                                                                                                                                                                                                                                                    | Other members                                                                                                                                       |
| ---------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------- |
| `base`           | `mise`, `homebrew`, `bash`, `zsh`, `fish`, `git`, `git-tools`, `ssh`, `cli`, `fnox`, `node`, `touchid-sudo`, `starship`, `network`, `macos-defaults`, `gh`, `ruby`, `fonts`, `mas`, `age`, `bat`, `coreutils`, `curl`, `doggo`, `eza`, `fzf`, `gping`, `httping`, `ipcalc`, `jq`, `lazygit`, `prettyping`, `ripgrep`, `zoxide`, `diff-so-fancy`, `glab`, `btop`, `pstree`, `tree`, `watch`, `wget`, `yq`, `vorssaint`, `pre-commit`, `python`, `uv` | `visual-studio-code`                                                                                                                                |
| `claude-apps`    | —                                                                                                                                                                                                                                                                                                                                                                                                                                                   | `claude-desktop`, `claude-cli`, `claude-status`, `codeburn`                                                                                         |
| `essentials`     | —                                                                                                                                                                                                                                                                                                                                                                                                                                                   | `alfred`, `easyfind`, `the-unarchiver`, `brave-browser`, `github-desktop`, `google-chrome`, `tailscale`, `taskexplorer`, `battery-health`, `setapp` |
| `1password-apps` | —                                                                                                                                                                                                                                                                                                                                                                                                                                                   | `1password`, `1password-cli`, `1password-safari`                                                                                                    |
| `dev`            | —                                                                                                                                                                                                                                                                                                                                                                                                                                                   | `lcov`, `orbstack`, `superfile`, `sublime-text`                                                                                                     |
| `terminal`       | —                                                                                                                                                                                                                                                                                                                                                                                                                                                   | `ghostty`, `warp`                                                                                                                                   |
| `mobile-dev`     | —                                                                                                                                                                                                                                                                                                                                                                                                                                                   | `xcode`, `developer`, `testflight`, `transporter`, `android-studio`                                                                                 |
| `iwork`          | —                                                                                                                                                                                                                                                                                                                                                                                                                                                   | `keynote`, `numbers`, `pages`                                                                                                                       |
| `ms-office`      | —                                                                                                                                                                                                                                                                                                                                                                                                                                                   | `microsoft-excel`, `microsoft-powerpoint`, `microsoft-word`                                                                                         |
| `disk`           | —                                                                                                                                                                                                                                                                                                                                                                                                                                                   | `daisydisk`, `disk-doctor`, `disk-map`, `duplicate-detective`                                                                                       |
| `media`          | —                                                                                                                                                                                                                                                                                                                                                                                                                                                   | `vlc`, `handbrake`                                                                                                                                  |

## The tools

### `1password`

1Password (the app) as SSH agent and git commit signer. The SSH agent offers
the keys of the vault `ssh_vault`. The cask goes to `/Applications` (`appdir`
of its package), not to `~/Applications` like the other casks. The tool gives
the feature `ssh-agent` of the tool `mise`: the socket
`~/Library/Group Containers/2BUA8C4S2C.com.1password/t/agent.sock` and the
`sign_program` `/Applications/1Password.app/Contents/MacOS/op-ssh-sign`. When
`1password` is the `ssh-agent` pick, the script `default-ssh-agent` examines
at each sync that the socket exists. If it does not, it gives an error: the
agent is off, and the owner turns it on in 1Password, Settings > Developer >
Use the SSH agent. The script changes nothing. Only the detect of the question
`ssh_vault` runs `op`, the command of the tool `1password-cli`. It gives each
vault as a candidate, and the owner selects one.

- **Packs:** `1password-apps`
- **Depends:** `ssh`, `git`
- **Files:**
  - `~/.config/1Password/ssh/agent.toml` — template
- **Scripts:** `default-ssh-agent`
- **Contributes to `mise`:** `features.ssh-agent.1password` (`socket`,
  `sign_program`)
- **Contributes to `git`:** the line `1password` of `skill.lines` (the skill
  `git-identity`)
- **Install:** `1password` (cask, `appdir = "/Applications"`)
- **Question `ssh_vault`:**
  [`macos/tools/1password/tools.toml`](../../macos/tools/1password/tools.toml)

### `1password-cli`

The 1Password CLI (op).

- **Packs:** `1password-apps`
- **Depends:** `1password`
- **Files:** none
- **Contributes to `fnox`:** the line `1password-cli` of `skill.lines` (the
  skill `secrets`)
- **Install:** `1password` (mise, `version = "latest"`)

### `1password-safari`

1Password for Safari, from the Mac App Store.

- **Packs:** `1password-apps`
- **Depends:** `mas`, `1password`
- **Files:** none
- **Install:** `1569813296` (mas, `name = "1Password for Safari"`)

### `age`

age, the encryption tool.

- **Packs:** `base` (required)
- **Files:** none
- **Contributes to `fnox`:** the line `age` of `skill.lines` (the skill
  `secrets`)
- **Install:** `age` (formula)

### `alfred`

Application launcher and productivity software.

- **Packs:** `essentials`
- **Files:** none
- **Install:** `alfred` (cask)

### `android-studio`

Tools for building Android applications.

- **Packs:** `mobile-dev`
- **Files:** none
- **Install:** `android-studio` (cask)

### `bash`

bash from Homebrew, its rc files and its drop-in folder ~/.config/bash/.
`~/.bash_profile` loads `~/.bashrc`, and `~/.bashrc` loads each
`~/.config/bash/*.bash` file in name order, so the drop-ins of other tools
(`01a-homebrew.bash`, `01b-mise.bash`) run after `00-bootstrap.bash`.
`00-bootstrap.bash` sets the XDG folders, `GPG_TTY` (mise cannot set it,
because it needs the live terminal) and `FNOX_CONFIG_DIR`. It adds
`~/.local/bin` at the end of `PATH`, in the shell config and not in
`[env] _.path` of mise. The path `/opt/homebrew/bin/bash` goes to the
`/etc/shells` block of the tool `homebrew`.

- **Packs:** `base` (required)
- **Stage:** `migrate`
- **Depends:** `homebrew`, `mise`
- **Files:**
  - `~/.bash_profile` — copy
  - `~/.bashrc` — copy
  - `~/.config/bash/00-bootstrap.bash` — copy
- **Contributes to `homebrew`:** `shells`
- **Contributes to `visual-studio-code`:** `extensions`
- **Install:** `bash` (formula)

### `bat`

bat, an alternative to cat, and its alias.

- **Packs:** `base` (required)
- **Files:** none
- **Install:** `bat` (formula)
- **Mise sections:** `[mise.shell_alias]`

### `battery-health`

Battery Health 2, from the Mac App Store.

- **Packs:** `essentials`
- **Depends:** `mas`
- **Files:** none
- **Install:** `1120214373` (mas, `name = "Battery Health 2"`)

### `bitwarden`

Bitwarden, the password manager, and its SSH agent. The value `build` is the
build on the Mac: `cask` (the `.dmg` build, the cask `bitwarden`) or
`app-store` (the `mas` entry `1352778147`). The tool gives the feature
`ssh-agent` of the tool `mise`. The socket is `~/.bitwarden-ssh-agent.sock`
(`cask`) or
`~/Library/Containers/com.bitwarden.desktop/Data/.bitwarden-ssh-agent.sock`
(`app-store`). Bitwarden ships no signing program, so the tool ships
`~/.local/bin/bitwarden-ssh-sign`, the `sign_program`: it sets `SSH_AUTH_SOCK`
to the socket of the build and runs `ssh-keygen` with the same arguments.
When `bitwarden` is the `ssh-agent` pick, the script `default-ssh-agent`
examines at each sync that the socket of the build exists. If it does not, it
gives an error: the agent is off, and the owner turns it on in Bitwarden,
Settings > App settings > Enable SSH agent. The script reads the build with
`jq` of `PATH`, else with `mise x jq@latest -- jq`. When jq fails, it gives
the error `cannot read the build of bitwarden: jq failed`. It changes nothing
but the tool cache of mise.

- **Packs:** none
- **Depends:** `ssh`, `git`
- **Files:**
  - `~/.local/bin/bitwarden-ssh-sign` — template, `perm = "755"`
- **Scripts:** `default-ssh-agent`
- **Contributes to `mise`:** `features.ssh-agent.bitwarden` (`socket`,
  `sign_program`)
- **Contributes to `git`:** the line `bitwarden` of `skill.lines` (the skill
  `git-identity`)
- **Defaults:** `build = "cask"`
- **Choices:** `build`: `"cask"`, `"app-store"`
- **Install:** `bitwarden` (cask), or with `build = "app-store"` `1352778147`
  (mas, `name = "Bitwarden"`)

### `brave-browser`

Brave Browser. It gives the feature `chromium` of the tool `mise`: the
executable of the Brave app of its channel, in the `appdir` of its cask, else
in `~/Applications`. When it is the `chromium` pick, `CHROME_EXECUTABLE` starts
Brave.

- **Packs:** `essentials`
- **Files:** none
- **Contributes to `mise`:** `features.chromium.brave-browser`
  (`executable`)
- **Defaults:** `channel = ""`, the stable channel
- **Choices:** `channel`: `""`, `"beta"`, `"nightly"`
- **Install:** `brave-browser` (cask), or `brave-browser@<channel>` with
  `channel`

### `btop`

btop, the resource monitor for the terminal.

- **Packs:** `base` (required)
- **Files:** none
- **Install:** `btop` (formula)

### `cardhop`

Cardhop, from the Mac App Store.

- **Packs:** none
- **Depends:** `mas`
- **Files:** none
- **Install:** `1290358394` (mas, `name = "Cardhop"`)

### `claude`

The shared Claude files: settings.json, CLAUDE.md, the npm hook, the skills of
the Mac tools and the upgrade:ai task. `claude-cli` and `claude-desktop` depend
on it, so the sync adds it with either one.

- **Packs:** none
- **Depends:** `jq`. The npm hook reads its JSON input with jq.
- **Files:**
  - `~/.claude/CLAUDE.md` — merge
  - `~/.claude/hooks/npm-normalize.sh` — copy, `perm` `755`
  - `~/.claude/settings.json` — merge
- **Tasks:**
  - `~/.config/mise/tasks/upgrade/ai.py`
- **Defaults:** `settings`, `lists`, `skills`. `skills = true` (the default)
  ships the skills of the Mac tools: `secrets` of `fnox` and `git-workflow` of
  `git` in `~/.claude/skills/`, and `mac-setup` of `mise` and `git-identity` of
  `git` in the config repo. Each skill entry has `when = "claude.skills"`, so
  `skills = false` stops all of them.
- **Mise sections:** none
- **Runtime:** `~/.claude/history.jsonl`, `~/.claude/hooks`,
  `~/.claude/projects`, `~/.claude/sessions`, `~/.claude/skills`. Thus the
  config repo links the synced files of `~/.claude` one by one. Other
  programs also write items into `~/.claude/skills` and `~/.claude/hooks`, so
  the config repo links each synced item of these two folders one by one,
  and each other item stays a real item in `$HOME`.
- **Settings:** Claude Code rewrites `~/.claude/settings.json`, so the merge
  spec adds only `$schema`, the install keys of `env`
  (`CLAUDE_INSTALL_METHOD`, `DISABLE_AUTOUPDATER`: Homebrew installs Claude
  Code, so it does not update itself), with `claude-status` its status lines
  and hook, and the `PreToolUse` item of the npm hook (matcher `Bash`). It
  removes `deniedMcpServers` and `env.CONTEXT7_RUNNER`, which bootstrap set
  before. A key that the spec does not name stays as Claude Code or the owner
  wrote it, and a key that the user or Claude Code changes keeps its value.
  The own keys of the user are in `settings` of `[tools.claude]`. `lists` maps
  a dotted path, for example `"permissions.allow"`, to the items that the sync
  adds to that list, and an item that the user adds in Claude Code stays.
- **CLAUDE.md:** bootstrap owns the section between the `bootstrap:start` and
  `bootstrap:end` lines at the top of the file, and each sync writes it again.
  The own rules of the user go after the `bootstrap:end` line, and they stay.
- **npm hook:** before each Bash command of Claude Code, the hook changes the
  command when pnpm is on PATH: each `npm ci` becomes
  `pnpm install --frozen-lockfile` (also before `;`, `&`, `|`, `)`, `<` and
  `>`), `npx` becomes `pnpm exec` with its flags kept, and each other `npm`
  becomes `pnpm`. It finds a command at the start of the line, after `;`, `&`
  or `|`, and after `$(`. It changes nothing, and prints `{}`, when pnpm is not
  on PATH, or when the command holds a newline, a quote or a backslash. It
  returns only `updatedInput`, with the whole `tool_input` and only the
  command changed, and no permission decision: the changed command goes
  through the normal permission rules. The change comes before the permission
  check, so an npm-only deny or ask rule, for example `Bash(npm publish:*)`,
  does not match the changed pnpm command. Add a matching pnpm rule, for
  example `Bash(pnpm publish:*)`, in `lists` of `[tools.claude]`.
- **upgrade:ai:** a hidden task that `updateall` runs when it exists. It
  calls the `claude` command of `claude-cli`. It adds the marketplaces
  `anthropics/claude-plugins-official` and `virajp/claude-plugins` when they
  are missing, and updates each marketplace. It updates each plugin of the
  user scope, but not a plugin of the `builtin` marketplace
  (`<name>@builtin`): that plugin ships inside Claude Code, and
  `claude plugin update` cannot find it. Then it removes the unused plugins
  of the user scope (`claude plugin autoremove`).

### `claude-cli`

Claude Code: its output styles, the func:claude task and the cc* aliases.
`func:claude` takes an optional `name`, `-n/--new` and `-m/--model`. It starts
`claude` with a session named after the current folder, or `<folder>-<name>`
with the argument `<name>`, and resumes that session with `--resume` unless
`--new` is given. It adds `--remote-control`, `--dangerously-skip-permissions`
and `--allow-dangerously-skip-permissions`. `cc` uses the default model, and
`ccf`, `cch`, `cco` and `ccs` give `--model` with Fable, Haiku, Opus and Sonnet
(each with `[1m]`).

- **Packs:** `claude-apps`
- **Depends:** `claude`, `cli`
- **Files:**
  - `~/.claude/output-styles/ste100.md` — copy
  - `~/.claude/output-styles/terse.md` — copy
- **Tasks:**
  - `~/.config/mise/tasks/func/claude.py`
- **Install:** `claude-code@latest` (cask)
- **Mise sections:** `[mise.shell_alias]`
- **Version:** 2. `migrations/2.py` moves the values `settings` and `lists`
  of `[tools.claude-cli]` to `[tools.claude]` (a value in both tables is a
  question), and asks about the lines of an old `~/.claude/CLAUDE.md` that
  the bootstrap section repeats.

### `claude-desktop`

Claude Desktop.

- **Packs:** `claude-apps`
- **Depends:** `claude`
- **Files:** none
- **Install:** `claude` (cask)

### `claude-status`

The status line of Claude Code (from the virajp/tap tap). When this tool is
selected, the merge spec of `~/.claude/settings.json` of `claude` adds
`statusLine`, `subagentStatusLine` and the `PostToolUse` hook of
`claude-status`. Its formula key `virajp/tap/claude-status` has two slashes,
so the Brewfile gets the tap line of `virajp/tap`.

- **Packs:** `claude-apps`
- **Depends:** `claude-cli`
- **Files:** none
- **Install:** `virajp/tap/claude-status` (formula)

### `cli`

The projects folder, the generic aliases and the func:*, cleanupDS and
keychain:delete tasks. Each command-line package is a tool of its own.
`projects_dir` (default `~/Projects`) sets `PROJECTS_DIR`, with `~` expanded,
because a value of `[mise.env]` does not expand it. `projects_dir` also sets the
alias `cdgh`. The tools `git` and `mise` also read `projects_dir`.
`CLOUD_PATH` is the iCloud Drive folder.

- **Packs:** `base` (required)
- **Files:** none
- **Tasks:**
  - `~/.config/mise/tasks/cleanupDS.py`
  - `~/.config/mise/tasks/func/backup.py`
  - `~/.config/mise/tasks/func/code.py`
  - `~/.config/mise/tasks/func/listStartupItems.py`
  - `~/.config/mise/tasks/func/zip.py`
  - `~/.config/mise/tasks/keychain/delete.py`
- **Defaults:** `projects_dir`
- **Mise sections:** `[mise.env]`, `[mise.shell_alias]`

### `codeburn`

codeburn, the usage and cost report of the AI tools, and its aistats alias.

- **Packs:** `claude-apps`
- **Depends:** `claude-cli`, `node`
- **Files:** none
- **Install:** `npm:codeburn` (mise, `version = "latest"`)
- **Mise sections:** `[mise.shell_alias]`

### `comet`

Comet, the web browser of Perplexity. It gives the feature `chromium` of the
tool `mise`: the executable of the Comet app, in the `appdir` of its cask,
else in `~/Applications`. Homebrew has no other channel of Comet.

- **Packs:** none
- **Files:** none
- **Contributes to `mise`:** `features.chromium.comet` (`executable`)
- **Install:** `comet` (cask)

### `coreutils`

coreutils, the GNU core utilities.

- **Packs:** `base` (required)
- **Files:** none
- **Install:** `coreutils` (formula)

### `curl`

curl, which transfers data with URLs.

- **Packs:** `base` (required)
- **Files:** none
- **Install:** `curl` (formula)

### `daisydisk`

DaisyDisk, from the Mac App Store.

- **Packs:** `disk`
- **Depends:** `mas`
- **Files:** none
- **Install:** `411643860` (mas, `name = "DaisyDisk"`)

### `dasel`

dasel, the query tool for JSON, YAML and TOML, and its fish completion. The
fish file loads the completion only when `dasel` is on PATH.

- **Packs:** none
- **Files:**
  - `~/.config/fish/conf.d/53-dasel.fish` — copy
- **Install:** `dasel` (formula)

### `developer`

Developer, from the Mac App Store.

- **Packs:** `mobile-dev`
- **Depends:** `mas`
- **Files:** none
- **Install:** `640199958` (mas, `name = "Developer"`)

### `diff-so-fancy`

diff-so-fancy, the git diff formatter. The tool `git` depends on it, and its
alias `diff` runs `diff-so-fancy`. The git config sets no pager.

- **Packs:** `base` (required)
- **Files:** none
- **Install:** `diff-so-fancy` (formula)

### `disk-doctor`

Disk Doctor, from the Mac App Store.

- **Packs:** `disk`
- **Depends:** `mas`
- **Files:** none
- **Install:** `455970963` (mas, `name = "Disk Doctor"`)

### `disk-map`

Disk Map, from the Mac App Store.

- **Packs:** `disk`
- **Depends:** `mas`
- **Files:** none
- **Install:** `715464874` (mas, `name = "Disk Map"`)

### `doggo`

doggo, the DNS lookup utility, and the dig alias.

- **Packs:** `base` (required)
- **Files:** none
- **Install:** `doggo` (formula)
- **Mise sections:** `[mise.shell_alias]`

### `dprint`

dprint, the code formatter, and its global config.

- **Packs:** none
- **Files:**
  - `~/.config/dprint/dprint.jsonc` — merge
- **Contributes to `visual-studio-code`:** `extensions`
- **Defaults:** `settings`, `blocks`, `excludes`, `plugins`
- **Install:** `dprint` (mise, `version = "latest"`)
- **Plugins:** The global config formats the base formats only: TOML, JSON,
  Markdown, YAML, shell and Python. A repository gets its own
  `dprint.jsonc`, which extends no other config. The ruff plugin
  (`npm:@dprint/ruff`, the block `ruff`) formats each `.py` file, also each
  Python task below `~/.config/mise/tasks/`. The shuck block formats the
  other task files, and skips `*.tmpl` and `*.py`. A key, an exclude or a
  plugin that the user adds stays. The sync finds a plugin by its name, so
  it keeps the version in the file. When the file exists and `dprint` is on
  PATH, `updateall` runs `dprint config update` on the file, and that step
  updates the versions.

### `duplicate-detective`

Duplicate Detective, from the Mac App Store.

- **Packs:** `disk`
- **Depends:** `mas`
- **Files:** none
- **Install:** `686428787` (mas, `name = "Duplicate Detective"`)

### `easyfind`

Find files, folders, or contents in any file.

- **Packs:** `essentials`
- **Files:** none
- **Install:** `easyfind` (cask)

### `eza`

eza, a modern replacement for ls, and the ls and tree aliases.

- **Packs:** `base` (required)
- **Files:** none
- **Install:** `eza` (formula)
- **Mise sections:** `[mise.shell_alias]`

### `final-cut-pro`

Final Cut Pro, from the Mac App Store.

- **Packs:** none
- **Depends:** `mas`
- **Files:** none
- **Install:** `424389933` (mas, `name = "Final Cut Pro"`)

### `firefox`

Mozilla Firefox. It does not give the feature `chromium`, because Firefox is
not based on Chromium.

- **Packs:** none
- **Files:** none
- **Defaults:** `channel = ""`, the stable channel
- **Choices:** `channel`: `""`, `"beta"`, `"esr"`, `"developer-edition"`,
  `"nightly"`
- **Install:** `firefox` (cask), or `firefox@<channel>` with `channel`

### `fish`

fish from Homebrew, its config, drop-in folder conf.d/ and functions, and the
login shell. fish loads `conf.d/` in name order: `01-env` and `02-path` set
the XDG folders, `HOMEBREW_PREFIX` and the PATH before mise activates at
`06-mise.fish`, so the tools of mise win on PATH. `02-path.fish` puts
`~/.local/bin` on `PATH`, not `[env] _.path` of mise. mise puts `_.path`
before its own tool paths, so with `_.path` the standalone copies in
`~/.local/bin` (`uv` and `uvx`) come before the tools of mise. `02-path.fish`
uses `fish_add_path --global`. A universal path stays in `fish_variables`
after its line is removed, and the global scope is built again at each start.
The path `/opt/homebrew/bin/fish` goes to the `/etc/shells` block of the tool
`homebrew`, as the paths of `bash` and `zsh`. The login shell is
`login_shell` of `[mise.bootstrap.user]`. `mise bootstrap` applies both.

- **Packs:** `base` (required)
- **Stage:** `migrate`
- **Depends:** `homebrew`, `mise`
- **Files:**
  - `~/.config/fish/conf.d/01-env.fish` — copy
  - `~/.config/fish/conf.d/02-path.fish` — copy
  - `~/.config/fish/conf.d/fish_frozen_key_bindings.fish` — seed
  - `~/.config/fish/conf.d/fish_frozen_theme.fish` — seed
  - `~/.config/fish/config.fish` — copy
  - `~/.config/fish/functions/fish_title.fish` — seed
- **Contributes to `homebrew`:** `shells`
- **Contributes to `visual-studio-code`:** `extensions`
- **Defaults:** `login_shell`
- **Install:** `fish` (formula)
- **Mise sections:** `[mise.bootstrap.user]`
- **Runtime:** `~/.config/fish/fish_variables`. Thus the config repo links
  `conf.d/`, `functions/` and `config.fish`, not `~/.config/fish`.

### `fnox`

fnox: secrets from the macOS Keychain, with a profile per consumer, and the
Claude skill `secrets`. fnox has one provider, `global`: it reads each secret
from the macOS Keychain (service `fnox`, prefix `global/`). `env = false`
exports no secret to the shell: only the command of `fnox exec -P <profile>`
gets it. `if_missing = "error"` stops a command when a secret is missing. The
profile `brew` gives `GITHUB_API_TOKEN` and `HOMEBREW_GITHUB_API_TOKEN` to the
command, from the Keychain item `GITHUB_API_TOKEN`. The second profile is
`fnox`. It gives `AGE_KEY`. The third profile is `pinact`. It gives
`GITHUB_TOKEN` from the same Keychain item, a read-only token, to
`setup:deps:70-pinact` of the repo `github` tool. That task reads this file
directly; see [`docs/design/fnox.md`](../design/fnox.md) ("The exception of the
user token").

- **Packs:** `base` (required)
- **Files:**
  - `~/.config/fnox/config.toml` — copy
  - `~/.claude/skills/secrets/SKILL.md` — template, `when = "claude.skills"`
  - `~/.claude/skills/secrets/references/conventions.md` — copy,
    `when = "claude.skills"`
  - `~/.claude/skills/secrets/references/local.md` — seed,
    `when = "claude.skills"`
- **Defaults:** `skill.lines`, an empty table. `1password-cli` and `age` add
  their lines.
- **Install:** `fnox` (formula)
- **Skill `secrets`:** secrets come from fnox (the macOS Keychain) or op. Give
  a secret to a command with `fnox exec` or `op run`. Never print a secret,
  never write it to a file, never put it in the chat. The skill ships only
  when the `claude` tool is selected and its value `skills` is `true`.

### `fonts`

The Nerd Fonts casks (Fira Code, Hack, Iosevka, Iosevka Term, Meslo LG).

- **Packs:** `base` (required)
- **Files:** none
- **Install:** `font-fira-code-nerd-font` (cask), `font-hack-nerd-font` (cask),
  `font-iosevka-nerd-font` (cask), `font-iosevka-term-nerd-font` (cask),
  `font-meslo-lg-nerd-font` (cask)

### `fzf`

fzf, the command-line fuzzy finder.

- **Packs:** `base` (required)
- **Files:** none
- **Install:** `fzf` (formula)

### `gcloud`

The Google Cloud CLI (gcloud) and its env. `CLOUDSDK_PYTHON` names the latest
Python of the `python` tool (`installs/python/latest`). Without it, gcloud runs
the system `python3` (3.9 on macOS) and fails.

- **Packs:** none
- **Depends:** `python`
- **Files:** none
- **Install:** `gcloud` (mise, `version = "latest"`)
- **Mise sections:** `[mise.env]`

### `gh`

the GitHub CLI (gh) and its config: ssh as git protocol, the editor, the
aliases. `gh config set` rewrites `config.yml`, so the file is a merge target:
the spec adds only `version`, `git_protocol`, `editor`, `pager` and the alias
`co`, and gh owns each other key.

- **Packs:** `base` (required)
- **Depends:** `git`
- **Files:**
  - `~/.config/gh/config.yml` — merge
- **Contributes to `git`:** the line `gh` of `skill.lines` (the skill
  `git-identity`)
- **Install:** `gh` (formula)
- **Runtime:** `~/.config/gh/hosts.yml`. Thus the config repo links
  `config.yml`, not `~/.config/gh`.
- **Question `editor`:**
  [`macos/tools/gh/tools.toml`](../../macos/tools/gh/tools.toml)

### `ghostty`

Ghostty, the terminal emulator, and its config. The config uses the font
MesloLGS Nerd Font, so the tool depends on `fonts`.

- **Packs:** `terminal`
- **Depends:** `fonts`
- **Files:**
  - `~/.config/ghostty/config` — copy
- **Install:** `ghostty` (cask)

### `git`

git, its global config, the commit identity per forge (GitHub, GitLab), the
git aliases, the Claude skill `git-identity` of the config repo and the Claude
skill `git-workflow` in `~/.claude/skills/`. Each forge
(`github`, `gitlab`) has one set of flat values: `<forge>_email`,
`<forge>_auth_key`, `<forge>_signing_key`, `<forge>_match` and
`<forge>_agent`. A forge is selected when its email is set. `config` includes
`identity`. `identity` holds `[user]`, and includes `<forge>.config` only for
a selected forge: `<forge>_match` `remote` gives the lines of the URL of a
remote (`hasconfig:remote.*.url:`), `folder` the line of the folder of the
repository (`gitdir:<projects_dir>/<forge>.com/`), and `both` (the default)
the three lines. `projects_dir` is a value of the `cli` tool, so `git` depends
on `cli`. The tool `ssh` reads the forge values too (see [`ssh`](#ssh)).

The global config has `gpg.format = ssh` and the `allowedSignersFile`. A
selected forge with a signing key gets, in `<forge>.config`,
`user.signingkey = "key::<signing key>"`, `commit.gpgsign = true`,
`tag.gpgsign = true` and `tag.forceSignAnnotated = true`. The agent of a forge
is `<forge>_agent`, else the `ssh-agent` pick of the tool `mise`, else none.
With an agent, `<forge>.config` also sets `gpg.ssh.program` to the
`sign_program` of that agent. With none, git signs with `ssh-keygen`. A
`<forge>_agent` that is not a selected tool that gives `ssh-agent` stops the
sync and names the candidates. `push.default` is `current`, so the alias `gp`
and the git alias `p` push only the current branch.

- **Packs:** `base` (required)
- **Depends:** `cli`, `diff-so-fancy`
- **Files:**
  - `~/.config/git/allowed_signers` — template
  - `~/.config/git/config` — template
  - `~/.config/git/github.config` — template
  - `~/.config/git/gitlab.config` — template
  - `~/.config/git/identity` — template
  - `~/.config/git/ignore` — copy
  - `~/.github/git-commit-guidelines.md` — copy
  - `<config_repo>/.claude/skills/git-identity/SKILL.md` — template,
    `root = "config-repo"`, `when = "claude.skills"`
  - `<config_repo>/.claude/skills/git-identity/references/conventions.md` —
    copy, `root = "config-repo"`, `when = "claude.skills"`
  - `<config_repo>/.claude/skills/git-identity/references/local.md` — seed,
    `root = "config-repo"`, `when = "claude.skills"`
  - `~/.claude/skills/git-workflow/SKILL.md` — template,
    `when = "claude.skills"`
  - `~/.claude/skills/git-workflow/references/conventions.md` — copy,
    `when = "claude.skills"`
  - `~/.claude/skills/git-workflow/references/landing.md` — copy,
    `when = "claude.skills"`
  - `~/.claude/skills/git-workflow/references/long-runs.md` — copy,
    `when = "claude.skills"`
  - `~/.claude/skills/git-workflow/references/plain-git.md` — copy,
    `when = "claude.skills"`
  - `~/.claude/skills/git-workflow/references/local.md` — seed,
    `when = "claude.skills"`
- **Defaults:** `core_editor`, `github_agent = ""`, `gitlab_agent = ""`,
  `github_match = "both"`, `gitlab_match = "both"`, and `skill.lines`, an
  empty table, only for `git-identity`. `1password`, `bitwarden`, `ssh`, `gh`
  and `glab` add their lines.
- **Choices:** `github_match` and `gitlab_match`: `"remote"`, `"folder"`,
  `"both"`
- **Install:** `git` (formula)
- **Mise sections:** `[mise.shell_alias]`
- **Skill `git-identity`:** the identity for each forge comes from `includeIf`,
  never a local `user.email`. The commits of a forge with a signing key are
  signed with SSH, by the signing program of the agent of that forge, else by
  `ssh-keygen`. If a signature fails, tell the user to unlock the SSH agent,
  and never turn off signing. Use `gh auth status` and `glab auth status`, and
  never print a token. `<config_repo>` is the config repo (`macos-setup`), the
  key `config_repo` of `macos.toml`. Without `config_repo`, the sync skips the
  skill.
- **Skill `git-workflow`:** the git workflow of an agent in each repository: a
  change in a worktree (`git:worktree:create` and `git:worktree:delete`), the
  commit with `code:precommit`, the push and the landing by the values of
  `repo.toml` (`default_branch`, `merge_from`, `merge_never`, `landing`,
  `[commits].scopes`, the members and the release tables), the update of a
  long run with `git:worktree:update`, the safe write to a core branch with
  the `git:land:*` tasks, and the safety rules (no force push, no
  `--no-verify`, no removal of an unmerged branch without a request). A
  caller can give its preferences, and with a recorded consent the skill asks
  nothing, except for a safety rule. `references/plain-git.md` is for a
  repository without the `git:*` tasks. `references/local.md` is a seed for the
  own rules of the Mac. The skill does not need `config_repo`.
- **Question `name`:**
  [`macos/tools/git/tools.toml`](../../macos/tools/git/tools.toml)
- **Question `github_email`:**
  [`macos/tools/git/tools.toml`](../../macos/tools/git/tools.toml)
- **Question `gitlab_email`:**
  [`macos/tools/git/tools.toml`](../../macos/tools/git/tools.toml)
- **Question `github_auth_key`:**
  [`macos/tools/git/tools.toml`](../../macos/tools/git/tools.toml)
- **Question `gitlab_auth_key`:**
  [`macos/tools/git/tools.toml`](../../macos/tools/git/tools.toml)
- **Question `github_signing_key`:**
  [`macos/tools/git/tools.toml`](../../macos/tools/git/tools.toml)
- **Question `gitlab_signing_key`:**
  [`macos/tools/git/tools.toml`](../../macos/tools/git/tools.toml)

`name` needs an answer. `github_email` and `gitlab_email` are in the group
`email`: give at least one email. With both emails empty, the sync stops with
code 2 and the message `the group git.email has no answer in macos.toml`. The
detect of `github_email` builds the noreply address from `gh api user`, and
the detect of `gitlab_email` reads `commit_email` of `glab api user` with
`plutil`. Each needs a login of its command. The detect of each key question
runs `scripts/question-ssh-key <forge> <use>` of the tool. The script lists
each public key of `SSH_AUTH_SOCK`, of the 1Password and Bitwarden agent
sockets and of `~/.ssh/*.pub`, one candidate for each key, with a label of
its comment, its type and its sources. The keys that the forge knows for the
use (`gh` or `glab` reads them) come first, with the mark `on GitHub` or
`on GitLab`. A key file that no agent holds has the mark `not in an agent`.
Without a key, the field is empty. The
key questions are optional, and a public key is the full line (type, key,
optional comment). The auth key of a selected forge is necessary: without it,
the sync stops. An empty signing key turns off the signing of that forge. The
selected forges change these files:

- `~/.config/git/identity`: `email` is `github_email` when it is not empty,
  else `gitlab_email`. It includes the `<forge>.config` of each selected
  forge.
- `~/.config/git/github.config` and `~/.config/git/gitlab.config`: only the
  header when the forge is not selected.
- `~/.config/git/allowed_signers`: one signer line for each selected forge
  with a signing key.

The Mac side has no check of an unknown key, so an old git key stays in
`macos.toml` and does nothing. The Mac format step 3
(`macos/migrations/3.py`) of `bootstrap mac migrate` moves the old keys.

### `git-tools`

git-tools, more git commands.

- **Packs:** `base` (required)
- **Files:** none
- **Install:** `git-tools` (formula)

### `github-desktop`

GitHub Desktop.

- **Packs:** `essentials`
- **Files:** none
- **Install:** `github` (cask)

### `glab`

glab, the GitLab CLI.

- **Packs:** `base` (required)
- **Files:** none
- **Contributes to `git`:** the line `glab` of `skill.lines` (the skill
  `git-identity`)
- **Install:** `glab` (formula)

### `google-chrome`

Google Chrome. It gives the feature `chromium` of the tool `mise`: the
executable of the Chrome app of its channel, in the `appdir` of its cask, else
in `~/Applications`.

- **Packs:** `essentials`
- **Files:** none
- **Contributes to `mise`:** `features.chromium.google-chrome`
  (`executable`)
- **Defaults:** `channel = ""`, the stable channel
- **Choices:** `channel`: `""`, `"beta"`, `"dev"`, `"canary"`
- **Install:** `google-chrome` (cask), or `google-chrome@<channel>` with
  `channel`

### `gping`

gping, ping with a graph.

- **Packs:** `base` (required)
- **Files:** none
- **Install:** `gping` (formula)

### `grok-build-cli`

Grok Build in the terminal. The cask gives the commands `grok`, `agent` and
`agent-host`. It does not need `grok-build-desktop`.

- **Packs:** none
- **Files:** none
- **Install:** `grok-build` (cask)
- **Manual step:** run `grok` and sign in.

### `grok-build-desktop`

The Grok Build desktop app, which was Cursor. The cask `grok-build-app` replaces
the cask `cursor`, and gives the commands `grok-build` and `cursor`. It does not
need `grok-build-cli`.

- **Packs:** none
- **Files:** none
- **Install:** `grok-build-app` (cask)

### `handbrake`

Open-source video transcoder.

- **Packs:** `media`
- **Files:** none
- **Install:** `handbrake-app` (cask)

### `handy`

Handy, offline speech-to-text dictation.

- **Packs:** none
- **Files:** none
- **Install:** `handy` (cask)
- **Manual step:** on the first start, give Handy the microphone and the
  accessibility permissions, then select a model.

### `homebrew`

Homebrew: its environment, the brew alias, the Brewfile, its upgrade task and
its shellenv in bash, zsh and fish. `HOMEBREW_CASK_OPTS` gives `brew` the cask
folder `~/Applications`. The alias `brew` runs
`fnox -c $HOME/.config/fnox/config.toml exec -P brew -- brew`, so `brew` gets
the GitHub token of the profile `brew` of fnox. Thus the tool depends on
`fnox`. The shellenv files (`01a-`, `05-`) run before the mise drop-ins
(`01b-`, `06-`), so the tools of mise win on PATH.

The Brewfile `~/.config/brewfile` is a template. The sync renders it from the
`formula`, `cask` and `mas` entries of the selected tools and of the own
`[install]` of `macos.toml` (`.install.formula`, `.install.cask` and
`.install.mas`), with the overrides. Each value is a single-quoted Ruby string.
It has these lines, each group sorted by key:

1. `cask_args appdir: "~/Applications", adopt: true`.
2. One `tap '<user>/<repo>', trusted: true` line for each tap that a formula
   or cask key with two slashes names (`virajp/tap` of
   `virajp/tap/claude-status`). The property `tap_url` of the entry gives a URL
   that is not the default: `tap '<user>/<repo>', '<url>', trusted: true`.
3. One `brew '<key>'` line for each formula.
4. One `cask '<key>'` line for each cask, with `, args: { appdir: '<appdir>' }`
   when the entry has `appdir`.
5. One `mas '<name>', id: <key>` line for each `mas` entry (`name`, else the
   key). A `mas` key that is not all digits stops the render. With
   `signed_in = "no"` of `[tools.mas]`, the Brewfile has no `mas` line.

An entry with `trusted = true` gets `, trusted: true` on its `brew` or `cask`
line. The Brewfile is the one source of the Homebrew trust: the cleanup of
`upgrade:brew` resets the trust of Homebrew to the trust that the Brewfile
declares, and removes each trust that the owner added with `brew trust`. To
trust an own app, give its own `[install]` entry of `macos.toml`
`trusted = true`. A `version` property has no effect on a Homebrew entry.

`upgrade:brew` runs `brew update --force`, then `upgrade:tailscale` when that
task exists, then `brew bundle install --upgrade` of the Brewfile, then
`brew bundle cleanup --force --formula --cask --tap` of the Brewfile. The
cleanup uninstalls each formula, cask and tap that the Brewfile does not list.
Thus a removed tool loses its formulas and casks at the next `upgrade:brew`.
An App Store app that the Brewfile does not list stays.
With `--no-cleanup`, the task installs and upgrades, prints one warning line,
and uninstalls nothing. When the install fails, for example for one cask, the
task prints an error line, uninstalls nothing and exits with the code of brew.
When `BOOTSTRAP_MAS_SIGNED_IN` is `no` (the answer
`signed_in` of `mas`), the task prints one warning line before the install:
the Brewfile has no `mas` line, so no App Store app installs or upgrades.
`updateall` gives `--no-cleanup` when
`updateall:configs` exits 1, because the Brewfile of a sync with errors can
miss packages. `updateall` runs `upgrade:brew` under
`fnox exec --profile brew` when fnox is on `PATH`, else without the token, with
a warning.

The tool owns the block `bootstrap` of `/etc/shells`: one line for each path in
`shells`, which `bash`, `zsh` and `fish` contribute, in the order of the
contributions. It is a `[mise.bootstrap.files."/etc/shells"]` entry with
`owner = "root"`, `group = "wheel"` and `mode = "0644"`. mise keeps the other
lines of the file, and uses `sudo` for the change, so the owner runs
`mise bootstrap` (`updateall`) in a terminal. Only this tool declares
`/etc/shells`, because mise uses the most local declaration of a path as a
whole.

- **Packs:** `base` (required)
- **Depends:** `fnox`
- **Files:**
  - `~/.config/bash/01a-homebrew.bash` — copy
  - `~/.config/brewfile` — template
  - `~/.config/fish/conf.d/05-homebrew.fish` — copy
  - `~/.config/zsh/01a-homebrew.zsh` — copy
- **Tasks:**
  - `~/.config/mise/tasks/upgrade/brew.py`
- **Scripts:** `before`, `check` and `inventory`. The first setup of
  `bootstrap mac migrate` runs `before` before the `mise bootstrap` step: it
  runs `brew bundle install` of the Brewfile, and a failure ends the first
  setup with code 1. `--no-bootstrap` and a dry run skip it. Each Mac sync runs
  `check`: it stops the sync with code 2 when `/opt/homebrew/bin/brew` is not
  an executable file, and its message names the official installer,
  `/bin/bash -c "$(curl -fsSL
  https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"`.
  `bootstrap mac detect` runs `inventory`, also when the tool is not selected.
  Each formula of `brew leaves` (all leaves, also a dependency that no formula
  needs now) and each cask of `brew list --cask --full-name` is installed, and
  each formula of `brew list --formula`, the dependencies included, is
  present. Each line is an entry with a key and a `via` (`formula` or `cask`).
  A brew name matches each `[install]` entry of its `via` with the same short
  name, the part after the last `/`, so `terraform` matches the formula
  `hashicorp/tap/terraform`. A name with no entry gives its brew line as the
  key. Without
  `brew`, the script gives the note `brew is not installed, so Homebrew
  packages are not scanned`. A `brew` command that fails stops `mac detect`.
  The script reads and writes its JSON with the `jq` of `PATH`, else
  `mise x jq@latest`.
- **Contributes to `mise`:** the line `homebrew` of `skill.lines` (the skill
  `mac-setup`)
- **Defaults:** `shells = []`. `bash`, `zsh` and `fish` add their paths.
- **Mise sections:** `[mise.env]`, `[mise.shell_alias]`,
  `[mise.bootstrap.files]`
- **Installers:** `formula` is a `Homebrew formula` (rank 1), and `cask` is a
  `Homebrew cask` (rank 2), each with the note
  `the next upgrade:brew uninstalls it.`

### `httping`

httping, which pings a web server over HTTP, and the hping alias.

- **Packs:** `base` (required)
- **Files:** none
- **Install:** `httping` (formula)
- **Mise sections:** `[mise.shell_alias]`

### `imagemagick`

ImageMagick, the image manipulation tool.

- **Packs:** none
- **Files:** none
- **Install:** `imagemagick` (formula)

### `ipcalc`

ipcalc, the IP address calculator.

- **Packs:** `base` (required)
- **Files:** none
- **Install:** `ipcalc` (formula)

### `jq`

jq, the command-line JSON processor.

- **Packs:** `base` (required)
- **Files:** none
- **Install:** `jq` (formula)

### `keynote`

Keynote, from the Mac App Store.

- **Packs:** `iwork`
- **Depends:** `mas`
- **Files:** none
- **Install:** `361285480` (mas, `name = "Keynote"`)

### `kindle`

Kindle, from the Mac App Store.

- **Packs:** none
- **Depends:** `mas`
- **Files:** none
- **Install:** `302584613` (mas, `name = "Kindle"`)

### `lazygit`

lazygit, a simple terminal UI for git.

- **Packs:** `base` (required)
- **Depends:** `git`
- **Files:** none
- **Install:** `lazygit` (formula)

### `lcov`

lcov, the code coverage tool.

- **Packs:** `dev`
- **Files:** none
- **Install:** `lcov` (formula)

### `macos-defaults`

macOS settings: Finder, Dock, Mission Control, window management, menu bar clock
and trackpad. `dock_orientation` is `bottom`, `left` or `right`. Its detect
proposes the current position of the Dock, else `bottom`. Another value stops
the render, and the sync stops. A `defaults` value is not a template and cannot
hold `$HOME`, so the hook `post-defaults` writes `NewWindowTargetPath` of
Finder with `$HOME`. It also runs `chflags nohidden ~/Library`, and restarts
`cfprefsd`, Finder, the Dock, `SystemUIServer` and Control Center, so they read
the new values. The `pmset` and `nvram` settings are in the task
`upgrade:power` of `mise`.

- **Packs:** `base` (required)
- **Files:** none
- **Contributes to `mise`:** the line `macos-defaults` of `skill.lines` (the
  skill `mac-setup`)
- **Mise sections:** `[mise.bootstrap.macos]`, `[mise.bootstrap.hooks]`
- **Question `dock_orientation`:**
  [`macos/tools/macos-defaults/tools.toml`](../../macos/tools/macos-defaults/tools.toml)

### `magnet`

Magnet, from the Mac App Store.

- **Packs:** none
- **Depends:** `mas`
- **Files:** none
- **Install:** `441258766` (mas, `name = "Magnet"`)

### `mas`

Mac App Store command-line interface. `mas` installs and upgrades an App
Store app only when an Apple ID is signed in to the App Store. No command shows
the sign-in on a recent macOS: mas 7 has no `account` command, and the mas
docs say that `account` stopped on macOS 12. Thus the question `signed_in`
asks it, with the choices `yes` and `no`. The question has no default: a sync
in a terminal asks it, and writes the answer to `[tools.mas]` of
`macos.toml`. Without a terminal, the sync stops with code 2 and the hint
`run bootstrap mac migrate`. The tool sets `BOOTSTRAP_MAS_SIGNED_IN` to the
answer in its mise env. With `no`, the Brewfile has no `mas` line, and
`upgrade:brew` and `upgrade:macos:download` each print one warning line and
skip the App Store apps. An App Store app that is already installed stays.
After a sign-in to the App Store, set `signed_in = "yes"`.

- **Packs:** `base` (required)
- **Files:** none
- **Question `signed_in`:**
  [`macos/tools/mas/tools.toml`](../../macos/tools/mas/tools.toml), with the
  choices `yes` and `no`
- **Scripts:** `inventory`. `bootstrap mac detect` runs it, also when the tool
  is not selected. The leading number of each line of `mas list`, after its
  leading white space, gives a `mas` entry with that id as installed. A line
  with no leading
  number, for example a warning, is skipped. Without `mas`, the script gives
  the note `mas is not installed, so App Store apps are not scanned`. A
  `mas list` that fails stops `mac detect`, except when it prints nothing and
  says `No installed apps found`: then the list is empty. The script reads
  and writes its JSON with the `jq` of `PATH`, else `mise x jq@latest`.
- **Contributes to `mise`:** the line `mas` of `skill.lines` (the skill
  `mac-setup`)
- **Install:** `mas` (formula)
- **Installers:** `mas` is an `App Store app` (rank 2), with the note
  `stays installed. Uninstall it yourself.` A `mas` entry has the App Store id
  as its key and the name of the app in `name`. The Brewfile installs it with
  a `mas` line, and the cleanup of `upgrade:brew` never uninstalls an App Store
  app.

### `microsoft-edge`

Microsoft Edge. It gives the feature `chromium` of the tool `mise`: the
executable of the Edge app of its channel, in the `appdir` of its cask, else
in `~/Applications`.

- **Packs:** none
- **Files:** none
- **Contributes to `mise`:** `features.chromium.microsoft-edge`
  (`executable`)
- **Defaults:** `channel = ""`, the stable channel
- **Choices:** `channel`: `""`, `"beta"`, `"dev"`, `"canary"`
- **Install:** `microsoft-edge` (cask), or `microsoft-edge@<channel>` with
  `channel`

### `microsoft-excel`

Microsoft Excel, from the Mac App Store.

- **Packs:** `ms-office`
- **Depends:** `mas`
- **Files:** none
- **Install:** `462058435` (mas, `name = "Microsoft Excel"`)

### `microsoft-powerpoint`

Microsoft PowerPoint, from the Mac App Store.

- **Packs:** `ms-office`
- **Depends:** `mas`
- **Files:** none
- **Install:** `462062816` (mas, `name = "Microsoft PowerPoint"`)

### `microsoft-word`

Microsoft Word, from the Mac App Store.

- **Packs:** `ms-office`
- **Depends:** `mas`
- **Files:** none
- **Install:** `462054704` (mas, `name = "Microsoft Word"`)

### `mise`

mise: its user-level config, its activation in bash, zsh and fish, ~/.zprofile,
the entry tasks of the Mac sync and the Claude skill `mac-setup` of the config
repo. The activation files read `projects_dir` of the `cli` tool, so the tool
depends on `cli`. The entry tasks are Python uv scripts, so the tool also
depends on `python` and `uv`: both are then in the init stage, and the first
setup installs them before its exit 4. `~/.zprofile` puts `~/.local/bin`, the
folder of mise, on PATH before the activation files run. Each activation file
exports `MISE_ENV=dev`. An interactive shell gets the full `mise activate`, and
a non-interactive shell gets `mise activate --shims`.

The activation of mise runs after `brew shellenv` and the `PATH` exports:
`01b-mise` sorts after `01a-homebrew` in bash and zsh, and `06-mise.fish`
after `02-path.fish` and `05-homebrew.fish` in fish. mise prepends its tool
paths to `PATH`, so its tools win, and a later change of `PATH` takes that
place back. The fish file sets `MISE_FISH_AUTO_ACTIVATE` to `0`, because the
Homebrew formula of mise ships `vendor_conf.d/mise-activate.fish`, which sorts
after it and runs a full `mise activate` again.
`MISE_BREW_CASK_OPT_APPDIR` of `~/.config/mise/config.toml` puts each cask that
mise installs into `~/Applications`. The tool owns the feature picks
`defaults.features.chromium` and `defaults.features.ssh-agent`, which a user
sets in `[tools.mise.defaults.features]` of `macos.toml` (see
[How a tool works](#how-a-tool-works)). The three activation files export
`CHROME_EXECUTABLE` as the `executable` of the `chromium` pick, only when a
pick exists. The place of `macos.toml` is fixed, at
`~/.config/bootstrap/macos.toml`, so the tool has no question `config_path`:
`mac migrate` moves an old answer to the key `config_repo`. See
[mac.md](../design/mac.md#the-place-of-macostoml).

- **Packs:** `base` (required)
- **Depends:** `cli`, `python`, `uv`
- **Files:**
  - `~/.config/bash/01b-mise.bash` — template
  - `~/.config/fish/conf.d/06-mise.fish` — template
  - `~/.config/mise/config.toml` — copy
  - `~/.config/mise/miserc.toml` — copy
  - `~/.config/zsh/01b-mise.zsh` — template
  - `~/.zprofile` — copy
  - `<config_repo>/.claude/skills/mac-setup/SKILL.md` — template,
    `root = "config-repo"`, `when = "claude.skills"`
  - `<config_repo>/.claude/skills/mac-setup/references/conventions.md` — copy,
    `root = "config-repo"`, `when = "claude.skills"`
  - `<config_repo>/.claude/skills/mac-setup/references/local.md` — seed,
    `root = "config-repo"`, `when = "claude.skills"`
- **Tasks:**
  - `~/.config/mise/tasks/_scripts/helpers.py` — library
  - `~/.config/mise/tasks/updateall/_default.py`
  - `~/.config/mise/tasks/updateall/configs/_default.py`
  - `~/.config/mise/tasks/upgrade/macos/download.py`
  - `~/.config/mise/tasks/upgrade/macos/upgrade.py`
  - `~/.config/mise/tasks/upgrade/power.py`
- **Task keys:** `tasks_root = ".config/mise/tasks"`, the folder of the task
  files below `$HOME`, and `[hints]` `next = "mise run updateall:configs"`:
  a sync that needs a new terminal ends with
  `open a new terminal, then run: mise run updateall:configs`. The Mac side
  refuses `ports`, `part_pattern` and `dispatches`. See
  [tools.md](../design/tools.md#the-task-keys).
- **Runner:** `[runner]` declares the mise commands of the engine:
  `exec = ["mise", "x", "--"]`, the prefix of each tool call;
  `path = "~/.local/bin/mise"` and `install_hint = "curl https://mise.run |
  sh"`,
  the mise check of the Mac sync; `bootstrap = ["mise", "bootstrap", "--yes"]`,
  the step of the first setup; and `own_folder = "zz-macos"`, the folder of
  `conf.d/` that gets the `[mise.*]` tables of `macos.toml`. See
  [tools.md](../design/tools.md#the-mise-keys).
- **Contributes to `visual-studio-code`:** `extensions`
- **Defaults:** `defaults.features.chromium = ""` and
  `defaults.features.ssh-agent = ""`, the feature picks, and `skill.lines`,
  an empty table. `homebrew`, `mas`, `setapp` and `macos-defaults` add their
  lines. The Chromium browsers, `1password` and `bitwarden` add to
  `features`.
- **Choices:** `defaults.features.chromium`: a tool of `features.chromium`;
  `defaults.features.ssh-agent`: a tool of `features.ssh-agent`
  (`{ from = "features.<feature>" }`)
- **Install:** `usage` (mise, `version = "latest"`), `ca-certificates`
  (formula), `github:virajp/bootstrap` (mise, `version = "latest"`)
- **Mise sections:** `[mise.shell_alias]`
- **Skill `mac-setup`:** to install or remove a tool or an app, or to change a
  setting, edit `macos.toml` and run `mise run updateall:configs`.
  `mise run updateall` also installs the packages. Never run `brew install`,
  `mise use -g` or `defaults write` directly. The dev tools come from mise,
  the others from Homebrew. A file with the `Synced from bootstrap` header is
  changed in `bootstrap`. `SKILL.md` shows one bullet for each key of
  `skill.lines`, in key order. `references/local.md` is a seed: the own rules
  of the Mac. `<config_repo>` is the config repo (`macos-setup`). The sync
  writes the skill only when the `claude` tool is selected and its value
  `skills` is true. Without `config_repo`, the sync skips the skill.
- **CA certificates:** the formula entry `ca-certificates` installs them.
  It is in this tool, because each Mac must have it.
- **Entry of the Mac sync:** `updateall:configs` runs `bootstrap mac sync`,
  with the flags `--dry-run`, `--no-bootstrap` and `--verbose`, and exits
  with its code. Before the sync, it upgrades the engine with
  `mise upgrade --yes --inactive github:virajp/bootstrap`, also with
  `--dry-run`. A failed upgrade prints a warning, and the sync runs with the
  installed engine. `BOOTSTRAP_BIN`, a local build, replaces the `bootstrap` of
  mise and gets no upgrade. `updateall` upgrades the Mac. It does these steps,
  in this order:

  1. `mise self-update`. Then, in a terminal only,
     `updateall:configs --migrate`, which upgrades the engine and runs
     `bootstrap mac migrate`. The migrate asks for the consent before it
     writes. It comes before `vorssaint:backup`, because a migrate with a
     change to make stops when `macos.toml` has a change that is not
     committed. On exit 4 (a first setup), and on exit 6 (a migration step
     needs a decision: paste the prompt into an AI app), `updateall` stops
     with that code. Another failure gives a warning, and the sync of step 2
     stops when a migration step is pending.
  2. Once a week, after the first weekly step 8 of this Mac:
     `vorssaint:backup`. Then `updateall:configs`. On exit 4 it
     stops with exit 4. On exit 1, the sync reported errors: it prints an
     error line, runs the later steps, and exits 1 at the end. On another
     failure it stops with that code. After an exit 4, open a new terminal,
     then run `updateall` again.
  3. `mise install --include-task-tools`, `mise upgrade` and `mise prune`.
  4. With the `dprint` tool, `dprint config update` of
     `~/.config/dprint/dprint.jsonc`.
  5. `upgrade:brew`, with `--no-cleanup` when `updateall:configs` exited 1.
     Then `upgrade:vscode`. On exit 1 of one of them, it prints an error line,
     runs the later steps, and exits 1 at the
     end. On another failure it stops with that code.
  6. `mise bootstrap --skip macos-defaults,packages`, `mise reshim` and
     `mise doctor`.
  7. `upgrade:npm` and `upgrade:ai`.
  8. Once a week: `mise bootstrap --only macos-defaults,defaults` and
     `upgrade:power`.
  9. `upgrade:macos:download`, `cleanupDS` of `PROJECTS_DIR`, and
     `tailscale:daemon`.

  On a terminal, a success line shows the time of each command or task of these
  steps after it ends, for example `✅ upgrade:brew (3m 41s)`. When `updateall`
  continues after an error, the time is at the end of the error line or the
  warning line. The last line shows the total:
  `Setup complete! (<time> total)`. A run that exits 1 at the end does not show
  that line. The wait for a password or an answer is part of a time. See
  [mac.md](../design/mac.md#the-entry-tasks).

  The weekly steps run when the stamp `/tmp/mise-updateall-weekly.stamp` is
  missing or older than one week, and `--force` runs them now. They come
  after the upgrades of steps 1 to 7, because they ask for sudo and restart
  Finder, the Dock and Control Center. macOS clears `/tmp` at a restart, and
  each macOS update restarts the Mac, so the first `updateall` after an update
  applies them again. The weekly `vorssaint:backup` comes before the render,
  because the weekly `macos-defaults` step writes the values of `macos.toml`
  over the settings of the app: without the backup, that step removes a change
  made in the app. A failure of the backup stops `updateall`. Step 8 writes
  the marker `$XDG_STATE_HOME/mise-updateall/defaults-applied` (default
  `~/.local/state/`) after its first apply of the macOS defaults. Without the
  marker, the backup does not run: on a new Mac the apps have only their own
  defaults, and a backup of them would replace the values of `macos.toml`. A
  step of an
  opt-in tool (`vorssaint:backup`, `upgrade:brew`, `upgrade:vscode`,
  `upgrade:npm`, `upgrade:ai`, `cleanupDS`, `tailscale:daemon`) runs only
  when its task exists, else `updateall` prints one skip line. The
  `upgrade:*` tasks download and install the macOS updates and apply the
  power profile. `upgrade:macos:download` first runs
  `softwareupdate --install-rosetta`. When x86_64 code runs
  (`arch -x86_64 /usr/bin/true`), this is an update of Rosetta 2, and a
  failure gives a warning only, because `softwareupdate` exits 1 also when no
  update is available. Else it is the install of Rosetta 2, and a failure
  stops the task. Then the task downloads the macOS updates and runs
  `mas upgrade`. When `BOOTSTRAP_MAS_SIGNED_IN` is `no` (the answer
  `signed_in` of `mas`), it skips `mas upgrade` with one warning line. The
  aliases are `updateall`, `osx-upgrade`,
  `cancelPrintJobs` and `listServices`.
- **CLI:** the `mise` entry `github:virajp/bootstrap` installs the CLI
  `bootstrap`. mise reads the release tags `bootstrap@X.Y.Z` as the
  versions `X.Y.Z`. `minimum_release_age_excludes` names
  `github:virajp/bootstrap`, so mise installs a new release of the CLI with no
  wait. mise accepts no owner pattern such as `github:virajp/*`.
- **Trust paths:** `MISE_TRUSTED_CONFIG_PATHS` holds `$HOME/.config/mise`,
  `<projects_dir>/github.com` and `<projects_dir>/gitlab.com`. mise loads a
  config below these paths with no prompt, so do not clone an untrusted
  repository below the two project folders.
- **Self-update:** `self_update.auto = true` lets mise install a new release
  before an interactive command. `self_update.minimum_release_age = "0h"` means
  that mise does not wait after a release.

### `network`

the ips:* tasks and the IP, DNS and routing aliases. Each network package is a
tool of its own.

- **Packs:** `base` (required)
- **Depends:** `doggo` (the task `ips:remoteip` runs it)
- **Files:** none
- **Tasks:**
  - `~/.config/mise/tasks/ips/gateway.py`
  - `~/.config/mise/tasks/ips/ii.py`
  - `~/.config/mise/tasks/ips/ips.py`
  - `~/.config/mise/tasks/ips/ipv4.py`
  - `~/.config/mise/tasks/ips/ipv6.py`
  - `~/.config/mise/tasks/ips/remoteip.py`
- **Mise sections:** `[mise.shell_alias]`

### `node`

Node.js (LTS), and the user config of the aube that mise embeds. The tool has no
pnpm and no `PNPM_HOME`, because a repository selects its own package manager.
mise installs the `npm:` tools with its embedded aube (`npm.package_manager`).
That aube reads `~/.config/aube/config.toml`, not the `[env]` of mise, so the
file holds `minimumPackageAge`: 600 minutes (10 hours) for a new package name.
`upgrade:npm` sets `fund=false` and upgrades the global npm packages, and it
does nothing when npm is not on PATH.

- **Packs:** `base` (required)
- **Files:**
  - `~/.config/aube/config.toml` — copy
- **Tasks:**
  - `~/.config/mise/tasks/upgrade/npm.py`
- **Contributes to `visual-studio-code`:** `extensions`
- **Install:** `node` (mise, `version = "lts"`)
- **Mise sections:** `[mise.settings]`, `[mise.env]`

### `notion`

App to write, plan, collaborate, and get organised.

- **Packs:** none
- **Files:** none
- **Install:** `notion` (cask)

### `numbers`

Numbers, from the Mac App Store.

- **Packs:** `iwork`
- **Depends:** `mas`
- **Files:** none
- **Install:** `361304891` (mas, `name = "Numbers"`)

### `obsidian`

Knowledge base that works on top Markdown files.

- **Packs:** none
- **Files:** none
- **Install:** `obsidian` (cask)

### `opencode`

OpenCode, the AI coding agent, and its alias.

- **Packs:** none
- **Files:** none
- **Install:** `opencode` (formula)
- **Mise sections:** `[mise.shell_alias]`

### `openwhispr`

Voice-to-text dictation with AI agents, and its hotkey. OpenWhispr writes
`.env` again at each start, so the file is a seed: the sync writes it once, and
then the app owns it. The app reads only `DICTATION_KEY` and `ACTIVATION_MODE`
from it, on a new install.

- **Packs:** none
- **Files:**
  - `~/Library/Application Support/open-whispr/.env` — seed, with the hotkey
    `Alt+S` and the `push` activation mode
- **Install:** `openwhispr` (cask)
- **Manual step:** OpenWhispr keeps the transcription mode and the model in its
  own storage, not in a file. On the first start, select **Local**, then
  **Whisper** with the **turbo** model. The app downloads the model to
  `~/.cache/openwhispr/`.

### `opera`

Opera. It gives the feature `chromium` of the tool `mise`: the executable
`Opera` of the Opera app of its channel, in the `appdir` of its cask, else in
`~/Applications`.

- **Packs:** none
- **Files:** none
- **Contributes to `mise`:** `features.chromium.opera` (`executable`)
- **Defaults:** `channel = ""`, the stable channel
- **Choices:** `channel`: `""`, `"beta"`, `"developer"`
- **Install:** `opera` (cask), or `opera@<channel>` with `channel`

### `orbstack`

OrbStack (Docker and Kubernetes), its env, the docker and kubectl aliases, its
fish and zsh init and its ssh Include. The Include `~/.orbstack/ssh/config`
gives the `orb` SSH host, and the `ssh` tool puts it at the top of
`~/.ssh/config`, before each Host block. `DOCKER_DEFAULT_PLATFORM` is
`linux/amd64`, and the aliases `dpull` and `drun` also force that platform.

- **Packs:** `dev`
- **Files:**
  - `~/.config/fish/conf.d/90-orbstack.fish` — copy
  - `~/.config/zsh/90-orbstack.zsh` — copy
- **Contributes to `ssh`:** `includes`
- **Install:** `orbstack` (cask)
- **Mise sections:** `[mise.env]`, `[mise.shell_alias]`

### `orca`

Orchestrating AI coding agents.

- **Packs:** none
- **Files:** none
- **Install:** `stablyai/orca/orca` (cask)

### `pages`

Pages, from the Mac App Store.

- **Packs:** `iwork`
- **Depends:** `mas`
- **Files:** none
- **Install:** `361309726` (mas, `name = "Pages"`)

### `pdf-protector`

PDF Protector, from the Mac App Store.

- **Packs:** none
- **Depends:** `mas`
- **Files:** none
- **Install:** `566631581` (mas, `name = "PDF Protector"`)

### `pdf-squeezer`

PDF Squeezer, from the Mac App Store.

- **Packs:** none
- **Depends:** `mas`
- **Files:** none
- **Install:** `1502111349` (mas, `name = "PDF Squeezer"`)

### `pre-commit`

pre-commit through mise, with a shared cache in `~/.cache/pre-commit`
(`PRE_COMMIT_HOME`).

- **Packs:** `base` (required)
- **Depends:** `python`
- **Files:** none
- **Install:** `pre-commit` (mise, `version = "latest"`)
- **Mise sections:** `[mise.env]`

### `prettyping`

prettyping, an enhanced ping, and the ping alias.

- **Packs:** `base` (required)
- **Files:** none
- **Install:** `prettyping` (formula)
- **Mise sections:** `[mise.shell_alias]`

### `pstree`

pstree, the process tree, with the func:myps task and its myps alias.

- **Packs:** `base` (required)
- **Files:** none
- **Tasks:**
  - `~/.config/mise/tasks/func/myps.py`
- **Install:** `pstree` (formula)
- **Mise sections:** `[mise.shell_alias]`

### `python`

Python through mise. uv is the tool `uv`. mise installs the latest Python,
which the Mac tasks use through `python="3"`, and does not compile it
(`python.compile = false`).

- **Packs:** `base` (required)
- **Files:** none
- **Install:** `python` (mise, `version = "latest"`)
- **Mise sections:** `[mise.settings]`

### `ripgrep`

ripgrep, the fast search tool.

- **Packs:** `base` (required)
- **Files:** none
- **Install:** `ripgrep` (formula)

### `ruby`

Ruby through mise, and the RubyGems config (`~/.gemrc`): no documentation on
install and update. mise uses Ruby to run the hooks of some casks and to build
a formula without a bottle. gem writes `~/.gemrc` again (the gem sources), so
the file is a merge: the spec adds only its keys, and sets the format `yaml`
because the file has no extension.

- **Packs:** `base` (required)
- **Files:**
  - `~/.gemrc` — merge
- **Install:** `ruby` (mise, `version = "latest"`)

### `setapp`

Collection of apps available by subscription.

- **Packs:** `essentials`
- **Files:** none
- **Contributes to `mise`:** the line `setapp` of `skill.lines` (the skill
  `mac-setup`)
- **Install:** `setapp` (cask)

### `sill`

Sill menu bar app.

- **Packs:** none
- **Files:** none
- **Install:** `saffsanity/sill/sill` (cask)

### `ssh`

the ssh client config: Host * defaults, the default user, the includes that
other tools contribute, a Host block and a public key file for each forge. An
Include works only at the top of
`~/.ssh/config`, before each Host block, so the template puts the `includes` of
other tools there, for example the one of `orbstack`. `~/.ssh/config` also
includes `~/.ssh/config.local`, the hosts and keys of this Mac only, which no
tool syncs. ssh ignores the Include when that file is missing. In `Host *`, it
includes `~/.ssh/config.identity`, which holds `User`. When the tool `mise` has
an `ssh-agent` pick, `Host *` gets `IdentityAgent`, the socket of that agent.

The tool reads the forge values of the tool `git`. Before `Host *`, each
selected forge (`github`, `gitlab`, see [`git`](#git)) gets a block
`Host <forge>.com` with `IdentityFile ~/.ssh/<forge>.com.pub` and
`IdentitiesOnly yes`, and with `IdentityAgent`, the socket of the agent of the
forge: `<forge>_agent`, else the `ssh-agent` pick, else none. A `<forge>_agent`
that is not a selected tool that gives `ssh-agent` stops the sync and names
the candidates. `~/.ssh/github.com.pub` and `~/.ssh/gitlab.com.pub` always
ship: the `<forge>_auth_key` line of a selected forge, else only the header.
ssh reads the public key, and the agent holds the private key. No tool writes
a private key file.
`StrictHostKeyChecking` is `accept-new`. ssh refuses a `~/.ssh` folder that
other users can read, so `dir_perm` keeps it at mode 700.

- **Packs:** `base` (required)
- **Files:**
  - `~/.ssh/config` — template, format `text`, `dir_perm` `700`
  - `~/.ssh/config.identity` — template, `dir_perm` `700`
  - `~/.ssh/github.com.pub` — template, `perm` `644`, `dir_perm` `700`
  - `~/.ssh/gitlab.com.pub` — template, `perm` `644`, `dir_perm` `700`
- **Contributes to `git`:** the line `ssh` of `skill.lines` (the skill
  `git-identity`)
- **Runtime:** `~/.ssh/known_hosts`, `~/.ssh/known_hosts.old`. Thus the config
  repo links the synced files of `~/.ssh` one by one.
- **Question `user`:**
  [`macos/tools/ssh/tools.toml`](../../macos/tools/ssh/tools.toml)

### `starship`

starship prompt, its config and the fish and zsh init drop-ins. Each init runs
only in an interactive shell, and only when `starship` is on PATH. bash gets no
starship init.

- **Packs:** `base` (required)
- **Files:**
  - `~/.config/fish/conf.d/51-prompt.fish` — copy
  - `~/.config/starship.toml` — copy
  - `~/.config/zsh/02b-starship.zsh` — copy
- **Install:** `starship` (formula)

### `sublime-text`

Text editor for code, markup and prose, and the edit alias.

- **Packs:** `dev`
- **Files:** none
- **Install:** `sublime-text` (cask)
- **Mise sections:** `[mise.shell_alias]`

### `superfile`

superfile, the terminal file manager, and its config. superfile rewrites its
config, so the merge spec adds only the keys of bootstrap, and superfile owns
each other key. The spec owns the list `sidebar_sections` as a block, so its
order holds. The config previews code with bat and uses zoxide, so the tool
depends on `bat` and `zoxide`.

- **Packs:** `dev`
- **Depends:** `bat`, `zoxide`
- **Files:**
  - `~/Library/Application Support/superfile/config.toml` — merge
- **Install:** `superfile` (formula)

### `tailscale`

Tailscale (the formula; tailscaled runs as a root brew service) and its daemon
and upgrade tasks. Homebrew installs the formula from the Brewfile, and only
the daemon goes through
`brew services`, because tailscaled needs root for the utun interface and mise
has no root services on macOS. The App Store app is sandboxed and cannot run
the Tailscale SSH server, so the tool uses the formula. `updateall` runs
`tailscale:daemon`, which starts the daemon with
`sudo brew services start tailscale` only when tailscaled does not run,
because a start of a running daemon restarts it and drops the tunnel.
`upgrade:brew` runs `upgrade:tailscale` first. It stops the service, gives each
root-owned keg back to the user, so that `brew cleanup` can remove it,
upgrades the formula with `brew upgrade --formula tailscale`, runs
`brew cleanup tailscale` as the user and starts the service again. With no
upgrade available, it gives back and removes only the old kegs, and the daemon
continues to run.

- **Packs:** `essentials`
- **Files:** none
- **Tasks:**
  - `~/.config/mise/tasks/tailscale/daemon.py`
  - `~/.config/mise/tasks/upgrade/tailscale.py`
- **Install:** `tailscale` (formula)

### `taskexplorer`

Explore running tasks (processes).

- **Packs:** `essentials`
- **Files:** none
- **Install:** `taskexplorer` (cask)

### `telegram`

Telegram, from the Mac App Store. The task `cleanupTelegram` (also the shell
alias `cleanupTelegram`) quits Telegram, deletes the `telegram-*` cache files
larger than 1 MB in its App Store group container, and starts Telegram again.

- **Packs:** none
- **Depends:** `mas`
- **Files:** none
- **Tasks:**
  - `~/.config/mise/tasks/cleanupTelegram.py`
- **Install:** `747648890` (mas, `name = "Telegram"`)
- **Mise sections:** `[mise.shell_alias]`

### `testflight`

TestFlight, from the Mac App Store.

- **Packs:** `mobile-dev`
- **Depends:** `mas`
- **Files:** none
- **Install:** `899247664` (mas, `name = "TestFlight"`)

### `the-unarchiver`

The Unarchiver, from the Mac App Store.

- **Packs:** `essentials`
- **Depends:** `mas`
- **Files:** none
- **Install:** `425424353` (mas, `name = "The Unarchiver"`)

### `thebrowsercompany-dia`

Dia, the web browser of The Browser Company. It gives the feature `chromium`
of the tool `mise`: the executable of the Dia app, in the `appdir` of its
cask, else in `~/Applications`. Homebrew has no other channel of Dia.

- **Packs:** none
- **Files:** none
- **Contributes to `mise`:** `features.chromium.thebrowsercompany-dia`
  (`executable`)
- **Install:** `thebrowsercompany-dia` (cask)

### `touchid-sudo`

Touch ID for sudo (/etc/pam.d/sudo_local). Each macOS update writes
`/etc/pam.d/sudo` again, but `sudo_local` is the drop-in that it includes, and
it stays. The target is outside `$HOME`, so it is a `[mise.bootstrap.files]`
entry (mode `0444`, owner `root`, group `wheel`) that `mise bootstrap`
applies.

- **Packs:** `base` (required)
- **Files:** none
- **Mise sections:** `[mise.bootstrap.files]`

### `transporter`

Transporter, from the Mac App Store.

- **Packs:** `mobile-dev`
- **Depends:** `mas`
- **Files:** none
- **Install:** `1450874784` (mas, `name = "Transporter"`)

### `tree`

tree, the directory tree.

- **Packs:** `base` (required)
- **Files:** none
- **Install:** `tree` (formula)

### `uv`

uv through mise, with uv as the pipx backend. Each Mac task is a uv script, so
each Mac must have uv. Each `pipx:` tool installs through uv (`pipx.uvx`).
`UV_NO_MANAGED_PYTHON` and `UV_PYTHON_DOWNLOADS = "never"` stop uv from
downloading a Python of its own.

- **Packs:** `base` (required)
- **Files:** none
- **Install:** `uv` (mise, `version = "latest"`)
- **Mise sections:** `[mise.settings]`, `[mise.env]`
- **Version:** 2. The tool no longer sets `UV_NO_CACHE`, and an override
  cannot add a key. `migrations/2.py` deletes `UV_NO_CACHE` of
  `[overrides.mise.env]` of `macos.toml`. For a true value it first asks
  whether the Mac must keep the uv cache off: for a yes, the value goes to the
  own `[mise.env]`.

### `visual-studio-code`

Open-source code editor. The hidden task `upgrade:vscode`, which `updateall`
runs after `upgrade:brew`, installs and upgrades the extensions with one call of
`code --install-extension`. It sets `NODE_USE_SYSTEM_CA=1`, so `code` trusts the
certificates of the macOS keychain, for example the certificate of a company
proxy. When an extension fails, or when `code` is not on `PATH`, the task exits

1. An extension that is not in `extensions` stays installed.

- **Packs:** `base`
- **Files:** none
- **Tasks:**
  - `~/.config/mise/tasks/upgrade/vscode.py`
- **Defaults:** `extensions`, the extensions that `upgrade:vscode` installs.
  Each
  selected tool adds its own in `[contributes.visual-studio-code]`, and
  `extensions` of `[tools.visual-studio-code]` in `macos.toml` adds more.
- **Install:** `visual-studio-code` (cask)

### `vlc`

Multimedia player.

- **Packs:** `media`
- **Files:** none
- **Install:** `vlc` (cask)

### `vorssaint`

Menu bar toolkit with keep-awake, system monitor and volume mixer. The defaults
leave out the audio device priorities, the state of one Mac (mic mute devices,
update checks, window sizes), the onboarding and migration markers, and the
binary values (`radialMenuProfiles`, `shelfItems`) that mise cannot write.
Restart the app after `mise bootstrap` applies the defaults.

Your own settings go in the table
`[mise.bootstrap.macos.defaults."com.vorssaint.utils"]` of `macos.toml`. The
sync writes that table into `~/.config/mise/conf.d/zz-macos/mise.toml`. mise
reads that file after the folder of this tool, so a key of the table replaces
a default of the tool, and it can also add a key that the tool does not set.

The task `vorssaint:backup` writes that table from the live settings of the
app (`defaults export com.vorssaint.utils -`). It writes each key whose value
differs from the default of the tool
(`~/.config/mise/conf.d/vorssaint/mise.toml`), and each key that the tool does
not set. Thus a key of a new Vorssaint version gets into the table without a
change to bootstrap. The task skips:

- A key that matches a shell pattern of `backup_skip`: the state of one Mac,
  for example `hasOnboarded` or `*Window[XY]`.
- A value that mise cannot write: data, a date, a dictionary and a nested
  list. The task names each of these keys.

When a value of the table changes, the task writes the whole table again, and
it writes through the link of `macos.toml` into the config repo. It compares
the values, not the text, so it keeps the format that dprint gives the table. It
prints each new, changed and removed
key. The two comment lines of the table are inside it, right after its header:
an edit of `macos.toml` that needs the yq code (see
[`docs/design/cli.md`](../design/cli.md#the-layout-of-a-values-file)) can move a
comment above a header to above the header of an empty table before it. When
the comment is not right after the header, the task writes the table again, also
with no change of a value, and removes each moved comment line. When the app has
no settings, the
task changes nothing. After the first
weekly apply of the macOS defaults on a Mac, the weekly steps of `updateall`
run the task before the render and before
`mise bootstrap --only macos-defaults`, so that step does not write the old
values of `macos.toml` over a change made in the app. To back up the settings
at another time:

1. Change the settings in the app.
2. Run `mise run vorssaint:backup`.
3. Examine the diff of `macos.toml` in the config repo. If a new key is the
   state of one Mac, add its name to `backup_skip` of `[tools.vorssaint]` in
   `macos.toml`, run `mise run updateall:configs`, then run the task again.
4. Commit `macos.toml` in the config repo.

- **Packs:** `base` (required)
- **Files:** none
- **Tasks:**
  - `~/.config/mise/tasks/vorssaint/backup.py` (template)
- **Defaults:** `backup_skip`, the list of the shell patterns of the state
  keys. A list in `[tools.vorssaint]` of `macos.toml` adds its items.
- **Install:** `vorssaint` (cask)
- **Mise sections:** `[mise.bootstrap.macos]`
- **Compare:** in the bootstrap repository,
  `mise run vorssaint:diff <backup.plist>` compares a Vorssaint backup
  (Settings > Export) with the defaults of this tool. Add `--all` to also show
  the keys that only the backup has.

### `warp`

Rust-based terminal.

- **Packs:** `terminal`
- **Files:** none
- **Install:** `warp` (cask)

### `watch`

watch, which runs a command again and again.

- **Packs:** `base` (required)
- **Files:** none
- **Install:** `watch` (formula)

### `wget`

wget, the network downloader.

- **Packs:** `base` (required)
- **Files:** none
- **Install:** `wget` (formula)

### `whatsapp`

Native desktop client for WhatsApp.

- **Packs:** none
- **Files:** none
- **Install:** `whatsapp` (cask)

### `worktrunk`

worktrunk, a manager of git worktrees.

- **Packs:** none
- **Depends:** `git`
- **Files:** none
- **Install:** `worktrunk` (mise, `version = "latest"`)

### `xcode`

Xcode, from the Mac App Store.

- **Packs:** `mobile-dev`
- **Depends:** `mas`
- **Files:** none
- **Install:** `497799835` (mas, `name = "Xcode"`)

### `yq`

yq, the YAML processor.

- **Packs:** `base` (required)
- **Files:** none
- **Install:** `yq` (formula)

### `zed`

Multiplayer code editor.

- **Packs:** none
- **Files:** none
- **Install:** `zed` (cask)

### `zed-delta`

Multiplayer environment for coding with agents.

- **Packs:** none
- **Files:** none
- **Install:** `zed-delta` (cask)

### `zen`

Zen Browser. It does not give the feature `chromium`, because Zen is not
based on Chromium.

- **Packs:** none
- **Files:** none
- **Defaults:** `channel = ""`, the stable channel
- **Choices:** `channel`: `""`, `"twilight"`
- **Install:** `zen` (cask), or `zen@<channel>` with `channel`

### `zoxide`

zoxide, the fast directory jumper, its shell init and the cd alias. The alias
makes `cd` run `z`. The zsh init runs only in an interactive shell, and loads
before `02b-starship.zsh` of `starship`.

- **Packs:** `base` (required)
- **Files:**
  - `~/.config/fish/conf.d/52-zoxide.fish` — copy
  - `~/.config/zsh/02a-zoxide.zsh` — copy
- **Install:** `zoxide` (formula)
- **Mise sections:** `[mise.shell_alias]`

### `zsh`

zsh from Homebrew with zinit, its rc files and its drop-in folder
~/.config/zsh/. `~/.zshenv` and `~/.zshrc` each source each
`~/.config/zsh/*.zsh` file in name order, so an interactive shell sources each
drop-in two times. Other tools add their drop-ins to this folder (`homebrew`,
`mise`, `zoxide`, `starship`, `orbstack`), and `~/.zprofile` belongs to the
tool `mise`. `00-bootstrap.zsh` holds only the bootstrap variables, because
each other variable is in the `[env]` of mise; `GPG_TTY` is here because mise
evaluates its `[env]` in a subprocess, which has no terminal.
`00-bootstrap.zsh` adds `~/.local/bin` at the end of `PATH`, in the shell
config and not in `[env] _.path` of mise. The fzf-tab plugin of `98-zinit.zsh`
needs fzf, so the tool depends on `fzf`. The path `/opt/homebrew/bin/zsh` goes
to the `/etc/shells` block of the tool `homebrew`.

- **Packs:** `base` (required)
- **Stage:** `migrate`
- **Depends:** `fzf`, `homebrew`, `mise`
- **Files:**
  - `~/.config/zsh/00-bootstrap.zsh` — copy
  - `~/.config/zsh/98-zinit.zsh` — copy
  - `~/.config/zsh/99-zsh.zsh` — copy
  - `~/.zshenv` — copy
  - `~/.zshrc` — copy
- **Contributes to `homebrew`:** `shells`
- **Install:** `zinit` (formula), `zsh` (formula)
