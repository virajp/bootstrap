# U3 — Docs

- **Read first:** each passage that an edit names.
- **Lazy-load:** `repo/tools/claude/tasks/setup-ai.py` of the finished U1.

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
- **D9** Who writes the Claude LSP entries? A reversal of 2026-11-14 (D6, LS1,
  B6). "bootstrap does, in each repository. stackgen writes no LSP entry into
  vwf-tools. The user removes the LSP servers from vwf by hand. (user,
  2026-12-22)" Rejected: vwf-tools at user scope, with claims for each
  repository.
- **D14** Do the documents that say that no tool ships a removal script change?
  "The design documents change. The decision record 2026-12-19-migration-scripts
  stays as history." Rejected: An amendment of the record.
- **D15** What does setup:ai do when no bootstrap command is available (no
  BOOTSTRAP_BIN, and helpers.has_tool finds no bootstrap), for example in CI?
  "It prints one print_warn line and skips the plugin. The old file stays, and
  the skip is not a failure: without claude, the task exits 0, as today."
  Rejected: A failure as in D5: setup stops in CI, where bootstrap is off on
  purpose.
- **D16** Is the second item of the parked LSP gap (vwf doctor and /vwf:execute
  run code:lsp:check) still open? "No. claude-plugins does it:
  skills/doctor/scripts/lib/lsp.mjs of vwf runs code:lsp:check, and its gap
  2026-11-13-execute-lsp-check is resolved. The bootstrap gap closes with D9 and
  this fact." Rejected: A gap that stays parked.
- **D17** What does docs/sync/vwf.md tell the vwf and stackgen plugins?
  "bootstrap registers the servers in Claude: setup:ai writes the plugin
  bootstrap-lsp@skills-dir at
  .claude/skills/bootstrap-lsp/.claude-plugin/plugin.json. A plugin writes no
  LSP entry. It reads the servers with `bootstrap lsp --json` and tests them
  with code:lsp:check, never from plugin.json." Rejected: No text: stackgen
  would write a second entry for the same extension.
- **D18** Who amends the copy of the 2026-11-14 record in claude-plugins? "The
  user, together with the removal of the LSP servers from vwf. Until then the
  two copies differ, which is accepted." Rejected: An edit of claude-plugins in
  this plan.

## Edits

Run `vwf:docs-sync` over the delta of the branch, then make sure that these are
done:

1. **`docs/design/repo.md`** ("The Claude plugins") — the write, the deletion
   and the failure of the LSP plugin (D1 to D5, D8).
2. **`docs/design/tools.md`** ("The `[lsp]` table") — `setup:ai` also reads the
   servers. "Skills": the folder `bootstrap-lsp/` is a plugin, not a skill, and
   `skills = false` does not stop it (D7).
3. **`docs/design/cli.md`** — `lsp`: `setup:ai` copies `servers`. "The migration
   scripts" and the
   text on `remove tool`: replace each "No tool of the catalog ships" one
   today with the `claude` tool as the one that ships a removal script. The
   same for "No tool ships one today" in `docs/design/tools.md` (D14).
4. **`docs/sync/tools/claude-tool.md`** — the intro, "What the tool ships", the
   steps of `setup:ai`, the removal script, how to stop the plugin (D7), that
   the user commits the file (D2), and the four accepted limits of `index.md`.
5. **`docs/sync/vwf.md`** — the contract of D17, next to the text on
   `setup:ai`.
6. **`docs/sync/tools/`** of each tool with an `[lsp]` table — only a sentence
   that the change makes false.
7. **`CLAUDE.md`**, below `bootstrap:end` only — the setup:ai cases in "Tests".
   **`README.md`** — only a passage that the change makes false.
8. **`docs/memory/decisions/2026-12-22-claude-lsp-plugin-in-repo.md`** — a new
   record of D1, D2 and D9, in the form of the other records.
   **`2026-11-14-bootstrap-plugins-split.md`** — one amendment that names the
   new record as the reversal of its LSP lines.
9. **`docs/memory/gaps/2026-11-14-plugins-use-bootstrap-lsp-parked.md`** —
   rename to `-resolved.md` with `mv`, and add the resolution: D9 and D16.

## Verification

- `mise x -- mise run code:format --all` exits 0.
- `mise x -- mise run code:lint --all` exits 0.
- `cat docs/design/*.md | tr '\n' ' ' | command grep -cE 'No tool of the
  catalog +ships|No tool ships one today'` prints 0.

## Guardrails

- Do not change the text between the `bootstrap:start` and `bootstrap:end`
  markers of `CLAUDE.md`: the sync owns it.
- Do not change a file in `docs/plans/archived/`.
- Write in the Simplified Technical English of the other documents.

## Commit

`docs: describe the bootstrap-lsp plugin`
