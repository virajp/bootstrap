# U1 — The name config repo and the Mac format 4

- **Read first:** `git grep -il backup -- . ':!docs'`, then each hit;
  "The migration scripts" of `docs/design/cli.md`; `macos/migrations/3.py` and
  `repo/migrations/_migrate.py`; `e2e/migrations/testdata/mac-3/`.
- **Lazy-load:** "The backup clone" of `docs/design/mac.md`.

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

## Edits

1. **`macos/migrations/4.py`** — the step of D4, in the form of `3.py`
   (header, `# MISE` lines, `_migrate.finish()`), with mode 755. It writes only
   `macos.toml`.
2. **`e2e/migrations/testdata/mac-4/`** — the cases: an old file with comments
   around the key, an old file with the key in a form that is not one plain
   line, both keys with the same value, both keys that differ (the item, and the
   same with a keep), an
   old file with no key, and a file that is new already.
3. **`cli/internal/macos/macos.go`** — `Format = 4`. The package scan stays at
   `scanFormat = 3` of `cli/internal/core/migrate.go`: a run from format 2 to
   4 scans, and a run from format 3 to 4 does not. Add a test for the second.
4. **`cli/internal/values/values.go`** — `ReadMacos` reads `config_repo` with
   the rule of `backup` (a string that is not empty), and gives the error of D3
   for `backup`. `macosKeys` has the new name. `ReadMacosSelection` reads
   `config_repo`, else `backup`, because it reads an old file before a step.
5. **`cli/internal/cli/`** — the flag `--config-repo` with its help and usage
   line, the error of D3 for `--backup`, and `tuiStart`, which reads
   `config_repo`, else `backup`, of a file that waits for its step.
6. **`cli/internal/manifest/`** — D5, with a test that reads an old row and
   one that writes the new row.
7. **`cli/internal/source/`** — `root = "config-repo"` and the first segment
   `@config-repo`. The value `backup` gets the message of each wrong value, and
   a target that starts with `@backup` stays refused (D5).
8. **The other uses in `cli/internal/`** — the identifiers, the comments and
   the messages, for example `the config repo <path> is not a folder - set
   config_repo in macos.toml to your clone, or remove the key`, the word
   `config repo:` before a conflict, and `(no config_repo in macos.toml)`.
   Rename `macos/backup.go`, `macos/backup_test.go` and
   `manifest/backup_test.go`: the new base name is `config_repo`.
9. **`macos/tools/{claude,fish,gh,git,mise,ssh}/tools.toml`** — the value of
   `root`, the comments and the descriptions. In the task
   `vorssaint-backup.py.tmpl`, only the comment on the link of `macos.toml`
   changes.
10. **`macos/setup`** — `CONFIG_REPO`, `--config-repo` and the texts.
11. **`macos/fixtures/` and `macos/examples/macos.toml`** — `format = 4` in each
    values file, and the new name. The fixture tool `backupfile` gets the name
    `configrepofile`, its file the name `notes/config-repo.txt`, and the fixture
    config `backup-target` the name `config-repo-target`.
12. **Tests of `cli/`, `e2e/mac/` and `e2e/macostools/`** — the new name,
    `format = 4` for a present Mac file, and the golden files. A case of
    `e2e/mac` runs `mac migrate` on a file at format 3 with `backup` and an old
    manifest row `@backup/…`, then a sync: the key and the row have the new
    name, and the file of the clone stays. A second case takes the tool away
    first: the sync removes the file of the clone.

## Verification

- `mise x -- go -C cli test ./...` is green.
- `mise x -- go test -timeout=30m ./e2e/mac/ ./e2e/macostools/
  ./e2e/migrations/` is green.
- `git grep -in backup -- cli macos e2e`: each hit is one of the cases of D2 or
  D3 to D5. List the files with a hit in the report.
- `git grep -n 'BACKUP_REPO\|"--backup"\|root = "backup"' -- macos` finds no
  line.
- `mise x -- shellcheck macos/setup` is green.

## Guardrails

- Do not edit `macos/migrations/2.py`, `3.py` or a case of `mac-2` and `mac-3`.
- Do not edit a document or `CLAUDE.md`: return a `DOCS FALSIFIED:` line.
- Do not run `bootstrap mac sync`, `mac migrate` or `updateall` on this Mac
  outside a test with its own `HOME`. A test of the Mac side sets
  `BOOTSTRAP_CACHE` or `XDG_CACHE_HOME` to a temporary folder: `HOME` alone is
  not enough.
- The engine names no tool (`TestEngineNamesNoTool`).
- Do not change the behavior of the links or of the sync: only the name.

## Commit

`feat: the clone of the Mac files has the name config repo`
