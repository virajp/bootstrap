# U2 — Read the keys in contract, describe, check, migrate and the messages

- **Read first:** every owned file that an edit below names, top to bottom,
  and the accessors U1 added to `cli/internal/source/` (its commit).
- **Lazy-load:** `docs/design/cli.md` (:119, :330-366, :998-1000,
  :1022-1033, :1054-1066), `cli/internal/core/plan.go:722-823, :953-991`,
  `cli/internal/repo/rules.go:606-630`.

## Ruling

> D2: A key on the task entry that runs the parts: dispatches = ["<group
> folder>", ...], each a folder relative to the task root, for example
> [tasks."code/lint/_default.py"] dispatches = ["code/lint"] and
> [tasks."setup/_default.py"] dispatches = ["setup/deps", "setup/secrets"].
> Two task entries can name the same group. User, 2026-11-28: 'Option A' (key
> on the entry), then 'Option A' (a list, so setup/deps and setup/secrets have
> a dispatcher).

> D3: A top-level ports = [...] list on each tool: the ports of the tasks the
> tool ships. The engine collects the ports of all tools of the catalog of the
> side, not only the selected tools. The mise tool declares p:<id>:deploy,
> which no tool ships. Two tools that declare one port are an error of the
> catalog. User, 2026-11-28: 'Option A'.

> D4: contract opens the clone, as describe does, with the clone settings that
> describe takes: the flags --config, --cache-dir, --url and --clone, and the
> config file (applySettings); cli/internal/cli/cli.go:395 and :445 skip them
> for contract today. The ports field and contract version 1 stay. A first
> contract with no cached clone fetches it. contract never fails because of
> the clone: when the clone is missing, cannot be fetched, does not open, or
> needs a newer engine (core.OpenClone runs CheckVersion, clone.go:138),
> contract still exits 0, prints versions and cli_version, gives the fallback
> list contract.Ports in this folder (an empty list in the catalog folder),
> and adds one warning that says why: in the envelope with --json, else one
> line on stderr. contract uses its own open path that returns the error and
> records nothing; catalogIndex (cli/internal/cli/values.go:473-494), which
> describe, lsp and config call, does not change. A config file that does not
> parse is not a clone failure: contract stops with code 2 on it, as each
> other command does. User, 2026-11-28: 'Option A', then 'A'; the open path,
> stderr and the config file: planner, rulings review round 2. When the fetch
> fails but the cached clone opens (the c.Warning path of catalogIndex),
> contract gives the declared ports of the cached clone and adds the fetch
> warning (envelope or stderr). The help text of the clone flags
> (cli/internal/cli/cli.go:123-128, 'each command except version and
> contract') changes to 'each command except version'. (Round 3.) contract
> shows no spinner and no Note line, with or without --json: its only output
> besides the result is the one warning. (Round 4; user, 2026-11-29: 'agree'.)

> D6: The repo mise tool declares part_pattern = "^[0-9][0-9]-." (the rule of
> own_tasks in repo/tools/mise/tasks/helpers.py: two digits, a dash and at
> least one more character). For each group of dispatches, check warns about a
> file whose name does not match and does not start with _. The warning names
> the pattern and the tool that declares it, for example "has no name that
> matches ^[0-9][0-9]-. (part_pattern of mise), so its dispatcher does not run
> it". The #MISE depends exception goes away in the catalog folder. User,
> 2026-11-28: 'Option A'; the exact pattern and the text: planner, after the
> rulings review. As today, the warning is only for a regular file with an
> exec bit (cli/internal/oldform/tasks.go:250); a file with no exec bit gets
> none. (Round 3.) As today, the warning is only for a regular file with an
> exec bit (cli/internal/oldform/tasks.go:250); a file with no exec bit gets
> none. (Round 3.)

> D7: A [hints] table on the mise tool of each side with one key, next: the
> command after a sync. Repo: the TUI 'Next:' line after a sync, today
> 'MISE_ENV=dev mise run setup'. Mac: the line 'open a new terminal, then run:
> mise run updateall:configs' of cli/internal/macos/macos.go:417, printed
> after a Mac sync that needs a new terminal, while the Mac catalog is open.
> In this engine folder, with no declared next, the engine prints the text of
> today (D8); in the catalog folder, with no key, it prints no command. The
> sync key is dropped: the messages of cli/internal/repo/repo.go:268 and
> cli/internal/macos/macos.go:256 print only when BOOTSTRAP_CLONE is unset or
> not a clone, so no catalog can give them a hint. This folder keeps their
> text; the catalog folder makes them name no task. User, 2026-11-28: 'Option
> A', then 'A'; the Mac next: planner, rulings review round 3.

> D8: Two folders for each plan, with a release by hand between them. This
> engine folder accepts and reads each new key, and keeps the old fixed list
> or text when no tool declares the key, so nothing changes for a consumer.
> The user cuts a release. The catalog folder 2026-11-28-task-keys-catalog
> declares the keys and drops the fixed lists. User, 2026-11-28: 'Option A'.

> D10: check opens the catalog index before its old-forms stage when
> BOOTSTRAP_CLONE is set. UnnamedParts takes the groups of dispatches of all
> tools of the catalog (a file in a group folder with no NN- name is wrong
> whatever the selection), and the pattern from part_pattern. HeaderCopies
> (migrate) takes the groups of dispatches of the selected tools only, as
> today. Each group joins the declared tasks_root, else oldform.TasksDir. When
> the index cannot open (a bad catalog, a BOOTSTRAP_CLONE with no repo/tools),
> old-forms reports no catalog error (the scripts stage reports it once, as
> today) and treats it as no catalog. In this folder, no catalog or no
> declared key means the fixed list DispatcherDirs and the fixed pattern: the
> NN- warnings still run on them. HeaderCopies removes the old copy <tasks
> root>/<group>/_default of each group, as today; for a group with no_default
> (setup/deps, setup/secrets) it removes nothing, and it never looks at the
> target of the declaring entry. migrate removes only what bootstrap wrote: a
> file with the bootstrap header, or a file that the manifest lists; a file of
> the user stays. (Round 4; user, 2026-11-29: 'migrate only removes the
> files/content bootstrap created'.)

> D13: oldform keeps its own TasksDir until plan 8 for TaskPorts, the 50-local
> moves (PlanMoves, TaskProblems) and copyPlaces: they describe the old layout
> and run before the catalog index opens (core/plan.go taskMoves runs before
> SelectionOf). UnnamedParts and HeaderCopies use the declared tasks_root when
> a tool declares it (D10).

> D14: Sorted by port name (byte order), each once. The fallback list keeps
> its order of today. The catalog folder changes the tests that pin the order.

## Edits

1. **`cli/internal/cli/cli.go`** (`contractCmd`, :619-643) — open the catalog
   with its own path (D4): the clone settings and the clone open of
   `a.catalogIndex()` (`cli/internal/cli/values.go:473-494`), but it returns
   the error and records nothing; `catalogIndex` does not change. The ports
   are the declared ports of the repo side when a tool declared any, else
   `contract.Ports`. Apply the clone settings of `describe` to `contract`
   (the skips at :395 and :445). A failure to get or open the clone, the
   version check included, is not an error of `contract`: it gives the
   fallback list, exit 0 and one warning: in the envelope with `--json`,
   else one line on stderr (D4). A config file that does not parse stops
   `contract` with code 2, as today for each other command. Keep `versions`,
   `cli_version` and
   `commands`. No spinner and no `Note` line (D4).
2. **`cli/internal/cli/catalog.go`** (`describe`, :231-325) — the port loop
   (:303-319) takes the same list as `contract`. `present` and `tasks` stay as
   they are.
3. **`cli/internal/contract/contract.go`** — keep `Ports` as the fallback;
   say so in its comment.
4. **`cli/internal/oldform/tasks.go`** — `HeaderCopies` (:124-164) and
   `UnnamedParts` (:231-271) take the groups as a parameter (or read them
   from the index they get), and `UnnamedParts` takes the part pattern and
   the tool that declares it, for the warning text of D6 (with the fallback,
   the text of today). Both join each group with the declared `tasks_root`,
   else `TasksDir` (D13). Keep `DispatcherDirs` and `partRe` as the
   fallback. Keep the `#MISE depends` exception in this folder. Do not change
   `TaskPorts`, `TasksDir`,
   `LocalPart`, `PlanMoves`, `TaskProblems` or `copies.go` (D13).
5. **`cli/internal/core/plan.go`** (`dropCopies`, :751-758) — pass the groups
   of `dispatches` of the selected tools (`sel.Idx`), else the fallback.
6. **`cli/internal/repo/repo.go`** (`check`, :695-700) and, if needed,
   `cli/internal/repo/rules.go` — open the catalog index before the
   `old-forms` stage when `BOOTSTRAP_CLONE` is set, and pass its groups and
   pattern to `UnnamedParts`; without the clone, with an index that does not
   open, or without a declared key, the fallback, and no message in
   `old-forms` (D10). Reuse the opened index in the `scripts` stage instead of a
   second open, if that is simple; else keep the second open.
7. **`cli/internal/tui/review.go`** (:24-26, :285, :379) and
   **`cli/internal/macos/macos.go`** (:417, "open a new terminal, then run:
   ...") — print the declared hint `next` of the side when a tool declares
   it, else today's text. Where the code has no index at hand, pass the hint
   in from the caller that has it. Do not change
   `cli/internal/repo/repo.go:268` or `cli/internal/macos/macos.go:256` (D7:
   the catalog folder changes them).
   7a. **`cli/internal/cli/cli.go`** (:123-128) — the help text of the clone
   flags says "each command except version" (D4). This is the one output
   that changes in this folder.
8. **Tests** — in the owned packages and `e2e/repo/{commands,migrate,tasks}`:
   a fixture catalog that declares `ports`, `dispatches`, `part_pattern` and
   `[hints]`, and a case for each reader: `contract --json` and `describe
   --json` give the declared ports sorted; `check` warns for a file in a
   declared group and uses `part_pattern`; `migrate` removes a header copy
   in a declared group; each hint prints the declared text. Each test of
   today keeps its expected output (the fallback); a test may gain a clone
   or a setting so that `contract` can open its catalog, but its expected
   output does not change. Add a `contract` case with a clone that needs a
   newer engine: exit 0, the fallback ports and one warning (D4).

## Verification

- In `cli/`: `mise x -- go test ./...` and `mise x -- go vet ./...` are green
  (except `toml-yq.golden`, which U5 regenerates; report it).
- `mise x -- go test ./e2e/repo/commands/ ./e2e/repo/migrate/ ./e2e/repo/tasks/`
  at the root is green.
- `git diff --stat` touches only the owned paths.

## Guardrails

- Do not touch `cli/internal/source/` (U1) or any doc (U4).
- Do not change the old-form moves (D13).
- With no declared key, each output equals today's, byte for byte, except
  the help text of Edit 7a.
- No string literal names a tool (`TestEngineNamesNoTool`).
- Delete with `rm`, never `git rm`.

## Commit

`feat: contract, describe, check and migrate read the declared task groups and
ports`
