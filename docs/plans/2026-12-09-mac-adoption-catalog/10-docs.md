# U10 — Docs

- **Read first:** `docs/setup/index.md` (the whole file), `docs/setup/tools.md`
  (the sections of `mise`, `git`, `ssh`, `1password`, `bitwarden`,
  `homebrew`, `bash`, `zsh`, `fish` and the six Chromium browsers, and the
  `CHROME_EXECUTABLE` paragraph, about :63-76), `docs/sync/migrate.md` (the
  Mac items, the newest is `M71`).
- **Lazy-load:** the vwf `docs-sync` skill
  (`/Users/virajpatel/Projects/github.com/virajp/claude-plugins/.dev-marketplace/plugins/vwf/skills/docs-sync/SKILL.md`),
  `docs/setup/migrate-dotfiles.md`, `docs/design/mac.md`,
  `docs/design/tools.md`, `macos/setup`, `CLAUDE.md`, `README.md`.

## Ruling

> D13: The user runs each command that runs mise bootstrap (bootstrap mac
> migrate, updateall) in a terminal and types the password; the files step
> (sudo_local, /etc/shells) and the user step (chsh) need it. The AI does the
> questions, writes macos.toml and examines the result.

> D15: For a used Mac: (a) after the first setup, the agent's shell runs
> export PATH="$HOME/.local/share/mise/shims:$HOME/.local/bin:$PATH"; (b) a
> Homebrew mise (brew list --formula mise) stays, and the AI tells the user
> to remove it after the curl mise works, because bootstrap removes nothing
> it did not install; (c) for each app in /Applications that a selected cask
> or mas package also installs, the user selects adopt or migrate; adopt
> writes [overrides.mise.bootstrap.packages."<key>"] appdir = "/Applications"
> (an App Store app can only be adopted: it keeps its mas package, or
> bitwarden gets build = "app-store"); migrate lets the sync install into
> ~/Applications, then the user removes the old copy in Finder; (d) the
> forge questions: which forges, the email, the auth key, the signing key,
> the match, the agent; the AI offers to add each key to the forge (gh
> ssh-key add, glab ssh-key add) only with the approval of the user; (e) the
> user turns on the SSH agent in the manager app; (f) the user runs the sync
> commands in a terminal (D13). The AI steps find the duplicates with
> commands; mac detect does not report them.

> D16: Item M72 of docs/sync/migrate.md and the update steps of
> docs/setup/index.md: email_github becomes github_email, email_gitlab
> becomes gitlab_email, signing_key becomes <forge>_signing_key of each
> selected forge, and the AI asks for <forge>_auth_key (often the same key).
> The old keys stay silently; only an empty email group stops the sync
> (D20 c).

> D1 to D12 of `index.json`: the feature picks, the contributions,
> CHROME_EXECUTABLE, the adopted browser path, the forge values, the agents,
> the git and ssh files, the scripts, bitwarden, /etc/shells.

> D19 (b) M72 removes an [overrides.mise.env] CHROME_EXECUTABLE that the old
> docs told the user to write; the chromium pick replaces it. (c) mise on
> PATH must be the curl mise (docs/design/mac.md, the mise check), so the
> user removes a Homebrew mise (brew uninstall mise) after the curl installer
> and before the first sync command; the AI gives the command.

> D20 (c): The Mac side has no unknown-key check, so an old signing_key or a
> hand-written [tools.ssh] identity_agent stays silently; only an empty email
> group stops the sync. M72 and the docs say so, and M72 tells the AI to
> remove the old keys. (d) U10 also edits the git-identity contributor row of
> docs/design/tools.md (about :764) for the bitwarden line.

> D22 (a): The verification grep of the old git keys runs only on
> docs/setup/, docs/sync/, docs/design/, CLAUDE.md and README.md; it finds only
> M72, the update steps and the older items of docs/sync/migrate.md.
> docs/plans/, docs/memory/ and docs/scratchpad/ are history and are not
> changed. (b) U10 also edits docs/design/mac.md:104-106 for D21.

> D23: When brew list --cask shows the cask, migrate is: the AI gives the
> user brew uninstall --cask <cask>, the user runs it, and the next mise
> bootstrap installs the app into ~/Applications. The data of the app in
> ~/Library stays. For an app that the user installed by hand, migrate stays:
> the user removes it in Finder. Adopt writes the appdir = "/Applications"
> override in both cases. User, 2026-12-10: '1, migrate is brew uninstall
> then reinstall'.

> D24 (b): U10 also edits docs/design/tools.md:610-611: the browsers,
> bitwarden, bash, zsh and fish contribute too. (c) The grep of the old git
> keys accepts the older items of docs/sync/migrate.md. (d) Lines
> /opt/homebrew/bin/<shell> outside the bootstrap block of /etc/shells are
> harmless duplicates; M72 and the update steps tell the AI to show them and
> to give the user one sudo command that removes them.

## Edits

1. Run `/vwf:docs-sync` over the branch delta and apply its findings, plus
   each `DOCS FALSIFIED:` line of U1 to U8.
2. **`docs/setup/index.md`** — the first adoption (Steps 1-7) and the update
   section get the AI steps of D13, D15 and D16, each at the step where the
   agent meets the case: the PATH export after the first setup; the
   Homebrew mise, which the user removes after the curl installer and
   before the first sync command (D19 c); the adopt-or-migrate question for each
   app (migrate of a Homebrew cask is
   `brew uninstall --cask <cask>` by the user, then the reinstall; of an app
   installed by hand, the user removes it in Finder, D23), with the
   commands that find the duplicates (`brew list --cask`, `mas list`, `ls
   /Applications`) and the Finder steps; the forge, key, match and agent
   questions and the approval before `gh ssh-key add` or `glab ssh-key add`;
   the agent setting of each manager app; the feature picks in
   `[tools.mise.defaults.features]`; the sync commands that the user runs
   in a terminal (and why: `sudo`). Item 4 of the update section (about
   :352-356): `CHROME_EXECUTABLE` now comes from the chromium pick.
3. **`docs/setup/tools.md`** — the sections of each changed tool: the new
   values, the contributions, the scripts, the wrapper, the `/etc/shells`
   block; the `CHROME_EXECUTABLE` paragraph (about :63-76).
4. **`docs/sync/migrate.md`** — item `M72`: the move of the git values
   (D16), the `[tools.mise.defaults.features]` picks when two or more tools
   give a feature, and the removal of the `[tools.ssh] identity_agent` or a
   `gpg.ssh.program` value that a user wrote by hand, if any, and an
   `[overrides.mise.env] CHROME_EXECUTABLE` (D19 b); old
   `/opt/homebrew/bin/<shell>` lines outside the bootstrap block of
   `/etc/shells`, with one `sudo` command for the user that removes them
   (D24 d).
5. **`docs/design/mac.md`**, **`docs/design/tools.md`** and
   **`docs/design/cli.md`** (the sample output of `mac questions`, about
   :558-560), the passage of `docs/design/mac.md` (about :104-106) that says
   `updateall` runs its other steps only when `updateall:configs` returns 0
   (D21: it also goes on after exit 1, D22 b), the list of the Mac tools that
   use
   `[contributes]` (`docs/design/tools.md:610-611`, D24 b), and the
   git-identity contributor row of `docs/design/tools.md`
   (about :764, add `bitwarden`, D20 d) — only a passage
   that names the old git keys, the ssh `identity_agent` contribution or a
   browser `CHROME_EXECUTABLE`.
6. **`CLAUDE.md`** — the `e2e/macostools` paragraph ("the git tool needs one
   email only", and the new cases of U8). **`README.md`** and
   **`docs/setup/migrate-dotfiles.md`** — only a passage that the change
   falsifies.

## Verification

- `mise x -- mise run code:format --all` and `mise x -- mise run code:lint
  --all` are green.
- `grep -rn 'email_github\|email_gitlab' docs/setup/ docs/sync/ docs/design/
  CLAUDE.md README.md` finds
  only the M72 item, the update steps and the older items of
  `docs/sync/migrate.md` (D24 c) that name the old keys.
- `grep -n 'M72' docs/sync/migrate.md docs/setup/index.md` finds the item and
  its reference.

## Guardrails

- Edit only the owned docs. Write in the style of the docs (ASD-STE100).
- Every user step that needs `sudo` or a password is a command or a Finder
  step for the user, never a command for the agent.

## Commit

`docs: the AI steps and the tools of the Mac adoption on a used Mac`
