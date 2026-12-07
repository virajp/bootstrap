# U8 — git:worktree:list quotes its commands, batches the branch data and times out each git call

- **Read first:** every owned file, top to bottom, before editing.
- **Lazy-load:** `repo/tools/mise/tasks/worktrees_page.py:220,305-306` (how
  `a_cmd` and `r_fix` reach the page; do not edit it);
  `e2e/repo/commands/helpers_test.go` (`gitTaskPath`, `writeScript`).

## Ruling

D10: "Each path, branch, ref and URL that goes into a command is quoted with
shlex.quote: git_in returns git -C <quoted path>, and the commands of the
attention list (status, switch, pull, log, branch -d) and the fixes (git clone
<url> <path>) quote each value. The placeholder <name> of the switch -c
command and the literal commands (worktree prune, mise run git:worktree:setup)
stay as they are. The a_cmd and r_fix strings carry the quoted form, so the
JSON command and fix fields and the HTML page get the same string.
worktrees_page.py does not change."

D11: "Two changes. (a) collect_repo gets the facts of all local branches with
one git for-each-ref refs/heads call, made right after the stash list call
(code-worktrees.py:424) and before the worktree loop (:460), so the worktree
loop and the branch loop read the same map; the for-each-ref call at :555 goes
away (the branch loop iterates the keys of the map), with the format fields
that ref_facts reads today (the upstream, the track state, the committer date
and the object name), and ref_facts reads from that map, so the per-row
for-each-ref of ref_facts and the per-branch rev-parse of the branch loop go
away. The other per-row calls (row_base, counts, merged_into, the sync
merge-base) stay. (b) Each subprocess.run of the file gets timeout=30 (a module
constant GIT_TIMEOUT = 30). A subprocess.TimeoutExpired is caught where the
call is made and counts as a failed call (the same path as a non-zero exit),
and the task prints with helpers.print_warn on stderr: git <args> timed out
after 30 s in <repo>. The rows and the order of the output do not change. A
timed-out call returns code 124 (the code of timeout(1)) and an empty stdout.
In git_must, a timeout therefore stops the task with exit 124, as any failed
call does there, after the warning."

D18 (U8): "The quoting case gets its git -C command from a detached worktree
(git worktree add --detach \"<path with a space>\"), which the task lists with
a switch -c <name> command (code-worktrees.py:541), and its branch -d command
from the merged branch feat$x."

D12: "U1 adds gitTaskPath(c, dir, args...) to
e2e/repo/commands/helpers_test.go: the same as gitTask, but with dir put first
on PATH (prependPath) for the mise run and the task. Each later unit of
e2e/repo/commands puts its cases in its own new test file (gitconfig_test.go,
pull_test.go, worktree_origin_test.go, worktrees_list_test.go), or in
release_test.go for U2, so the owned files are disjoint. A fake git or mise is
a script written with writeScript that logs or changes one call and execs the
real command (the real git found with exec.LookPath before the PATH change; the
real mise is harness.RealMise) for each other call."

D21 (U8): "The quoting test replaces the placeholder <name> with x in each
command before it splits the command, because the shell reads <name> as a
redirect."

## Edits

1. **`repo/tools/mise/tasks/code-worktrees.py`, quoting** — `import shlex`.
   `git_in(path)` (line 172) returns `"git"` for `.`, else
   `f"git -C {shlex.quote(path)}"`. Quote each value in the commands of lines
   537, 539, 541 (not `<name>`), 544, 552, 611 (`branch -d`) and 680
   (`git clone`), and in any other command string that the survey did not list
   (search for each f-string that starts with `git` or holds `{g}`).
2. **The batch** — right after the `stash list` call (line 424), before the
   worktree loop, make one `for-each-ref refs/heads` call
   with the fields that `ref_facts` (lines 262-290) reads, separated by a
   tab (`%09`; a ref name cannot hold a control character), and build a map from
   branch to facts. `ref_facts` takes the
   facts from that map; the worktree loop (lines 460-552) reads the same map
   for the branch of each worktree. Remove the `for-each-ref` call at line 555:
   the branch loop iterates the keys of the map, and its per-branch
   `rev-parse` goes away.
3. **The timeout** — `GIT_TIMEOUT = 30` near the top. `run` (line 66) and
   `git_ok` (line 106), and each other `subprocess.run` of the file, pass
   `timeout=GIT_TIMEOUT`, catch `subprocess.TimeoutExpired`, print the warning
   of D11 with `helpers.print_warn(..., file=sys.stderr)` (check the
   signature in `helpers.py`), and return code 124 with an empty stdout (D11);
   `git_ok` returns
   False.
4. **`e2e/repo/commands/worktrees_list_test.go`** (new) — `TestWorktreeList`.
   The task prints JSON Lines when stdout is not a terminal, which is the case
   under `gitTaskPath`. Cases:
   - **quoting:** a consumer with a bare origin, a local branch `feat$x`
     merged into the default branch (so the task suggests `branch -d`), and
     a detached worktree whose path, as `display_path` (line 159) shows it,
     holds a space (`git worktree add --detach "../wt dir"`), so the task
     suggests `git -C <path> switch -c <name>` (D18). For
     each JSON line, split each `command` and `fix` value into words the way
     a shell does: run `sh -c` with the script `set -- <value>; printf
     '%s\n' "$@"` (the value pasted into the script as text, with `<name>`
     replaced by
     `x` first, D21), and assert
     that the path and the branch come back as one word each. Before edit
     1, the path splits into two words and `$x` expands.
   - **the batch:** a fake `git` logs each call's arguments and execs the real
     git. Run the task with 1 local branch, then with 6 (no worktrees for the
     extra branches): the count of `for-each-ref` calls is the same in both
     runs. Before edit 2, it grows with each branch.
   - **the timeout:** a fake `git` that sleeps 60 s on `stash list` and execs
     the real git for each other call: the task ends in less than 60 s, its
     stderr has `timed out after 30 s`, and it exits 0. This case takes about
     30 s.

## Verification

- `mise x -- go test ./e2e/repo/commands/ -run 'TestWorktreeList'` passes.
- `mise x -- go test ./e2e/repo/pylib/ -run 'TestWorktreesPage'` passes (the
  page fixtures do not change).
- `mise x -- go vet ./e2e/...` passes.
- The unit gate: `mise x -- mise run code:format --all`.

## Guardrails

- Do not touch `worktrees_page.py`, `helpers_test.go`, `tasks_test.go` or
  another unit's test file.
- Do not change the rows, the attention order or the text of the output,
  except the quoting.
- Do not add a dependency (no Go or Python package).
- Do not edit a doc; report a falsified passage as `DOCS FALSIFIED:`.

## Commit

`fix: git:worktree:list quotes its commands and runs fewer git calls`
