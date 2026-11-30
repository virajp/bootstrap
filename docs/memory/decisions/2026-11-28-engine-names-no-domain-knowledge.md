DECISION 2026-11-28 ★5 | repo:bootstrap, cli/, repo/tools/mise,
repo/tools/git, repo/tools/pre-commit, macos/tools/mise | the engine names no
tool and no other domain knowledge (task groups, ports, task paths, env names,
branch names, pack names, tool history); the tool config owns it; each new key
lands as an engine folder, a release by hand and a catalog folder | alt
rejected: move only the task keys and keep the rest in the engine, fixed lists
as a fallback, one folder with no release between the engine and the catalog

# The engine names no domain knowledge

The user settled this in the plan interview of
`docs/plans/2026-11-28-task-keys-engine` and
`docs/plans/2026-11-28-task-keys-catalog` (D1 to D21 of the catalog folder).
The user said: "Engine (the name itself states) should be agnostic and must
only provide high level abstraction or capability to implement things. Rest
tool config must handle". This record widens the rule of
`TestEngineNamesNoTool`, which examines only the names of the tools.

## Reversal

The `#MISE depends` exception of the `NN-` warning goes away (D18 of the
catalog folder):

- D18 of `docs/plans/archived/2026-11-14-task-ports` said: a file whose task a
  `#MISE depends` line of the same folder names is not a part and gets no
  warning. Now `bootstrap check` warns about each executable file of a group
  folder whose name does not match `part_pattern` and does not start with
  `_`. A helper task starts with `_` (migrate.md M64).
- D14 of `docs/memory/decisions/2026-11-18-python-tasks.md` accepted a false
  warning that this exception caused. The exception is gone, so that accepted
  warning is gone too.

This repository's own `test/go.py` became the part `test/10-go.py` (D19), and
`50-local.py` dropped its `# MISE depends` line.

## The rulings

- **The chain (D1).** All 12 themes of the engine hardcoding report leave the
  engine before B31 (`code:check`), as a chain of plan folders. The task keys
  are plan 1. Rejected: the task keys only, the rest to the backlog; the task
  keys with the mise env and the pack `base`.
- **The groups (D2).** A key on the task entry that runs the parts:
  `dispatches = ["<group folder>", ...]`, each a folder relative to the task
  root, for example `dispatches = ["code/lint"]` on `code/lint/_default.py`
  and `["setup/deps", "setup/secrets"]` on `setup/_default.py`. Two task
  entries can name the same group. Rejected: a top-level `[groups]` table;
  `dispatcher = true`; a `_default.py` for `setup/deps` and `setup/secrets`.
- **The ports (D3).** A top-level `ports = [...]` list on each tool: the ports
  of the tasks that the tool ships. The engine collects the ports of all tools
  of the side. The `mise` tool declares `p:<id>:deploy`, which no tool ships.
  Two tools that declare one port are an error of the catalog. Rejected:
  `port = true` on a task entry; one `repo/ports.toml`.
- **The ports of `contract` (D4).** `contract` opens the clone, as `describe`
  does. The `ports` field and contract version 1 stay. `contract` never fails
  because of the clone: when the clone is missing, cannot be fetched, does not
  open, or needs a newer engine, it gives an empty list of ports and one
  warning that says why. Rejected: drop `ports` from `contract`; an empty list
  with no cached clone.
- **The task root (D5).** The `mise` tool of each side declares
  `tasks_root = ".config/mise/tasks"`. Only one tool of a side declares it.
  The engine has no `_scripts/` rule. Rejected: drop `[tasks]` for `[files]`
  entries with `task = true`.
- **The part rule (D6).** The repo `mise` tool declares
  `part_pattern = "^[0-9][0-9]-."`, the rule of `own_tasks`. For each group of
  `dispatches`, `check` warns about an executable file whose name does not
  match and does not start with `_`:
  `<file> has no name that matches ^[0-9][0-9]-. (part_pattern of mise), so
  its dispatcher does not run it`. Rejected: a check script of the `mise`
  tool; no warning.
- **The hints (D7).** A `[hints]` table on the `mise` tool of each side with
  one key, `next`, the command after a sync: `MISE_ENV=dev mise run setup`
  (repo, the `Next:` line of the TUI) and `mise run updateall:configs` (Mac,
  `open a new terminal, then run: <next>`). With no key, the engine prints no
  command. The messages about `BOOTSTRAP_CLONE` say only what is wrong, for
  example `BOOTSTRAP_CLONE is not set - set it to a clone of bootstrap`.
  Rejected: neutral text with no command.
- **Two folders (D8).** An engine folder, a release by hand, then a catalog
  folder. The catalog folder runs only with that release installed. Rejected:
  one folder with no self-sync after the landing.
- **The sides (D9).** The repo side accepts all five keys. The Mac side
  accepts `tasks_root` and `[hints]`, and refuses `ports`, `part_pattern` and
  `dispatches` with `is for repo tools only`. `[hints]` accepts only `next`.
  Rejected: accept all keys on both sides.
- **No catalog (D10).** With `BOOTSTRAP_CLONE` set and a catalog that opens,
  `check` reads the groups and the rule from the catalog. Else it skips the
  `NN-` warning, and the one warning of the scripts stage says so:
  `no clone of bootstrap - the check scripts of the tools and the NN- check of
  the task groups were skipped`. `migrate` with no selected tool that declares
  `dispatches` finds no old copy of a dispatcher. Rejected: keep the fixed
  list as a fallback.
- **The order of the ports (D14).** Sorted by name (byte order), each once.
  Rejected: the order of the tools, then the order of each list.

## The chain

Each later plan is an engine folder, a release by hand and a catalog folder:

- Plan 2: the mise env, the schema and the paths.
- Plan 3: `bootstrap lsp`.
- Plan 4: the branch model, the commits, the release and the tool keys of
  `repo.toml`.
- Plan 5: the pack `base`.
- Plan 6: the project discovery.
- Plan 7: the Mac packages and the backup.
- Plan 8: the old forms as migrate scripts of the tools.
- Plan 9: the formatter conventions.
- Plan 10: the `code:check` group (B31).
