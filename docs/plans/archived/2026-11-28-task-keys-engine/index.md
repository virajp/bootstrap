# Plan — The engine reads task groups, ports, the task root, the part pattern and the hints from tools.toml (2026-11-28)

## Goal

After this plan lands, the engine accepts five new keys of `tools.toml` and
reads them: `dispatches` on a task entry, and the top-level `ports`,
`tasks_root`, `part_pattern` and `[hints]`. When no tool declares a key, the
engine keeps the fixed list or text of today, so no consumer sees a
difference. `bootstrap contract` opens the clone, as `describe` does.

This is the engine half of plan 1 of a chain. The user asked for B31, a
`code:check` group, and refused an engine change for each new group: "the tool
definition must have provision to define such model", and "move even the
existing code from engine to tool definition". An audit then found 12 themes
of domain knowledge in the engine
(`docs/scratchpad/engine-hardcoding/report.md`, not committed), and the user
ruled that all of them leave the engine before B31 (D1). Plan 1 is theme T1.
The catalog half is `docs/plans/2026-11-28-task-keys-catalog`; the user cuts
an engine release by hand between the two (D8).

No recorded decision is reversed. The memory rule "the engine names no tool"
(`TestEngineNamesNoTool`) grows: the catalog folder records it as a decision.

## Facts the survey established

- **The fixed lists.**
  - `contract.Ports` (`cli/internal/contract/contract.go:23-40`): 14 ports.
    Readers: `contractCmd` (`cli/internal/cli/cli.go:619-643`) and `describe`
    (`cli/internal/cli/catalog.go:231-325`, the port loop :303-319).
    `PortMatch` (`cli/internal/core/tasks.go:35-55`) matches a `<...>`
    segment.
  - `DispatcherDirs` (`cli/internal/oldform/tasks.go:38-40`): `code/format`,
    `code/lint`, `code/sec`, `setup/deps`, `setup/secrets`, `test`,
    `test/e2e`, `test/golden`. Readers: `HeaderCopies` (tasks.go:124-164,
    loop :151; called from `core.(*PlanResult).dropCopies`,
    `cli/internal/core/plan.go:751-758`, for `migrate` and the TUI review)
    and `UnnamedParts` (tasks.go:231-271, loop :240, pattern `partRe`
    `^[0-9][0-9]-.` :223, `#MISE depends` exception; called from
    `cli/internal/repo/repo.go:695-700`, stage `old-forms` of `check`).
  - `TasksTarget` (`cli/internal/source/inventory.go:24`, used :156): each
    `[tasks]` target is below `.config/mise/tasks`.
  - The `_scripts/` rule (`cli/internal/source/inventory.go:273-283`).
    All 9 library entries of `repo/tools/` and `macos/tools/` already write
    `library = true`.
  - The hint texts: `nextRepo = "MISE_ENV=dev mise run setup"`
    (`cli/internal/tui/review.go:24-26`, used :285, :379);
    "run mise run setup:configs" (`cli/internal/repo/repo.go:268`);
    "run mise run updateall:configs" (`cli/internal/macos/macos.go:256,
    :417`).
- **Who ships each port today.** `mise`: `code:format`, `code:lint`,
  `code:sec`, `code:lsp:check`, `git:worktree:setup`, `setup`, `test`,
  `test:e2e`, `test:golden`. `git`: `git:merge:<branch>`,
  `git:worktree:create`, `git:worktree:delete`. `pre-commit`:
  `code:precommit`. No tool ships `p:<id>:deploy` (stackgen packs do).
- **Who runs `own_tasks`.** `code/format/_default.py`, `code/lint/_default.py`,
  `code/sec/_default.py`, `test/_default.py`, `test/e2e/_default.py`,
  `test/golden/_default.py` (own group); `setup/_default.py` and
  `git/worktree/setup.py` (`setup:secrets`, `setup:deps`). All of them ship
  from `repo/tools/mise/`.
- **How tools.toml is read.** `source.Manifest`
  (`cli/internal/source/manifest.go:82-125`), `source.FileEntry`
  (manifest.go:18-43), the cross-tool `source.Index`
  (`cli/internal/source/check.go:22-35`, owner maps such as `MiseOwner` and
  `LSPOwner`, the duplicate check :109-115). `openRepo` (check.go:64-131)
  calls `LoadManifest` (manifest.go:171-225) and `repoLines`
  (manifest.go:229-360). Task entry keys: `tasksKind.keys`
  (inventory.go:153-158); an unknown entry key is refused at
  inventory.go:221-227. On the repo side an unknown top-level key is not
  refused; on the Mac side `macosRules` refuses it (check.go:~360-363,
  "is for repo tools only" at :360).
- **Where the catalog is open.** `describe` opens it through
  `a.catalogIndex()` (`cli/internal/cli/values.go:473-494`). `contract`
  opens nothing today (`docs/design/cli.md:119`, :998). `migrate` has
  `sel.Idx` when `dropCopies` runs. `check` opens the index only in its
  `scripts` stage (`cli/internal/repo/rules.go:606-630`), after `old-forms`;
  the clone path is in `BOOTSTRAP_CLONE` (`core.OpenClone`,
  `cli/internal/core/clone.go:141`).
- **Tests that pin the lists:** `cli/internal/contract/contract_test.go:51-65`,
  `cli/internal/cli/contract_test.go:47-61`,
  `cli/internal/cli/catalog_test.go:~110-167`,
  `e2e/repo/commands/json_test.go:25, :72`,
  `cli/internal/oldform/tasks_test.go:276-351`,
  `cli/internal/repo/check_test.go:172-186`,
  `e2e/repo/migrate/migrate_test.go:292, :369-387`. This folder keeps them
  green through the fallbacks; the catalog folder changes them.
- **The golden file** `cli/internal/source/testdata/toml-yq.golden` is
  generated from each TOML file of `repo/` and `macos/` only
  (`cli/internal/source/toml_test.go:32-45`):
  `UPDATE_GOLDEN=1 mise x -- go test ./internal/source` in `cli/`. This
  folder changes neither tree.
- **`docs/design/repo.md:499-504`** lists the `NN-` warning among the local
  rules that need no clone; D10 makes it read the catalog.
- **Docs that describe the lists:** `docs/design/tools.md` (top-level keys
  :46-68, refusal :72-80, `[tasks]` keys :284-293, task rules :297-306),
  `docs/design/cli.md` (:51, :119, :121, migrate step 4 :330-366, the JSON
  shapes :998-1000, `old-forms` :1022-1033, the task ports :1054-1066).
- **Gates and commits.** The gate tasks are in `mise tasks ls --hidden`.
  The commit types are those of `.config/git-conventional-commits.yaml`,
  with no scope. The project is `bootstrap` (`cli/`, release
  `bootstrap@X.Y.Z`). `cli/VERSION` is 6.2.0.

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
and answers; the resumed unit applies them and returns the whole block again
(the execute skill's `references/questions.md`).

## Out of scope

- Declaring the keys in `repo/tools/` and `macos/tools/`, and dropping the
  fixed lists: the catalog folder `2026-11-28-task-keys-catalog`, after the
  release (D8).
- `TaskPorts`, the `50-local` moves, `copyPlaces` and the old `TasksDir` of
  `oldform`: plan 8 of the chain (D13).
- `mise tasks ls` in `core.TaskNames`: plan 2 of the chain (the mise runner).
- The `code:check` group itself: the last plan of the chain.
- The vwf plugin and CI: not asked.

## Parked

- B31: the catalog half of plan 1, `docs/plans/2026-11-28-task-keys-catalog`.
- B31: plans 2 to 9 of the chain (T2+T3 mise env, schema and paths; T10
  `bootstrap lsp`; T4+T11 branch model, commits, release, tool keys of
  repo.toml; T5 the pack `base`; T6 project discovery; T7 Mac packages and the
  backup; T8 old forms as tool migrate scripts; T9 formatter conventions),
  each an engine folder and a catalog folder, then plan 10, the `code:check`
  group. The themes and their `file:line` pointers are in
  `docs/scratchpad/engine-hardcoding/report.md` of the main checkout.

## Launch

This folder is already committed and pushed on the branch it was planned on, so
the run's worktree — cut from the integration branch — can see it.

Run in a fresh context — a fresh session, or a runner that `all` dispatches —
whichever kind the plan is:

/vwf:execute docs/plans/2026-11-28-task-keys-engine

or let the queue pick it, by priority:

/vwf:execute next

or run every runnable plan, highest priority first:

/vwf:execute all
