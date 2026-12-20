# U8 — Engine: run the scripts in migrate and sync, and delete oldform

- **Read first:** every owned file that you edit, top to bottom, before
  editing; `cli/internal/migrate/` as U1 left it; `docs/design/cli.md`
  ("migrate", "migrate before sync", "The exit codes"); the facts of
  `index.md` ("The engine: migration today").
- **Lazy-load:** `repo/migrations/*.py`, `macos/migrations/*.py`,
  `*/tools/*/migrations/*.py` (U5, U6, U7), `e2e/migrations/`.

## Ruling

D7: "The engine reads format, runs each script from format + 1 to the newest
(the highest script number of the side), and each script sets format = N
last."

D9: "A script writes the deterministic part. For each open point it prints one
JSON item line on stdout and exits 6 ("needs a decision"). An item is {"id",
"file", "key" (optional), "question", "instruction" (optional)}; file is a path
of the input of its step. The engine then stops and runs no later step. After
consent, it applies the changes of the steps that finished with exit 0, with
their format or version record, and discards the changes of the step that exited
6 (on the Mac side, the runtime saves a snapshot of the saved paths before each
step, and puts back the snapshot of the step that exited 6), so each item names
a file that exists in the real tree. It exits 6, prints the rendered prompt in
one block, and with --json puts the prompt in .data.prompt and the items in
.data.items. The AI asks the user, writes the answers with bootstrap toml, and
runs migrate again; each script is idempotent. A dry run applies nothing. Code 3
keeps its meaning (fail.Missing). The user accepted the hand-over and chose "New
code 6"."

D16: "The engine runs the bootstrap-level format steps first, then the tool
steps of each selected tool in the order of the tool names".

D17: "A tool can ship an optional removal script <tool>/migrations/remove.py. No
catalog tool ships one in this plan. The engine runs it in the scratch copy for
each tool that a removal drops (bootstrap remove tool, bootstrap replace tool,
mac remove tool, and each dependency that the removal drops with it), in name
order, before the sync deletes the files of the tools, with the same protocol as
a migration step (exit 6 with items). In replace tool, the remove.py of the old
tool runs first; the migrate-<old> script of the new tool then runs as today.
The engine also removes the version record of each dropped tool, and each
[overrides.install] or [overrides.install_env] of a key that no selected tool
ships after the removal. The user: "Let's keep provision for the removal script,
I am sure we will need it in future if not immediately"."

D19: the frozen pack copies are in the clone now.

D20: "Only after consent (a terminal answer, or --yes) does it write each
changed, created or deleted file into the real repository. A failure of any
step leaves the real repository unchanged."

D27: "After the format steps, bootstrap mac migrate runs the package scan of mac
detect (the inventory scripts of the tools) when the file moved to format 3 in
this run or is new [...]. On a terminal the user accepts or declines each
offered tool; with --yes each offered tool is selected. A dry run runs no scan.
A failed scan writes nothing (the saved paths come back) and exits 2. A real run
with no terminal and no --yes stops with code 2 before any step, as migrate does
today."

D29: "On both sides, sync (also --dry-run, and setup:configs and
updateall:configs through it) stops with code 2 and writes nothing when a
format step or a tool step is pending, or when the values file has no format
key. The message names the old format or the tool versions, and the hint is
"run bootstrap migrate, then bootstrap sync" ("run bootstrap mac migrate, then
bootstrap mac sync" on the Mac). This replaces the automatic migrate before a
sync of today (cli/internal/cli/cli.go:861-901)".

D31: "The manifest (repo-generated.tsv, macos-generated.tsv) gets one row for
each selected tool with its applied version, as the line
"#version<TAB><tool><TAB><N>": the reader of today skips each line that starts
with "#", so an older engine ignores it. The rows of a tool step are written
only when that step finished with exit 0, and only after consent: bootstrap
migrate writes them with the sync that follows a run that exits 0, and itself
when the run stops with exit 6 (no sync follows); bootstrap mac migrate writes
them itself at its end. The engine computes BOOTSTRAP_SELECTION before each
format step whose input is at format 3 or newer on the repo side (2 or newer on
the Mac side), with a reader of the selection alone: the [tools.*] tables, the
packs and the members, which do not change from format 3 to 4 (2 to 3 on the
Mac); it does not read the install tables or their overrides. The keys of each
selected tool come from the catalog of the clone, rendered with the values as a
sync renders them. BOOTSTRAP_SELECTION is not set for an earlier format step.
The tool-step plan is computed after the format steps, from the values of the
newest format in the scratch copy. The manifest writer of each sync keeps the
version rows of the selected tools. The engine passes the path of the manifest
of the side to each script as BOOTSTRAP_MANIFEST, and a JSON file with the
selected tools and the [install] and [install_env] keys of each as
BOOTSTRAP_SELECTION. A tool with no row is new or at version 1 (D44). A removed
tool loses its row."

D32 (S8): "engine tests: a failure in any step leaves the real tree
byte-identical, --dry-run writes nothing, no write without consent, the format
and the version record of a step change only when that step finishes with exit 0
and the user consents, and exit 6 stops before the next step and discards the
changes of the step that stopped (D9)."

D42: the task moves are in `repo/migrations/4.py` now.

D44: "A tool is new when the manifest has no version row and no file row of it.
The engine records the current version of each new tool and runs no catch-up
step of it: its files come new from the sync. This covers bootstrap add tool,
add pack, replace tool, mac add tool, a selection in the TUI, a new required
member of base, a new depends, a [tools.X] added by hand, the tools of a new
adoption, a new macos.toml, the scan of D27, and a Mac whose cache folder was
cleared. A catch-up step runs only for a tool with file rows and no version row,
or with an older version row. The user: "yes, record the current version and
skip catch-up steps"."

D47: "An entry is identified by its key and its via together: node with via
formula and node with via mise are two entries, and both stay. D33 counts a
collision only for the same key with the same via, on one side. D4: an own Mac
entry wins only over a tool entry with the same key and the same via. D45: an
own repo entry is refused only when a selected tool ships the same key with the
same via. An override names a key and changes only the entry of a selected tool
with that key; it never changes an own entry. The package scan of D27 matches by
key and via (D43)."

## Edits

1. **`cli/internal/core/**`, `cli/internal/cli/**`** — `bootstrap migrate`
   and `bootstrap mac migrate` run the plan of `cli/internal/migrate`:
   - On the repo side, a repository with neither the old file nor the values
     folder gets a new values folder at the newest format (`initFolder` with
     the newest number), as today; on the Mac side, a new `macos.toml` at the
     newest format.
   - A dry run prints the change list of the scratch run and writes nothing
     (exit 0, or 6 with the prompt).
   - A real run asks consent on a terminal, or needs `--yes` (else code 2, as
     today), then applies the change list, writes the version rows and the
     sync of today (repo side) or "Next: run bootstrap mac sync" (Mac side,
     except the first setup).
   - Exit 6 with the prompt (text) or the envelope (`--json`).
   - The Mac scan of D27 after the format steps (the `scanMac` of U2), with
     its exits.
   - `--answer` of today keeps its role for the questions of a tool.
   - The selection reader of D31 for `BOOTSTRAP_SELECTION`: the
     `[tools.*]` tables, the packs and the members of a values file at
     repo format 3 or 4 (Mac 2 or 3), with the keys of the catalog rendered
     as a sync renders them. It never reads an install table.
   - "Nothing to change" when no step is pending and the scratch run changes
     nothing.
2. **D29** — In `a.sync`, a pending format step or tool step (and a values
   file with no `format` key) is the stop of D29 on both sides, before any
   write; `bootstrap check` reports the same stop. The other cases of
   `MigrateNeeded` today (a missing file of the values folder, a question
   of a selected tool without an answer) keep their behaviour of today:
   the sync asks them on a terminal as it does now. Only the automatic run
   of the format and task moves goes away.
3. **D44** — Each command that writes the manifest writes the current
   version row of each new tool (no version row and no file row), and the
   runtime runs none of its steps. Add e2e cases: an add of a tool with
   `version` 2 writes the row 2, and the sync after it does not stop; a
   tool added by hand in `[tools.X]` is new; a tool with file rows and no
   version row runs its catch-up step.
   **`cli/internal/manifest/**`** — the reader keeps each
   `#version<TAB><tool><TAB><N>` line as a version row, `Stale` never prunes
   one, and the writer writes the version rows of the selected tools
   (D31).
   **Exit 6 (D9)** — after consent, apply the change list of the steps that
   finished, with their records; add e2e cases for it, and for a dry run
   that applies nothing.
4. **D17** — `remove tool`, `replace tool` (the old tool) and `mac remove
   tool` run `remove.py` of each dropped tool (the dependencies that the
   removal drops included), in name order, then the sync. In `replace
   tool`, `remove.py` of the old tool runs first, then the `migrate-<old>`
   script of the new tool as today. Drop the version row of each dropped
   tool, and each `[overrides.install]` or `[overrides.install_env]` of a key
   that no selected tool ships after the removal.
5. **Delete `cli/internal/oldform/`** (`rm -r`, with `packs-v2/` and each
   other file), and the two parity tests `cli/internal/core/parity_test.go`
   and `parity_tasks_test.go`, which need it, and each call of it
   (`core/plan.go`,
   `core/apply.go`, `core/state.go`, `core/core.go`, `macos/macos.go`,
   `repo/resolve.go`, `repo/repo.go`, `repo/rules.go`). The old-form
   detection of today (`oldform.Repo`, `oldform.Mac`) becomes the D29 stop.
   `schema.Format` becomes 4 and the Mac format constant becomes 3: they
   stay constants, because `bootstrap config get|set` checks the schema
   with no clone. Add a test that reads `repo/migrations/` and
   `macos/migrations/` of the work tree and fails when a constant is not
   the highest script number of its side. Remove the lines that name
   `cli/internal/oldform/packs-v2/` from `dprint.jsonc`,
   `.config/bootstrap/tools.toml` and `.config/bootstrap/config-files.toml`,
   and the manifest row of that dprint exclude item in
   `.config/bootstrap/repo-generated.tsv`, as the next sync writes it.
6. **`cli/internal/source/notools_test.go`** — remove the `exempt` entries of
   the oldform files. **`cli/internal/source/inventory.go`** and its test —
   the `migrations/` folder and `remove.py` in the list of names that a tool
   can ship (if U2 did not do it).
7. **`repo/examples/**`, `macos/examples/macos.toml`** — `format = 4` in each
   repo example values file and `format = 3` in the Mac example.
8. **e2e** — `e2e/repo/migrate/**`: each case of today runs through the
   scripts (the old-form cases expect the new results, the unknown-pack case
   expects exit 6 and its item, not 3); new cases: a dry run writes nothing;
   a failed step leaves the repository unchanged; exit 6 with
   `.data.prompt` and `.data.items`; a second run has nothing to change; a
   sync with a pending step stops with code 2 and the hint; a tool step runs
   once and its version row is written. `e2e/mac/**`: the old-form cases
   (`caseSyncNoFormat`, `caseSyncOldForm`, `caseInitMigrate`,
   `caseInitMigratePacks`) to the D29 stop and the new migrate; the scan of
   D27 with the fake inventories (a catalog key, an unknown key, a declined
   tool, a failed inventory, `--yes` selects each offered tool, a dry run
   runs no scan). `e2e/macostools/**`: `testInit`
   expects format 3. `e2e/repo/detect/**` (`selection_test.go:93`) and
   `e2e/internal/**`: the old-form fixtures (`OldValues`, `NoFormat`) as the
   new flow needs them. Each other test fixture of `cli/internal/` and
   `e2e/` that writes `format = 3` (repo) or `format = 2` (Mac) gets the
   new number, the values files of `macos/fixtures/**` included, for
   example `e2e/repo/selection/selection_test.go:445-453`,
   `e2e/repo/pylib/helpers_test.go:239`,
   `e2e/repo/config/config_test.go:642`,
   `e2e/repo/commands/release_test.go:62`, `cli/internal/selection/
   cases_test.go` and `cli/internal/target/tables_test.go`. The texts
   that cite an M item of `docs/sync/migrate.md`
   (`e2e/mac/sync_test.go:1478`, `e2e/repo/config/config_test.go:644`, and
   each other hit in the owned paths) follow the new messages of U2 and U3.

## Verification

- `mise x -- mise run code:format --all` exits 0 (the unit gate).
- `cd cli && mise x -- go test ./...` exits 0.
- `mise x -- go test ./e2e/...` exits 0.
- `test ! -e cli/internal/oldform`.
- `rg -n 'oldform' cli --glob '!**/testdata/**'` finds nothing.
- `rg -n 'oldform' dprint.jsonc .config/bootstrap` finds nothing.

## Guardrails

- Do not change a migration script, the library or a fixture of
  `e2e/migrations/`: a red script case is a QUESTION for that unit.
- The engine names no tool and no via value other than `mise`. The two
  format constants are the one exception (item 5).
- Delete with `rm`, never `git rm`.

## Commit

`feat: run the migration scripts in migrate and stop a sync with a pending step`
