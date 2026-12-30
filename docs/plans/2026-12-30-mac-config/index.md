# Plan — The config repo, bootstrap mac config and the tab Config of the Mac (2026-12-30)

## Goal

The clone that holds the files of the Mac has the name **config repo**
everywhere. A person can read and change `config_repo`, the own packages and the
keys of the tools on the Mac, with `bootstrap mac config` and in the tab Config
of `bootstrap mac tui`.

The user tested 8.0.0 and found no tab Config in `bootstrap mac tui`. The user
then ruled that the clone is not a backup, and must not have that name anywhere.

One ruling reverses, by D13: the tab Config is for the repo side only (the plan
`2026-12-29-tui-complete` and the record
`docs/memory/decisions/2026-12-29-tui-does-each-job.md`).

**CAUTION:** After the landing and before the next release, the Mac commands
of 8.0.0 stop with an error, because 8.0.0 does not know
`root = "config-repo"`. This is also true for `updateall` and for `macos/setup`
on a new Mac. They change no file. A person cuts the release directly after the
landing. The user knows this.

## Facts the survey established

All facts are of `main` at `a4ae6be`.

- **The old name.** `git grep -il backup` finds about 70 files outside
  `docs/plans/` and `docs/memory/`. D2 names the ones that keep the word.
- **Read of the key.** `ReadMacos` and `ReadMacosSelection` of
  `cli/internal/values/values.go` read it. `tuiStart` of
  `cli/internal/cli/init.go` reads the plain TOML, because the file can wait
  for its step. `Plan` writes it for `mac migrate`.
- **The format.** `Format` of `cli/internal/macos/macos.go` is 3. The sync, the
  write commands and `ReadRaw` stop on an older format before they read a key.
  `scanDue` is `from < scanFormat && res.Format >= scanFormat`.
- **The links.** The sync links each synced file of `$HOME` into
  `<clone>/dotfiles/`. A link to another place is a conflict: code 2, before any
  change, one line for each link.
- **The rules of config.** `cli/internal/core/config.go` has the rules for the
  CLI (`SetConfig`, `UnsetConfig`) and for the TUI (`List.Config` in `Plan`,
  `CheckList` and `StateOf`). The code reads `Path[1]` of a `ToolValues` edit
  as the name of a tool in many places of `core` and `tui`.
- **On the Mac.** `config` is in `repoOnly` of `cli/internal/cli/cli.go`.
  `StateOf` gives the state with no change on the Mac. The keys `env` and
  `projects` are no default and no question of a Mac tool.
- **Own packages.** `AddPackage` writes `via`, and `version = "latest"` for a
  mise tool. `schema.OwnInstallMessages` examines the shape of an entry, and
  `values/install.go` examines the via at the sync.
- **The tab.** `configGroups` of `cli/internal/tui/config.go` has the groups of
  the repo side, and most functions of the tab read this list.
- A test of the Mac side must set `BOOTSTRAP_CACHE` or `XDG_CACHE_HOME` to a
  temporary folder. `HOME` alone is not enough.

## Out of scope

- `[overrides.*]`, `[mise.*]`, `format`, `bootstrap_commit` and `[migrations]`
  in `mac config` and in the tab: a hand edit, as the user ruled.
- A move of the files or of the links to a new config repo (D9).
- A rename of the folder `dotfiles/` or of the repository `macos-setup`.
- A release. A person cuts it later.
- A sync or a migration of a real Mac.

## Parked

- The own documents of the repository `macos-setup` call the clone a backup:
  `docs/memory/gaps/2026-12-30-macos-setup-docs-config-repo-parked.md`.

## Launch

This folder is on `main`. Run it in a fresh context:

/vwf:execute docs/plans/2026-12-30-mac-config
