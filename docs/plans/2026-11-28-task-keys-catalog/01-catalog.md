# U1 — Declare the keys in the mise, git and pre-commit tools, and make test:go a part

- **Read first:** the owned `tools.toml` files and
  `.config/mise/tasks/test/go.py`
  and `.config/mise/tasks/test/50-local.py`, top to bottom.
- **Lazy-load:** `docs/design/tools.md` (the rows of the new keys, written by
  the engine half), `repo/tools/linter/tools.toml` (the comment style of a
  table), `repo/tools/mise/tasks/test.py` (the test dispatcher passes its
  arguments unchanged to each part).

## Ruling

> D2: A key on the task entry that runs the parts: dispatches = ["<group
> folder>", ...], each a folder relative to the task root, for example
> [tasks."code/lint/_default.py"] dispatches = ["code/lint"] and
> [tasks."setup/_default.py"] dispatches = ["setup/deps", "setup/secrets"].
> Two task entries can name the same group. User, 2026-11-28: 'Option A', then
> 'Option A'.

> D3: A top-level ports = [...] list on each tool: the ports of the tasks the
> tool ships. The engine collects the ports of all tools of the catalog of the
> side. The mise tool declares p:<id>:deploy, which no tool ships. Two tools
> that declare one port are an error of the catalog. User, 2026-11-28: 'Option
> A'.

> D5: The mise tool of each side declares a top-level tasks_root =
> ".config/mise/tasks". Only one tool of a side declares it. The engine
> dropped the_scripts/ rule in the engine folder. User, 2026-11-28: 'Option
> A'.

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

> D7: A [hints] table on the mise tool of each side with one key, next: the
> command after a sync. Repo: next = "MISE_ENV=dev mise run setup" (the TUI
> 'Next:' line). Mac: next = "mise run updateall:configs"
> (cli/internal/macos/macos.go:417, 'open a new terminal, then run: ...').
> With no key, the engine prints no command. The sync key is dropped: the
> messages of cli/internal/repo/repo.go:268 and
> cli/internal/macos/macos.go:256 print only when BOOTSTRAP_CLONE is unset or
> not a clone. They say only what is wrong, for example "BOOTSTRAP_CLONE is
> not set: set it to a clone of bootstrap", with no task name. User,
> 2026-11-28: 'Option A', then 'A'; the Mac next: planner, rulings review
> round 3. The Mac fixture catalog macos/fixtures/repo/tools/mise/tools.toml
> declares next = "mise run updateall:configs" (and tasks_root where it has
> [tasks] entries, D16), so e2e/mac/sync_test.go:626 keeps its expected line;
> U2 owns macos/fixtures/. (Round 4; user, 2026-11-29: 'agree'.)

> D9: The repo side accepts all five keys. The Mac side accepts tasks_root and
> [hints], and refuses ports, part_pattern and dispatches with the message of
> a repo-only key (source/check.go macosRules, 'is for repo tools only'),
> because no Mac group or port exists. On each side, [hints] accepts the key
> next only, and another key is an error.

> D19: Rename .config/mise/tasks/test/go.py to
> .config/mise/tasks/test/10-go.py: a part of test that runs before 50-local.
> 50-local.py drops its # MISE depends=["test:go"] line. 10-go.py declares #
> USAGE flag "--all" (accepted, no effect), because the test dispatcher passes
> its arguments unchanged to each part. The task name test:go becomes
> test:10-go in CLAUDE.md (:110, :609, :614) and docs/design/cli.md (:75,
> :1035). User, after the rulings review, 'A'.

## Edits

1. **`repo/tools/mise/tools.toml`** — add, each with a one-line comment in
   the style of the file: `tasks_root`, `part_pattern`, `ports` (the ten
   ports of the facts section), `[hints]` with `next` only, and `dispatches`
   on the eight task entries of the facts section (`code/format`,
   `code/lint`, `code/sec`, `test`, `test/e2e`, `test/golden` on their own
   `_default.py`; `["setup/deps", "setup/secrets"]` on `setup/_default.py`
   and `git/worktree/setup.py`). Put top-level keys with the other top-level
   keys, before the first table.
2. **`repo/tools/git/tools.toml`** — `ports = ["git:merge:<branch>",
   "git:worktree:create", "git:worktree:delete"]`.
3. **`repo/tools/pre-commit/tools.toml`** — `ports = ["code:precommit"]`.
4. **`macos/tools/mise/tools.toml`** — `tasks_root = ".config/mise/tasks"`
   and `[hints]` `next = "mise run updateall:configs"`.
5. **`.config/mise/tasks/test/go.py`** → **`.config/mise/tasks/test/10-go.py`**
   — `mv` the file (mode 755 stays), and add `# USAGE flag "--all"` with a
   help text that says it has no effect, after the `# MISE` lines. The task
   body does not change.
6. **`.config/mise/tasks/test/50-local.py`** — remove the line
   `# MISE depends=["test:go"]`.

## Verification

- `mise x -- dprint check repo/tools/mise/tools.toml repo/tools/git/tools.toml
  repo/tools/pre-commit/tools.toml macos/tools/mise/tools.toml
  .config/mise/tasks/test/10-go.py .config/mise/tasks/test/50-local.py`
  is green.
- The union of the three `ports` lists is the 14 ports of
  `cli/internal/contract/contract.go:23-40`, each once.
- `env BOOTSTRAP_CLONE="$PWD" mise x -- bootstrap check` in this worktree,
  with the released engine installed (the wave gate checks it, D8), reports no
  catalog error for the new keys.
- `mise tasks ls --hidden | grep 'test:10-go'` finds the task, and
  `mise run test:10-go --all` exits 0.

## Guardrails

- Touch only the owned files. U2 owns the engine and the tests; U4 owns the
  docs (`CLAUDE.md`, `docs/sync/tools/*.md`, `docs/setup/tools.md`,
  `docs/design/cli.md`), where `test:go` becomes `test:10-go`.
- A `tools.toml` is a catalog file, not a synced copy, so edit it directly.
- Move with `mv`, never `git mv`: a unit stages nothing.
- Do not regenerate the golden file: U5 owns it.

## Commit

`ops: the tools declare their task groups, ports and hints, and test:go is a
part of test`
