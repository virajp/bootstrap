# U2 — The rules of core and bootstrap mac config

- **Read first:** `cli/internal/core/config.go`; `cli/internal/cli/values.go`;
  `repoOnly`, `takesJSON`, `jsonCommands`, `argsOf` and the flags of
  `cli/internal/cli/cli.go`; `ReadMacos` of `cli/internal/values/values.go`;
  the own entries of `cli/internal/values/install.go`.
- **Lazy-load:** `StateOf`, `ConfigKeys` and `CommandText` of
  `cli/internal/core/effect.go`; `Plan` of `cli/internal/core/plan.go`;
  "`config`" and "The JSON contract" of `docs/design/cli.md`.

## Ruling

> D3: Each one stops with code 2 and gives the new name. A macos.toml at
> format 3 gives the stop of an old format first, with the hint to run
> bootstrap mac migrate. At format 4, the key backup gives: backup in <file>
> has the new name config_repo - rename the key. bootstrap mac migrate
> --backup gives: mac migrate has no flag --backup - use --config-repo.
> macos/setup does not read BACKUP_REPO: without CONFIG_REPO it asks for the
> repository, as today without the variable.

> D6: Three kinds: config_repo, install.<key> with install.<key>.<property>,
> and tools.<tool>.<key>. Each names a key of macos.toml as the file writes
> it, with a segment that has a dot in double quotes. A longer path below a
> property is valid too, because a property can be a table. get also takes
> install and tools.<tool>, each the whole table. set and unset refuse install
> and name install.<key>, and they refuse tools.<tool> as on the repo side.
> Each other key is refused with: a key of the Mac is config_repo,
> install.<key> or tools.<tool>.<key>. The overrides, [mise.*], format,
> bootstrap_commit and [migrations] stay a hand edit.

> D7: A new config file MacValues of core, for the keys of macos.toml that are
> not of a tool: the paths ["config_repo"] and ["install", <key>, ...]. Its
> file is macos.toml, the same as ToolValues on the Mac, and its keys have no
> word before them. ToolValues stays the file of the tools.* keys, so each
> rule on the path of a tool stays as it is. The Mac side permits MacValues
> and ToolValues, and the repo side refuses MacValues. The CLI and the TUI use
> the same rules.

> D8: A set of install.<key> takes a JSON object and writes the whole entry. A
> set of install.<key>.via or .version takes a text, and a set of each other
> property takes JSON when the text is JSON, else the text. After the edits,
> core examines each entry that an edit names: when its via is mise and it has
> none of version, path, prefix and ref, core adds version = "latest", as an
> accept on the tab Detected does. mise refuses a file with an entry that has
> none of them. This is also true after an unset of version and in the TUI. An
> entry that has two or more of the four is refused with code 2:
> [install."<key>"] in <file> has version and path - mise takes only one of
> version, path, prefix and ref, so set the whole entry. Then macos.toml must
> pass the reader of the sync, which wants a via and refuses requires_found.
> The via of each entry that a set names must be mise or an installer that a
> selected tool declares, else code 2 with the message of the sync. A via that
> is a template is not examined here: the sync does it. An unset of
> install.<key> removes the entry, and an [install] table that is then empty
> goes. An unset of a property removes only that property, so an unset of via
> is refused by the reader.

> D9: The same as an edit by hand. set takes a text that is not empty, writes
> the key as given, and examines no folder: the sync does. When the file had
> another value, set also prints: the links of $HOME into <old value> stop the
> next sync - it names each one, replace it by hand. A second line says: the
> link that holds macos.toml must point to the new folder, and the new folder
> must have the file. The sync makes each other link again when it is gone.
> The sync then stops with code 2, before any change, as today. In the TUI,
> the plan runs this check, so Apply writes nothing. One exception: the plan
> reads macos.toml from a temporary folder, so it does not see the link that
> holds macos.toml. When this is the only link, Apply writes the key through
> it, as an edit by hand does, and the sync then stops and names the link.
> unset removes the key, and the links stay.

> D10: The envelope of config get. config_repo and install.*give the value of
> the file with the source file, else null with the source default, and need
> no catalog. A tools.* key gives the merged value with its source, as on the
> repo side, with the derive scripts of the Mac side. It never fetches. The
> Mac has no environments and no projects: tools.<tool>.env and
> tools.<tool>.projects are not keys for get, set and unset, and the whole
> table of a tool has neither. The hint of a wrong tool key names files, the
> questions and the defaults.

> D11: bootstrap mac config show prints macos.toml and takes no name of a
> file. get and show take --format, and all four take --json. The word of the
> envelope is mac config get, mac config set, mac config unset or mac config
> show, and contract lists these four. The version of the contract stays 1.
> set and unset write the change and then say: run bootstrap mac sync to apply
> it. No config command runs a sync. Three hints of the Mac have an own text
> only because there was no command. They now name bootstrap mac config set
> tools.<tool>.<key> <value>, in the words of the repo side: sync --answer,
> the questions with no answer, and MissingPickLine. Each other hint that
> names a table of macos.toml stays: the two of mac detect, and the stop of
> the sync on a missing pick, which has one text for both sides. As on the
> repo side, these commands take --clone and no --no-bootstrap.

> D12: Each of the four commands stops with code 2. With no file: <file> is
> not there, with the hint run bootstrap mac migrate. With an older format:
> the stop of the sync for that format, with its hint. With the key backup at
> the new format: the error of D3, also for get and show. Another problem of
> the file does not stop get and show, as on the repo side. A pending tool
> step does not stop them, as on the repo side.

> D14: A new row asks for the key, then for via and version. via has the
> choices of core: mise and each installer that a tool that is selected after
> the change list declares. The note of version says: for a mise tool, for
> example latest. The form of an entry of the file also has one field for each
> other property that the entry has, with the type of its value. A property
> that the entry does not have is a job for bootstrap mac config set or for a
> hand edit. key and via are necessary. A key that a row has already is
> refused. When the via of an entry is not one of the choices, for example a
> template, the field shows it as one more choice, and an Accept that keeps it
> changes nothing in the via. The rules of core then decide on the edit, as
> for the command.

## Edits

1. **`cli/internal/core/config.go`** — the config file `MacValues` (D7) in
   `word`, `pathOf`, `Key`, `Check`, `kind`, `set`, `unset`, `check` and
   `configEdits`, with the rules of D8 and D9. `BadConfigKey` gives the hint of
   the side. In a plan, `MacValues` reads and writes the text of `macos.toml`,
   as `ToolValues` does, before the items. The rule of the via runs at the end,
   on the tools that are selected after the change list.
2. **`cli/internal/core/`** — `env` and `projects` are no tool keys on the Mac
   (D10). `StateOf`, `ConfigKeys`, `CommandText` and `ToolTables` accept
   `MacValues`. A function gives the vias of D14 for a set of selected tools.
3. **`cli/internal/values/install.go`** — the message for a via that no tool
   declares, and its rule, are one function that the sync and `core` call.
4. **`cli/internal/cli/`** — `bootstrap mac config get|set|unset|show` with D6
   and D9 to D12: the side, the usage line, the error texts with
   `mac config`, `contract`, and the merge of `get` with `macos.Derive`. The
   catalog of a `set` or `unset` is the one of the Mac side. The three hints of
   D11 are in `cli.go`, `plandata.go` and `core/picks.go`: correct their tests
   in `cli/` and in `e2e/mac/pick_test.go`, and the golden screen
   `review-picks.golden` of the TUI, which shows the third hint.
5. **Tests of `cli/`** — the tables of `config_test.go`, the CLI cases (each
   key form, each refused key, each verb with `--json` and `--format`, no file,
   an old format) and the list of `contract`. Two tests expect today that
   `mac config` is not a command: `contract_test.go` and `cli_test.go`.
6. **`e2e/mac/`** — cases with the real engine: `set` and `unset` of
   `config_repo`, of an own package (whole and one property) and of a tool key,
   with the text of the other lines of the file unchanged; a via that no
   selected tool gives (code 2, no change); a change of `config_repo` with links
   (the note, then a sync with code 2 that changes nothing); `get` of a default,
   of a derived value and of a value of the file; and `show`.

## Verification

- `mise x -- go -C cli test ./...` is green.
- `mise x -- go test -timeout=30m ./e2e/mac/ ./e2e/repo/config/` is green.
- `mise x -- mise run code:lint --all` is green.

## Guardrails

- The repo side does not change: each case of `e2e/repo/config` stays as it is.
- Do not edit `cli/internal/tui/`, except `review-picks.golden`: U3 owns it. The
  package must compile, and its tests stay green.
- Do not edit a document: return a `DOCS FALSIFIED:` line.
- `get` never fetches the clone.
- No test writes the real `~/.config/bootstrap` or `~/.cache/bootstrap`: set
  `HOME`, and `BOOTSTRAP_CACHE` or `XDG_CACHE_HOME`.
- The engine names no tool. `mise` and `git` are permitted.

## Commit

`feat: bootstrap mac config reads and changes macos.toml`
