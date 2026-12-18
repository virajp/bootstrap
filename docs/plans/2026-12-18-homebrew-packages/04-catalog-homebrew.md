# U4 — Catalog: the homebrew, mise and mas tools

- **Read first:** every owned file that you edit, top to bottom, before editing.
  Read the "Task scripts" and "Task output" sections of `CLAUDE.md` before you
  change a task. Read `docs/design/tools.md` ("Scripts", the input of an
  `after` script) before you write a script.
- **Lazy-load:** `macos/tools/1password/scripts/default-ssh-agent` (a model of
  a Mac script), `e2e/macostools/inventory_test.go` (a model of a script
  test), `cli/internal/misegen` (how `.all_packages` looks, as U1 left it).

## Ruling

D1: "Homebrew installs them, not mise, because mise bootstrap packages is
unreliable. The homebrew tool renders one Brewfile from the selected tools.
updateall installs and upgrades through brew bundle, and removes with brew
bundle cleanup each formula or cask that the Brewfile does not list."

D2: "Yes, move mas too, no cleanup for mas."

D4: "Automatic cleanup on each updateall. upgrade:brew runs brew update, then
brew bundle install --upgrade --file ~/.config/brewfile, then brew bundle
cleanup --force --formula --cask --tap --file ~/.config/brewfile. No opt-in
flag."

D6: "The homebrew tool ships scripts/before, which runs brew bundle install
--file ~/.config/brewfile."

D7: "Leave vscode extensions alone: no --vscode in the cleanup. [...] The
hand-run task brew:casks goes away, because upgrade:brew does its work."

D8: "The Brewfile template writes tap "<user>/<repo>", trusted: true for each
brew-tap: key (with the url as the second argument when given) and for each
tap that a full name of a brew: or brew-cask: key needs
(brew:virajp/tap/claude-status needs virajp/tap), each tap once. trusted: true
is necessary, because Homebrew does not load a tap that it does not trust."

D9: "The homebrew tool ships scripts/check, which the Mac sync already runs.
It stops the sync when /opt/homebrew/bin/brew is not an executable file, and
its message names the official installer: /bin/bash -c "$(curl -fsSL
https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"."

D10: "The Brewfile starts with cask_args appdir: "~/Applications", adopt:
true. [...] (Homebrew expands ~ in a cask directory option [...]). A brew:<name>
key
gives brew "<name>". A brew-cask:<name> key gives cask "<name>"; a table value
with appdir gives cask "<name>", args: { appdir: "<appdir>" }. A mas:<id> key
gives mas "<name>", id: <id>, where <name> is the name key of a table value,
else the id. A version string has no effect [...]. The lines are sorted by
kind (tap, brew, cask, mas, then the vscode lines of today) and by key."

D15: "both scripts read the brew path from BOOTSTRAP_BREW, with
/opt/homebrew/bin/brew as the default
(${BOOTSTRAP_BREW:-/opt/homebrew/bin/brew}).
Only the two scripts and their tests name it."

D18: "homebrew adds [kinds."brew-tap:"] with kind = "Homebrew tap", note =
"the next upgrade:brew removes it when no listed package needs it." and rank =
0, below brew: (1) and brew-cask: (2). The brew: and brew-cask: notes become
"the next upgrade:brew uninstalls
it."; the mas: note stays."

## Edits

1. **`macos/tools/homebrew/files/.config/brewfile`** — The template renders,
   in this order, from `.all_packages` (U1) and the `vscode` lines of today:
   1. The header comment of today, changed to say that the file lists each
      package of the selected tools and of `macos.toml`.
   2. `cask_args appdir: "~/Applications", adopt: true`. The appdir is the
      value of `HOMEBREW_CASK_OPTS` of this tool, so the `before` script works
      before mise activates.
   3. One `tap "<user>/<repo>", trusted: true` line for each tap: each
      `brew-tap:<user>/<repo>` key (a table value with `url` gives
      `tap "<user>/<repo>", "<url>", trusted: true`), and each `<user>/<repo>`
      of a `brew:` or `brew-cask:` key with three `/`-separated parts. Each tap
      once, sorted.
   4. One `brew "<name>"` line for each `brew:<name>` key, sorted.
   5. One `cask "<name>"` line for each `brew-cask:<name>` key, sorted; a table
      value with `appdir` adds `, args: { appdir: "<appdir>" }`.
   6. One `mas "<name>", id: <id>` line for each `mas:<id>` key, sorted by id;
      `<name>` is the `name` key of a table value, else the id.
   7. The `vscode` lines of today, only when `.all_packages` has the key
      `brew-cask:visual-studio-code` (D10), so the init render of the first
      setup lists no extension.
      Quote each string with `data.ToJSON`, as the `vscode` lines do. A key with
      no known prefix (for example a `[mise.tools]` key) gives no line.
2. **`macos/tools/homebrew/scripts/before`** (new, mode 755) — A bash script
   in the form of the other Mac scripts. It runs
   `"${BOOTSTRAP_BREW:-/opt/homebrew/bin/brew}" bundle install --file
   "$HOME/.config/brewfile"` and
   exits with its code. It reads no stdin value that it needs.
3. **`macos/tools/homebrew/scripts/check`** (new, mode 755) — When
   `${BOOTSTRAP_BREW:-/opt/homebrew/bin/brew}` is not an executable file, it
   prints one line in
   the form of the other check scripts: Homebrew is missing, install it with
   `/bin/bash -c "$(curl -fsSL
   https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"`,
   then run the sync again; and it exits with the code that stops the sync.
   Else it prints nothing and exits 0. Read `docs/design/cli.md` ("The
   scripts", the `check` row) for the codes and the output form.
4. **`macos/tools/homebrew/tasks/upgrade-brew.py`** — The steps, each a
   `print_subheader` under the one header: `brew update --force`; the
   `upgrade:tailscale` step of today; `brew bundle install --upgrade --file
   <HOME>/.config/brewfile`; `brew bundle cleanup --force --formula --cask
   --tap --file <HOME>/.config/brewfile`. A failed step stops the task with its
   code (the cleanup does not run after a failed install). Remove the three
   `mise bootstrap packages` calls, `MISE_IGNORED_CONFIG_PATHS` and the
   commented-out lines of `brew:casks`, autoremove and cleanup. Change the
   `# MISE description` to name the Brewfile.
   D24: "upgrade:brew declares # USAGE flag "--no-cleanup"; with it, it
   still runs brew update and brew bundle install --upgrade, prints one
   print_warn line that it skipped the cleanup because the sync reported
   errors, and runs no cleanup."
   4a. **`macos/tools/homebrew/scripts/inventory`** — D5: "The inventory of
   homebrew gives full names (brew list --cask --full-name; brew leaves prints
   the full name of a tap formula)". Change `brew list --cask` to
   `brew list --cask --full-name`. The short-name match against a catalog key
   stays; a line with no catalog key becomes `brew:<full name>` or
   `brew-cask:<full name>`. Add a case to `TestInventoryHomebrew`: a fake
   `brew list --cask --full-name` line `user/tap/thing` gives
   `brew-cask:user/tap/thing`.
5. **`macos/tools/homebrew/tasks/brew-casks.py`** — `rm` it.
6. **`macos/tools/homebrew/tools.toml`** —
   - Remove the `[tasks."brew/casks.py"]` entry.
   - The top comment, `description` and `summary`: Homebrew installs the
     packages of each tool from the Brewfile; the tool has the check and the
     `before` script.
   - The skill line: "Homebrew: each package is a key of `[packages]`: a
     formula is `brew:<name>`, a cask is `brew-cask:<name>` and a tap is
     `brew-tap:<user>/<repo>`. `upgrade:brew` installs the Brewfile and
     uninstalls each formula, cask and tap that it does not list."
   - `[kinds."brew:"]` note: "the next upgrade:brew uninstalls it.";
     `[kinds."brew-cask:"]` note: the same. Add `[kinds."brew-tap:"]` with
     `kind = "Homebrew tap"`, `note = "the next upgrade:brew removes it when
     no listed package needs it."` and `rank = 0`.
   - `[mise.bootstrap.files."/etc/shells"]` and its comment stay.
7. **`macos/tools/mas/tools.toml`** — `[mise.bootstrap.packages]` becomes
   `[packages]` with `"brew:mas"`. The skill line adds that `upgrade:brew`
   installs each `mas:` app and never uninstalls one. The `[kinds."mas:"]` note
   stays. The header comment at 1-2 ("The [mise.*] tables become ...") goes
   when no `[mise.*]` table is left. The header of `scripts/inventory:2` says
   that `mac detect` and `mac migrate` run it.
8. **`macos/tools/mise/tools.toml`** — `[mise.bootstrap.packages]` becomes
   `[packages]` with `"brew:ca-certificates"` and its comment. The comment at
   7-8 ("The [mise.*] tables (usage, ca-certificates and the system
   aliases)") no longer names ca-certificates. `[runner]` does
   not change: `mise bootstrap --yes` still writes the files, the user and the
   macOS defaults.
9. **`macos/tools/mise/files/.config/mise/config.toml`** — Remove
   `[bootstrap.brew] adopt = true` (35-36) and `MISE_BREW_CASK_OPT_APPDIR`
   (45), with their comments.
10. **`macos/tools/mise/tasks/updateall.py`** — The comment at 85
    (`[bootstrap.packages]`), the comment at 96 and each
    other comment or help text that says that `mise bootstrap` or
    `upgrade:brew` installs the packages through mise: Homebrew installs them
    through the Brewfile in `upgrade:brew`. The command at 151 does not change.
    The `--no-bootstrap` help of `tasks/updateall-configs.py` (12 and the
    `USAGE` line at 32): "skip the before scripts and the mise bootstrap of a
    first setup" (D6).
    D24: when `updateall:configs` exits 1 (`configs_failed`), the call of
    `upgrade:brew` (139-148) passes `--no-cleanup`. D28: a format 2
    `macos.toml` makes `updateall:configs` exit 2; the `else` branch at 108-110
    already stops `updateall` before `upgrade:brew`, so it does not change.
11. **`macos/tools/mise/files/.claude/skills/mac-setup/references/conventions.md:12-13`**
    — "A package that no tool of bootstrap has goes in the own `[packages]`
    table of `macos.toml` (a formula, cask, tap or App Store app), or in
    `[mise.tools]`." Change each other passage of the `mac-setup` skill that
    names `[mise.bootstrap.packages]`.
12. **`macos/examples/macos.toml`** — `format = 3`.
13. **`e2e/macostools/**`** —
    - `testInit` (417-451) runs `mac migrate --yes --no-bootstrap` on a file
      with no `format`. After D5 that migrate runs the package scan, which
      runs the real `homebrew` and `mas` inventory scripts. Put a fake `brew`
      and a fake `mas` first on PATH, as `TestInventoryHomebrew` and
      `TestInventoryMas` do, each with a fixed list (one key of a selected
      tool, one key of a catalog tool that the case does not select, one
      unknown key). Assert the result: the catalog key selects its tool, the
      unknown key is in the own `[packages]`, and the file is `format = 3`.
      The case never reads the Homebrew or App Store apps of the Mac that
      runs the test.
    - `testChromeExecutable`: the override is
      `[overrides.packages."brew-cask:google-chrome"] appdir = ...`.
    - `testRender`: the example renders; add an assertion that the rendered
      `~/.config/brewfile` has `cask_args`, a `tap ..., trusted: true` line for
      `virajp/tap`, one `brew`, one `cask` and one `mas` line of the example
      selection, and no line with `brew:`, `brew-cask:`, `brew-tap:` or `mas:`.
    - A new case for `scripts/check` of `homebrew`, run directly with a
      scratch `HOME`: without `/opt/homebrew/bin/brew` the test cannot remove
      the real file, so the script reads the path from `BOOTSTRAP_BREW` when it
      is set (D15); the case sets it to a missing path (stop, the
      `curl` line in the output) and to an executable fake (exit 0, no
      output).
    - A new case for `scripts/before` with `BOOTSTRAP_BREW` at a fake `brew`
      that logs its arguments: the log is `bundle install --file
      <HOME>/.config/brewfile`, and a fake that exits 3 gives exit 3.
    - Each other case that names `[mise.bootstrap.packages]` or
      `format = 2`: the new names.

## Verification

- `mise x -- mise run code:format --all` exits 0 (the unit gate).
- `mise x -- go test ./e2e/macostools/` exits 0.
- `mise x -- go test ./e2e/mac/` exits 0.
- `rg -n 'mise bootstrap
  packages|mise\.bootstrap\.packages|bootstrap\.brew|\[bootstrap\.packages\]'
  macos/tools`
  finds nothing.
- `test ! -e macos/tools/homebrew/tasks/brew-casks.py`.
- `test -x macos/tools/homebrew/scripts/before && test -x
  macos/tools/homebrew/scripts/check`.
- `mise x -- mise run code:lint:06-shellcheck
  macos/tools/homebrew/scripts/before macos/tools/homebrew/scripts/check`
  exits 0.

## Guardrails

- Do not touch the `tools.toml` of another tool: U3 owns them.
- Do not touch `cli/**`, `macos/fixtures/**` or `e2e/mac/**`. When an
  `e2e/macostools` case needs an engine change, return a QUESTION.
- The `BOOTSTRAP_BREW` variable is a test hook of the two scripts only; no
  other file names it.
- Each task follows "Task output" of `CLAUDE.md`: one header, subheaders, no
  success line in a leaf.
- Delete with `rm`, never `git rm`.

## Commit

`feat: install the Mac packages with brew bundle from the homebrew Brewfile`
