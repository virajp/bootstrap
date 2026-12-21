DECISION 2026-12-22 ★4 | repo:bootstrap, repo:claude-plugins,
repo/tools/claude, plugin:stackgen | bootstrap writes the Claude LSP entries of
a repository: setup:ai writes the plugin
.claude/skills/bootstrap-lsp/.claude-plugin/plugin.json from
`bootstrap lsp --json`, and git tracks it | reverses the LSP lines (D6, LS1, B6)
of 2026-11-14-bootstrap-plugins-split | alt rejected: vwf-tools at user scope
with claims for each repository, a file that the sync renders, the official LSP
plugins, an ignored file

# The LSP plugin of a repository is bootstrap's

The user settled this in the change-plan interview of
`docs/plans/2026-12-22-claude-lsp-plugin`.

## Reversal

`docs/memory/decisions/2026-11-14-bootstrap-plugins-split.md` said that stackgen
writes the Claude LSP entries into the user-scope plugin `vwf-tools` (D6, LS1
and B6). The user confirmed the reversal on 2026-12-22.

## The rulings

- **Who writes the entries (D9).** bootstrap does, in each repository. stackgen
  writes no LSP entry into `vwf-tools`. The user removes the LSP servers from
  vwf by hand.
- **What writes the plugin (D1).** `setup:ai` of the `claude` tool writes
  `.claude/skills/bootstrap-lsp/.claude-plugin/plugin.json` from `data.servers`
  of `bootstrap lsp --json`. The engine does not change.
- **Git tracks the file (D2).** No `.gitignore` line is added. The user commits
  a changed file after `setup:ai`.

The behaviour of the task is in `docs/design/repo.md` ("The LSP plugin").

## Rejected

- `vwf-tools` at user scope, with claims for each repository.
- A file that the sync renders: it needs the server data a second time in the
  catalog.
- The official LSP plugins: they expect the binary on `PATH`, and bootstrap
  starts a server with `mise x --`.
- An ignored file: each clone must run `setup` first, and a new worktree does
  not have the file.
