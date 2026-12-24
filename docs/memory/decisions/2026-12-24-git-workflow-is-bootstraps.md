DECISION 2026-12-24 ★4 | repo:bootstrap, repo:claude-plugins, repo/tools/git,
macos/tools/git, plugin:vwf | bootstrap owns the git workflow of an agent: the
user-level skill git-workflow, the git:land tasks (the safe write to a core
branch), git:worktree:update and git:worktree:clean, with a JSON contract that
vwf builds on | alt rejected: the skill stays in the plugin, a skill of each
repository

# The git workflow of an agent belongs to bootstrap

The user ruled this in the plan interview of
`docs/plans/2026-12-24-git-workflow` (its decisions D1 to D40) on 2026-12-24.
The full rulings, and the JSON contract of the tasks, are in the `index.md` of
that plan folder. `docs/sync/vwf.md` ("The git workflow") holds the contract
for a plugin.

## Reversals

- **OW2 of 2026-11-14** (`2026-11-14-bootstrap-plugins-split.md`, "Ownership
  (OW2)"): the `git-workflow` skill of the plugin was the one place for the git
  decisions. Now bootstrap owns the skill git-workflow, at user level, in the
  `git` tool of `macos/tools/`. A plugin calls the skill when it is present,
  and works without it (D1).
- **"Raw git for the worktrees (D3)" of 2026-11-14** (the R2 amendment of the
  same record): `git:worktree:delete` deleted the branch only when a core
  branch had it, and had no guard but the one of git. Now it also refuses a
  locked worktree, a submodule commit that origin does not have, a submodule
  stash and a changed copy of a `[worktree].files` file, and a merged request
  is also a proof (D24, D5). The worktree tasks still use raw git, not
  worktrunk.
- **D8 of 2026-11-28** (`2026-11-28-tool-skills-are-bootstraps.md`): the Mac
  skills were `secrets`, `mac-setup` and `git-identity`. The `git` tool now has
  a second skill, `git-workflow`, in `~/.claude/skills/` (D1).
- **D22 and D27 of the archived plan `2026-11-14-git-tasks`**: the proof of
  `git:worktree:delete` was a core branch, the local ref first, else
  `origin/<core>`. Now the proof is a core branch on origin or a local core
  branch, or a merged request into a core branch that holds the tip (D24, D5).

## The rulings, in short

- **The skill (D1, D2, D3, D21, D22).** `~/.claude/skills/git-workflow/` takes
  its decisions from `repo.toml`: `default_branch`, `merge_from` and
  `merge_never`, the `landing`, `[commits].scopes`, the members and the release
  tables. It names no vwf. A caller can give its preferences (isolate without a
  question, the branch name, commit only, land and clean without a question),
  and with a recorded consent the skill asks nothing, except for a safety rule.
  A repository without the `git:*` tasks gets plain git with the same safety
  rules. Only customisation stays: at most 60 lines for `SKILL.md`, 25 for
  `references/conventions.md` and 40 for each other reference file. Rejected:
  a list of the vwf callers, the text of the vwf skill copied.
- **The safe write to a core branch (D8, D9, D10, D32, D36, D38).** Four tasks,
  `git:land:open`, `git:land:close`, `git:land:abandon` and `git:land:finish`,
  with one library `_scripts/land.py`. Each prints one JSON object on stdout.
  A scratch branch has `branch.<name>.landBase` and the trailer
  `Git-Land: close`; open locks its worktree with the reason
  `git:land: <name>`. Rejected: one task with a verb, the old names `Vwf-Land`
  and `vwfLandBase`, no lock, a forced removal with no guard.
- **A finished worktree and the cleanup (D4, D5, D6, D7, D11, D12, D33, D34,
  D40).** `git:worktree:clean` removes a worktree only when a core branch on
  origin or a merged request holds its commits, it has no change, its
  submodules have no commit that origin lacks and no stash, it has no lock and
  no process, the quiet time of 24 hours is over, and its copied files are the
  same as in the main checkout. The lock is the only sign between a tool and
  the cleanup. It works on each member too, and removes with no question.
  Rejected: a check of each ignored file, the time of the git index, a file or
  a name pattern of a plugin, a dry run as the default.
- **The update of a long run (D13 to D18, D30, D31, D35, D39).**
  `git:worktree:update` merges the default branch into the work branch, never
  rebases, in each landing mode: the submodules with a work branch first, then
  the worktree, then the sibling worktrees. If one check fails, no repository
  moves. It commits no submodule pointer. A conflict aborts the merge of that
  repository, names the files and exits 1; the agent then merges by hand with
  the same ref, resolves the conflict without a question when the intent of
  both sides is clear and runs the tests, else it stops and asks (D16).
  Rejected: a rebase, a timer, a worktree left in the middle of the merge, an
  agent that never resolves a conflict.
- **The push (D19, D20, D23).** Under `pr`, `git:worktree:create` pushes a new
  branch, and the skill pushes after each commit. No task uses a force push.
  Under `pr`, `git:merge:<branch>` reuses an open request and prints its URL.
  Rejected: the skill decides without the values, a force push with a lease.
- **The guards of the delete (D24, D25).** See the reversals. A task that mise
  finds in the root repository from a submodule stops with code 2 by the
  predicate `checks.foreign_repository`; a linked worktree and its main
  checkout are one repository. Rejected: a flag that skips the guards, a copy
  of the predicate in each library.
- **A case that no ruling names (D37).** The task takes the safe result: it
  removes, moves and forces nothing in that repository, gives the kept, failed
  or warning form of the contract with a reason, and goes on with the other
  repositories. Rejected: a question for each such case.
- **The release (D26).** No engine change, no release, no migration step and no
  new version of the `git` tool.
