# U5 — Docs

- **Read first:** `git grep -in 'backup' -- docs/design docs/setup README.md
  CLAUDE.md`; "`config`", "The JSON contract", "The TUI" and "The migration
  scripts" of `docs/design/cli.md`.

## Ruling

> D1: Config repo. The user does not call it a backup. The new names are: the
> key config_repo in macos.toml, the flag --config-repo of bootstrap mac
> migrate, the value root = "config-repo" in the catalog, the manifest rows
> @config-repo/<target>, and the variable CONFIG_REPO of macos/setup. Each
> message, comment, identifier, test and document says config repo too. The
> folder dotfiles/ of the clone keeps its name.

> D2: In the code that reads or migrates an old form (D3, D4, D5 and their
> tests), in the old steps macos/migrations/2.py and 3.py and their cases, in
> archived plans and in older records of docs/memory/. The real backups also
> keep their name: vorssaint:backup, backup_skip and vorssaint:diff,
> func:backup and func:zip, the temporary copy of setup-deps-swift.py, the
> .pulumi/backups/ line of the gitignore, and the sentence on telemetry of the
> otel-lgtm skill. The sentence of docs/design/cli.md that the engine makes no
> backup also stays, because it is about a copy of a file. The two paragraphs
> of migrate-dotfiles.md that say that the repo keeps the files as a backup
> get new words: the repo holds the files.

> D3: Each one stops with code 2 and gives the new name. A macos.toml at
> format 3 gives the stop of an old format first, with the hint to run
> bootstrap mac migrate. At format 4, the key backup gives: backup in <file>
> has the new name config_repo - rename the key. bootstrap mac migrate
> --backup gives: mac migrate has no flag --backup - use --config-repo.
> macos/setup does not read BACKUP_REPO: without CONFIG_REPO it asks for the
> repository, as today without the variable.

> D4: By the format step macos/migrations/4.py, so the Mac format is 4. The
> step renames the top-level key backup to config_repo on its own line, so the
> value, the comments and the order of the file stay. A form that is not one
> plain line gets the set of the new key and the delete of the old key: the
> value stays, and a comment on the lines of the old key can go. When both
> keys are there with the same value, the old key goes. When they differ, the
> step prints the item config-repo-both, whose key is config_repo: the
> question is which folder is the config repo, and the instruction is to write
> it in config_repo and to delete backup. The question also says that a keep
> of the item keeps config_repo. After a keep, the step removes backup. With
> no key backup, the step changes only the format. It writes format = 4 last.

> D5: manifest.Read reads a Mac row @backup/<target> as @config-repo/<target>,
> and the next sync writes the new form. So the sync still finds and removes
> the old files of the clone. The migration step does not touch the manifest.
> A target of the catalog or a repo row that starts with @config-repo is
> refused as @backup was. Each other rule on the word @backup stays as today,
> on the two sides: a target of the catalog and a repo row that start with it
> are refused, and in a Mac row @backup alone or as a later segment is
> refused. The one new thing is the read of the first segment of a Mac row.

> D6: Three kinds: config_repo, install.<key> with install.<key>.<property>,
> and tools.<tool>.<key>. Each names a key of macos.toml as the file writes
> it, with a segment that has a dot in double quotes. A longer path below a
> property is valid too, because a property can be a table. get also takes
> install and tools.<tool>, each the whole table. set and unset refuse install
> and name install.<key>, and they refuse tools.<tool> as on the repo side.
> Each other key is refused with: a key of the Mac is config_repo,
> install.<key> or tools.<tool>.<key>. The overrides, [mise.*], format,
> bootstrap_commit and [migrations] stay a hand edit.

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

> D13: Tools, Packs, Config and Detected, in this order, as on the repo side.
> The tab Config of the Mac has two groups. Config repo has the one row
> config_repo: e edits it, d unsets it, and n says Edit the row with e. Own
> packages has one row for each [install] entry of macos.toml, with e, n and
> d. The bottom pane, the marks, the review and the count of the changes work
> as on the repo side. The key m does nothing. This reverses the ruling of the
> plan 2026-12-29-tui-complete that the tab is for the repo side only.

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

> D15: A package that the user accepted on Detected shows as a new row in Own
> packages. e and d on it say Change it on the tab Detected, as for an
> accepted project. On Detected, a package whose key has an edit on the tab
> Config is refused with <key> is on the tab Config already, and the key a
> (accept all) skips it.

> D16: bootstrap mac config set or unset for each edit of the tab Config, and
> now also for each edit of a tool key on the tab Tools. The rules for the
> word -- and for a value that the command cannot read stay as they are.

## Edits

1. **`docs/design/mac.md`, `docs/design/tools.md`, `docs/design/cli.md`,
   `docs/setup/index.md`, `docs/setup/tools.md`,
   `docs/setup/migrate-dotfiles.md`** — the name config repo, the key, the flag,
   the variable, the rows of the manifest, and the Mac format 4 with its step.
   The section "The backup clone" of `mac.md` gets the name "The config repo",
   and each link to it changes.
2. **`docs/design/cli.md`** — `bootstrap mac config` in the table of the
   commands, in "`config`" and in "The JSON contract"; the tab Config of the
   Mac, Detected (D15) and `Same as:` (D16). Remove each passage that says that
   there is no `mac config`, or that the tab is for the repo side only.
3. **`README.md`** — the row of `bootstrap mac <command>`.
4. **`CLAUDE.md`**, below its bootstrap section — the newest Mac format is 4,
   the commands of the engine, and the descriptions of the tests of `e2e/mac`,
   `e2e/macostools` and `e2e/migrations`.
5. **`docs/memory/decisions/2026-12-30-config-repo-and-mac-config.md`** — D1 to
   D16, with the reversal of D13 and the rejected alternatives, in the form of
   the newest record of that folder. It names the old record
   `2026-12-29-tui-does-each-job.md`, and does not edit it.
6. Run `vwf:docs-sync` over the delta of the run, with each `DOCS FALSIFIED:`
   line. Return a QUESTION for a passage outside `owns`.

## Verification

- `git grep -in backup -- docs/design docs/setup README.md CLAUDE.md`: each hit
  is a real backup or an old form of D2 to D5.
- `git grep -in 'no .mac config' -- docs/design README.md` finds no line.
- `mise x -- mise run code:format --all` and
  `mise x -- mise run code:lint --all` are green.

## Guardrails

- Do not edit a plan folder, an older record of `docs/memory/`, or the
  bootstrap section of `CLAUDE.md`.
- Write STE100 text, wrapped at 80 columns.

## Commit

`docs: the config repo and bootstrap mac config`
