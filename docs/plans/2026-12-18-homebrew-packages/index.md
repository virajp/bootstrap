# Plan — Homebrew installs the Mac packages from one Brewfile (2026-12-18)

## Goal

On a Mac, Homebrew installs, upgrades and removes each formula, cask, tap and
App Store app from one Brewfile, which the `homebrew` tool renders from the
`[packages]` tables of the selected tools and of `macos.toml`. mise installs no
package. Homebrew is a required tool that the Mac sync examines. Each adopted
Mac moves to this model through `bootstrap mac migrate` (format 2 to 3), which
adds each installed package to `macos.toml`, so the automatic cleanup of
`updateall` removes nothing that the user has now.

The framing: backlog item B34. The user ruled that `mise bootstrap packages` is
unreliable, and that `updateall` must install, upgrade and remove the packages
with `brew`.

**Reversal:** `docs/design/cli.md:56-57` says that each tool installs only
through mise (`[mise.tools]`, and the entries of `[mise.bootstrap.packages]` on
the Mac). The user confirmed that Homebrew installs the `[packages]` of the Mac
side. U6 writes the decisions doc (D14).

## Facts the survey established

Read 2026-12-18. Paths are relative to the repository root.

**The catalog today**

- 99 Mac tools have `[mise.bootstrap.packages]` or `[mise.bootstrap.brew]`:
  the 97 tools of U3, and `mise` (`brew:ca-certificates`,
  `macos/tools/mise/tools.toml:55-56`) and `mas` (`brew:mas`, line 17).
  `homebrew` has no package; its only `[mise.bootstrap]` table is
  `[mise.bootstrap.files."/etc/shells"]`, which stays. There are 41
  `brew:` keys in 40 tools, 38 `brew-cask:` keys in 34 tools and 24 `mas:`
  keys. `bitwarden` has a template key that gives `mas:1352778147` or
  `brew-cask:bitwarden` by its value `build`.
- `1password` has a table value `{ appdir = "/Applications" }`. `firefox` and
  `zen` have channel template keys (`brew-cask:firefox@<channel>`).
- Three tools have a tap in `[mise.bootstrap.brew.taps]`: `claude-status`
  (`"virajp/tap" = "https://github.com/virajp/homebrew-tap.git"`), `orca`
  (`"stablyai/orca" = "https://github.com/stablyai/homebrew-orca.git"`) and
  `sill` (`"saffsanity/sill" =
  "https://github.com/saffsanity/homebrew-sill.git"`).
  Their packages use the full name, for example
  `brew:virajp/tap/claude-status`.
- Six browser tools read `.packages` in an `executable` contribution:
  `google-chrome:21`, `microsoft-edge:21`, `brave-browser:21`, `opera:22`,
  `thebrowsercompany-dia:15`, `comet:15`. Each reads
  `index .packages "brew-cask:<name>[@channel]"` and its `appdir`.
- `macos/tools/homebrew/tools.toml`: `depends = ["fnox"]` (8), the skill line
  of the key forms (19), `[kinds."brew:"]` (22) and `[kinds."brew-cask:"]`
  (27), `[mise.env]` HOMEBREW_* with `HOMEBREW_BUNDLE_FILE` (32-45), the
  `brew` shell alias through fnox (47-48),
  `[mise.bootstrap.files."/etc/shells"]`
  (55-64), the Brewfile entry (70-72), the tasks `brew/casks.py` (82) and
  `upgrade/brew.py` (85). Its only script is `inventory`.
- `macos/tools/homebrew/files/.config/brewfile` is a template. Today it holds
  only `vscode` lines from `.all["visual-studio-code"].extensions`.
- `macos/tools/homebrew/tasks/brew-casks.py` (hidden, by hand):
  `brew bundle install --upgrade` and
  `brew bundle cleanup --force --casks --vscode`.
- `macos/tools/homebrew/tasks/upgrade-brew.py`: `brew update --force`, then
  `upgrade:tailscale` when it exists, then (line 68)
  `mise bootstrap packages prune --yes` with `MISE_IGNORED_CONFIG_PATHS`, then
  (71-72) `mise bootstrap packages upgrade --yes` and
  `mise bootstrap packages apply --update --yes`.
- `macos/tools/tailscale/tasks/upgrade-tailscale.py:90` runs
  `mise bootstrap packages upgrade brew:tailscale --yes`.
- `macos/tools/mise/tasks/updateall.py`: `mise self-update`,
  `updateall:configs` (the sync), `mise install`/`upgrade`/`prune` (114-121),
  `upgrade:brew` (139-148, under the brew profile of fnox),
  `mise bootstrap --skip macos-defaults,packages --yes` (151), and weekly
  `mise bootstrap --only macos-defaults,defaults` (172). The comment at 96
  names the `mise bootstrap` steps.
- `macos/tools/mise/files/.config/mise/config.toml`: `[bootstrap.brew]
  adopt = true` (35-36) and `MISE_BREW_CASK_OPT_APPDIR` (45).
- `macos/tools/mise/files/.claude/skills/mac-setup/references/conventions.md:12-13`:
  "A package that no tool of bootstrap has goes in the own
  `[mise.bootstrap.packages]` or `[mise.tools]` table of `macos.toml`."
- `macos/tools/homebrew/scripts/inventory`: installed = `brew leaves
  --installed-on-request` and `brew list --cask`; present = `brew list
  --formula`. A line matches a catalog key by its short name, else it becomes
  `brew:<line>` or `brew-cask:<line>`. Without brew it prints a note and
  exits 0. `macos/tools/mas/scripts/inventory` gives `mas:<id>` from `mas list`.
- `macos/packs.toml:10`: `homebrew = { required = true }` in `[pack.base]`.
- `macos/setup:58-62` installs Homebrew with
  `/bin/bash -c "$(curl -fsSL
  https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"`
  and runs `eval "$(/opt/homebrew/bin/brew shellenv)"`. Then (64-68) it
  installs mise with `curl -fsSL https://mise.run | sh`.
- `macos/examples/macos.toml` has `format = 2` (line 11) and only `[tools.*]`
  tables.

**The engine today**

- The engine never names `brew:`, `brew-cask:`, `mas:` or a tool:
  `TestEngineNamesNoTool` and `TestEngineNamesNoGitValue`
  (`cli/internal/source/notools_test.go:278,290`) enforce it. The `[kinds]`
  prefixes come from the catalog (`Index.Kinds()`,
  `cli/internal/source/check.go:578`).
- The path `[mise.bootstrap.packages]` is in these places:
  - `cli/internal/core/packages.go`: `Package.Table()`/`expr()` (35-48) write
    `.mise.bootstrap.packages[key] = "latest"`; `packageKeys` (52) reads
    `mise.bootstrap.packages` and `mise.tools`; `installedPackages` (125) runs
    each inventory script with `{tool, values, home, packages}` on stdin;
    `toolKeys` (221) renders template keys; `scanMac` (329); `KindOf` (400).
  - `cli/internal/core/plan.go:1302-1306`: `AddPackage` of `mac detect --add`.
  - `cli/internal/values/contrib.go:111,204-270`: `Packages`, `liftMerge`,
    `MiseOverridesFile`; the `.packages` of a contribution template.
  - `cli/internal/values/merge.go:35`.
  - `cli/internal/misegen/generate.go:350-393` (`toolContext`, `packages()`),
    `:615-640` (`packageShape`), `:715` (`markOverrides`);
    `cli/internal/misegen/templates.go:12-27` (`se_lift`, `overridesTemplate`),
    `:89,126` (`miseTemplate`, `bootstrap` in `$devonly`).
  - `cli/internal/source/manifest.go:776-777` (`MiseToolsKind`).
  - Messages: `cli/internal/cli/select.go:214,265`,
    `cli/internal/tui/detected.go:373-377`, `cli/internal/tui/review.go:435`.
- The own config of `macos.toml`: `OwnConfig` (`generate.go:405`) writes each
  `[mise.*]` table to `conf.d/zz-macos/mise.toml` (`own_folder` of `[runner]`).
- The Mac format: `oldform.Format` (2) in `cli/internal/oldform/oldform.go:96`
  and `cli/internal/macos/macos.go:807`. The repo values folder uses
  `schema.Format` (3, `cli/internal/schema/schema.go:21`), which does not
  change. The Mac old forms: `oldform.Mac` (`macos.go:527`).
- The script kinds: `cli/internal/source/inventory.go:29`
  (`ScriptNames = derive, check, after, detect`) and
  `cli/internal/scripts/scripts.go:35`. The after scripts run at
  `cli/internal/macos/scripts.go:107`. The first setup is
  `firstSetup` at `cli/internal/macos/macos.go:467-477`; it runs
  `[runner] bootstrap` (`sys.go:147`).
- The Mac sync runs the check scripts (`docs/design/mac.md:267`).
- Generic contributions exist (`[contributes.<owner>]`), but no mechanism
  gives one tool the packages of another tool. A contribution template sees
  `.config`, `.env` and `.packages`, and no `.all`.

**Tests that assert on packages**

- `e2e/mac`: `commands_test.go:240-305` (`fakePackages`, `caseMacDetect`,
  `caseMacDetectNobrew`; the lines written into `macos.toml` at 281-282 and
  `conf.d/chantool/mise.toml` at 288), `overridetable_test.go:11-33`,
  `contribrender_test.go:13-75`, `sync_test.go:298-310` (`caseMiseUser`,
  `caseMiseOverride`), registered in `mac_test.go:191`.
- `macos/fixtures/repo/tools`: `fmlaback` (`[kinds]` and an inventory over
  `fmlalist`), `pkgtool` (`brew:pkgfmla`, `brew-cask:pkgcask`), `chantool` (a
  channel cask template), `appcmd`. `crapp` and `crowner` are inline in
  `e2e/mac/contribrender_test.go`.
- `e2e/macostools`: `inventory_test.go:86` (`TestInventoryHomebrew`),
  `:153` (`TestInventoryMas`), `macostools_test.go:776`
  (`testChromeExecutable`, the appdir override of `brew-cask:google-chrome`),
  `testRender`.
- Unit tests: `core/packages_test.go:28-63,113,132`,
  `core/choices_test.go:32-79`, `values/contrib_test.go:22-65`,
  `misegen/contribctx_test.go`, `misegen/overridetable_test.go`,
  `misegen/cases_test.go:29-64`, `cli/grammar_test.go:238-290`
  (`TestMacDetectAdd`), `source/notools_test.go:310` (`TestKindPrefixes`).
- Goldens:
  `cli/internal/misegen/testdata/golden/macos-package-key-default.golden`,
  `macos-package-key-channel.golden`, `macos-package-key-collapses.golden`,
  `macos-all-sections.golden`.

**Homebrew facts (Homebrew docs, through Context7 `/homebrew/brew`)**

- A Brewfile has `tap "user/repo"` (an optional URL as the second argument),
  `brew "name"`, `cask "name", args: { appdir: "..." }`, `cask_args`
  (arguments for each `cask` line), `mas "Name", id: <id>` and `vscode`.
- `tap "user/repository", trusted: true` trusts a tap "so Homebrew loads it
  when tap trust is required"; it also works on `brew` and `cask` lines.
- `brew bundle cleanup --force` uninstalls what the Brewfile does not list. A
  type flag (`--formula`, `--cask`, `--tap`, `--mas`, `--vscode`) limits it to
  those types. Cleanup "also makes Homebrew's global trust store match the
  selected Brewfile". It keeps the dependencies of the listed formulae.
- `brew bundle list --all` prints the entries of a Brewfile.
- Without `--force`, `brew bundle cleanup` "prompts before removing anything
  and returns a 1 exit code if the prompt is declined or cannot be shown"
  (`brew bundle cleanup --help`, Homebrew 7.0.21). With `< /dev/null` it lists
  and removes nothing.
- `updateall` goes on after `updateall:configs` exits 1
  (`macos/tools/mise/tasks/updateall.py:96-108`), and exits 1 at the end.

**Docs that describe today's behaviour** (U6 owns each)

- `docs/design/cli.md`: 28, 40, 56-57 (the reversal), 159, 562-568, 980-1035
  (the package scan of `mac detect`), 1548, 1560, 1571 (script kinds), 1606,
  2242-2244, 2313.
- `docs/design/tools.md`: 30 (the script list), 79, 85, 198-216 (`[runner]`),
  275-311 (`[kinds]`), 360-371 (inventory), 863-913 (`.packages`), 1070.
- `docs/design/mise.md`: 320, 363-365, 400-418 (own config), 510-552
  (overrides of packages).
- `docs/design/mac.md`: 5-7, 60, 68, 75, 110-139, 141-155, 173 and 182-196
  (`format`), 280, 304-358 (the first setup), 366-370, 386.
- `docs/design/packs.md:175-176`.
- `docs/design/bootstrap-config.md:817-840` ("Older forms of the values file":
  `format = 2` as the current form).
- `docs/setup/index.md`: 19-24, 110-117, 127-139 (requirement 2: the
  standalone mise), 326, 330, 380, 403-433 (the apps in `/Applications`),
  437-439, 451-527 (the update list, with migrate notes under item 4), 542.
- `docs/setup/tools.md`: 21-22, 42, 57-60, 82-83, 94-112 (the packages
  passage: "mise, not a Brewfile, installs these packages"), 194, 953-1018
  (`### homebrew`), and the "**Mise sections:** `[mise.bootstrap.packages]`"
  line of nearly every tool section.
- `docs/setup/migrate-dotfiles.md`: 404, 417-420.
- `docs/sync/migrate.md`: the last item is M76 (line 2425).
- `CLAUDE.md`: the test passages of `e2e/mac` (pick, detect, override table,
  contribution render cases) and of `e2e/macostools` (inventory cases,
  `CHROME_EXECUTABLE`).

**Gates and convention**

- `mise tasks ls --hidden` lists `code:format`, `code:lint`, `code:precommit`
  and `test`.
- `.config/git-conventional-commits.yaml`: types `feat`, `fix`, `perf`,
  `refactor`, `revert`, `test`, `ops`, `docs`, `merge`, `wip`; no scopes.
- The engine is `bootstrap@6.10.0` (`cli/VERSION`). A release is a signed tag
  `bootstrap@X.Y.Z` that the user cuts by hand; the workflow writes
  `cli/VERSION`.
- New dependencies: none.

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

One exception of this plan: a unit regenerates the Go golden files of its own
test cases with the update flag of those tests. That is part of its test
change, not a generator run.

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

- The repo side: it has no packages, and it refuses `[packages]`.
- A cleanup of App Store apps: the user ruled no cleanup for `mas` (D2).
- A cleanup of VS Code extensions: the user ruled to leave them alone (D7).
- Linux and Intel Macs: the engine ships for darwin arm64 only, and Homebrew
  is at `/opt/homebrew`.
- `macos/setup` and `[pack.base]`: they already install and require Homebrew
  (D9).
- The release `bootstrap@7.0.0` and the migration of this Mac: both are hand
  steps after the landing. The migration needs the release.

## Parked

none

## Launch

This folder is already committed and pushed on the branch it was planned on, so
the run's worktree — cut from the integration branch — can see it.

Run in a fresh context — a fresh session, or a runner that `all` dispatches —
whichever kind the plan is:

/vwf:execute docs/plans/2026-12-18-homebrew-packages

or let the queue pick it, by priority:

/vwf:execute next

or run every runnable plan, highest priority first:

/vwf:execute all
