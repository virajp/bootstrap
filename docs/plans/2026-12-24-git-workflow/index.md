# Plan — The git workflow of an agent (2026-12-24)

## Goal

After this plan, bootstrap owns the git workflow of an agent: a user-level skill
that takes its decisions from `repo.toml`, the safe write to a core branch, the
update of a long run, and a cleanup that removes only finished work.

The source is a prompt of the user of 2026-12-24 and an interview on the same
day.
The prompt file is not in git, so this folder holds all that a unit needs.

**Reversals:** OW2 and "Raw git for the worktrees (D3)" of
`docs/memory/decisions/2026-11-14-bootstrap-plugins-split.md`, D8 of
`docs/memory/decisions/2026-11-28-tool-skills-are-bootstraps.md`, and D22 and
D27 of
the archived plan `2026-11-14-git-tasks`. U6 writes the record.

## Rulings

- **D1, who owns the git workflow of an agent.** bootstrap owns the skill
  git-workflow, at user level, in the git tool of macos/tools/. It replaces the
  ruling OW2 of 2026-11-14 (the plugin skill owned the git decisions) and adds a
  second skill to D8 of 2026-11-28. A plugin calls the skill when it is present,
  and works without it. Rejected: A skill of each repository, or the skill stays
  in the plugin.
- **D2, whether the skill names vwf.** The skill names no vwf. It keeps the
  generic rule that a caller can give its preferences: isolate without a
  question, the branch name, commit only, land and clean without a question.
  When a caller has a recorded consent, the skill asks nothing, because a
  question stops an unattended run. Rejected: A list of the vwf callers in the
  skill.
- _*D3, a repository without the git:* tasks._* The skill uses plain git with
  the same safety rules. Rejected: The skill stops there.
- **D4, when a worktree is finished.** All of these must be true. (1) A core
  branch on origin has each of its commits, or a merged pull request holds them;
  without a remote, the local core branch counts. (2) It has no uncommitted or
  untracked file. (3) origin has all the commits of each submodule, and the
  submodule has no stash. (4) It is not locked with git worktree lock. (5) No
  process has its working folder in it. (6) The quiet time of 24 hours is over:
  no commit, merge or checkout in the worktree or in one of its submodules. (7)
  Each file of [worktree].files is the same as the file in the main checkout: a
  copy that is different, or that the main checkout does not have, keeps the
  worktree, and the report names the file. If a check cannot run, the worktree
  stays. The other ignored files are not examined. Rejected: A check of each
  ignored file (almost no worktree is then finished); the time of the git index
  (git status can write it).
- **D5, what proves that a pull request holds a branch.** The request is merged,
  its base is a core branch, and its head commit equals the local tip or has the
  local tip as an ancestor. A head commit that is not in the local clone, no
  forge command line tool, or a failed call is no proof. Rejected: The state
  merged alone.
- **D6, the sign between a tool and the cleanup.** The git worktree lock is the
  only sign. The cleanup keeps a locked worktree and shows its reason. bootstrap
  needs no knowledge of a plan of a plugin. Rejected: A file or a name pattern
  of a plugin.
- **D7, items that the cleanup only reports.** A folder in .worktrees/ (or
  worktrees/) that git does not list, and a worktree with no branch. Rejected:
  Their removal.
- **D8, the form of the safe write to a core branch.** Four tasks,
  git:land:open, git:land:close, git:land:abandon and git:land:finish, with one
  library _scripts/land.py. Each takes the branch name, not a path. Each always
  prints one JSON object on stdout, and all other text goes to stderr. The exit
  codes are 0, 1 and 2 as in land.mjs. Rejected: One task git:land with a verb.
- **D9, the marks of a scratch branch.** The commit trailer is Git-Land: close,
  and the git config keys are branch.<name>.landBase and
  branch.<name>.landSetup. The new tasks do not recognize a scratch branch of
  the old land.mjs. Rejected: The old names Vwf-Land and vwfLandBase.
- **D10, the lock of git:land:open.** open locks its worktree with the reason
  'git:land: <branch>' immediately after git:worktree:create. close, abandon and
  finish unlock it before they remove it. After a conflict or a failure of
  close, the lock stays. Rejected: No lock.
- **D11, the cleanup task.** git:worktree:clean works on this repository and on
  each submodule and sibling member on this machine, in each run. The default
  run removes with no question, and --dry-run removes nothing. It first runs git
  fetch --prune origin in each repository; if the fetch fails, each item of that
  repository stays. It also deletes a finished local branch that has no
  worktree, with the same proof and quiet time. It never deletes a core branch
  or a branch on origin. The quiet time has no option. The exit code is 0 also
  when items stay, and 1 when a fetch or a removal failed. No hook and no setup
  task runs it. It works from the main checkout, also when it starts in a linked
  worktree, so each folder of [members.*] is relative to the main checkout.
  Rejected: The members only with --all; a dry run as the default.
- **D12, the checks before a removal.** Immediately before it removes a
  worktree, the cleanup runs the lock, status and process checks again for that
  worktree, and makes sure that the branch still has the same tip. Rejected: One
  check at the start of the run.
- **D13, how a long run gets the changes of the core branch.**
  git:worktree:update merges the core branch into the work branch, in each
  landing mode. All commit ids stay, each conflict comes one time, a normal push
  is enough, and the records of submodule commits stay correct. The rebase of
  git:land:close stays, because its branch is short and local. Rejected: A
  rebase (new commit ids, a force push under pr, repeated conflicts, a new
  signature for each commit); a rebase for a local branch and a merge for a
  pushed one.
- **D14, the scope and the order of git:worktree:update.** It runs in the
  worktree. The order is: each submodule with a work branch, the deepest first,
  then this worktree, then each sibling worktree with the same branch name. In
  each repository, the merged ref is origin/<default branch>, by the values of
  that repository, else the local default branch when there is no remote. A
  submodule with no work branch moves to the commit that the updated branch
  records. Rejected: Only the base repository.
- **D15, the checks before git:worktree:update changes something.** Each
  repository in scope has no uncommitted or untracked file, no merge in
  progress, no lock with a reason that starts with 'git:land: ', a successful
  fetch, and no commit on the origin branch that the local branch lacks. A
  submodule without a work branch has no commit that is not on origin. If one
  check fails, no repository moves: the cause is failed and the others are
  skipped. Another lock does not stop the update. Rejected: Each lock stops the
  update (a run that locks its own worktree could then never update it).
- **D16, a conflict in git:worktree:update.** The task aborts the merge of that
  repository, names the files, and exits 1. If a submodule stops, its outer
  worktree does not move and is skipped. A sibling still moves. The agent then
  does the merge by hand with the same ref. It can resolve the conflict without
  a question when the intent of both sides is clear, and then runs the tests. If
  the intent is not clear, it stops and asks. Rejected: The worktree stays in
  the middle of the merge; the agent never resolves a conflict.
- **D17, the submodule pointers.** git:worktree:update commits no submodule
  pointer. The pointer commit is a step of the landing, after the submodule
  lands, because origin has the submodule commits only then. Rejected: A pointer
  commit in the update.
- **D18, when the agent runs git:worktree:update.** After a commit, before it
  starts the next piece of work, and before the landing. There is no timer.
  Rejected: A timer (an update in the middle of an edit is not safe).
- **D19, whether a work branch goes to origin.** The landing of default_branch
  in the repo.toml of each repository decides. Under pr, git:worktree:create
  pushes the new branch and sets its upstream. Under direct-merge and
  direct-commit, or without a repo.toml or an origin, the branch stays local
  with no upstream. If the push fails, the worktree stays and the task prints a
  warning with the push command, and exits 0. A branch of git:land:open stays
  local until close. Only a new branch gets the push, not a branch that exists.
  Rejected: The skill decides without the values.
- **D20, the push after a commit.** Under pr, the skill pushes the work branch
  after each commit without a question, because the pr landing is the consent,
  and git:worktree:update pushes after its merge. Each other push needs the
  request of the user. No task and no rule uses a force push. When the branch is
  gone from origin although it has an upstream, git:worktree:update does not
  push, and a warning says so. (The last sentence: decided by the planner.)
  Rejected: A force push with a lease after a rebase.
- **D21, the other decisions that repo.toml gives the skill.** default_branch:
  the base of each new branch and the destination of each landing, with no
  question. merge_from and merge_never: the permitted route; the skill never
  offers another one. landing pr: after the push, the worktree stays until the
  request merges, and then the cleanup removes it. landing direct-merge: the
  landing removes the worktree immediately. landing direct-commit: a small
  change can go directly on the core branch, with no worktree and no question.
  [commits].scopes: the commit scope; without the key, the member names are the
  scopes, so the folder of the changed files gives it, and changes in more than
  one member have no scope. [members] and [home]: a submodule uses the worktree
  of the base repository, a sibling gets its own worktree with the same branch
  name, and the landing order is submodules, siblings, then the base.
  [release.<project>.<kind>]: after a landing on the branch of a release, the
  skill names the applicable release task, and runs it only on request. A
  preference of the caller or the words of the user win over these defaults, but
  never over merge_from, merge_never or a safety rule. Rejected: environments,
  topology, [commits].style and [projects] as inputs (no git decision depends on
  them).
- **D22, the size and the content of the skill.** Only customisation stays
  (ruling 3 of 2026-12-23). At most 60 lines for SKILL.md and 25 for
  references/conventions.md, 40 for each other reference file. The frontmatter
  and the header lines do not count. Dropped: the table of useful git commands,
  the shell code that the tasks replace, the list of the vwf callers, and the
  line model: sonnet. Rejected: The text of the vwf skill, copied.
- **D23, an open pull request in the merge task.** Under pr, when an open
  request from the source to the destination exists, git:merge:<branch> pushes,
  prints the URL of the request, and exits 0. Today gh pr create stops with an
  error there. Rejected: The caller finds the open request.
- **D24, the guards of git:worktree:delete.** Before the removal, it refuses
  with exit 1: a locked worktree, a submodule commit that is not on origin, a
  submodule stash, and a changed or extra copy of a [worktree].files file. It
  deletes the branch when a core branch, local or on origin, has each of its
  commits, or when D5 proves a merged request. It has no quiet time and no
  process check, because the caller names the worktree. The other exit codes
  stay. Rejected: A flag that skips the guards.
- **D25, a task that mise finds in the wrong repository.** In a submodule, mise
  can run the task of the root repository. Each new task and git:worktree:delete
  stop with exit 2 in that case, by the rule that the merge tasks use today. The
  predicate moves to checks.py, and merge.py keeps its messages and its exit
  code 1. A linked worktree and its main checkout are the same repository, so a
  run from the shell of a worktree with --cd to its main checkout passes, also
  in the merge tasks. (The last sentence: decided by the planner.) Rejected: A
  copy of the function in each library.
- **D26, the release.** No engine change and no release: the level is NONE. No
  migration step and no new version of the git tool, because no key, file or
  task goes away. Rejected: A MINOR level.
- **D27, the review unit.** One review unit after U4, because the plan ships
  code that deletes worktrees and branches and that pushes. Rejected: Only the
  wave review.
- **D28, the execution mode.** teams, the default. The units of wave 1 have
  disjoint paths. Rejected: solo.
- **D29, the order against 2026-12-23-stack-knowledge-content.** This plan runs
  first. It gets into the requires list of that plan, whose priority becomes 40.
  The planner writes both edits when it lands this folder. No unit edits these
  two files. Rejected: This plan last.
- **D30, what a work branch of a submodule is, and how its pointer counts.** A
  submodule has a work branch when its HEAD is on a branch that is not a core
  branch of the submodule. A detached HEAD or a core branch is no work branch.
  In D15, the changed pointer of a submodule with a work branch is not an
  uncommitted change. The changed pointer of another submodule is one. A failed
  check of a submodule with no work branch gives failed to the repository that
  holds it, and the reason names the submodule. (Decided by the planner.)
  Rejected: Only the branch name of the outer worktree.
- **D31, how git:worktree:update keeps the work branches of the submodules.** It
  moves the submodules level by level, without --recursive, and never moves one
  with a work branch, also when that one is nested in a submodule that moves. It
  runs git:worktree:setup with an environment config
  submodule.<name>.update=none for each submodule with a work branch, because
  the setup runs git submodule update --init --recursive, which detaches a work
  branch. A scratch test showed both effects. When the move of a submodule fails
  after the outer merge, the outer result stays moved with a warning, and the
  merge stays. (Decided by the planner.) Rejected: A change of
  git:worktree:setup.
- **D32, the limits of close, abandon and finish.** close works only on a branch
  with the key landBase; another branch gives failed. A lock with a reason that
  does not start with 'git:land: ' stops close with failed, and abandon with
  abandoned false; neither removes that lock. The removal obeys the guards of
  D24 for the submodule commits and stashes in each case, and for the copied
  files after a landing. --force is only for a scratch branch, after these
  guards. A refused removal after a landing gives a warning, and the lock does
  not come back. A refused abandon sets the lock again and gives exit 1. For a
  branch that is not a scratch branch, abandon runs git:worktree:delete: a
  removed worktree with a kept branch is abandoned true with a warning, and a
  worktree that stays is abandoned false. finish removes a worktree that is
  left, only for a scratch branch and by the same rules; when a worktree stays,
  finished is false, and command is git:worktree:delete. (Decided by the
  planner.) Rejected: The forced removal of the source, with no guard.
- **D33, the limits of the submodule proof.** A merged request (D5) of a
  submodule branch also proves the commits of that branch. A submodule with no
  origin is a check that cannot run. A submodule that is not initialized, with
  no git folder below modules/ of the worktree, has nothing to lose and passes
  each check; with such a git folder, the check cannot run. The cleanup runs git
  fetch --prune origin in the submodules of a worktree when each other check
  passed, and a failed fetch keeps the worktree. git:worktree:delete does no
  fetch: a ref of origin that it has is the proof. (Decided by the planner.)
  Rejected: A fetch in the delete task (it works without a network today).
- **D34, a worktree whose folder is gone.** The cleanup keeps its entry and its
  branch, with a reason that names git worktree prune. git:worktree:delete
  removes the entry as today, but refuses when a git folder below modules/ of
  that worktree exists, because it can hold submodule commits. (Decided by the
  planner.) Rejected: git worktree prune in the cleanup.
- **D35, the files that a setup changes after git:worktree:update.** They stay,
  and the warning names them, because the worktree belongs to the user or the
  agent. Only git:land:open puts such files back. (Decided by the planner.)
  Rejected: The restore of git:land:open.
- **D36, the meaning of exit 2 and the failures in the middle.** A failed fetch
  in git:worktree:update is the result failed with exit 1. git:land:open has no
  JSON for a failure: exit 2, after it unlocks and removes the worktree and the
  branch that it made, as the source does. If that removal fails, stderr names
  what stays. In git:land:finish, a failed git branch -D gives finished false
  with that command. (Decided by the planner.) Rejected: An error object in the
  JSON.
- **D37, a case that no ruling names.** The task takes the safe result: it
  removes nothing, moves nothing and forces nothing in that repository, gives
  the kept, failed or warning form of the contract with a reason, and goes on
  with the other repositories. The unit reports the case in DECIDED. It asks a
  question only when the contract has no form for the case. (Decided by the
  planner.) Rejected: A question for each such case.
- **D38, the branch of git:land under pr.** close removes its worktree also when
  the shell is inside it, as the source does. When origin already has the
  scratch branch, a retry of close does no rebase: it commits, and runs
  git:merge:<into>, which pushes. The cleanup keeps each branch with the key
  landBase, and the reason names git:land:finish, because only finish deletes
  the branch on origin. (Decided by the planner.) Rejected: A rebase and a force
  push.
- **D39, the scope limits of the update.** A repository with an origin but no
  origin/<default branch> gives failed, as a check of D15, so no repository
  moves. A stopped submodule stops only the repositories that hold it: another
  submodule and a sibling still move. A sibling worktree has the same order: its
  submodules with a work branch first, then the sibling. (Decided by the
  planner.) Rejected: A stop of the full run.
- **D40, the report limits of the cleanup.** A failed fetch in a submodule gives
  the line kept with its reason, and exit 1. Values of a member that cannot be
  read give one line with the kind repository and the result failed in the
  cleanup, exit 1, and the other repositories go on. In the update, they are a
  failed check of D15, so no repository moves. After a failed fetch of a
  repository, its one line is the only line for that repository. A parent folder
  of a listed worktree is not reported, and the cleanup removes the parent
  folders below .worktrees/ that a removal leaves empty. (Decided by the
  planner.) Rejected: A stop of the full run.

## The JSON contract

A session in claude-plugins builds vwf on this contract. A unit does not change
a
key, a value or an exit code: it asks a question.

**The common rules of the output**

- stdout has only the JSON. All other text goes to stderr, also the output of
  each called task, of git and of the print functions (`file=sys.stderr`).
- Exit 2 is a usage error, or a failure with no result in the list below:
  nothing
  on stdout. stderr has the reason, and names each item that stays.
- Each path is absolute, and each commit id is full. A key marked `?` is absent
  when it has no value. Only `url` can be `null`.
- Each task works with `mise run --cd <repo> <task>`, also when `<repo>` is a
  submodule. The shell can be in `<repo>`, in one of its worktrees or outside
  it,
  but not in a submodule of `<repo>`: that is exit 2.

**`git:land:*`: always one JSON object, also on a terminal**

```text
git:land:open <name> --into <branch>
  0  {"worktree": str, "branch": str, "into": str, "base": str, "warning"?: str}
git:land:close <name> --into <branch> --message <text>
  0  {"landed": true, "commit": str, "warning"?: str}
  1  {"landed": false, "kind": "pr", "url": str|null, "branch": str, "warning"?: str}
  1  {"landed": false, "kind": "conflict", "files": [str], "reason": str, "warning"?: str}
  1  {"landed": false, "kind": "failed", "reason": str, "unpushed"?: true, "warning"?: str}
git:land:abandon <name>
  0  {"abandoned": true, "branch": str, "warning"?: str}
  1  {"abandoned": false, "branch": str, "reason": str}
git:land:finish <name> --into <branch>
  0  {"finished": true, "warning"?: str}
  1  {"finished": false, "reason": str, "command": str}
```

`base` is the ref: `origin/<into>`, or `<into>` without a remote. The `warning`
of `open` is a setup that failed: the worktree is usable.

**`git:worktree:update [--no-setup]`: one JSON object when stdout is not a
terminal, text on a terminal**

```text
{"repositories": [{
  "path": str, "type": "root"|"submodule"|"sibling", "branch": str, "ref"?: str,
  "result": "moved"|"current"|"conflict"|"skipped"|"failed",
  "before": str, "after": str, "files"?: [str], "reason"?: str,
  "pushed": bool, "setup": "ran"|"failed"|"skipped", "warning"?: str}]}
```

- `ref` is the merged ref, absent only when the values cannot be read. `before`
  and `after` are the ids of HEAD, equal
  unless the result is `moved`.
- `files` is present only for `conflict`. `reason` is present for `conflict`,
  `skipped` and `failed`.
- A submodule with no work branch is not listed.
- `pushed` is true only under the `pr` landing. A failed push gives `false` and
  a `warning`, and the result stays `moved`.
- Exit 0 when each result is `moved` or `current`, also with `setup` `failed`.
  Exit 1 for each `conflict`, `skipped` or `failed`.

**`git:worktree:clean [--dry-run]`: JSON Lines when stdout is not a terminal,
text on a terminal**

```text
{"repository": str, "kind": "worktree"|"branch"|"folder"|"repository",
 "path"?: str, "branch"?: str,
 "result": "removed"|"would-remove"|"kept"|"reported"|"failed",
 "reason"?: str, "lock"?: str}
```

- `repository` is the path of the main checkout of the repository.
- `would-remove` comes only with `--dry-run`. `reported` is a folder that git
  does not list, or a worktree with no branch. The kind `repository` is only for
  a failed fetch,
  or for values that cannot be read.
- `lock` is the reason text of a locked worktree. `reason` is present for each
  result except `removed` and `would-remove`.
- A removed worktree and its branch give two lines.
- Exit 0 also when items stay. Exit 1 when a fetch or a removal
  failed, or when values cannot be read.

## Facts the survey established

The survey ran on 2026-12-24 at `66e20ce`, before
`2026-12-23-skill-tools-samples` landed. Find each function by its name when a
line
number is old.

**Ports.** A new port is a catalog change: `ports` of
`repo/tools/git/tools.toml`,
read by `cli/internal/source/taskkeys.go`. Exact lists: `catalogPorts` in
`cli/internal/cli/contract_test.go`, and two lists in
`e2e/repo/commands/json_test.go`.

**Files.** A new task or library needs no migration step and no new `version`.
`e2e/repo/commands/tasks_test.go` has the list `newGitTasks`.
`e2e/repo/pylib/main_test.go` maps each library to its tool.
`realMerge` of `e2e/repo/tasks/configs_test.go` copies only `git-merge-main.py`,
`merge.py` and `checks.py`, so `merge.py` must import no new library.

**The merge task.** The check of unpushed commits runs only in the direct modes:
a
branch with an upstream and unpushed commits is refused, and a branch with no
upstream passes. Under `pr`, `gh pr create` stops with an error when the branch
has
an open request into the same base (source of `gh`,
`pkg/cmd/pr/create/create.go`).
A squash merge fails `git merge-base --is-ancestor`.

**The delete task.** Today it removes the worktree before it looks for the
proof, and
it takes the local core branch first. `git worktree remove` deletes ignored
files
with no message. For a worktree with submodules it needs `--force`. The objects
of a
submodule of a linked worktree are in `.git/worktrees/<name>/modules/`, so a
removal
deletes them. The stashes of the outer repository survive, because its worktrees
share them.

**The lock.** git refuses to remove a locked worktree, also with one `--force`.
`git worktree list --porcelain` prints `locked <reason>`.

**A merge with submodules.** A worktree whose submodule is on its own work
branch
shows ` M <path>`, and git still updates the outer branch and does not touch the
submodule.

**mise.** `mise run <task> --message <text>` gives the text unchanged in
`usage_message`: quotes, `$HOME`, backticks, an em dash and a line break. A text
that
starts with `-` is refused by mise.

**git config.** `code:git-config` has a fixed list of refused keys, and
`branch.<name>.landBase` is not in it. `git branch -D` removes the section of
the
branch.

**Processes.** No library uses `lsof`. On a Mac it is `/usr/sbin/lsof`, so find
it with
`shutil.which` and call it with no `mise x --`. A process can stay in a folder
that was
removed. A process check alone is not enough: an active run can have no process
in its
worktree.

**Tests.** `gitTask`, `gitTaskIn` and `gitTaskPath` run a task, `pullOrigin`
makes an
origin, and `worktree_origin_test.go` has a fake mise. No test has a fake `gh`
today:
`helpers.tool("gh")` runs `mise x -- gh`, and the mise shim finds it on PATH. A
submodule in a test needs `protocol.file.allow=always`. Remove
`.config/pre-commit-config.yaml` of the consumer before a merge, else the hooks
run.

**The skill.** `secrets` of `macos/tools/fnox/` is the model for the target
`$HOME`.
`git-identity` goes to the backup clone. `[defaults.skill.lines]` of the `git`
tool is
only for `git-identity`. A list line of a `SKILL.md` has 80 characters at most
(`e2e/macostools/claude_test.go`).

**No Python gate.** This repository has no `pyproject.toml`, so ruff and pyrefly
do not
examine the new files.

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
assumption. A `GAP:`, `GAPS:` or `UNRESOLVED:` line from a folder written
before this rule is read as a question with no options, and the orchestrator
writes the options itself.

A unit completes every edit that does not depend on an answer, never builds on
a part an answer can change, then returns all its open questions in one block.
Its edits stay uncommitted in the worktree. The orchestrator asks the user,
records each answer in `decisions`, and resumes the unit with the question ids
and answers; the resumed unit applies them and returns the whole block again
(the execute skill's `references/questions.md`).

## Out of scope

- The edits in claude-plugins: a session there does them. It removes its copy of
  the
  skill and of `land.mjs`.
- A push for a branch that worktrunk (`wt`) creates.
- `git:pull --all`, which can create a cleaned branch again while it is on
  `origin`.
- The deletion of a branch on `origin` by the cleanup.
- A commit scope from `[projects]`.

## Parked

None.

## Launch

Run in a fresh context:

```text
/vwf:execute docs/plans/2026-12-24-git-workflow
```
