# U2 — Drop the fixed lists of the engine

- **Read first:** every owned file that an edit below names, top to bottom,
  and the commits of the engine half that touched `cli/internal/` (the
  accessor names and the fallbacks).
- **Lazy-load:** `docs/design/cli.md` (:119, :330-366, :1022-1033,
  :1054-1066), `cli/internal/source/notools_test.go`.

## Ruling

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

> D18: Yes. It reverses D18 of docs/plans/archived/2026-11-14-task-ports (a
> file whose task a #MISE depends line of the same folder names is not a part
> and gets no warning) and the accepted false warning of
> docs/memory/decisions/2026-11-18-python-tasks.md (D14). The user chose it
> with D6, 2026-11-28: the option text said that the exception goes away. The
> D17 record names both as reversed.

> D4: contract opens the clone, as describe does, with the clone settings of
> describe. The ports field and contract version 1 stay. contract never fails
> because of the clone: when the clone is missing, cannot be fetched, does not
> open, or needs a newer engine, contract prints versions and cli_version, an
> empty ports list and one warning that says why. User, 2026-11-28: 'Option
> A', then 'A'.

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

> D20: Yes, until plan 8. OldWorktreeCmd and NewWorktreeCmd (mise run
> setup:worktree, mise run git:worktree:setup, rename.go:18-21, :91, :95) are
> the migration of an old form. The goal of this folder covers the engine
> outside cli/internal/oldform/. The U2 grep excludes that folder.

> D13: oldform keeps its own TasksDir until plan 8 for TaskPorts, the 50-local
> moves (PlanMoves, TaskProblems) and copyPlaces. UnnamedParts and
> HeaderCopies use the declared tasks_root. After the init move of an unshaped
> repository (test/_default to test/50-local), a helper such as test/go that a
> #MISE depends line names now gets the NN- warning: accepted, M63 tells the
> user to rename it; U2 flips the assertion of
> e2e/repo/migrate/migrate_test.go:350 ('no warning for test:go (D18)') to
> expect the warning. The move does not rename the helper. (Round 4; user,
> 2026-11-29: 'ok'.)

> D14: Sorted by port name (byte order), each once. This folder changes the
> tests that pin the order of today.

> D16: A [tasks] entry in a catalog side where no tool declares tasks_root is
> an error of the catalog that names the entry and says that the clone is
> older than the engine or the mise tool lacks tasks_root (a newer engine with
> an older cached clone: accepted, the user fetches a newer clone). A missing
> hint key prints no command (D7). A catalog with no declared ports gives an
> empty ports list.

## Edits

1. **`cli/internal/contract/contract.go`** — remove `Ports` and its comment;
   keep `Version`, `Supported`, `Item` and `Envelope`. Remove each fallback
   use of it in `cli/internal/cli/`: with no clone, `contract` gives an empty
   `ports` list and its warning (D4).
2. **`cli/internal/oldform/tasks.go`** — remove `DispatcherDirs` and
   `partRe`, and the `#MISE depends` exception of `UnnamedParts`. The groups
   and the pattern come only from the caller. Keep `TasksDir`, `LocalPart`,
   `MoveNote`, `TaskPorts`, `PlanMoves`, `TaskProblems` and `copies.go`
   (D13).
3. **`cli/internal/repo/`** — the `old-forms` stage of `check` per D10, and
   the new text of the scripts-stage warning (`rules.go:609`).
4. **`cli/internal/source/inventory.go`** — remove `TasksTarget`; D16 for a
   `[tasks]` entry with no declared root.
5. **The hints** — `cli/internal/tui/review.go`: remove the fallback text;
   with no declared `next`, print no "Next:" command (D7, D16).
   `cli/internal/macos/macos.go:417`: "open a new terminal", then the
   declared Mac `next`, else no command. `cli/internal/repo/repo.go:268` and
   `cli/internal/macos/macos.go:256`: the messages say only what is wrong,
   with no task name (D7).
6. **Tests** in `cli/` and `e2e/` — change each test that pinned a fixed
   list or text to the declared values: the 14 ports sorted by name (D14) in
   `cli/internal/contract/contract_test.go`,
   `cli/internal/cli/contract_test.go`,
   `cli/internal/cli/catalog_test.go` and `e2e/repo/commands/json_test.go`;
   the groups in `cli/internal/oldform/tasks_test.go`,
   `cli/internal/repo/check_test.go` and `e2e/repo/migrate/migrate_test.go`.
   Remove the fallback tests of the engine half, and add: check with no
   `BOOTSTRAP_CLONE` prints the skip line (D10); a `_helper` file in a group
   gets no warning, and a helper file named only in a `#MISE depends` line
   now gets one (D6); a `[tasks]` entry with no declared root is an error
   (D16).
   6a. **`macos/fixtures/repo/tools/mise/tools.toml`** — declare `[hints]`
   `next = "mise run updateall:configs"`, and `tasks_root` when the fixture
   has `[tasks]` entries (D7, D16). Flip the assertion of
   `e2e/repo/migrate/migrate_test.go:350` to expect the warning (D13).
7. **`cli/internal/source/notools_test.go`** — if a removed list freed an
   entry of the allow list, remove the entry; add none.

## Verification

- In `cli/`: `mise x -- go test ./...` and `mise x -- go vet ./...` are green
  (except `toml-yq.golden`, which U5 regenerates; report it).
- At the root: `mise x -- go test ./e2e/...` is green.
- `grep -rn
  'code:lint\|code/lint\|code/sec\|setup/deps\|setup:configs\|updateall:configs\|mise
  run setup\|NN- name' cli/internal --include='*.go' | grep -v '_test.go' | grep
  -v '^cli/internal/oldform/'`
  prints only comments, and no string literal (examine each hit).

## Guardrails

- Touch only `cli/`, `e2e/` and `macos/fixtures/`. U1 owns the catalog files; U4
  owns the docs.
- Do not change the old-form moves (D13).
- No string literal names a tool (`TestEngineNamesNoTool`).
- Delete with `rm`, never `git rm`.

## Commit

`refactor: the engine has no fixed list of task groups, ports or task commands`
