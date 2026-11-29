# U4 — Docs

- **Read first:** each owned doc, the sections the edits name.
- **Lazy-load:** the vwf `docs-sync` skill
  (`/Users/virajpatel/Projects/github.com/virajp/claude-plugins/.dev-marketplace/plugins/vwf/skills/docs-sync/SKILL.md`),
  `docs/memory/decisions/2026-11-15-gate-file-sets.md` (the record form),
  the memory rule
  `/Users/virajpatel/Projects/github.com/virajp/claude-plugins/.dev-marketplace/plugins/vwf/assets/memory.md`.

## Ruling

> D1: All 12 themes of docs/scratchpad/engine-hardcoding/report.md leave the
> engine before B31, as a chain of plan folders. User, 2026-11-28: 'Option B'.
> This folder is plan 1 (T1), catalog half.

> D6: The repo mise tool declares part_pattern = "^[0-9][0-9]-." (the rule of
> own_tasks in repo/tools/mise/tasks/helpers.py: two digits, a dash and at
> least one more character). For each group of dispatches, check warns about a
> file whose name does not match and does not start with _. The warning names
> the pattern and the tool that declares it, for example "has no name that
> matches ^[0-9][0-9]-. (part_pattern of mise), so its dispatcher does not run
> it". The #MISE depends exception goes away in the catalog folder. User,
> 2026-11-28: 'Option A'; the exact pattern and the text: planner, after the
> rulings review. As today, the warning is only for a regular file with an
> exec bit. (Round 3.)

> D8: Two folders, with a release by hand between them. This catalog folder
> runs only after the release of the engine folder and only with that release
> installed: the first wave gate line fails while cli/VERSION is 6.2.0, and
> the second fails while the installed engine (mise x -- bootstrap --version)
> is not the version of cli/VERSION (run mise upgrade github:virajp/bootstrap,
> or mise install, first). The executor runs the wave gate once before wave 1
> (vwf change-plan gates-consent.md: once before wave 1, and after every
> wave), so the run stops before U1. User, 2026-11-28: 'Option A'; the
> installed-engine line: planner, rulings review round 2.

> D10: With BOOTSTRAP_CLONE set and an index that opens, check reads the
> groups (dispatches of all catalog tools) and the pattern from the catalog.
> Without it, or when the index cannot open, check skips the NN- warning. It
> adds no line of its own: the one warning of the scripts stage
> (cli/internal/repo/rules.go:609) becomes "no clone of bootstrap - the check
> scripts of the tools and the NN- check of the task groups were skipped", so
> a check with no clone keeps one warning, as today. When the index cannot
> open, the scripts stage reports the error once, as today. With no tool that
> declares part_pattern or a group, there is nothing to warn about.
> HeaderCopies (migrate) with no selected tool that declares dispatches finds
> no copies. Text: planner, rulings review round 2.

> D18: Yes. It reverses D18 of docs/plans/archived/2026-11-14-task-ports (a
> file whose task a #MISE depends line of the same folder names is not a part
> and gets no warning) and the accepted false warning of
> docs/memory/decisions/2026-11-18-python-tasks.md (D14). The user chose it
> with D6, 2026-11-28: the option text said that the exception goes away. The
> D17 record names both as reversed.

> D19: Rename .config/mise/tasks/test/go.py to
> .config/mise/tasks/test/10-go.py: a part of test that runs before 50-local.
> 50-local.py drops its # MISE depends=["test:go"] line. 10-go.py declares #
> USAGE flag "--all" (accepted, no effect), because the test dispatcher passes
> its arguments unchanged to each part. The task name test:go becomes
> test:10-go in CLAUDE.md (:110, :609, :614) and docs/design/cli.md (:75,
> :1035). User, after the rulings review, 'A'.

> D17: U4 writes
> docs/memory/decisions/2026-11-28-engine-names-no-domain-knowledge.md: the
> engine names no tool and no other domain knowledge (task groups, ports, task
> paths, env names, branch names, pack names, tool history); the tool config
> owns it; each new key lands as an engine folder, a release by hand and a
> catalog folder. It widens the rule of TestEngineNamesNoTool. CLAUDE.md
> (Layout rule, the cli/ item) says the same in one sentence.

> The user, 2026-11-28: "Engine (the name itself states) should be agnostic
> and must only provide high level abstraction or capability to implement
> things. Rest tool config must handle".

## Edits

1. Run `/vwf:docs-sync` over the branch delta and apply its findings, plus
   each `DOCS FALSIFIED:` line of U1 and U2.
2. **`docs/memory/decisions/2026-11-28-engine-names-no-domain-knowledge.md`**
   — the record of D17, in the form of the facts section, with the rulings D1
   to D10 and D14 of this folder and their rejected alternatives, a
   `## Reversal` section for D18 (D18 of
   `docs/plans/archived/2026-11-14-task-ports` and D14 of
   `docs/memory/decisions/2026-11-18-python-tasks.md`), and a closing
   `## The chain` section that names the plans 2 to 10 of the Parked list.
3. **`CLAUDE.md`** — the cli/ item of "Layout rule": one sentence of D17 next
   to the `TestEngineNamesNoTool` sentence. "Task scripts": the groups that
   `own_tasks` runs come from `dispatches`; a leaf part matches
   `part_pattern`. `test:go` becomes `test:10-go`, a part of `test` that runs
   before `50-local` (D19; :110, :609, :614). Do not edit the bootstrap
   section above `bootstrap:end`.
4. **`docs/design/tools.md`, `docs/design/cli.md`, `docs/design/mise.md`** —
   remove each mention of the fixed lists and fallbacks of the engine half;
   the groups, ports, root, pattern and hints are catalog data; `mise.md`
   (:597-627, :712) names `dispatches` and `ports` of the mise tool; `cli.md`
   gives the D10 text of the scripts-stage warning and drops the fixed group
   list and the
   `#MISE depends` exception (:1022-1036), and names `test:10-go` for
   `test:go` (:75, :1035). **`docs/design/repo.md`**
   (:499-504): the `NN-` warning of the local rules needs the catalog
   (D10).
5. **`docs/sync/tools/mise.md`, `git.md`, `pre-commit.md`** — the new keys
   of each tool in the sections that list its values and rules (mise.md
   :49-58: a helper file in a group folder starts with `_`).
   **`docs/setup/tools.md`**
   — the mise section: `tasks_root` and `[hints]` `next` (D7, D9).
6. **`docs/sync/migrate.md`** — item M63, "A helper task in a group folder":
   a consumer file in a group folder (for example `code/lint/`) whose name has
   no `NN-` and no `_`, which a `#MISE depends` line runs, now gets a
   warning; rename it with a leading `_` and change the `#MISE depends` line.
   Add its row to the table of items at the top. In M42 (:1168-1171), remove
   the text of the `#MISE depends` exception and point to M63.

## Verification

- `mise x -- mise run code:format --all` and `mise x -- mise run code:lint
  --all` are green.
- `grep -n "M63" docs/sync/migrate.md` finds the heading and the table row.
- `grep -n "DispatcherDirs\|contract.Ports" docs/ CLAUDE.md -r` finds nothing
  outside `docs/plans/` and `docs/memory/`.

## Guardrails

- Edit only the owned docs. Write in the style of the docs (ASD-STE100).
- The bootstrap section at the top of `CLAUDE.md` is a synced copy: do not
  edit it.

## Commit

`docs: the engine names no task group or port`
