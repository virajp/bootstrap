# U5 — Scripts: the format steps repo 2, repo 3 and Mac 2

- **Read first:** `repo/migrations/_migrate.py` and the harness of
  `e2e/migrations/` as U4 left them; `cli/internal/oldform/oldform.go`,
  `folder.go`, `packs.go` and their tests, top to bottom; the facts of
  `index.md` ("The engine: migration today").
- **Lazy-load:** `cli/internal/core/plan.go:809-970,1201-1209` (the callers:
  `initValues`, `migrateFolder`, `toolsHead`), `e2e/repo/migrate/`,
  `e2e/mac/commands_test.go:120-181`, `docs/design/bootstrap-config.md`
  ("Old forms").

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

D10: "repo/migrations/<N>.py (2, 3, 4 [...]) and macos/migrations/<N>.py (2, 3
[...]). Each script is a Python uv script with the standard library only, the
Synced from bootstrap header and mode 755".

D19: "cli/internal/oldform/packs-v2/{repo,macos}.toml move to
repo/migrations/packs-v2/repo.toml and macos/migrations/packs-v2/macos.toml,
beside the format scripts that read them. dprint keeps them excluded."

D32 (S1 to S7): each script writes only through `_migrate.py`, has the three
kinds of cases, runs two times with no change, compares the whole tree, and
"S7: parity of the format scripts 2 and 3 and of the old task moves with
oldform on all inputs of its unit tests and of the e2e old-form cases: the
same parsed TOML, each comment line kept, the same other files."

D34: "bootstrap toml and yq write different spacing, so byte equality with
oldform is not possible. Parity (S7) is: tomllib reads the same data from both
outputs, each comment line of the input is in the output, and each other file
(.gitignore, .vscode/extensions.json, the task files) has the same content."

## Edits

A format step N reads the values file of format N - 1 and writes format N. It
reads `format` itself: a file at format N or higher is "already new" (exit 0,
no change). Format 1 means no `format` key.

1. **`repo/migrations/packs-v2/repo.toml`, `macos/migrations/packs-v2/
   macos.toml`** — byte copies of `cli/internal/oldform/packs-v2/
   {repo,macos}.toml` (`cp`; do not delete the originals: U8 does). Add
   the two new `packs-v2/` folders to the excludes that name
   `cli/internal/oldform/packs-v2/` today: `dprint.jsonc:11`,
   `.config/bootstrap/tools.toml:20` and
   `.config/bootstrap/config-files.toml:10` (by hand, exactly as the next
   sync renders it from `.config/bootstrap/tools.toml`, and the manifest
   row of each new dprint exclude item, as U4 does). Keep
   the old lines: U8 removes them with the folder.
2. **`repo/migrations/2.py`** — the repo step 1 to 2, the port of
   `MigrateRepo` (`oldform.go:203-279`) and `tablesOf` (`packs.go:145-299`),
   on `.config/bootstrap.toml`. Each transformation of the facts list, in the
   same order. The decision points become items, never a guess:
   - an unknown pack (`packs.go:183-186`): an item (the user names the tools
     of the pack, or removes the table);
   - a `[tools.X]` that the clone no longer has: an item, not a silent
     delete (the old code dropped it with its values);
   - a `.vscode/extensions.json` that does not parse: an item;
   - `BOOTSTRAP_CLONE` missing: exit 2 with one stderr line.
     The submodule test runs `git rev-parse --show-superproject-working-tree`
     through `_migrate.git`. The JSONC edit of `.vscode/extensions.json` keeps
     the comments, as `addExtensions` does (`oldform.go:357-401`), with the
     standard library only.
3. **`repo/migrations/3.py`** — the repo step 2 to 3, the port of
   `SplitRepo` (`folder.go:43-195`) and of `migrateFolder` (`core/
   plan.go:923-970`): fold the overrides file, write
   `.config/bootstrap/repo.toml` and `tools.toml` with `format = 3` and the
   headers of today (`formatFirst`, `toolsHead`), copy the manifest, then
   remove the three old files with `_migrate.retire` (no item: their content
   is in the values folder now). Decision points as items: a branch table that
   is not `main` or
   `develop` or does not exist; neither `main` nor `develop` exists; the old
   file and the folder both exist.
4. **`macos/migrations/2.py`** — the Mac step 1 to 2, the port of
   `MigrateMac` (`oldform.go:284-323`) on `macos.toml` in the values folder.
   The values folder is inside the save of D20, so no `# PATHS` line is
   necessary. A missing `macos.toml` is not this step's case (exit 0, no
   change): U8 creates a new file at the newest format.
5. **Fixtures** (`e2e/migrations/testdata/repo-2/`, `repo-3/`, `mac-2/`) —
   for each script: an `old-*` case for each transformation, a `new-*` case,
   and one case for each item id. Take the inputs of the unit tests
   (`oldform_test.go`, `folder_test.go`) and of the e2e old-form cases
   (`TestMigrateOldForm`, `TestMigrateFormat2`, `TestMigratePacks`,
   `TestOldKeys`, the Mac `oldMacValues`), one case each, with the output
   that the scripts give.
6. **`cli/internal/core/parity_test.go`** (new; package `core`, because
   `migrateFolder` is a method of `core.PlanResult`) — S7 and D34: for each
   `before/` of the three fixture sets that oldform can read, run the Go
   function of today (`MigrateRepo`, `SplitRepo` with the steps of
   `migrateFolder`, `MigrateMac`) on one copy and the script on another
   (with `BOOTSTRAP_BIN` built from the work tree), and assert the D34
   parity. A case where the script prints an item that the Go code did not
   have (an unknown pack, a dropped tool) asserts the item instead. The test
   skips with one line when `uv` is not on PATH.

## Verification

- `mise x -- mise run code:format --all` exits 0 (the unit gate).
- `mise x -- go test ./e2e/migrations/` exits 0 (S1 to S6 for the three
  scripts).
- `cd cli && mise x -- go test ./internal/core/ -run Parity` exits 0 (S7).
- `test -x repo/migrations/2.py && test -x repo/migrations/3.py && test -x
  macos/migrations/2.py`.
- `cmp cli/internal/oldform/packs-v2/repo.toml
  repo/migrations/packs-v2/repo.toml` and the same for `macos.toml` exit 0.

## Guardrails

- Do not change `cli/internal/oldform/*` or `cli/internal/core/*` other
  than the new `parity_test.go`; do not wire the scripts into the engine
  (U8).
- Do not edit `_migrate.py` or the harness of U4: when the library lacks an
  operation, return a QUESTION.
- A script never guesses a decision: each decision is an item.
- Delete with `rm`, never `git rm`.

## Commit

`feat: port the old format steps of oldform to migration scripts`
