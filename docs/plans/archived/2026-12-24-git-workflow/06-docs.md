# U6 — Docs

- **Read first:** `index.md` with the facts and the contract, each passage that
  a
  `DOCS FALSIFIED:` line names, and the tasks as they landed.

## Ruling

> D1: bootstrap owns the skill git-workflow, at user level, in the git tool of
> macos/tools/. It replaces the ruling OW2 of 2026-11-14 (the plugin skill
> owned the git decisions) and adds a second skill to D8 of 2026-11-28. A
> plugin calls the skill when it is present, and works without it.

> D26: No engine change and no release: the level is NONE. No migration step
> and no new version of the git tool, because no key, file or task goes away.

The rulings of all the units are in `index.md`.

## Edits

1. **`docs/memory/decisions/2026-12-24-git-workflow-is-bootstraps.md`** — the
   record: the rulings of `index.md` in short form with the rejected
   alternatives,
   and the reversals: OW2 and the part "Raw git for the worktrees (D3)" of
   `2026-11-14-bootstrap-plugins-split.md`, and D8 of
   `2026-11-28-tool-skills-are-bootstraps.md`. Add one line at each replaced
   ruling
   that points to the new record. It also names D22 and D27 of the archived plan
   `2026-11-14-git-tasks`.
2. **`docs/sync/vwf.md`** — the rows of the new tasks, the changed rows of
   `git:worktree:create` and `git:worktree:delete`, the key
   `repo.branches.<b>.landing`, and a new section with the full JSON contract of
   `index.md`, the lock (`git:land: <branch>`, and a caller locks its own
   worktree
   with its own reason and unlocks it before the removal), and the skill: its
   name,
   its path `~/.claude/skills/git-workflow/SKILL.md`, and the preferences.
3. **`docs/sync/tools/git.md`** — the files, the tasks, the ports, the text of
   `create`, `delete` and the merge under `pr`, the new tasks, the row of
   `landing`,
   and the worktrunk part: a branch of `wt` gets no push at its creation.
4. **`docs/sync/tools/mise.md`** — `git:worktree:setup` also runs from
   `git:worktree:update`, and the MERGED column of `git:worktree:list` uses only
   the local core branches.
5. **`docs/design/repo.md`** — the worktree tasks, the branch model and the
   landing.
   The sentence "No other task merges" is false now.
6. **`docs/design/bootstrap-config.md`** (the readers of `default_branch`,
   `landing` and `[worktree].files`, and the effect of `pr`),
   **`docs/design/mise.md`** (the task row, the ports, the library table),
   **`docs/design/packs.md`** (the row of `git`), **`docs/design/tools.md`**
   (the
   skill table, a skill with more reference files, and an owner with two
   skills),
   **`docs/design/mac.md`** (the work in the backup clone).
7. **`docs/setup/tools.md`** — the sections `claude` and `git`.
8. **`CLAUDE.md`** — the libraries of the `git` tool,
   `checks.foreign_repository`,
   and the test cases. Do not edit its bootstrap section.
9. Run `vwf:docs-sync` over the range, and fix each passage that it names.

## Verification

- `mise x -- mise run code:format --all` and `mise x -- mise run code:lint
  --all`
  are green.
- Each `DOCS FALSIFIED:` line of the units has an edit.
- The contract in `docs/sync/vwf.md` agrees with the output of the tasks in the
  tests.

## Commit

`docs: the git workflow, its tasks and their JSON contract`
