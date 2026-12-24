# U2 — The skill git-workflow

- **Read first:** `macos/tools/git/tools.toml`, `macos/tools/fnox/tools.toml`
  and
  its skill `secrets` (the model of a skill in `$HOME`), "Skills" of
  `docs/design/tools.md`, `e2e/macostools/claude_test.go`, and the contract in
  `index.md`.
- **Lazy-load:** the old skill, in
  `$HOME/Projects/github.com/virajp/claude-plugins`:
  `git show vwf-v26.2.0:plugins/vwf/skills/git-workflow/SKILL.md` and its
  `references/`. `docs/memory/decisions/2026-12-23-lean-skill-samples.md`, when
  it
  exists: its remarks win over D22 for the style.

## Ruling

> D1: bootstrap owns the skill git-workflow, at user level, in the git tool of
> macos/tools/. It replaces the ruling OW2 of 2026-11-14 (the plugin skill
> owned the git decisions) and adds a second skill to D8 of 2026-11-28. A
> plugin calls the skill when it is present, and works without it.

> D2: The skill names no vwf. It keeps the generic rule that a caller can give
> its preferences: isolate without a question, the branch name, commit only,
> land and clean without a question. When a caller has a recorded consent, the
> skill asks nothing, because a question stops an unattended run.

> D3: The skill uses plain git with the same safety rules.

> D13: git:worktree:update merges the core branch into the work branch, in
> each landing mode. All commit ids stay, each conflict comes one time, a
> normal push is enough, and the records of submodule commits stay correct.
> The rebase of git:land:close stays, because its branch is short and local.

> D16: The task aborts the merge of that repository, names the files, and
> exits 1. If a submodule stops, its outer worktree does not move and is
> skipped. A sibling still moves. The agent then does the merge by hand with
> the same ref. It can resolve the conflict without a question when the intent
> of both sides is clear, and then runs the tests. If the intent is not clear,
> it stops and asks.

> D17: git:worktree:update commits no submodule pointer. The pointer commit is
> a step of the landing, after the submodule lands, because origin has the
> submodule commits only then.

> D18: After a commit, before it starts the next piece of work, and before the
> landing. There is no timer.

> D19: The landing of default_branch in the repo.toml of each repository
> decides. Under pr, git:worktree:create pushes the new branch and sets its
> upstream. Under direct-merge and direct-commit, or without a repo.toml or an
> origin, the branch stays local with no upstream. If the push fails, the
> worktree stays and the task prints a warning with the push command, and
> exits 0. A branch of git:land:open stays local until close. Only a new
> branch gets the push, not a branch that exists.

> D20: Under pr, the skill pushes the work branch after each commit without a
> question, because the pr landing is the consent, and git:worktree:update
> pushes after its merge. Each other push needs the request of the user. No
> task and no rule uses a force push. When the branch is gone from origin
> although it has an upstream, git:worktree:update does not push, and a
> warning says so. (The last sentence: decided by the planner.)

> D21: default_branch: the base of each new branch and the destination of each
> landing, with no question. merge_from and merge_never: the permitted route;
> the skill never offers another one. landing pr: after the push, the worktree
> stays until the request merges, and then the cleanup removes it. landing
> direct-merge: the landing removes the worktree immediately. landing
> direct-commit: a small change can go directly on the core branch, with no
> worktree and no question. [commits].scopes: the commit scope; without the
> key, the member names are the scopes, so the folder of the changed files
> gives it, and changes in more than one member have no scope. [members] and
> [home]: a submodule uses the worktree of the base repository, a sibling gets
> its own worktree with the same branch name, and the landing order is
> submodules, siblings, then the base. [release.<project>.<kind>]: after a
> landing on the branch of a release, the skill names the applicable release
> task, and runs it only on request. A preference of the caller or the words
> of the user win over these defaults, but never over merge_from, merge_never
> or a safety rule.

> D22: Only customisation stays (ruling 3 of 2026-12-23). At most 60 lines for
> SKILL.md and 25 for references/conventions.md, 40 for each other reference
> file. The frontmatter and the header lines do not count. Dropped: the table
> of useful git commands, the shell code that the tasks replace, the list of
> the vwf callers, and the line model: sonnet.

## Edits

1. **`macos/tools/git/tools.toml`** — six `[files]` entries below
   `.claude/skills/git-workflow/`, with no `root` and with
   `when = "claude.skills"`: `SKILL.md` (template), `references/conventions.md`,
   `references/landing.md`, `references/long-runs.md`,
   `references/plain-git.md` (copy) and `references/local.md` (seed). Change the
   header comment, `description` and `summary` (47 characters at most). The
   lines
   `[defaults.skill.lines]` stay for `git-identity` only.
2. **`macos/tools/git/files/.claude/skills/git-workflow/`** — the six files:
   - `SKILL.md.tmpl`: name `git-workflow`; the description says to use it for
     each
     git action that changes a repository. The user can call it, so it has no
     `user-invocable: false`. Content: when a worktree is necessary; the
     outermost
     repository for a submodule, and the sibling rule; only the `git:*` tasks
     make
     and remove a worktree, never a worktree tool of Claude Code; the
     preferences
     of a caller (D2); the commit steps (`mise run code:precommit` before the
     staging, a second run when a hook changed a file, `git add <files>` and
     never
     `git add -A`, the types and scopes of
     `.config/git-conventional-commits.yaml`, a new commit after a failed hook);
     the push rule (D19, D20); the choice after a commit (commit only; land and
     clean; land and keep), with the words of the landing of the destination;
     the
     safety rules: no force push, no `--no-verify`, no `--amend` after a failed
     hook, no `reset --hard`, no change of the git config, no removal of an
     unmerged or remote branch without a request, and no abort of a merge in the
     main checkout.
   - `references/landing.md`: the order of the landing with submodules, pointers
     and siblings; `git:merge:<branch>`; the `pr` landing and how to wait for
     the
     request; each result of `git:land:close` and what to do for it, with
     `unpushed`; a conflict in the main checkout is a stop for the user; then
     `git:worktree:delete`, and `git:worktree:clean` for the older ones; the
     write
     to a core branch outside a work branch goes through `git:land:open` and
     `git:land:close`; the release task (D21).
   - `references/long-runs.md`: D13, D16, D17, D18: when to run
     `git:worktree:update`, its results, and the merge by hand with the same
     ref.
   - `references/plain-git.md`: D3, with the checks of D4 before a removal.
   - `references/conventions.md`: the keys of `repo.toml` and what each one
     decides (D21), read with `bootstrap config get <key> --json`; the lock; the
     names of a branch and its worktree; the quiet time.
   - `references/local.md`: a seed in the form of the other Mac skills.
3. **`e2e/macostools/claude_test.go`** — the skill is in `$HOME`, also without
   `backup`, `local.md` keeps a change of the user, and `skills = false` ships
   no
   file. Add a check of the limits of D22 on the source files.

## Verification

- `mise x -- go test ./e2e/macostools/` is green.
- `grep -rniE 'vwf|stackgen' macos/tools/git` finds nothing.
- Each named task and flag exists in the contract of `index.md` or in
  `repo/tools/`.

## Guardrails

- ASD-STE100 for all the text. Width 80. The Mac sync has no formatter, so the
  source has the wrap of dprint.
- The header is on lines 2 and 3 of `SKILL.md`, inside the frontmatter, and in
  an
  HTML comment at the top of each copied reference file.
- The template delimiters are `<%` and `%>`.
- Do not edit a doc, `git-identity` or the merge spec of `~/.claude/CLAUDE.md`.

## Commit

`feat: the user-level skill git-workflow`
