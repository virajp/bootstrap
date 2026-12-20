# U4 — Scripts: the guarded library, the prompt templates and the safety tests

- **Read first:** every owned file that you edit, top to bottom, before
  editing. Read the "Python tasks" rules of `CLAUDE.md` (the form of a Python
  uv script, the standard library only, the preamble of a file that the
  engine runs from the clone), `cli/internal/migrate/` and
  `cli/internal/cli/toml.go` as U1 left them (the protocol and the
  `bootstrap toml` command), and `.config/mise/tasks/test/60-python.py`.
- **Lazy-load:** `repo/tools/go/tasks/workspace_go.py` (a script that the
  engine runs from the clone), `e2e/repo/pylib/` (a model of a Python test in
  Go), `e2e/internal/harness/`.

## Ruling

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

D10: "Each script is a Python uv script with the standard library only, the
Synced from bootstrap header and mode 755, and gets the root of the consumer as
its working folder."

D12: "One template for each side, repo/migrations/prompt.md.tmpl and
macos/migrations/prompt.md.tmpl, holds the frame text: ask the user each
question, write each answer with bootstrap toml, do each instruction, then run
bootstrap migrate (or bootstrap mac migrate) again."

D20 (the Mac part): "a script declares each home path that it changes outside
the values folder (a # PATHS header line, relative to HOME)".

D32: "S1: one guarded library, repo/migrations/_migrate.py, which the Mac
scripts and the tool steps also import; a script writes, moves and deletes only
through it; each path must resolve inside the root (or a declared Mac path),
with no .. part and no symlink below the root (the values folder itself can be a
link, as macos/setup makes it); a delete needs the Synced from bootstrap header
or a manifest row, else the script prints an item for the AI. S2: a static test
reads each script with Python ast and refuses a write, delete or move outside
_migrate.py, an import of a network module (socket, urllib, http, ftplib,
smtplib), and each subprocess call outside the library (the library runs only
git read commands and BOOTSTRAP_BIN toml). S3: a coverage test refuses a script
with no fixtures: each script needs an old-form case, an already-new case (no
change), and a case for each item id that it can print. S4: each case runs the
script two times; the second run changes nothing and prints the same items. S5:
each case compares the full result tree byte for byte (written files, deleted
files, item lines, exit code). S6: the script tests run on each Python minor
from 3.11 (test:60-python). S7: parity of the format scripts 2 and 3 and of the
old task moves with oldform on all inputs of its unit tests and of the e2e
old-form cases: the same parsed TOML, each comment line kept, the same other
files. S8: engine tests: a failure in any step leaves the real tree
byte-identical, --dry-run writes nothing, no write without consent, the format
and the version record of a step change only when that step finishes with exit 0
and the user consents, and exit 6 stops before the next step and discards the
changes of the step that stopped (D9). S9: the review unit U9. S10: the
orchestrator keeps K1 and K3. The user: "I want to ensure that the deterministic
part (scripts) are safe and that is extremely critical. Please add checks in the
plan to validate this part"."

D36: "The engine renders the prompt template with the template engine of the
catalog files (cli/internal/tmpl, <% %> delimiters), with .items (the item
objects in the order of the steps), .clone (the clone path) and .command
(bootstrap migrate or bootstrap mac migrate) and .root (the repository root, or
HOME on the Mac side, the folder in which the AI runs bootstrap toml)."

The user: "I want to ensure that the deterministic part (scripts) are safe and
that is extremely critical."

D48: "The values file holds a list of answered item ids: [migrations] keep =
[...] in repo.toml on the repo side and in macos.toml on the Mac side. When the
user keeps a file as it is, the AI writes the item id into that list with
bootstrap toml, as the prompt template says. _migrate.item() prints nothing for
an id in the list, so the step can finish. The schema of each side accepts the
key (a list of strings). An id in the list never asks again."

## Edits

1. **`repo/migrations/_migrate.py`** (new, mode 644, a library: the header and
   `# MISE hide=true` as `CLAUDE.md` says for a library) — the only way a
   script changes a file. Its functions, each with a docstring:
   - `root()`: the working folder (the repo root, or HOME on the Mac side,
     from `BOOTSTRAP_SIDE`).
   - `path(rel)`: resolves a relative path below `root()`; refuses (raises)
     an absolute path, a `..` part, a path whose real path is outside the
     root, and, on the Mac side, a path outside the values folder and the
     `# PATHS` of the calling script. On the repo side, an ignored path is
     usable only when the `# PATHS` header of the calling script names it
     (the engine copies only those ignored paths into the scratch copy).
   - `read_toml(rel)`: `tomllib` read; a missing file is `None`.
   - `toml_set(rel, keypath, value)`, `toml_delete(rel, keypath)`,
     `toml_table(rel, keypath)`: run `$BOOTSTRAP_BIN toml …` with the value
     as JSON; a non-zero exit raises.
   - `write_text(rel, text)`, `replace_text(rel, old, new, count=1)`: atomic
     write (a temp file in the same folder, then `os.replace`), mode kept;
     no write when the content does not change.
   - `move(rel_from, rel_to)`: refuses an existing target.
   - `delete(rel, item_id, question)`: deletes the file (or the folder with
     all its files) only when each file has the `Synced from bootstrap`
     header in its first 5 lines or a row in the manifest (the file that
     `BOOTSTRAP_MANIFEST` names); else it prints the
     item (`item(...)`) and deletes nothing.
   - `retire(rel)`: deletes one of the old values files of bootstrap
     itself, and only these: `.config/bootstrap.toml`,
     `.config/bootstrap.overrides.toml` and `.config/repo-generated.tsv`.
     It needs no header and prints no item, because the step that calls it
     wrote their content into the values folder first. Each other path
     raises.
   - `selection()`: reads the JSON file that `BOOTSTRAP_SELECTION` names
     and returns the selected tools and the `[install]` and `[install_env]`
     keys of each.
   - `git(*args)`: runs only `git` with a read subcommand (`ls-files`,
     `rev-parse`, `config --get`, `branch --list`, `show-ref`, `status
     --porcelain`, `log`), with `GIT_OPTIONAL_LOCKS=0` and
     `--no-optional-locks`, so it never writes the index; it returns
     stdout; each other subcommand raises.
   - `item(id, file, question, key=None, instruction=None)`: prints one item
     line and marks the run as "needs a decision", unless `id` is in
     `[migrations] keep` of the values file (D48: then it prints nothing);
     `finish()` exits 6 when an
     item was printed, else 0. A script calls `finish()` last.
   - `set_format(rel, n)`: the last write of a format step.
   - Each function refuses a symlink on the path below the root. The values
     folder itself can be a symlink (D32 S1).
   - The import preamble of each script, the same on both sides and in the
     tool steps: `sys.dont_write_bytecode = True`, then
     `sys.path.insert(0, os.path.join(os.environ["BOOTSTRAP_CLONE"], "repo",
     "migrations"))`, then `import _migrate  # noqa: E402`. Write this
     preamble in the module docstring of `_migrate.py`, so U5, U6 and U7 copy
     it.
2. **`repo/migrations/prompt.md.tmpl`** and **`macos/migrations/
   prompt.md.tmpl`** (new, with the header) — The frame text, in STE: what
   happened (a migration needs decisions); for each item, its file, key,
   question and instruction; the rules: ask the user each question one at a
   time, write each answer with `bootstrap toml set <file> <path> <value>`,
   do each instruction and show the user each change, never change a file
   that no item names; then run `<% .command %>` again until it exits 0. The
   clone path for reading the scripts when a question needs context. The
   template data also has `.root` (the repository root, or HOME on the Mac
   side): the AI runs each `bootstrap toml` in that folder. After the
   answers (when the user keeps a file as it is, the AI adds the item id
   to `[migrations] keep`, D48), the AI runs `<% .command %> --dry-run`, shows
   the user the
   change list, and on the user's yes runs `<% .command %> --yes`.
3. **``e2e/migrations/*.go``** (new Go test package of the root module, with
   ``TestMain`` through ``e2e/internal/harness``) — The harness of each script
   test. Each script has a testdata folder `e2e/migrations/testdata/<set>/
   <script>/<case>/` with `before/` (the input tree), `after/` (the expected
   tree), `items.jsonl` (the expected item lines, empty for none) and `code`
   (the expected exit code), and, when the script needs them,
   `selection.json` (the file that `BOOTSTRAP_SELECTION` names for the case)
   and `manifest.tsv` (the file that `BOOTSTRAP_MANIFEST` names). A fixture
   file named `.gitignore` or
   `.gitattributes` is stored as `_gitignore` or `_gitattributes`, so git
   never applies it inside this repository; the harness gives it its real
   name when it copies `before/` and `after/`. `<set>` is `repo-<N>`, `mac-<N>`,
   `tools/<side>/<tool>/<N>` or `library`. The tests:
   - **S5, the case run:** copy `before/` to a scratch root (a git repository
     for the repo side, a scratch HOME for the Mac side), run the script
     with the engine of the work tree as `BOOTSTRAP_BIN`, and compare the
     whole tree byte for byte with `after/` (each file, each mode, no extra
     file), the item lines and the exit code.
   - **S4, idempotence:** run the script again on the result: no file
     changes, the same item lines, the same exit code.
   - **S3, coverage:** list each `repo/migrations/<N>.py`,
     `macos/migrations/<N>.py` and `*/tools/*/migrations/*.py`; each must
     have a case named `old-*`, a case named `new-*` (no change, exit 0, no
     item) and, for each item id that the script source can print (a literal
     id argument of `item(` or of `delete(`), a case whose `items.jsonl` has
     that id. An id that is not a literal is refused.
   - **S2, the static check:** parse each script with Python `ast` (run a
     small Python checker with the `python3` of PATH) and refuse: `open()`
     with a mode other than `"r"` or `"rb"`; each function of `os`,
     `shutil` and `pathlib` that writes, moves, deletes or changes a mode;
     `subprocess`, `os.system`, `os.exec*`, `os.spawn*`; each import of
     `socket`, `urllib`, `http`, `ftplib`, `smtplib`, `ssl`, `ctypes`;
     `eval`, `exec`, `__import__`. Only `_migrate.py` is exempt. Each script
     must start with the shebang and the header, have mode 755, import only
     the standard library and `_migrate`, and call `finish()`.
   - **S1, the library:** cases in `testdata/library/` with a small test
     script each: a path with `..`, an absolute path, a symlink in the path,
     a Mac path outside `# PATHS`, a delete of a file with no header and no
     manifest row (an item, no delete), an item whose id is in `[migrations] keep` (no line, exit 0), a git write subcommand (refused), an
     unchanged write (the file time stays).
   - Each case runs in its own scratch folder, in parallel, as the other e2e
     packages do.
4. **`.config/mise/tasks/test/60-python.py`** — Add `e2e/migrations` to the
   packages that run on each Python minor.
5. **The excludes of the fixtures** — `e2e/migrations/testdata/**` in the
   `excludes` of `dprint.jsonc` (a change of this file stays), and
   `e2e/migrations/testdata/` in `[tools.mise.code_files]` of
   `.config/bootstrap/tools.toml`, and `'(^|/)e2e/migrations/testdata/'` in
   the `exclude` of `[tools.pre-commit]` there, so no gate and no
   pre-commit hook reads or rewrites a fixture. Write the rendered
   `exclude` line of `.config/pre-commit-config.yaml` by hand in the same
   way. Then write the same line into `.config/bootstrap/
   config-files.toml` by hand, exactly as the template
   `repo/tools/mise/files/.config/bootstrap/config-files.toml.tmpl` renders
   it from the new values: no unit runs the sync (D35), and the next sync
   writes the same bytes. Add the manifest row of the new dprint exclude
   item to `.config/bootstrap/repo-generated.tsv`, in the form of the rows
   that the sync writes for the other exclude items.

## Verification

- `mise x -- mise run code:format --all` exits 0 (the unit gate).
- `mise x -- go test ./e2e/migrations/` exits 0 (with no format or tool
  script yet, the coverage test lists none and passes; the library cases
  run).
- `mise x -- go vet ./...` at the root exits 0.
- `python3 -B -c 'import ast,sys; ast.parse(open(sys.argv[1]).read())'
  repo/migrations/_migrate.py` exits 0 (no `__pycache__` folder).
- `mise x -- mise run code:lint --all` exits 0 (no gate reads a fixture).

## Guardrails

- Do not write a format step or a tool step: U5, U6 and U7 do.
- Do not touch `cli/**`: when the protocol of U1 does not let the library
  work, return a QUESTION.
- No third-party Python package (D8).
- Delete with `rm`, never `git rm`.

## Commit

`feat: add the guarded migration library, the prompt templates and the script
safety tests`
