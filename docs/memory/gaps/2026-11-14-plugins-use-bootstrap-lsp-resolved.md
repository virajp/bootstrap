GAP 2026-11-14 ★3 | plan:2026-11-14-lsp, plugin:stackgen, skill:doctor,
skill:execute | the plugins still keep their own LSP data and park their LSP
check | resolved 2026-12-22 by docs/plans/2026-12-22-claude-lsp-plugin

**Source** The R2b interview of `docs/plans/2026-11-14-lsp/`.

From R2b on, bootstrap holds the LSP server of each language tool in an
`[lsp]` block, `bootstrap lsp --json` prints the servers of a repo in Claude's
`lspServers` shape, and `code:lsp:check` tests that each one resolves.

What claude-plugins must change, in R3 (plugins use the contract) or R5 (stack
without packs):

- stackgen writes vwf-tools' `lspServers` from `bootstrap lsp --json`, and
  stops using the packs' `lsp_servers` blocks (for example
  `stacks/language/kotlin/pack.yaml`). The server keys stay `kotlin-lsp`,
  `sourcekit-lsp`, `dart-lsp` and `typescript-lsp`; bootstrap adds `gopls`,
  `pyrefly`, `rust-analyzer` and `jdtls`.
- vwf doctor and `/vwf:execute` can run `code:lsp:check` for their parked LSP
  check (claude-plugins
  `docs/memory/gaps/2026-11-13-execute-lsp-check-parked.md`,
  doctor's `checks.mjs`).

**Resolution** (2026-12-22, `docs/plans/2026-12-22-claude-lsp-plugin`, D9 and
D16)

- The first item is reversed: bootstrap writes the Claude LSP entries, in each
  repository, and stackgen writes no LSP entry into `vwf-tools`. The user
  removes the LSP servers from vwf by hand. See
  `docs/memory/decisions/2026-12-22-claude-lsp-plugin-in-repo.md`.
- The second item is done in claude-plugins:
  `skills/doctor/scripts/lib/lsp.mjs` of vwf runs `code:lsp:check`, and its gap
  `2026-11-13-execute-lsp-check` is resolved.
