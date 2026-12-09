# Plan — The catalog and the AI steps of the Mac adoption on a used Mac (2026-12-09)

## Goal

After this plan lands, `bootstrap mac` can adopt a Mac that already has
Homebrew, a Homebrew mise and apps. `git` gets one set of flat values for
each forge (GitHub, GitLab), with at least one forge, an auth key, an
optional signing key, a match rule and an agent. `ssh` writes a `Host` block
and a public key file for each forge. The `mise` tool owns the feature picks
(`chromium`, `ssh-agent`) and `CHROME_EXECUTABLE`; the Chromium browsers,
`1password` and `bitwarden` contribute to the features, and the two managers
examine their agent socket at each sync. `homebrew` owns the `/etc/shells`
block. `docs/setup/index.md` gives the AI each step that the user must do by
hand: the sync commands in a terminal (`sudo`), the adopt-or-migrate choice
for each app in `/Applications`, the removal of old copies and of a
Homebrew mise, and the forge keys.

This is plan 2 of 2: it requires `docs/plans/2026-12-09-mac-adoption-engine`
and the engine release that the user cuts by hand after it (D14, K1). The
rulings of 2026-12-09 are in the memory file
`project-mac-adoption-existing-mac.md` and in `decisions` of `index.json`.

No recorded decision is reversed.

## Facts the survey established

The line numbers are of `main` at `66f8110`.

- **git** (`macos/tools/git/`): the questions `name`, `email_github` (group
  `email`), `email_gitlab` (group `email`) and `signing_key`.
  `identity.tmpl` always writes the GitHub and GitLab includeIf lines
  (hasconfig https, hasconfig ssh, `gitdir:<projects_dir>/<host>/`) and one
  global `signingkey`. `config.tmpl` has `commit.gpgsign = true` (about
  :77-78), `gpg.format = ssh` (:89-90) and `[gpg "ssh"] program` from
  `.config.gpg.ssh.program` (:92-95). `projects_dir` comes from `.all.cli`.
- **ssh** (`macos/tools/ssh/`): `config.tmpl` has the contributed
  `includes`, `Include ~/.ssh/config.local`, and one `Host *` block with
  `IdentityAgent` from the contribution `identity_agent`.
  `config.identity.tmpl` holds only `User <user>`.
- **1password**: `[contributes.ssh] identity_agent` and `[contributes.git]
  gpg.ssh.program`; the package `"brew-cask:1password" = { appdir =
  "/Applications", version = "latest" }`; the question `ssh_vault`.
- **bitwarden**: only `"brew-cask:bitwarden" = "latest"`. The cask installs
  the `.dmg` build (`bit-Bitwarden-2026.11.0-universal.dmg`); `mas info
  1352778147` is Bitwarden. The Bitwarden docs: the socket of the `.dmg`
  build is `~/.bitwarden-ssh-agent.sock`, of the App Store build
  `~/Library/Containers/com.bitwarden.desktop/Data/.bitwarden-ssh-agent.sock`;
  the setting is Settings > App settings > Enable SSH agent; Bitwarden ships
  no signing program.
- **Chromium browsers**: `google-chrome`, `brave-browser`, `microsoft-edge`,
  `opera` (channel templates), `thebrowsercompany-dia` and `comet` (fixed
  paths) each set `[mise.env] CHROME_EXECUTABLE` below `${HOME}/Applications`.
  `firefox` and `zen` set none.
- **Shells**: `bash`, `zsh` and `fish` have `[mise.dotfiles]
  "/etc/shells/brew-<shell>" = { line = "/opt/homebrew/bin/<shell>" }`; mise
  "writes dotfiles as the user running it and never uses `sudo`", so these
  lines fail without root. `[bootstrap.files]` "retries a change with root
  privileges", and with `block` and `id` keeps the other lines. "When
  several config files declare the same path, the most local declaration is
  used as a whole". `touchid-sudo` already has a `[bootstrap.files]` entry
  (`/etc/pam.d/sudo_local`).
- **mise**: `[env] VAR = false` unsets a variable. A `brew-cask` package
  accepts `appdir` (it does not move an installed app) and `adopt`; the
  `mise` tool sets `[bootstrap.brew] adopt` and
  `MISE_BREW_CASK_OPT_APPDIR = "$HOME/Applications"`.
- **The example and the tests**: `macos/examples/macos.toml` `[tools.git]`
  (about :107-115) has `email_github`, `email_gitlab`, `name` and
  `signing_key`, and selects six Chromium browsers. `e2e/macostools`:
  `testGitEmail` (about :449-482), `driftAllowed`, the `ssh_vault` case.
- **ssh-keygen**: `ssh-keygen -Y sign` gets the agent from `SSH_AUTH_SOCK`,
  not from `IdentityAgent`, so an agent needs its own signing program.
- **The docs that this folder falsifies:** `docs/setup/index.md` (the first
  adoption and the update, item 4 at about :352-356), `docs/setup/tools.md`
  (the tool sections and the `CHROME_EXECUTABLE` paragraph at about
  :63-76), `docs/sync/migrate.md` (a new item `M72`; the newest is `M71`),
  `CLAUDE.md` (the `e2e/macostools` paragraph).

## Unit contract

Every unit prompt carries, in order: its ruling quoted from this plan, its
owned paths plus "touch nothing outside this list", the facts section, the
plan's shared files, and the return block below. A unit never bumps a version,
never runs a generator, never edits a doc, never adds a dependency the plan
does not list, never commits. A unit deletes with plain `rm`, never `git rm` —
it stages nothing. A unit never writes a lock file — the file a package
manager or a toolchain manager writes to pin what it resolved — with Write,
Edit, `sed` or a script: a lock file changes only as the output of the CLI
that owns it, the command the stack's package-manager conventions name, and
the unit keeps what that CLI wrote. A unit whose manifest change moves a lock
file lists that lock file in its `owns` beside the manifest.

A unit returns exactly this block and nothing else — no file contents, no diff:

    CHANGED: <path> — <one line>            (one per file)
    DECIDED: <what> — <why>                 (choices made inside scope, or none)
    DOCS FALSIFIED: <path> — <passage>      (reported, never edited; or none)
    QUESTION Q<n>: <the question, readable alone>
    OPTIONS Q<n>: <option 1, the recommendation> — <consequence> | <option 2> — <consequence> [| <option 3> | <option 4>]
    WHY Q<n>: <path:line or plan section> — <why the plan does not decide it>

The three QUESTION lines repeat per question, `n` counting from 1 in the
block, with two to four options; a block with no question carries the one
line `QUESTION: none`. A question is a point the plan does not decide and the
unit cannot settle inside its scope; the unit never proceeds on an
assumption.

A unit completes every edit that does not depend on an answer, never builds on
a part an answer can change, then returns all its open questions in one block.
Its edits stay uncommitted in the worktree. The orchestrator asks the user,
records each answer in `decisions`, and resumes the unit with the question ids
and answers; the resumed unit applies them and returns the whole block again.

## Out of scope

- Any change to the engine code of `cli/`: the engine folder owns it (D14).
  U11 changes only the testdata golden (D19 d).
- A smaller `base` pack: the user ruled that only `git` needs rework.
- `mac detect` reports of duplicates: the AI steps find them (D15).
- Removal of an app or of a Homebrew mise by bootstrap: bootstrap removes
  nothing it did not install; the user removes it.
- The test on the Mac of the user: a hand step after this folder lands.

## Parked

- The TUI defaults screen
  (`docs/memory/gaps/2026-12-09-tui-defaults-screen-parked.md`).
- The categories and the first category script, for example the default
  browser (`docs/memory/gaps/2026-12-09-category-defaults-parked.md`).
- Forge hosts other than `github.com` and `gitlab.com`, and more than one
  account on a forge (`docs/memory/gaps/2026-12-09-more-forges-parked.md`).
- The security key provider model (macOS native Secure Enclave, FIDO2) and
  Secretive (`docs/memory/gaps/2026-12-09-key-providers-parked.md`).

## Launch

This folder is already committed and pushed on the branch it was planned on, so
the run's worktree — cut from the integration branch — can see it.

Run in a fresh context — a fresh session, or a runner that `all` dispatches —
whichever kind the plan is:

/vwf:execute docs/plans/2026-12-09-mac-adoption-catalog

or let the queue pick it, by priority:

/vwf:execute next

or run every runnable plan, highest priority first:

/vwf:execute all
