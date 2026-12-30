DECISION 2026-12-30 ★4 | repo:bootstrap, tree:cli/internal, tree:macos | the
clone that holds the files of the Mac is the config repo, and a person changes
the values of `macos.toml` with `bootstrap mac config` and in the tab Config of
`bootstrap mac tui` | alt rejected: the word backup in the engine, an alias for
the old key, a tab Config for the repo side only, a sync after each set

# The config repo, `bootstrap mac config` and the tab Config of the Mac

The user ruled this in the plan interview of `docs/plans/2026-12-30-mac-config`
on 2026-12-30, and D19 during the run. The full rulings are in the `index.json`
of that plan folder.

The user found no tab Config in `bootstrap mac tui`, and does not call the clone
a backup.

## The name

- **Config repo (D1).** The new names are the key `config_repo`, the flag
  `--config-repo` of `mac migrate` and `root = "config-repo"` in the catalog.
  The manifest rows are `@config-repo/<target>`, and the variable of
  `macos/setup` is `CONFIG_REPO`. The folder `dotfiles/` of the clone keeps its
  name.
- **Where the word backup stays (D2).** It stays in the code that reads or
  migrates an old form, and in the old steps 2 and 3. It also stays in older
  records and archived plans. A real backup, for example `vorssaint:backup`,
  also keeps it.
- **The old key and the old flag stop with code 2 (D3),** and the message gives
  the new name. `macos/setup` does not read `BACKUP_REPO`.
- **The Mac format is 4 (D4).** `macos/migrations/4.py` renames the key on its
  own line, so the value, the comments and the order stay. Two keys with two
  values give the item `config-repo-both`. A keep of it keeps `config_repo`.
- **The manifest (D5).** The engine reads an old Mac row `@backup/<target>` as
  `@config-repo/<target>`, and the next sync writes the new form. The step does
  not touch the manifest.

## `bootstrap mac config`

- **The keys (D6)** are `config_repo`, `install.<key>` with its properties, and
  `tools.<tool>.<key>`. Each other key of `macos.toml` stays a hand edit.
- **The rules are in `core` (D7).** `MacValues` is a config file of `core` for
  the keys that are not of a tool. `ToolValues` stays the file of the
  `tools.*` keys. The CLI and the TUI use the same rules.
- **An own package (D8, D19).** With `via = "mise"` and none of `version`,
  `path`, `prefix` and `ref`, the engine adds `version = "latest"`. Two or more
  of the four stop with code 2. D19 limits this stop to a package with
  `via = "mise"`, because only mise has the limit of one. The `via` of a
  set must be `mise` or an installer of a selected tool. The sync examines a
  `via` that is a template.
- **A change of `config_repo` (D9)** is the same as an edit by hand. The command
  tells that the old links stop the next sync, and it moves nothing. In the TUI,
  the plan runs the check, except for the link that holds `macos.toml`.
- **`get` (D10)** gives the envelope of `config get` and never fetches. The Mac
  has no `env` and no `projects` of a tool.
- **`show`, the flags and the hints (D11).** `show` prints `macos.toml`. No
  config command runs a sync. Three hints of the Mac now name
  `bootstrap mac config set`. The version of the JSON contract stays 1.
- **No file, an old format or the old key (D12)** stop the four commands with
  code 2.

## The tab Config of the Mac

- **Two groups (D13):** Config repo and Own packages. The tab Tools has the keys
  of the tools.
- **The form of an own package (D14)** has `via`, `version` and each other
  property that the package has.
- **The tab Detected (D15).** An accepted package shows as a row, and changes
  only on Detected. Detected refuses a package with an edit on the tab Config.
- **`Same as:` (D16)** shows `bootstrap mac config` for each edit, also for a
  key of a tool.

## The reversal

D13 reverses a part of D2 of the plan `2026-12-29-tui-complete`. The tab Config
was for the repo side only, because the Mac has no `repo.toml`, `releases.toml`
or `packs.toml`. The old record is `2026-12-29-tui-does-each-job.md`. The
reason: `config_repo` and the own packages had no way in the TUI.

The rules are in `docs/design/mac.md` ("The config repo", "The format steps")
and `docs/design/cli.md` ("`mac config`", "The tab Config of the Mac").

## The rejected alternatives

- **The word backup in the engine, and a new word only in the documents (D1).**
  The user asked for the new name everywhere.
- **A change of the old steps (D2).** A step changes an old form, and its cases
  compare each byte.
- **An alias for the old key (D3).** Two names for one thing stay for a long
  time.
- **A rename in the engine with no format step (D4).** A change of the structure
  of a values file is a step.
- **A change of the manifest by the step (D5).** The engine owns this file, and
  a run that stops after the step leaves a manifest that the old engine cannot
  use.
- **A first segment for the file (D6).** The Mac has one values file.
- **The new keys in `ToolValues` (D7).** Many places read the second segment of
  its path as the name of a tool.
- **A list of permitted properties (D8).** The installers of the catalog decide
  what a property does.
- **The stop for each package, whatever its `via` (D19).**
- **A refusal while links are there, a move of the links, or a key that is only
  shown (D9).** The sync already protects the files.
- **The values of `env` and `projects` (D10).** The reader of `macos.toml`
  refuses `env`, and no Mac tool reads `projects`.
- **A sync after each `set` (D11).** The repo side does not do it.
- **An empty answer of `get` for an old file (D12).** A file at format 3 has the
  old key, so the answer is wrong.
- **A group for the keys of the tools (D13).** The tab Tools has them.
- **A field for each property of each installer (D14).** The engine does not
  know them.
- **One list for the tabs Config and Detected (D15).** An accepted package is an
  item of the change list, and an edit is an edit of a file.
- **No line for a key of a tool (D16).** The command is there now.
