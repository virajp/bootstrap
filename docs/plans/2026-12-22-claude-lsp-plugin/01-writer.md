# U1 — The writer of the plugin and its removal script

- **Read first:** every owned file, top to bottom, before editing.
- **Lazy-load:** `repo/tools/mise/tasks/code-lsp-check.py` (how a task calls
  `bootstrap lsp`), `repo/migrations/_migrate.py`,
  `repo/tools/claude/migrations/2.py` (the form of a script),
  `e2e/migrations/main_test.go` (the layout of a case).

## Ruling

- **D1** What writes the plugin? "setup:ai of the claude tool writes
  .claude/skills/bootstrap-lsp/.claude-plugin/plugin.json from data.servers of
  `bootstrap lsp --json`. The engine does not change." Rejected: A file that the
  sync renders: it needs the server data a second time in the catalog. The
  official LSP plugins: they expect the binary on PATH.
- **D2** Does git track the file? "Git tracks the file. No .gitignore line is
  added. The user commits a changed file after setup:ai. (user, 2026-12-22)"
  Rejected: An ignored file: each clone must run setup first, and a new worktree
  does not have it.
- **D3** When does setup:ai write? "In each run, right after its header and
  before the search for claude, so also when claude is not on PATH. It writes
  only when the content differs from the file. It owns the whole file and
  replaces any other content." Rejected: A write only when claude is installed.
- **D4** What happens with no server? "setup:ai deletes plugin.json, then
  .claude-plugin/ and bootstrap-lsp/ when they are empty. It prints no line when
  there was no file." Rejected: A plugin with an empty lspServers.
- **D5** What happens when `bootstrap lsp` fails, its answer is not valid, or
  the file change fails? "The old file stays, the error is printed, the other
  steps of setup:ai run, and the task exits 1 at its end. The same is true for a
  write or a deletion that fails with an OSError, for example a folder at the
  path of the file. A later stop with its own code, for example code 2 of a
  failed config read, keeps that code." Rejected: A deleted file, or a stop
  before the plugin steps.
- **D6** How does the removal of the claude tool delete the plugin? "The
  description of the plugin starts with `Synced from bootstrap` and is in the
  first 5 lines of the file. A new repo/tools/claude/migrations/remove.py
  deletes the file plugin.json (not the folder) with _migrate.delete, with no
  question. A `# PATHS` line of the script names .claude/skills/bootstrap-lsp,
  so it also works when git ignores .claude/. Another file in the folder stays.
  Only a plugin.json without that text, which the user wrote, gives the item
  claude-lsp-plugin. The TUI does not show an item of a removal script (D62 of
  2026-12-19-migration-scripts): accepted for this case. The version of the tool
  stays 2." Rejected: A deletion by hand; a manifest row, which needs an engine
  change.
- **D7** Is there a value to stop the plugin? "No new value. A user sets
  "bootstrap-lsp@skills-dir": false in enabledPlugins of Claude. skills = false
  does not stop the plugin." Rejected: A new key in tools.toml.
- **D8** Does a submodule get a plugin? "No. setup:ai still does nothing in a
  git submodule." Rejected: A plugin for each submodule.
- **D13** Who writes the golden files of cli/ that hold a hash or a text of
  tools.toml? "U1, with the update flag of the test, for example
  `UPDATE_GOLDEN=1 go test ./internal/source` in cli/. No other file of cli/
  changes." Rejected: A stale hash in toml-yq.golden.
- **D15** What does setup:ai do when no bootstrap command is available (no
  BOOTSTRAP_BIN, and helpers.has_tool finds no bootstrap), for example in CI?
  "It prints one print_warn line and skips the plugin. The old file stays, and
  the skip is not a failure: without claude, the task exits 0, as today."
  Rejected: A failure as in D5: setup stops in CI, where bootstrap is off on
  purpose.
- **D19** Does the comment of setup-worktree.py.tmpl change, which says that
  setup:ai configures the machine? "Yes, the comment only: setup:ai configures
  the machine, and its one file of the checkout, the LSP plugin, is tracked by
  git, so a new worktree has it. The task still does not run setup:ai."
  Rejected: A comment that is no longer true.

## Edits

1. **`e2e/repo/commands/tasks_test.go`** — first, the cases in `TestSetupAI`,
   with the present helpers. Use values with the `go` tool and a `go.mod` in the
   consumer, because the source pin of `gopls` needs `go.mod`.
   - A first run writes the file. Its `lspServers` equals `data.servers` of
     `bootstrap lsp --json`, and `Synced from bootstrap` is in its first 5
     lines.
   - A second run does not change the modification time of the file.
   - A file with other content is written again.
   - No server: an old file and its two folders go. Another file in
     `bootstrap-lsp/` stays, with its folder.
   - A failed `bootstrap lsp` (extend the stub engine `aiEngine` with a
     variable `AI_LSP_FAIL`): the old file stays, the plugin steps run, exit 1.
   - `claude` is not found: the file is written, exit 0.
   - `claude` and `bootstrap` are not found: a warning, no change, exit 0.
   - A git submodule: no file.
   - A folder at the path of `plugin.json`: the plugin steps run, exit 1.
2. **`repo/tools/claude/tasks/setup-ai.py`** — a function that writes the
   plugin, called after `os.chdir(root)`. Move the `os.chdir(root)` lines above
   the search for `claude`, and keep the header first. Its result goes into
   `failed`. The return without `claude` gives 1 when `failed`, else 0.
   - The command is `[BOOTSTRAP_BIN]`, else `mise x -- bootstrap`, with
     `lsp --json`. An `OSError`, a code that is not 0, invalid JSON or a
     `data.servers` that is not an object is a failure (D5).
   - With no `BOOTSTRAP_BIN` and no `helpers.has_tool("bootstrap")`, print one
     warning and skip the plugin (D15).
   - The content is `json.dumps(…, indent=2, ensure_ascii=False)` and one
     newline, with the keys in this order: `name` (`bootstrap-lsp`),
     `description`, `version` (`1.0.0`), `lspServers`. The entries of
     `data.servers` go in unchanged.
   - The description is `Synced from bootstrap: setup:ai writes the LSP servers
     of the selected tools. Do not edit this file.` on one line.
   - Print one `print_wait` and `print_success` for a write or a deletion, and
     nothing when nothing changes. Print a failure with `print_error` and
     `print_errors`.
   - Update the `# MISE description` line, so that it also names the LSP plugin.
3. **`repo/tools/claude/tools.toml`** — the header comment, `description` and
   `summary` also name the LSP plugin. `version` stays 2.
4. **`repo/tools/claude/migrations/remove.py`** — the form of `2.py`, mode 755,
   with the header line `# PATHS .claude/skills/bootstrap-lsp`: call
   `_migrate.delete` for
   `.claude/skills/bootstrap-lsp/.claude-plugin/plugin.json` with the item id
   `claude-lsp-plugin` and a question that asks whether to delete a file that
   bootstrap did not write, then `_migrate.finish()`.
5. **`e2e/migrations/testdata/tools/repo/claude/remove/`** — the cases
   `old-plugin` (the file goes, exit 0), `old-ignored` (the same with an
   ignored `.claude/`), `old-other-file` (the file goes, another file of the
   folder stays, exit 0), `old-own-manifest` (a `plugin.json` without the text:
   the item, exit 6, no change) and `new-none` (no folder, no change, exit 0).
6. **`cli/internal/**/testdata/**`** — only the golden files that the edit of
   `tools.toml` changes (D13).
7. **`repo/tools/mise/tasks/setup-worktree.py.tmpl`** — the comment on
   `setup:ai` only (D19).

## Verification

- `mise x -- go test ./e2e/repo/commands/ ./e2e/migrations/
  ./e2e/repo/selection/`
  exits 0.
- In `cli/`: `mise x -- go test ./...` exits 0.
- `mise x -- mise run code:format --all` exits 0.

## Guardrails

- In `cli/`, change only the golden files of D13. Do not touch the synced
  copies below `.config/` or a doc.
- Use the Python standard library only.
- Delete with `rm`, never `git rm`.

## Commit

`feat: write the LSP servers of a repository into a Claude plugin`
