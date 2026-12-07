# U4 — git:worktree:create asks before it trusts and sets up a branch from origin

- **Read first:** every owned file, top to bottom, before editing.
- **Lazy-load:** `e2e/repo/commands/tasks_test.go:914-952` (`TestWorktreeBase`,
  the bare origin) and `:997-1003` (a push from a second clone);
  `e2e/repo/commands/helpers_test.go` (`gitTaskPath`, `writeScript`);
  `e2e/internal/harness/harness.go:37,186-204` (`RealMise`, the shim).

## Ruling

D7: "Option 1, chosen by the user. A new flag # USAGE flag "--trust"
help="trust the mise config of a branch that comes from origin, and set it up,
with no question". For a branch only on origin: with --trust, the task trusts
and runs setup as today, with no question. Without --trust, when stdin and
stdout are both a terminal (sys.stdin.isatty() and sys.stdout.isatty()), the
task prints with helpers.print_warn The mise config of the worktree comes from
origin/<branch>, which another person can push. and asks Trust the mise config
of origin/<branch> and run git:worktree:setup? [y/N] ; y or yes (any case)
continues as with --trust; any other answer, an empty answer or EOF is no.
Without --trust and with no terminal, or after a no: the task creates the
worktree, does not run mise trust and does not run git:worktree:setup, prints
with helpers.print_warn the lines Skipped mise trust and git:worktree:setup:
the branch comes from origin/<branch>. Review the branch before you run a mise
command in the worktree, then run: and the two commands mise -C <worktree>
trust and mise run --cd <worktree> git:worktree:setup (the path quoted with
shlex.quote), and exits 0. --no-setup keeps its meaning: with consent, the
trust runs and the setup does not. A new branch and a branch that exists
locally do not change: trust and setup run with no question. The help text of
--no-setup changes to: skip git:worktree:setup in the new worktree; mise trust
still runs, except for a branch from origin with no consent. The same warning
line replaces the old line "... is trusted and run as is" and prints before the
question and with --trust (then the task goes on with no question). With no
consent, only the skip lines print, and no other warning."

D12: "U1 adds gitTaskPath(c, dir, args...) to
e2e/repo/commands/helpers_test.go: the same as gitTask, but with dir put first
on PATH (prependPath) for the mise run and the task. Each later unit of
e2e/repo/commands puts its cases in its own new test file (gitconfig_test.go,
pull_test.go, worktree_origin_test.go, worktrees_list_test.go), or in
release_test.go for U2, so the owned files are disjoint. A fake git or mise is
a script written with writeScript that logs or changes one call and execs the
real command (the real git found with exec.LookPath before the PATH change; the
real mise is harness.RealMise) for each other call."

D13: "With the macOS script command, which gives the task a pseudo-terminal:
printf 'y\n' | script -q /dev/null <the mise run command> and printf 'n\n' |
script -q /dev/null <the same command>. The y case logs a trust and a setup
call in the fake mise; the n case logs neither and prints the two commands. If
script is not on PATH, the two cases call t.Skip with one line. The
no-terminal case (the plain gitTaskPath call) and the --trust case need no
script."

D20: "git-worktree-create.py gets the header line # MISE interactive=true. The
mise docs: Set interactive = true on a task that needs the terminal, such as one
that prompts. So the question works in each consumer, with or without the raw
setting, and the script cases of D13 need no --raw or MISE_RAW. The unit
confirms that the nested mise run --cd <wt> git:worktree:setup still runs under
interactive=true (the --trust case of the test logs it)."

D21 (U4): "With --no-setup and a branch only on origin, the question asks only
Trust the mise config of origin/<branch>? [y/N] and, with no consent, the skip
lines print only mise -C <worktree> trust."

D23: "Chosen by the user: the consent of D7 stays for both steps, and the texts
describe it correctly. Without consent, the task does not run
git:worktree:setup and does not run mise trust, which leaves untrusted only a
config file that exists on that branch alone. The skip line tells the person
to review the branch before a mise command in the worktree (D7 text), because
mise already trusts the shared config paths. The task does not run mise trust
--ignore. The comment of the consent block in git-worktree-create.py, the docs
of U10 and M70 (D16) say this; no text claims that the skip keeps the whole
config untrusted. mise trust takes a config file, not a folder, so each printed
trust command is mise -C <worktree> trust, with the path quoted by
shlex.quote."

## Edits

1. **`repo/tools/git/tasks/git-worktree-create.py`** — add `# MISE
   interactive=true` after the `# MISE tools=` line (D20). The `# USAGE` lines:
   add the `--trust` flag of D7 after `--no-setup`, and change the help of
   `--no-setup` to the text of D7. Read `usage_trust` like the other flags.
2. **The consent** (lines 121-139) — when `FROM_ORIGIN`: consent is `--trust`,
   else the terminal question of D7 (use `input()`; catch `EOFError` as no),
   else no. With `--no-setup`, the question and the skip lines name only the
   trust (D21). With no consent, print the lines of D7 with `helpers.print_warn`
   and `sys.exit(0)` before the trust. Replace the warning line at line 124 with
   the
   warning of D7; it prints before the question and with `--trust`. With
   consent, go on to the trust and the setup as today. The header comment of
   the file (lines 15-22) gets one sentence on the consent, worded per D23.
3. **`e2e/repo/commands/worktree_origin_test.go`** (new) —
   `TestWorktreeFromOriginOnly`. Setup: the consumer with a bare origin, a
   branch `feature` pushed to origin from a second clone and fetched, with no
   local `feature`. A fake `mise` in a scratch folder logs each `trust` call
   and each `run --cd <wt> git:worktree:setup` call to a log file and exits 0
   for them; it execs `harness.RealMise` for each other call. Cases:
   - **no terminal, no flag:** `gitTaskPath(c, fake, "git:worktree:create",
     "feature")`: exit 0, the worktree exists with `feature` tracking
     `origin/feature`, the log file has no trust and no setup, and the task
     log has `Skipped mise trust`, `mise -C` and `mise run --cd`. Before edit 2
     the trust
     and the setup run.
   - **--trust:** a second branch, with `--trust`: the log file has one trust
     and one setup.
   - **--trust --no-setup:** one trust, no setup.
   - **--no-setup, no terminal, no flag:** no trust, and the task log has
     `mise trust` but not `git:worktree:setup` in the skip lines (D21).
   - **terminal yes / terminal no:** per D13, with the `mise run` command of
     `gitTaskPath` run under `script -q /dev/null`; the environment and the
     PATH folder the same as `gitTaskPath` (build the command with the same
     env, or add a small local helper in this file).
   - **a local branch:** a branch that exists only locally still trusts and
     sets up with no question (one trust, one setup).

## Verification

- `mise x -- go test ./e2e/repo/commands/ -run 'TestWorktree'` passes (the old
  worktree cases and the new ones).
- `mise x -- go vet ./e2e/...` passes.
- The unit gate: `mise x -- mise run code:format --all`.

## Guardrails

- Do not touch `tasks_test.go`, `helpers_test.go` or another unit's test file.
- Do not touch a synced copy below `.config/mise/tasks/`.
- Do not change the trust and setup of a new or a local branch.
- Do not edit a doc; report a falsified passage as `DOCS FALSIFIED:`.

## Commit

`fix: git:worktree:create asks before it runs a branch from origin`
