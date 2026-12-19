# U1 — Engine: the migration runtime

- **Read first:** every owned file that you edit, top to bottom, before
  editing. Read `docs/design/cli.md` ("The engine knows features, not tools",
  "migrate", "The JSON contract", "The exit codes") and
  `cli/internal/projects/readers.go:53-110` (the model of a Python script
  run).
- **Lazy-load:** `cli/internal/core/plan.go:809-1005,1221-1252` and
  `cli/internal/core/apply.go:60-219` (the migrate of today, which U8
  replaces), `cli/internal/tmpl/` (the template engine), `cli/internal/
  source/manifest.go` (the manifest rows).

## Ruling

D7: "Deterministic migration scripts, one for each format step, run in
sequence (for example 1 to 2 to 3). AI does only the steps that a script
cannot decide. The engine reads format, runs each script from format + 1 to the
newest (the highest script number of the side), and each script sets format =
N last."

D8: "A new hidden engine command, bootstrap toml set|delete|table <file>
<key.path> [value], over cli/internal/tomledit, which keeps comments. It does
not show in --help. A script reads with tomllib and writes through bootstrap
toml with BOOTSTRAP_BIN."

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

D12: "One template for each side, repo/migrations/prompt.md.tmpl and
macos/migrations/prompt.md.tmpl, holds the frame text [...]. The engine
renders it with the open items and the path of the clone."

D16: "The engine runs the bootstrap-level format steps first, then the tool
steps of each selected tool in the order of the tool names, each from its
recorded version + 1 to its version."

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

D18: "The engine runs a migration or removal script through its shebang (uv
run --script), as projects.RunReaders runs the workspace readers today [...],
with the runner exec prefix of the catalog, the root (repo root, or HOME on the
Mac side) as the working folder, BOOTSTRAP_BIN, BOOTSTRAP_CLONE and
BOOTSTRAP_VALUES in the environment, and no stdin."

D20: "The engine runs all steps in a scratch copy first. Repo side: it copies
the tracked and the untracked, not ignored files of the repository (with git
ls-files --cached --others --exclude-standard) and the .git folder link into a
scratch folder, runs all steps there, and shows the difference, also in
--dry-run. Only after consent (a terminal answer, or --yes) does it write each
changed, created or deleted file into the real repository. A failure of any
step leaves the real repository unchanged. Mac side: a script declares each
home path that it changes outside the values folder (a # PATHS header line,
relative to HOME); the engine saves the values folder and those paths before
the run, runs the steps in place, and puts all of them back after a failure or
a code 6."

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

D36: "The engine renders the prompt template with the template engine of the
catalog files (cli/internal/tmpl, <% %> delimiters), with .items (the item
objects in the order of the steps), .clone (the clone path) and .command
(bootstrap migrate or bootstrap mac migrate) and .root (the repository root, or
HOME on the Mac side, the folder in which the AI runs bootstrap toml)."

D44: "A tool is new when the manifest has no version row and no file row of it.
The engine records the current version of each new tool and runs no catch-up
step of it: its files come new from the sync. This covers bootstrap add tool,
add pack, replace tool, mac add tool, a selection in the TUI, a new required
member of base, a new depends, a [tools.X] added by hand, the tools of a new
adoption, a new macos.toml, the scan of D27, and a Mac whose cache folder was
cleared. A catch-up step runs only for a tool with file rows and no version row,
or with an older version row. The user: "yes, record the current version and
skip catch-up steps"."

## Edits

This unit builds the runtime as a library with its own tests. It does not
wire it into `migrate` or `sync`, and it does not delete `oldform`: U8 does
both.

1. **`cli/internal/fail/fail.go`** — Add the code 6 ("needs a decision") with
   a name in the style of the others (for example `fail.Decision`). Codes 0 to
   5 do not change.
2. **`cli/internal/tomledit/**`** — Make `Set`, `Delete` and `EnsureTable`
   handle each case that a migration script needs: a quoted key with dots or
   slashes (`install."virajp/tap/claude-status"`), a dotted key and an inline
   table on the path. Where a case cannot keep the comments, the function
   still returns ok=false, and `bootstrap toml` (item 3) falls back to yq
   (`format.YQ`), as the callers of today do. Add a test for each new case,
   with a comment above and beside the changed key.
3. **`cli/internal/cli/toml.go`** (new) and **`toml_test.go`** — The hidden
   command `bootstrap toml`:
   - `bootstrap toml set <file> <path> <json-value>`: the value is JSON
     (a string, a number, a bool, an array or an object), decoded with
     `tomledit.Decode`.
   - `bootstrap toml delete <file> <path>`: deletes the key, and an empty
     parent table.
   - `bootstrap toml table <file> <path>`: makes sure that the table exists.
   - A path is dot-separated; a part in double quotes can hold dots and
     slashes, as in TOML.
   - It writes the file atomically (a temp file in the same folder, then a
     rename), keeps each comment, and changes nothing when the value is
     already there (exit 0, no write, the file time stays).
   - It refuses a file outside the working folder of the call or a symlink,
     with code 2.
   - It does not show in `--help`, in the command list of an error, or in
     `bootstrap contract`. `bootstrap toml --help` prints its own usage and
     exits 0.
4. **`cli/internal/cli/cli.go`** — Register `toml` as a hidden command.
5. **`cli/internal/migrate/`** (new package) — The runtime. It names no tool,
   no via value and no format number other than what it reads.
   - **Discovery:** the format steps are `<clone>/repo/migrations/<N>.py` or
     `<clone>/macos/migrations/<N>.py` (N an integer from 2); the newest
     format of a side is the highest N. The tool steps are
     `<clone>/<side>/tools/<tool>/migrations/<N>.py`, and the removal script
     is `<clone>/<side>/tools/<tool>/migrations/remove.py`. A
     `<side>/migrations/` folder can also hold `prompt.md.tmpl`, the folder
     `packs-v2/` and library files whose name starts with `_`; a tool
     `migrations/` folder can also hold `_` library files. The runtime
     ignores `__pycache__/` and each name that starts with `.`. Each other
     name is a catalog error (code 2).
   - **The format of a values file:** read from `.config/bootstrap.toml`
     when it exists (formats 1 and 2; no `format` key is format 1), else
     from `.config/bootstrap/repo.toml`; on the Mac side from `macos.toml`.
   - **The plan of a run:** the format steps from the `format` value of the
     values file + 1 to the newest; then, after the format steps, the
     runtime computes the tool-step plan from the values of the newest
     format in the scratch copy (D31): for each selected tool in name order,
     the tool steps from its recorded version + 1 to its `version` key
     (a tool with no key is 1; a tool with no row is 1). In that range, the
     runtime runs each `<N>.py` that exists, in order, and skips each number
     with no script (D15 gives a tool one catch-up script). A new tool (no
     version row and no file row in the manifest, D44) runs no tool step,
     and the runtime returns its current version as its record.
   - **Run a step:** through the shebang, with the runner exec prefix
     (`idx.RunnerExec()`), the root as the working folder, no stdin, and
     `BOOTSTRAP_BIN`, `BOOTSTRAP_CLONE`, `BOOTSTRAP_VALUES`,
     `BOOTSTRAP_SIDE` (`repo` or `macos`), `BOOTSTRAP_MANIFEST` (the path
     of the manifest of the side, D31), `BOOTSTRAP_SELECTION` (a JSON file
     with the selected tools and the `[install]` and `[install_env]` keys of
     each, D31) and `GIT_OPTIONAL_LOCKS=0` in the environment. On the repo
     side, `BOOTSTRAP_VALUES` is `<scratch>/.config/bootstrap` and
     `BOOTSTRAP_MANIFEST` is `<scratch>/.config/bootstrap/repo-generated.tsv`
     (the newest form, also before step 3 creates it: the library reads the
     old `.config/repo-generated.tsv` when the new one is missing). Exit 0 is
     done. Exit 6 with item lines is a stop for a decision. Each other exit
     is a failure: the engine prints each stderr line as `<step>: <line>`
     and exits 2.
   - **Items:** each stdout line of a step that exits 6 is one JSON object
     with `id`, `file`, `question` (strings, not empty) and the optional
     `key` and `instruction`. A line that is not such an object is a failure
     (code 2), also with exit 0. A step that exits 0 and prints an item is a
     failure.
   - **Scratch copy (repo side):** copy each file of
     `git ls-files -z --cached --others --exclude-standard` into a scratch
     folder below the cache of the engine, with its mode, and write a `.git`
     file there that names the real git folder (`gitdir: <path>`), so a
     script can run git read commands. Symlinks are copied as links. A
     gitlink (a submodule entry) is not copied: a member is its own
     repository, and its own migrate run migrates it. An ignored file is
     not in that list: a repo step that reads or changes ignored paths
     names them in a `# PATHS` header line (relative to the root, no `..`,
     no absolute path), and the copy adds each such path that exists. Run
     all steps there. The step environment sets `GIT_DIR` to the real git
     folder and `GIT_WORK_TREE` to the scratch folder, so a `core.worktree`
     of a submodule never sends a git command to the real tree. A tracked
     file that is deleted in the work tree is not copied. The result is a
     change list: each file that differs
     (changed, created or deleted, with its mode). Remove the scratch folder
     after the run, also after a failure.
   - **Mac side:** read the `# PATHS` header of each step that will run: one
     line `# PATHS <path> [<path>…]`, each relative to HOME, with no `..`
     and no absolute path. Save the values folder and each such path (a
     file, or a folder with all its files) into a scratch folder before the
     first step. Run the steps in place. After a failure or a code 6, put
     each saved path back and delete each path that did not exist before.
     The result is the same change list as the repo side, read from the
     saved copy and the result. A dry run always puts each saved path back
     after the run. A real run shows the change list, then asks consent;
     on a decline it puts each saved path back. The values folder itself can
     be a symlink (`macos/setup` links it into the backup clone): the
     runtime saves and restores through the link, and keeps the link. When
     the values folder is outside HOME, it is a second root of the run: the
     runtime saves it, and
     `bootstrap toml` and the library accept a path below it.
   - **Exit 6 (D9):** the result holds the change list of the steps that
     finished with exit 0 and their records; the changes of the step that
     exited 6 are discarded. On the Mac side the runtime saves a snapshot of
     the saved paths before each step, and puts back the snapshot of the
     step that exited 6.
   - **Selection (D31):** before each format step whose input is at format 3
     or newer (repo) or 2 or newer (Mac), write `BOOTSTRAP_SELECTION` from a
     reader of the selection alone (the `[tools.*]` tables, the packs, the
     members); it never reads an install table. The caller (U8) gives the
     reader; this unit defines its interface.
   - **Apply:** a function that writes the change list into the real
     repository: each file atomically, each delete with `os.Remove`, each new
     folder as necessary. The caller (U8) calls it only after consent.
   - **Records:** after all steps succeed, the runtime returns the new
     format and the new version of each tool; it writes nothing itself. Add a
     codec for the version row of the generated manifest
     (`repo-generated.tsv`, `macos-generated.tsv`) in `cli/internal/migrate`:
     `#version<TAB><tool><TAB><N>`, one row per tool (D31: the reader of
     today skips a line that starts with `#`), and a reader that
     returns the recorded version of each tool from a manifest file. The code
     that writes the manifest today is outside the owned paths of this unit:
     U8 wires the codec into it, so that `bootstrap migrate` writes the rows
     with its sync, `bootstrap mac migrate` writes them at its end, and the
     manifest writer of each sync keeps them (D31). Read that code (search the
     engine for
     `ManifestName` and `macos-generated.tsv`) so that the row form agrees
     with the rows of today. The manifest reader (`cli/internal/manifest`)
     belongs to U8, which makes it keep these rows.
   - **Removal:** a function that runs `remove.py` of each dropped tool, in
     name order, in the scratch copy (repo) or with the saved paths (Mac),
     with the same protocol, and returns the change list and the record
     without the dropped tools (D17).
   - **Prompt:** render `<clone>/<side>/migrations/prompt.md.tmpl` with
     `cli/internal/tmpl` and `.items`, `.clone`, `.command`, `.root` (D36). A
     missing
     template is a catalog error (code 2).
6. **`cli/internal/contract/**` and `cli/internal/cli/plandata.go`** — With
   `--json`, a run that stops for a decision has `code` 6, `ok` false,
   `data.prompt` (the rendered prompt) and `data.items` (the item objects in
   step order, each with a `step` field that names the script path relative
   to the clone). Keep the contract version unless a field of today changes.
7. **`cli/internal/cli/init.go`** — Only what the new runtime needs to be
   callable from `finish` (for example the change-list printer for a dry
   run). The wiring into `migrate` is U8.
8. **Tests (S8)** in `cli/internal/migrate/`: fake steps (small scripts with
   a `#!/bin/sh` shebang written by the test) for each case:
   - a failure in step 2 of 3: the real tree is byte-identical (compare a
     hash of each file and mode), the scratch folder is gone;
   - exit 6 in step 1: step 2 does not run, the items come back in order, no
     record changes;
   - a bad item line, and an item with exit 0: code 2;
   - the order: format steps, then tool steps by name, each from record + 1;
   - a tool with no row and no `version` key runs no step;
   - Mac: a step that changes a declared path and then fails: the path comes
     back; a step that creates a declared path and fails: the path is gone;
   - Apply writes exactly the change list, with the modes;
   - the prompt renders the items and the clone path;
   - exit 6 in step 2 of 3: the change list holds step 1 only;
   - a missing `<N>.py` in the range of a tool is skipped;
   - a new tool (no row of any kind) runs no step and gets its version;
   - a step that runs `git status` leaves `.git/index` of the real
     repository byte-identical;
   - Mac: a dry run puts each saved path back; a values folder outside
     HOME is saved and put back.

## Verification

- `mise x -- mise run code:format --all` exits 0 (the unit gate).
- `cd cli && mise x -- go test ./internal/migrate/ ./internal/tomledit/
  ./internal/cli/ ./internal/fail/ ./internal/contract/` exits 0.
- `cd cli && mise x -- go vet ./...` exits 0.
- `cd cli && go run ./cmd/bootstrap --help` does not name `toml`.
- `rg -n '"(brew|cask|formula|mas)"' cli/internal/migrate` finds nothing.

## Guardrails

- Do not touch `cli/internal/source/**`, `core/**`, `macos/**`, `repo/**` or
  the other files of `cli/internal/cli/` that U2 owns in this wave.
- Do not delete or change `cli/internal/oldform/`: U8 deletes it after the
  parity tests of U5 and U6.
- The runtime names no tool and no domain (CLAUDE.md, "The engine is a
  platform"). `TestEngineNamesNoTool` must pass.
- Delete with `rm`, never `git rm`.

## Commit

`feat: add the migration runtime, bootstrap toml and the exit code 6`
