# Plan — The tools declare their task groups, ports, task root, part pattern and hints, and the engine drops its fixed lists (2026-11-28)

## Goal

After this plan lands, the engine outside the old-form code of
`cli/internal/oldform/` (plan 8, D20) names no task group, task port, task
root, part pattern or task command. The `mise`, `git` and `pre-commit` tools
declare
them in `tools.toml`, and a new group or port needs no engine release.

This is the catalog half of plan 1 of a chain that moves all domain knowledge
out of the engine before B31 (`code:check`). The engine half,
`docs/plans/2026-11-28-task-keys-engine`, taught the engine the five keys
with a fallback to the fixed lists. The user cuts a release of that engine by
hand before this folder runs (D8): the first wave gate line fails while
`cli/VERSION` is 6.2.0.

One recorded decision is reversed (D18): the `#MISE depends` exception of the
`NN-` warning goes away. It reverses D18 of
`docs/plans/archived/2026-11-14-task-ports` and the accepted false warning of
`docs/memory/decisions/2026-11-18-python-tasks.md` (D14). The user chose it
with D6. The rule of `TestEngineNamesNoTool` grows into a decision record
(D17), which names the reversal.

## Facts the survey established

- The engine half added: `dispatches` on a task entry, the top-level `ports`,
  `tasks_root`, `part_pattern` and `[hints]`, the index accessors, and the
  fallbacks `contract.Ports`, `oldform.DispatcherDirs`, `partRe`,
  `source.TasksTarget` and the hint texts in `cli/internal/tui/review.go`,
  `cli/internal/repo/repo.go` and `cli/internal/macos/macos.go`. Read its
  commits (`git log --oneline -- cli/internal`) and its `index.json` for the
  accessor names (its units' `DECIDED:` lines are in the run log).
- **The values to declare.**
  - `repo/tools/mise/tools.toml`: `tasks_root = ".config/mise/tasks"`;
    `part_pattern = "^[0-9][0-9]-."`; `[hints]` `next = "MISE_ENV=dev mise run
    setup"` only (D7); `ports = ["code:format",
    "code:lint", "code:lsp:check", "code:sec", "git:worktree:setup",
    "p:<id>:deploy", "setup", "test", "test:e2e", "test:golden"]`;
    `dispatches` on `code/format/_default.py` (:113), `code/lint/_default.py`
    (:117), `code/sec/_default.py` (:127), `test/_default.py` (:148),
    `test/e2e/_default.py` (:151), `test/golden/_default.py` (:154), and
    `["setup/deps", "setup/secrets"]` on `setup/_default.py` (:137) and on
    `git/worktree/setup.py` (:133).
  - `repo/tools/git/tools.toml`: `ports = ["git:merge:<branch>",
    "git:worktree:create", "git:worktree:delete"]` (the tasks at :86, :90,
    :105, :108).
  - `repo/tools/pre-commit/tools.toml`: `ports = ["code:precommit"]` (the task
    at :104).
  - `macos/tools/mise/tools.toml`: `tasks_root = ".config/mise/tasks"`;
    `[hints]` `next = "mise run updateall:configs"` (D7).
  - This repository's own `.config/mise/tasks/test/go.py` (task `test:go`)
    has no `NN-` name; only `# MISE depends=["test:go"]` of `50-local.py:7`
    keeps it from the warning today. D19 makes it the part `10-go.py`. The
    name `test:go` is in `CLAUDE.md` (:110, :609, :614) and
    `docs/design/cli.md` (:75, :1035).
- **The engine places to clean.** `cli/internal/contract/contract.go:23-40`;
  `cli/internal/oldform/tasks.go:38-40` (`DispatcherDirs`), :223 (`partRe`),
  the `#MISE depends` exception in `UnnamedParts` (:231-271);
  `cli/internal/source/inventory.go:24` (`TasksTarget`); the hint fallbacks.
  `oldform.TasksDir`, `LocalPart`, `TaskPorts` and `copies.go` stay (D13).
- **Tests that pin the lists:** `cli/internal/contract/contract_test.go:51-65`,
  `cli/internal/cli/contract_test.go:47-61`,
  `cli/internal/cli/catalog_test.go:~110-167, :170-`,
  `e2e/repo/commands/json_test.go:25, :72`,
  `cli/internal/oldform/tasks_test.go:276-351`,
  `cli/internal/repo/check_test.go:172-186`,
  `e2e/repo/migrate/migrate_test.go:292, :369-387`.
- **Docs that describe the lists and rules:** `CLAUDE.md` (the cli/ item of
  "Layout rule", "Task scripts" :227-231 the groups of `own_tasks`),
  `docs/design/tools.md` (:46-68, :284-306), `docs/design/cli.md` (:119,
  :330-366, :998-1000, :1022-1033, :1054-1066), `docs/design/mise.md`
  (:597-627, :712), `docs/sync/tools/mise.md` (:49-58),
  `docs/sync/tools/git.md`,
  `docs/sync/tools/pre-commit.md`, `docs/setup/tools.md` (the mise section),
  `docs/sync/migrate.md` (last item M62 at :1855; the table of items near
  :17-65).
- **Decision records** have no frontmatter: a header line
  `DECISION <date> ★<1-5> | <scope> | <ruling> | alt rejected: <list>`, then
  `# <title>`, a provenance paragraph, `## The rulings` with
  `**<Name> (D<n>).** <ruling>. Rejected: <alternatives>.`, and a closing
  section (`docs/memory/decisions/2026-11-15-gate-file-sets.md`).
- **The golden file** `cli/internal/source/testdata/toml-yq.golden` changes
  with each `tools.toml` of `repo/` and `macos/`: `UPDATE_GOLDEN=1 mise x --
  go test ./internal/source` in `cli/`.
- **Gates and commits** as in the engine half. The project is `bootstrap`.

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

- The old task names of `cli/internal/oldform/rename.go` (`mise run
  setup:worktree`, `mise run git:worktree:setup`): plan 8 (D20).
- `TaskPorts`, the `50-local` moves, `copyPlaces` and the old `TasksDir` of
  `oldform`: plan 8 of the chain (D13).
- `mise tasks ls` in `core.TaskNames`: plan 2 of the chain.
- The `code:check` group: the last plan of the chain.
- The vwf plugin and CI: not asked.

## Parked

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
whichever kind the plan is, after the release of the engine half:

/vwf:execute docs/plans/2026-11-28-task-keys-catalog

or let the queue pick it, by priority:

/vwf:execute next

or run every runnable plan, highest priority first:

/vwf:execute all
