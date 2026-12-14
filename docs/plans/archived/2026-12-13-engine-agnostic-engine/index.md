# Plan — The engine names no catalog tool, package backend or branch (2026-12-13)

## Goal

After this folder and its catalog folder land, the engine in `cli/` names no
catalog tool, no package backend and no branch name. It runs the inventory
scripts of the Mac tools, reads the kinds of the Mac packages and the core
branch candidates from the catalog, and leaves the branch rules and the
version file form to the git check script. `TestEngineNamesNoTool` splits
words on `-`, compares them without case, and also examines the values of
the git tool. This is folder 1 of 2. A release of the engine by hand comes
next, then `docs/plans/2026-12-13-engine-agnostic-catalog` (D12).

**Reversal (D7):** the pack name `base` stays in the engine as a frame name.
`docs/memory/decisions/2026-11-28-engine-names-no-domain-knowledge.md` and
`CLAUDE.md` list pack names as domain knowledge; U7 writes the new record.

**Requires:** `docs/plans/2026-12-13-project-tasks` (B21), which owns all of
`cli/` while it runs and removes the Go reader of `projects.go` (D1). Keep K1
stops the run until it is complete.

## Facts the survey established

The survey ran on 2026-12-12 and 2026-12-13, before the B21 plan changed
`cli/`. The line numbers are from that time: find each function by its name.

**Mac package scan.** `cli/internal/core/packages.go`: the prefixes
`brew:`, `brew-cask:`, `mas:` and the command `mas` (`:48-53`, `:70`); the
scan `installedPackages` (`:156-202`) runs `brew leaves --installed-on-request`
and `brew list --cask` (offered), `brew list --formula` (dependencies, not
offered), `mas list` and `mise ls --global --installed --json`; a missing
`brew` or `mas` gives a note. `match` (`:58`) cuts a `brew:` key to the part
after its last `/`. `scanMac` (`:337-389`), the choices (`:215-336`),
`appStoreTool` (`:393`), `IsApp` (`:404`), `KindOf` (`:410-430`: `brew:` or a
`[mise.tools]` key is a terminal app; `brew-cask:` or `mas:` a desktop app,
which wins). Callers: `core/detect.go:94-103` and `:227-249` (`Items`, the
auto-add of the `mas` tool), `core/plan.go` (`AddPackage`),
`cli/select.go:146-269`, `tui/detected.go`, `tui/review.go:434-504`
(`uninstallNotes` names `upgrade:brew`, rulings 41 and 42),
`tui/tools.go:473`, `:510-518` (`kindName`). Tests:
`core/packages_test.go`, `core/choices_test.go`, `cli/grammar_test.go:249-283`,
`e2e/mac/commands_test.go:232-322` (`fakePackages`, the five detect cases),
`e2e/mac/pick_test.go:327-342` (`noPackages`), fixtures
`macos/fixtures/repo/tools/{pkgtool,chantool,appcmd}`.

**Scripts.** `source/inventory.go:26-46` (`ScriptNames`: `derive`, `check`,
`after`, `detect`; `migrate-<tool>`; `default-<feature>`; `scriptOK`).
`scripts/scripts.go:56-86` (the JSON input `{tool, values, repo|home}`),
`:203-266` (`bash <clone>/<side>/tools/<tool>/scripts/<name>`, in `$HOME` on
the Mac, with the `mise x -- env -0` environment), `:293-376` (the output
readers). The Mac side runs no detect script today (`detect.go:94-104`).

**Catalog of packages.** 40 Mac tools have `brew:` keys, 34 `brew-cask:`, 24
`mas:` (each with `depends = ["mas"]`), 11 `[mise.tools]`.
`macos/tools/homebrew/` and `macos/tools/mas/` (`"brew:mas"`) own the
backends. `macos/tools/mise/` is the frame tool.

**compat and Moved.** `values/values.go:232-287` `compat` runs in each
`ReadRepo` (`:187`). It writes `[tools.git].commit_scopes`,
`[tools.git.branch.<b>]` (`merge_from`, `merge_never`, `merge_model`,
`direct_commit`) and `[tools.mise].worktree_files`. No file of `repo/` or
`macos/` reads the git outputs: the commit template reads `.commits.scopes`,
the git tasks read `repo.branches` through `bootstrap config get`. Only
`repo/tools/mise/tasks/setup-worktree.py.tmpl:18,41,48` reads
`.config.worktree_files`. Unit test: `values_test.go:71-84`.
`schema/schema.go:124-131` `Moved` (`git.commit_scopes`, `git.branch`,
`mise.worktree_files`), read by `moved()` (`:615`, from `CheckToolsShape`
`:573`, `:594`), `CheckTools` (`:669`) and `oldform/folder.go:178`,
`:256-263`. Tests: `e2e/repo/migrate/b2_test.go:94-112` (`TestOldKeys`),
`e2e/repo/sync/sync_test.go:158-160`.

**Branches.** `core/git.go:142-160` `CoreBranches` (`main`, `develop` that
exist, else the current branch; a detached HEAD is an error), one caller
`core/plan.go:864` (`initFolder`). `schema/schema.go:101` (`Default: "main"`
of `release.*.*.branch`; `release.py:272` has its own default), `:276-303`
`branchRules` (`:290` the direct-commit rule, `:293-299` the default branch
rule), `:410`, `:467` (a release branch is a core branch).
`repo/tools/git/scripts/check` checks that each core branch exists; the git
tool has no `[defaults]` and no `[questions]`. `core/clone.go:386,405`
fetches the `main` of bootstrap itself (frame). `cli/values.go:525` has the
example `'["main","develop"]'`.

**Release version source.** `schema/schema.go:469-470`, `:495-507`
`versionFileOK` (a `.json` path or `Cargo.toml`).
`repo/tools/git/tasks/release.py`
`read_version` (`:104-116`) reads `.json` by its `version` key and any other
file as TOML `[package].version`.

**The pack base.** `selection/repo.go:11` `BasePack`, 13 uses:
`selection/repo.go:46`, `selection/macos.go:18`,
`selection/selection.go:146,151-152`,
`core/plan.go:302-303,705,1506`, `core/state.go:180`, `tui/packs.go:172`,
`macos/macos.go:817`, `repo/rules.go:676`. A copy in `oldform/packs.go:33`.
`repo/packs.toml:7` and `macos/packs.toml:7` mark their base members with
`required = true`. The pack reader (`source/packs.go:103-160`) treats an
unknown key of a pack as a bad member.

**The test.** `source/notools_test.go`: tool names are the folders of
`repo/tools/` and `macos/tools/` minus `mise`, `git`, `bash`; words match
`[A-Za-z0-9_][A-Za-z0-9_-]*`, case-sensitive; `englishWords` `go`, `tree`;
the allow list at `:32-58`. A simulation on 2026-12-13 of the `-` split with
no case found, outside the known groups, only `go` and `tree`; inside them:
`packages.go:52,70` (`mas`), `:163` (`Homebrew`), `macos/macos.go:396`
(`Homebrew`), and `projects.go` (`pnpm`, `aube`, `uv`), which the B21 plan
removes. The Mac git `[defaults]` (`macos/tools/git/tools.toml:15-25`) and
`[choices]` (`:27-29`) hold `remote`, `folder`, `both`. `main` is also the Mac
stage (`selection/repo.go:30-35`, `macos/macos.go:622-626`, `macos/plan.go:99`).

**The repo side and new keys.** Only `macosRules` (`source/check.go:411-535`)
refuses an unknown top-level key. The repo side ignores one, so the released
engine accepts `core_branch_candidates` (keep K2). The Mac side and
`scriptOK` refuse `kinds` and `inventory`, so they wait for the release.

**Golden.** `cli/internal/source/testdata/toml-yq.golden` hashes each TOML
file of `repo/` and `macos/` (`toml_test.go:16-17,36`; `TestTOMLMatchesYq`,
`UPDATE_GOLDEN=1`).

**Commit convention.** `.config/git-conventional-commits.yaml`: `feat`,
`fix`, `perf`, `refactor`, `revert`, `test`, `ops`, `docs`, `merge`, `wip`;
no scopes.

**Docs.** `docs/design/cli.md` (the sections "The engine knows features, not
tools" with the allow list, "The package scan of `mac detect`", "The tool
calls" and "The scripts of a tool"), `docs/design/repo.md` (near `:249` "The
engine has no branch rule", `:262-267` the git check script),
`docs/design/bootstrap-config.md` (the release table `:525-540`),
`docs/setup/tools.md` (`:94-100`, `:955-960`), `docs/sync/tools/git.md`,
`docs/sync/tools/mise.md`, `CLAUDE.md` ("The engine is a platform", the
`cli/` item of the layout rule).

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
Its edits stay uncommitted in the worktree. The orchestrator asks the user,
records each answer in `decisions`, and resumes the unit with the question ids
and answers; the resumed unit applies them and returns the whole block again.

## Out of scope

- `cli/internal/oldform/`: the migration history of the old forms ("plan 8"
  of the 2026-11-28 chain). The test exempts it (D9).
- `cli/internal/projects/projects.go`: the B21 plan
  `2026-12-13-project-tasks` owns it (D1).
- The formatter conventions (T9), the tool keys of `repo.toml` (T11), the
  backup folder `dotfiles`, and the `mise bootstrap packages` lift of
  `misegen` (mise is a frame tool) (D9).
- The real inventory scripts and kinds of `macos/tools/`: the catalog folder
  (D12).

## Parked

- The catalog folder `docs/plans/2026-12-13-engine-agnostic-catalog`, after
  the release of this folder by hand: the inventory scripts of `homebrew`
  and `mas`, the `[kinds]` tables, and the docs of the Mac tools.
- If `cli/internal/projects/projects.go` still holds the skip list
  (`node_modules`, `vendor`), `MaxDepth` or the category names after the B21
  plan, a later plan moves them to the catalog (D9).

## Launch

This folder is already committed and pushed on the branch it was planned on, so
the run's worktree — cut from the integration branch — can see it.

Run in a fresh context — a fresh session, or a runner that `all` dispatches —
whichever kind the plan is:

/vwf:execute docs/plans/2026-12-13-engine-agnostic-engine

or let the queue pick it, by priority:

/vwf:execute next

or run every runnable plan, highest priority first:

/vwf:execute all
