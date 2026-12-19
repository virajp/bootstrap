# Plan — One [install] table, Homebrew packages, and migration scripts for bootstrap and each tool (2026-12-19)

## Goal

After this plan lands, one `[install."<key>"]` table, with `via` = `mise`,
`formula`, `cask` or `mas`, says how each tool installs, on the repo side and
the Mac side. Homebrew installs, upgrades and removes the Mac formulas, casks
and App Store apps from one Brewfile. All migrations run as tested, idempotent
Python scripts: format steps of bootstrap (`repo/migrations/`,
`macos/migrations/`) and version steps of each tool. The engine runs them in a
scratch copy, and stops with exit code 6 and a ready prompt when a decision is
necessary. `oldform` and `docs/sync/migrate.md` go away.

The framing: backlog items B34 (Homebrew installs the Mac packages) and B32
(a version for each tool), redesigned in one interview on 2026-12-19. It
replaces the plan `docs/plans/2026-12-18-homebrew-packages`, which stopped at
wave 1 and is archived as not run (D41).

**Reversals** (D40): each tool installs only through mise
(`docs/design/cli.md:56-57`); own `[tools]` stay in `zz-repo` and migrate moves
nothing (`docs/memory/decisions/2026-12-15-zz-repo-pins.md`); `oldform` and
`migrate.md` hold the migration knowledge; B32 Q4 to Q7 were open.

## Facts the survey established

Read 2026-12-19 on `main` at 6967d85. Paths are relative to the repository
root.

### The catalog

- **Repo side:** 31 of 36 `repo/tools/*/tools.toml` have `[mise.tools.*]`,
  43 entries: python 4, github 3, rust 3, go 2, kotlin 2, linter 2, mise 2,
  node 2, the others 1. Options: `version` 43, `envs` 38 (always
  `["dev","ci"]`; not on doppler, fnox, git, pre-commit, pulumi),
  `requires_found` 5, `minimum_release_age` 2, `allow_builds` 1,
  `allow_low_downloads` 1, `asset_pattern` 1, `profile` 1.
- **Repo `[mise_env.dev.tools]`:** 6 entries: `go:golang.org/x/tools/gopls`
  (go:63), `http:jdtls` (java:22), `http:kotlin-lsp` (kotlin:39, with
  `platforms`), `github:virajp/bootstrap` (mise:128),
  `npm:typescript-language-server` (node:90, `requires_found`),
  `aqua:rust-lang/rust-analyzer` (rust:61). `[mise_env.<env>.settings]` (mise
  133 and 141, swift 42) is not an install table and stays.
- **Mac side:** 99 tools have `[mise.bootstrap.packages]`, 104 keys: `brew:`
  41 (with `brew:mas` of the mas tool), `brew-cask:` 38, `mas:` 24, and one
  template key (bitwarden:23 gives `mas:1352778147` or `brew-cask:bitwarden`
  from `.config.build`). Six keys take `@<channel>` from `.config.channel`
  (brave-browser, firefox, google-chrome, microsoft-edge, opera, zen, each at
  line 15). One table value: 1password:28
  `{ appdir = "/Applications", version = "latest" }`.
- **Mac `[mise.tools]`:** 11 tools, 12 entries (1password-cli, codeburn,
  dprint, gcloud, mise with usage and github:virajp/bootstrap, node, pre-commit,
  python, ruby, uv, worktrunk). No Mac `[mise_env]`.
- **Taps:** `[mise.bootstrap.brew.taps]` in claude-status, orca and sill; each
  URL is the default GitHub URL of its name. No Go code reads it; it passes
  through the `bootstrap` devonly section of the mise render.
- **`[kinds]`:** homebrew:22 `"brew:"` (rank 1), homebrew:27 `"brew-cask:"`
  (rank 2), mas `"mas:"` (rank 2), mise:46 `"[mise.tools]"` (rank 1).
- **`.packages` readers:** six `[contributes.mise.features.chromium.*]
  .executable` templates read `index .packages "brew-cask:<name>[@channel]"`
  and its `appdir`: google-chrome:21, microsoft-edge:21, brave-browser:21,
  opera:22, comet:15, thebrowsercompany-dia:15. No repo template reads it.
- **homebrew tool:** `tools.toml` (kinds, `[mise.env]` HOMEBREW_* with
  `HOMEBREW_CASK_OPTS=--appdir=~/Applications`, the brew alias through fnox,
  the `/etc/shells` block, `[files]`); `tasks/brew-casks.py` (hidden, `brew
  bundle install --upgrade` and `cleanup --casks --vscode`);
  `tasks/upgrade-brew.py` (`mise bootstrap packages prune`, `upgrade`, `apply
  --update` at 53-72); `scripts/inventory` (45 lines);
  `files/.config/brewfile` (only vscode lines today).
- **mas tool:** `[kinds."mas:"]`, `"brew:mas"`, `scripts/inventory` (`mas
  list`).
- **mise tool (Mac):** `tasks/updateall.py:151` runs
  `mise bootstrap --skip macos-defaults,packages`; `files/.config/mise/
  config.toml` has `[bootstrap.brew] adopt = true` and
  `MISE_BREW_CASK_OPT_APPDIR`.
- **Examples:** `repo/examples/monorepo/tools.toml:32,35`
  (`[overrides.mise.tools.node]`, `[overrides.mise_env.ci.tools.node]`),
  `repo/examples/repo-submodules/backend/tools.toml:30`,
  `repo/examples/repo-submodules/iac/tools.toml:26`. `macos/examples/
  macos.toml` has no install table.
- **Mac fixtures with old tables:** `macos/fixtures/repo/tools/{fmlaback,
  pkgtool,appcmd,chantool}/tools.toml`, `macos/fixtures/config/override-env/
  macos.toml:3`, `fmlaback/scripts/inventory:15`.

### The engine: the install reads (U2)

- `source/manifest.go:77-87` (`MiseTool`, `MiseEnvTool`), 121-155 (`Mise`,
  `MiseEnv`, `MiseOrder`, `Kinds`), 334-418 (parse of `[mise.tools]` and
  `[mise_env]`), 543 `PinsMise`, 580 `miseOrder` (key order makes the mise
  depends: the new table must keep the file order), 599-630, 776-873 (kinds).
- `source/check.go:27,143-148` `MiseOwner`; 300-336 messages; 473-542
  `macosRules` (the Mac top-level key list); 554, 578 kinds.
- `values/contrib.go:109-114` (`ctx["packages"]`), 204-279 (`Packages`,
  `liftMerge`, `MiseOverridesOf`); `values/merge.go:33-36`; `values/
  values.go:183-208,273,360-373`; `repo/rules.go:77-88,274-310`;
  `schema/schema.go:525-567`.
- `misegen/templates.go:11-159` (`se_lift`, `overridesTemplate`,
  `miseTemplate`); `generate.go:57,155-251,284-458,518,615-640`
  (`packageShape`); `extend.go:11-160`; `misegen.go:112-284`.
- `core/packages.go` (423 lines: `Table`, `expr`, `packageKeys`,
  `installedPackages`, `toolKeys`, `scanMac`, `KindOf`); `core/
  detect.go:99-105,241-257`; `core/plan.go:1301-1306`; `cli/select.go:214,265`;
  `tui/tools.go:473,510-512`, `tui/review.go:434-480`, `tui/detected.go`;
  `cli/lsp.go:42-43,61,97-111`; `macos/scripts.go:33-70`, `repo/
  scripts.go:61-90`, `macos/macos.go:337,341,570,609,615`.
- `source/notools_test.go`: `frameTools` (:35), `exempt` (oldform.go,
  folder.go, :43), allow lists (:48-73), `kindPrefixes` (~:180, forbids the
  words brew, brew-cask and mas). `formula` and `cask` are no tool name today.
- About 24 unit-test files, 26 golden files (`misegen/testdata/golden/`
  macos-package-key-*, macos-override-*, macos-own-config*, macos-mise-env-*;
  `selection/testdata/` macos-values-*, repo-old-keys), and 11 e2e files name
  these tables.

### The engine: migration today (U1, U5, U6, U8)

- **Formats:** repo `schema.Format = 3` (`schema/schema.go:22`,
  `values.Format` at `values/values.go:25`); Mac `oldform.Format = 2`
  (`oldform/packs.go:16-21`); a literal `format = 2` in `tablesOf`
  (`packs.go:256-259`).
- **Repo 1 to 2** (`MigrateRepo`, `oldform.go:203-279`): the pack tables of the
  frozen `packs-v2` (`packs.go:145-299`; members with `default = true`, nested
  `pack:<x>`, the depends; no table for a tool that has one, is missing,
  `selectable = false`, `root_only` in a submodule, or a non-required member
  of `base`); delete `[packs]` and each `[tools.X]` that the clone lacks
  (except `macos-setup`); `commit_scopes`, `[branch.*]`, `worktree_files`,
  `[claude.plugins.*]`; `[overrides.gitignore]` (remove lines become
  `[tools.git.files.".gitignore"]` entries, add lines go into `.gitignore`);
  top-level `extensions` into `.vscode/extensions.json` (JSONC, hujson).
  Unknown pack: `fail.Missing`, exit 3 (`packs.go:183-186`).
- **Repo 2 to 3** (`SplitRepo`, `folder.go:43-195`, caller `core/
  plan.go:923-970`): fold `.config/bootstrap.overrides.toml`; branch tables
  must be `main` or `develop` and exist (else code 2); `core_branches` from the
  existing branches (none: code 2); `repo.toml` (`[branches.*]` with `landing`
  from `Landing`, `folder.go:231-244`; `[commits]`; `[worktree]`;
  `[members.*]` with `type`); `tools.toml` (`[overrides.tools.*]`);
  `formatFirst`, `toolsHead`; the manifest copy; the old files removed; the
  folder written atomically. Old file and folder both: code 2 (`core/
  core.go:170-171`).
- **Mac 1 to 2** (`MigrateMac`, `oldform.go:284-323`): pack tables without
  `env`; `[tools.macos-setup]` into `[tools.mise]`; `config_path` to top-level
  `backup`; a new file with a header and `format = 2` (`core/plan.go:820-827`).
- **Not values steps, run on each migrate:** `taskMoves` (`core/
  plan.go:976-991`, `oldform/tasks.go`), `renameWorktree` (`core/
  plan.go:1117-1165`, `oldform/rename.go`), `dropCopies` and `knownCopies`
  (`core/plan.go:999-1005`, `oldform/copies.go`).
- **Wiring:** `cli/init.go:18-36,98-258` (`finish`, dry run, consent,
  `--answer`); `core.MigrateNeeded` (`core/plan.go:1221-1252`); sync runs
  migrate first (`cli/cli.go:861-901`); `core.Apply` with restore
  (`core/apply.go:60-130,212-219`); exit codes `fail/fail.go:17-23` (0, 1, 2,
  3 Missing, 4 Terminal, 5 Network); envelope `contract/contract.go`.
- **Tests:** unit `oldform_test.go` (8), `folder_test.go` (5), `core/
  migrate_test.go` (6), `rename_test.go` (5), `taskmoves_test.go` (4),
  `copies_test.go` (7), `tasks_test.go` (13); e2e `e2e/repo/migrate/
  migrate_test.go` (`TestMigrateOldForm` 8, `TestMigrateFormat2` 5,
  `TestMigratePacks` 5, `TestMigrateNew` 9), `b2_test.go` (`TestOldKeys` 5),
  `values_test.go:222`, `e2e/repo/detect/selection_test.go:93`,
  `e2e/repo/config/config_test.go:353,661`; Mac `e2e/mac/sync_test.go:199,
  ~212`, `commands_test.go:120-181`.
- **Script runner:** `scripts/scripts.go:259-294` runs only `bash <path>` from
  `tools/<tool>/scripts/`. `projects.RunReaders` (`projects/
  readers.go:53-110`) runs a Python reader through its shebang with the runner
  exec prefix: the model for D18. `BOOTSTRAP_BIN` (`cmd/bootstrap/
  main.go:21-26`), `BOOTSTRAP_CLONE` (`core/clone.go:145`),
  `BOOTSTRAP_VALUES` (`core/plan.go:415`).
- **tomledit** (`tomledit/tomledit.go`): `Set` :276, `Delete` :416,
  `EnsureTable` :480, `Decode` :646; it refuses `[[x]]`, dotted keys and an
  inline table on the path (callers fall back to yq through `format.YQ`).
- **zz-repo check:** `repo/tools/mise/scripts/check` (318 lines, bash, yq, jq;
  loop at :101, catalog read :121-160, messages :293-311); `e2e/repo/config/
  zzrepo_test.go` (36 refuse and 17 permit cases).

### The old M items of `docs/sync/migrate.md`

The file has 76 items, M1 to M76. Classes: D fully deterministic, P a
deterministic part and a question, A AI only, E done by `oldform` or the sync,
X obsolete. Home: a tool name means the catch-up step of that tool (D15,
D37); `repo-4` and `mac-3` mean the new format step. M42 is listed E because
its file moves are `taskMoves` of `oldform`; the other parts are items.

| Item | Class | Home                    | Trigger, in short                                                                                   |
| ---- | ----- | ----------------------- | --------------------------------------------------------------------------------------------------- |
| M1   | P     | repo-4                  | `.config/gist-sync/`, `_scripts/gist-sync`, old `setup/configs`                                     |
| M2   | P     | mise                    | old `setup/deps/*` and `setup/pnpm/*` tasks, `#PLACEHOLDER` stubs                                   |
| M3   | P     | mise                    | old `setup/all`, `code/all`, `code/format`, `code/lint`, `setup/secrets` tasks                      |
| M4   | P     | repo-4                  | in a submodule: `setup/external/*`, `setup/vscode`, `.vscode/`                                      |
| M5   | P     | mise                    | `.config/mise.toml` with `REPO_NAME`, `MEMBERS`, `MERGE_MODEL*`, own `[env]`                        |
| M6   | P     | repo-4                  | own mise files pin a mise tool that a selected tool ships                                           |
| M7   | P     | repo-4                  | `conf.d/_base/`, `conf.d/ai/`, `_formatter`, `_linter`, `_security`                                 |
| M8   | P     | fnox                    | root `fnox.toml`, `fnox exec` without `-P`, no `root = true`                                        |
| M9   | D     | repo-4                  | `MARKED POSITION` blocks, `// >>> vscode.d` blocks, `.config/vscode.d/`                             |
| M10  | X     | none                    | superseded by M48 and M51                                                                           |
| M11  | P     | git                     | old commit config with scopes or old types                                                          |
| M12  | P     | pre-commit              | hooks that a tool ships; own hooks without `mise x --`                                              |
| M13  | P     | repo-4                  | old forge templates; `gh`, `actionlint`, `pinact`, `glab` pins                                      |
| M14  | P     | repo-4                  | `core_tools`, `_env/`, `conf.d/repo/`, headered `conf.d/*`, `_alias`, `_task`                       |
| M15  | P     | repo-4                  | `.config/repo-config.toml`                                                                          |
| M16  | A     | kotlin                  | `[tools.flutter]` or `[tools.kotlin]`: is Java 21 necessary                                         |
| M17  | P     | repo-4                  | `conf.d/_repo/`; an `env` without `dev`                                                             |
| M18  | P     | git                     | `.config/repo-sync/gitignore`                                                                       |
| M19  | P     | repo-4                  | old stackgen files of several tools                                                                 |
| M20  | P     | repo-4                  | an empty `[tools.vscode]`; a root without vscode                                                    |
| M21  | D     | linter                  | `@askviraj/linter`                                                                                  |
| M22  | X     | none                    | an opt-in with no trigger                                                                           |
| M23  | X     | none                    | gate renamed in M34                                                                                 |
| M24  | D     | repo-4                  | `[overrides.graphifyignore]`, graphify files and hooks                                              |
| M25  | P     | fnox                    | `fnox.toml` with top-level `[secrets]` or `[profiles.default]`                                      |
| M26  | A     | repo-4                  | a submodule with no `[members.*]` table                                                             |
| M27  | X     | none                    | superseded by M32                                                                                   |
| M28  | X     | none                    | the item says nothing to do                                                                         |
| M29  | D     | repo-4                  | headered `conf.d/*/mise*.toml` that the manifest does not list                                      |
| M30  | P     | node                    | `package.json` with `[tools.node]` and no pnpm or aube                                              |
| M31  | D     | mise                    | headered `tasks/setup/configs/sync`                                                                 |
| M32  | D     | repo-4, mac-3           | `SYNC_ENGINE_*`; `~/.cache/sync-engine`, `~/.cache/bootstrap.lock`                                  |
| M33  | D     | mise                    | old unnumbered task names in repository files                                                       |
| M34  | P     | repo-4                  | `setup/configs/sync`, `_scripts/repo-sync`, `60-repo-sync`, `conf.d/repo-sync`                      |
| M35  | D     | repo-4, mac-3           | `version_prefix="cli-v"`; `~/.config/mise/conf.d/mise/mise.toml`                                    |
| M36  | P     | mac-3                   | `[tools.gem]`; `[packs.security]`                                                                   |
| M37  | P     | repo-4                  | `[tools._security_base]`                                                                            |
| M38  | E     | repo-2, mac-2           | no `format`, `[packs.*]`, `devtools`                                                                |
| M39  | D     | go                      | headered `code/format/20-gofmt`                                                                     |
| M40  | P     | dprint                  | `exec.commands` of `dprint.jsonc`                                                                   |
| M41  | E     | repo-3                  | `.config/bootstrap.toml`, `bootstrap.overrides.toml`, `repo-generated.tsv`                          |
| M42  | E     | repo-4                  | own `test`, `test/e2e`, `test/golden`; `[tasks.test]`; unnumbered parts                             |
| M43  | P     | repo-4                  | `code:merge*`, `setup:worktree`, `code:worktrees` in scripts, hooks, CI, docs                       |
| M44  | D     | repo-4                  | vwf lines in `.gitignore`, a plugin entry, no `[tools.virajp-plugins]`                              |
| M45  | P     | repo-4                  | excludes in `linter.yaml`, dprint, ruff, pyrefly, swiftlint                                         |
| M46  | P     | python (repo), uv (Mac) | `UV_NO_CACHE` in `[overrides.mise.env]` (both sides)                                                |
| M47  | P     | python                  | `[tool.ruff.format]` in `pyproject.toml`                                                            |
| M48  | A     | mise                    | own tasks that source the old shell libraries                                                       |
| M49  | P     | git                     | `origin/develop..origin/main` not empty                                                             |
| M50  | A     | git                     | scripts or hooks that commit after `setup:configs`                                                  |
| M51  | A     | mise                    | own tasks that are not `.py`; `_scripts/local`                                                      |
| M52  | D     | repo-4                  | `release_env`, `[deploy.<env>]` in `repo.toml`                                                      |
| M53  | A     | git                     | own release tasks                                                                                   |
| M54  | D     | repo-4                  | `type = "local"` in `[release.*]`                                                                   |
| M55  | P     | claude (Mac)            | `[tools.claude-cli.settings]` or `.lists`                                                           |
| M56  | P     | mac-3                   | `macos.toml` at the clone root; old `{{ vars }}` templates; `MACOS_SETUP_REPO_PATH`                 |
| M57  | P     | osv-scanner             | `audit.ignore` or `auditConfig.ignoreGhsas`                                                         |
| M58  | P     | git                     | a local work branch whose upstream is a core branch                                                 |
| M59  | A     | osv-scanner             | osv entries only for local compose images                                                           |
| M60  | P     | repo-4                  | `[tools.bun]` and its overrides                                                                     |
| M61  | E     | none                    | the sync adds kotlin                                                                                |
| M62  | P     | claude (repo)           | old stackgen skills and the `npm-normalize.sh` hook                                                 |
| M63  | E     | none                    | the sync fixes it                                                                                   |
| M64  | P     | mise                    | an unprefixed file in a group folder                                                                |
| M65  | A     | rust                    | an own crate fetch or upgrade task                                                                  |
| M66  | P     | repo-4                  | old header lines of `.vscode/settings.json`; `[tool.pyrefly]` or `pyrefly.toml`                     |
| M67  | P     | github                  | `uses:` with a tag                                                                                  |
| M68  | A     | python                  | a python override below 3.11                                                                        |
| M69  | E     | none                    | no file change                                                                                      |
| M70  | P     | mise                    | `python="3"` in own Python tasks                                                                    |
| M71  | A     | git                     | scripts or skills that run `git:worktree:create` for origin branches                                |
| M72  | P     | mac-3                   | `email_github`, `email_gitlab`, `signing_key`; `identity_agent`; `CHROME_EXECUTABLE`; `/etc/shells` |
| M73  | P     | repo-4                  | `audit` in `[tools.node]` or `[tools.go]`                                                           |
| M74  | P     | repo-4                  | `projects` on a tool with no project concept                                                        |
| M75  | P     | mise                    | an own `code:check` task or another shipped name                                                    |
| M76  | P     | repo-4                  | `zz-repo` keys that the check refuses; the 6 settings in the root `mise.toml`                       |

**Higher-risk parts:** many items delete or move files outside
`.config/bootstrap/` with no header to examine: M1 (`.config/gist-sync/`), M3
(old own tasks), M4 (`.vscode/`), M7, M9 (`.config/vscode.d/`), M14, M18, M19,
M62. Through S1, each such delete becomes an item for the AI unless the file
has the `Synced from bootstrap` header or a manifest row. M49 (merge and push)
and M58 (unset an upstream) change git state: they are items, never code. M67
(pinact, network and token) is an item. `/etc/shells` (M72) needs `sudo`: an
item gives the owner the command.

### Docs that describe today's behaviour (U10)

- `CLAUDE.md`: 119, 160, 755, 875, 970, 986-993 (zz-repo, TestZzRepo, the
  migrate.md rule).
- `README.md:141`.
- `docs/design/cli.md`: 13-61 (28, 34, 56-57, 77), 358-505 (migrate, migrate
  before sync), 506-569 (TUI), 982-1041 (the package scan), 1153-1322 (JSON
  contract), 1563-1631 (scripts of a tool), 1970, 2315-2553 (exit codes),
  2468, 2519, 2523.
- `docs/design/mise.md`: 7, 65, 86, 97, 109, 171-190, 231-248, 283-322, 363,
  388-438, 512-553 (overrides), 554-774 (zz-repo and its rule, the mise tools).
- `docs/design/tools.md`: 70-85, 174-231 (the mise keys), 275-312 (`[kinds]`),
  339, 346, 386-394, 748, 872-913 (`.packages`).
- `docs/design/bootstrap-config.md`: 17-34, 114-225, 555-726 (157-164,
  715-726 the overrides), 750-892 (old forms).
- `docs/design/mac.md`: 161-201 (`format = 2`), 228-357.
- `docs/design/repo.md`: 20, 561-573. `docs/design/packs.md`: 204, 244.
  `docs/design/index.md:90`.
- `docs/sync/index.md`: 92-173 (129-130), 281-378, 594-724 (699-722 the
  override examples), 745-764. `docs/sync/vwf.md:40` and its migrate text.
  `docs/sync/tools/*.md`: android, go, java, kotlin, melange, mise, node,
  python, rust, swift (the hits of `mise.tools` and `mise_env`).
- `docs/setup/index.md`: 45-122, 289-353, 372-443 (380, 421), 451-542.
  `docs/setup/tools.md`: about 122 hits, one for each tool section.
- `docs/sync/migrate.md`: deleted (D21).
- Non-normative and not edited: `docs/memory/decisions/*` of earlier dates,
  `docs/memory/handoff/`, `docs/scratchpad/`.

### Gates and conventions

- Tasks: `code:format` (dprint), `code:lint` (linter, shellcheck, go,
  gomod, bootstrap), `code:check` (go), `code:sec`, `code:precommit`, `test`
  (`10-go`, `50-local`, `60-python`).
- `.config/git-conventional-commits.yaml`: types feat, fix, perf, refactor,
  revert, test, ops, docs, merge, wip; no scopes.
- A golden file below `testdata/` is a test file of the unit that owns it:
  the unit updates it with the update flag of its own test. The unit
  contract's "never runs a generator" means the code generators and the
  sync, not the update flag of a test.
- `mise run <task> --all` passes `--all` to the task: `mise run --help`
  says "Put mise flags before the task name; everything after it goes to
  the task".
- No new dependency: the scripts use the Python standard library only; the Go
  code uses the modules of today (hujson, BurntSushi toml).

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
Its edits stay uncommitted in the worktree.

## Out of scope

- The vwf and stackgen plugins (the claude-plugins repository), which read the
  exit code of the engine: they learn code 6 in their own plan (Parked).
- A move of the bash tool scripts of `scripts/` to Python: the existing gap
  `docs/memory/gaps/2026-11-18-engine-scripts-python-parked.md` stays.
- The self-sync of this repository and of each consumer: each runs by hand,
  with `bootstrap migrate`, after the user cuts the engine release (D35).
- A removal script for a catalog tool: no tool needs one now (D17).

## Parked

- The vwf and stackgen plugins handle the exit code 6 of `bootstrap migrate`
  and `bootstrap mac migrate`: they show the prompt of `.data.prompt` and ask
  the user the items of `.data.items`. A plan in the claude-plugins
  repository; `docs/memory/gaps/2026-12-19-plugins-exit-6-parked.md`.

## Launch

This folder is already committed and pushed on the branch it was planned on, so
the run's worktree — cut from the integration branch — can see it.

Run in a fresh context — a fresh session, or a runner that `all` dispatches:

/vwf:execute docs/plans/2026-12-19-install-and-migrations

or let the queue pick it, by priority:

/vwf:execute next

or run every runnable plan, highest priority first:

/vwf:execute all
