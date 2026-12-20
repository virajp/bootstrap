DECISION 2026-12-19 ★5 | repo:bootstrap, cli/, repo/tools/, macos/tools/ |
one `[install."<key>"]` table with `via` = `mise`, `formula`, `cask` or `mas`
says how each tool installs, on the repo side and the Mac side; Homebrew
installs, upgrades and removes the Mac formulas, casks and App Store apps from
one Brewfile | reverses the rule of `docs/design/cli.md` that each tool
installs only through mise, and the ruling of
`docs/memory/decisions/2026-12-15-zz-repo-pins.md` that own `[tools]` stay in
`zz-repo` and that `bootstrap migrate` moves nothing | alt rejected: Mac-only
tables, a fixed via list in the engine, the old `[kinds]` prefix model,
`mise bootstrap packages`

# One `[install]` table and the Brewfile

The user settled this in the interview of
`docs/plans/2026-12-19-install-and-migrations` (D1 to D6, D22 to D28, D33,
D43 to D49) and in its run (D50 to D68). The plan carries the backlog items
B34 and B32. The migration scripts of the same plan have their own record:
`docs/memory/decisions/2026-12-19-migration-scripts.md`.

## The reason

The Mac packages had their own table and their own key prefixes
(`brew:`, `brew-cask:`, `mas:`), and the repo side had `[mise.tools]` and
`[mise_env.<env>.tools]`. `mise bootstrap packages` installed the Mac packages,
and the user found it not reliable. The user said: "I want a single form so
that things become easy for anyone reading them".

## The rulings

- **D1, one table.** `[install."<key>"]` with `via = "mise" | "formula" |
  "cask" | "mas"` replaces the old mise tool table, the old Mac package table
  and the old tap table, on both sides. The key is the native name. Each other
  property passes through (`version`, `envs`, `requires_found` and each native
  mise option for `mise`; `appdir` for a cask; `name` for `mas`).
- **D2, the tool reference.** The entries stay in the tool. A removed tool
  drops its entries from the Brewfile and the mise config, and the cleanup of
  `upgrade:brew` uninstalls its formulas and casks.
- **D3, own entries.** The own entries go in the own `[install]` of
  `macos.toml`, and in the own `[install]` and `[install_env.<env>]` of
  `.config/bootstrap/tools.toml`. The engine writes the repo own entries into
  `conf.d/zz-install/` (`own_install_folder` of the `mise` tool).
  `conf.d/zz-repo/` keeps only `[env]` and `[settings]`: the check script of
  `mise` refuses each `[tools]` key, and the format step 4 moves it.
- **D4, D47, the overrides and the identity.** `[overrides.install."<key>"]`
  and `[overrides.install_env.<env>."<key>"]` change an entry of a selected
  tool. `via` is fixed. An entry is its key and its via together. An own Mac
  entry wins over a tool entry with the same key and via.
- **D5, one environment.** `[install_env.<env>."<key>"]` replaces
  `[mise_env.<env>.tools]`. The Mac side refuses it with code 2.
- **D6, D23, the installers.** `via = "mise"` is the one frame value of the
  engine. A tool declares each other via in `[installers.<via>]` (`kind`,
  `rank`, `note`): `homebrew` declares `formula` and `cask`, and `mas`
  declares `mas`. No repo tool declares one, so the repo side has only
  `mise`. The templates read `.install.<via>`.
- **D22, D63, the taps and the strings.** A key with two slashes names its
  tap, and the Brewfile trusts the tap. `tap_url` gives a URL that is not the
  default. The Brewfile writes each value as a single-quoted Ruby string, and
  a `mas` key that is not all digits stops the render.
- **D24, D28, the Brewfile.** `upgrade:brew` runs `brew bundle install
  --upgrade`, then `brew bundle cleanup --force --formula --cask --tap`. The
  cleanup keeps the App Store apps and the VS Code extensions. With
  `--no-cleanup` (from `updateall` when `updateall:configs` exits 1), no
  cleanup runs. The task `brew:casks` goes away.
- **D25, D26, the first setup.** The `before` script of `homebrew` installs
  the Brewfile in the first setup. Its `check` script stops the sync when
  Homebrew is not installed, and names the official installer.
- **D27, D43, D49, the package scan.** `bootstrap mac migrate` runs the
  inventory scripts after the move to format 3, or for a new file. Each
  installed entry of a catalog tool offers the tool; each other entry goes
  into the own `[install]`, so the first cleanup removes nothing. An inventory
  prints entries with a key and a via. The homebrew inventory reads all
  leaves.
- **D33, D45, collisions.** Two selected tools with the same key and via on
  one side stop the catalog check. An own repo key that a selected tool also
  ships stops the sync with the fix `use [overrides.install."<key>"]`.
- **D67, the scope.** The key and the via identify an entry across the scopes
  `[install]` and `[install_env.<env>]`. An own repo entry in either scope with
  the key and the via of an entry of a selected tool in either scope stops the
  sync with code 2 (D68 limits it to overlapping environments), and the fix
  names the override of the scope of the tool entry. Thus a new catalog entry
  needs no migration step for a moved
  `zz-repo` pin.
- **D68, the overlap.** The D67 stop counts a tool entry only when its
  environments overlap the environments of the own entry (`[install]` with no
  `envs` has each environment, `envs = [...]` narrows it, and
  `[install_env.<env>]` has `<env>`). An own entry that does not overlap
  stays and installs, so an owner can install a key in an environment that
  the tool entry does not cover.
- **D46, the trust.** The Brewfile is the one source of Homebrew trust. The
  cleanup resets the trust store. `trusted = true` on an entry trusts it.

## Rejected

- D1: `[brew.formulas]` and `[brew.casks]` in `macos.toml` only; a top-level
  `[packages]` table on the Mac side only; a table for each installer.
- D2: only the entries of `macos.toml` count, with no tool reference.
- D3: own repo tools stay in `zz-repo` `[tools]`.
- D4: overrides that can change `via`; no overrides.
- D5: an `envs` property on `[install]` only.
- D6: a fixed via list in the engine; the `[kinds]` prefix model.
- D22: a separate entry with `via = "tap"`.
- D24: `mise bootstrap packages`; a cleanup only by hand.
- D25: no before script; all packages in the first setup.
- D27: no scan; a scan only by hand.
- D28: a cleanup after each sync.
- D33: the later tool wins.
- D43: keep the `brew:`, `brew-cask:` and `mas:` prefixes in the inventory.
- D45: the own repo entry wins, as on the Mac side.
- D46: read the trust store before the cleanup and keep each trust added by
  hand.
- D47: one key, one entry on a side.
- D67: keep the scope in the identity, so that an own env entry wins with no
  message.
- D68: stop in each scope, and tell the owner to change the tool selection.
- D49: `brew leaves --installed-on-request`, which lets the first cleanup
  remove an orphan dependency.
- D63: an engine check of the `mas` key, which names a tool in the engine.
