# Plan — The bootstrap-lsp plugin gives Claude the LSP servers of a repository (2026-12-22)

## Goal

After this plan lands, Claude Code gets an LSP server for each language tool
that a repository selects. The servers come from a plugin that git tracks in
that repository: `.claude/skills/bootstrap-lsp/.claude-plugin/plugin.json`.
The task `setup:ai` of the `claude` tool writes it from `bootstrap lsp --json`.

This plan reverses a part of the decision of 2026-11-14
(`docs/memory/decisions/2026-11-14-bootstrap-plugins-split.md`, D6 and LS1,
and its B6 text): stackgen wrote the Claude LSP entries into the user-scope
plugin `vwf-tools`. The user confirmed the reversal, and removes the LSP
servers from vwf by hand.

## Facts the survey established

- `bootstrap lsp --json` exists since 4.0.0. `data.servers` maps each server to
  an entry in the `lspServers` format of Claude: `command`, `args`,
  `extensionToLanguage`, `startupTimeout`, `initializationOptions`. A
  repository with no server gives an empty object. See `docs/design/cli.md`
  ("`lsp`"). Eight tools have an `[lsp.<server>]` table: `flutter`, `go`,
  `java`, `kotlin`, `node`, `python`, `rust` and `swift`.
- Claude Code loads a folder of the project's `.claude/skills/` with a
  `.claude-plugin/plugin.json` as the plugin `<name>@skills-dir`, with no
  install step
  (<https://code.claude.com/docs/en/plugins/loading.md>, "Plugins shared
  through a repository"). The user accepted these limits: the user must trust
  the folder; the session must start in the folder that holds
  `.claude/skills/`; the desktop app in a worktree loads the plugin of the main
  checkout; a cloud session starts no language server.
- When two plugins claim one file extension, Claude uses only the first one.
- `claude plugin validate` (2.1.353) accepted a plugin made from the
  `data.servers` of this repository, with exit 0 and warnings.
- The output of Python `json.dumps(value, indent=2, ensure_ascii=False)` with a
  final newline is already in the dprint format of this repository.
- `repo/tools/claude/tasks/setup-ai.py` prints its header, then returns 0
  without `claude`, returns 1 when `claude plugin list --json` fails, and
  exits with the code of `helpers.bootstrap_get` when a config read fails. It
  returns 0 with no output in a git submodule. `setup` runs it in each run.
  `git:worktree:setup` does not run it.
- `_migrate.delete(rel, item_id, question)` of `repo/migrations/_migrate.py`
  deletes a file or a folder when each of its files has the text
  `Synced from bootstrap` in its first 5 lines, or a manifest row. Else it
  prints an item. No tool of the catalog has a `migrations/remove.py` today
  (`docs/design/cli.md`, "The migration scripts").
- `TestCoverage` of `e2e/migrations` wants for each script an `old-*` case, a
  `new-*` case and a case for each item id. The case layout is in the package
  comment of `e2e/migrations/main_test.go`.
- `TestSetupAI` and its helpers (`aiSetup`, `aiRun`, `aiValues`) are in
  `e2e/repo/commands/tasks_test.go`. They use the real engine and a stub
  `claude`.
- Documents that describe the present behaviour: `docs/design/repo.md` ("The
  Claude plugins"), `docs/design/tools.md` ("The `[lsp]` table", "Skills"),
  `docs/design/cli.md` ("`lsp`", and "No tool of the catalog ships one
  today" for a removal script), `docs/design/mise.md` (`setup:ai`),
  `docs/sync/tools/claude-tool.md`, `docs/sync/vwf.md`, `CLAUDE.md` ("Tests").
- The commit convention has the types `feat`, `fix`, `perf`, `refactor`,
  `revert`, `test`, `ops`, `docs`, `merge` and `wip`, and no scopes.

## Unit contract

Every unit prompt carries, in order: its ruling quoted from this plan, its
owned paths plus "touch nothing outside this list", the facts section, the
plan's shared files, and the return block below. A unit never bumps a version,
never runs a generator, never edits a doc (the docs unit excepted), never adds
a dependency the plan does not list, never commits. A unit deletes with plain
`rm`, never `git rm` — it stages nothing. A unit never writes a lock file by
hand.

A unit returns exactly this block and nothing else — no file contents, no diff:

    CHANGED: <path> — <one line>            (one per file)
    DECIDED: <what> — <why>                 (choices made inside scope, or none)
    DOCS FALSIFIED: <path> — <passage>      (reported, never edited; or none)
    QUESTION Q<n>: <the question, readable alone>
    OPTIONS Q<n>: <option 1, the recommendation> — <consequence> | <option 2> — <consequence>
    WHY Q<n>: <path:line or plan section> — <why the plan does not decide it>

The three QUESTION lines repeat per question. A block with no question carries
the one line `QUESTION: none`. A question is a point the plan does not decide
and the unit cannot settle inside its scope; the unit never proceeds on an
assumption. A unit completes every edit that does not depend on an answer, then
returns all its open questions in one block.

## Out of scope

- `claude-plugins`: the user removes the LSP servers from vwf, and amends the
  copy of the 2026-11-14 record there (D18).
- The syncs of the other consumer repositories: each one gets the plugin at its
  next `setup:configs` and `setup`.
- The engine code in `cli/`: `bootstrap lsp` already gives the data. Only golden
  files change there.
- The TUI question for an item of a removal script (D6).
- The official LSP plugins of Anthropic: they expect the binary on `PATH`, and
  bootstrap starts a server with `mise x --`.
- A plugin in a git submodule: `setup:ai` skips a submodule.

## Parked

None.

## Launch

This folder is already committed and pushed on the branch it was planned on, so
the run's worktree — cut from the integration branch — can see it.

Run in a fresh context — a fresh session, or a runner that `all` dispatches:

/vwf:execute docs/plans/2026-12-22-claude-lsp-plugin

or let the queue pick it, by priority:

/vwf:execute next

or run every runnable plan, highest priority first:

/vwf:execute all
