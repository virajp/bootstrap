# U7 — Docs

- **Read first:** `index.md` of this folder (Facts, Out of scope, Parked),
  and the `DOCS FALSIFIED:` lines of U1 to U5.
- **Lazy-load:** `${CLAUDE_PLUGIN_ROOT}/skills/docs-sync/SKILL.md`,
  `${CLAUDE_PLUGIN_ROOT}/assets/memory.md`.

## Ruling

> The fixed docs unit: it runs `/vwf:docs-sync` over the branch delta and
> applies its findings, every `DOCS FALSIFIED:` line of the earlier units,
> and the list of the docs below.

> D7: [...] a reversal of the 2026-11-28 decision and of CLAUDE.md, which
> list pack names as domain knowledge. [...] U7 writes
> docs/memory/decisions/2026-12-13-base-pack-frame-name.md and changes the
> passages of CLAUDE.md and of the 2026-11-28 decision.

## Edits

1. Run `/vwf:docs-sync` over the branch delta and apply its findings inside
   the owned paths.
2. **`docs/design/cli.md`** — "The package scan of `mac detect`" (the
   inventory scripts, their input and output, the auto-add of the backend
   tool); "The scripts of a tool" (the name `inventory`, Mac side only);
   the commands that the Mac side runs (only `mise ls` stays); the kinds of
   the TUI and the uninstall lines; `core_branch_candidates` in `migrate` and
   `init`; "The engine knows features, not tools" (the frame names `base`,
   the Mac stages `init` and `main`, and the branch of the bootstrap clone);
   the stale line about "the old Mac header in `internal/header`" of the
   allow list.
3. **`docs/design/tools.md`** — the top-level keys `core_branch_candidates`
   (repo only) and `[kinds."<prefix>"]` (Mac only), and the script name
   `inventory`.
4. **`docs/design/bootstrap-config.md`** — the `version` rule of
   `[release.*.*]` (the engine checks the path; the git check script checks
   the form); no default of `branch`; the branch rules that moved to the git
   check script; the old keys of `Moved` now give the generic error.
5. **`docs/design/mac.md`, `docs/design/packs.md`, `docs/design/repo.md`** —
   the scan, if mac.md names it; a side with no pack `base`; in repo.md
   (near `:249` "The engine has no branch rule" and `:262-267`) the check
   script of git now holds the two branch rules and the version file form.
6. **`docs/sync/tools/git.md`** — the new key, the three new checks of the
   check script. **`docs/sync/tools/mise.md`** — `setup:worktree` reads
   `[worktree].files` of `repo.toml`. **`docs/sync/index.md`** — only if
   docs-sync finds a passage there.
7. **`docs/setup/tools.md`** — only the passages the engine change falsifies
   now (for example that detect runs `brew` itself); the sections of
   `homebrew` and `mas` change in the catalog folder.
8. **`docs/memory/decisions/2026-12-13-base-pack-frame-name.md`** — new, per
   `memory.md`: the reversal of D7, with the words of the user and the
   rejected alternatives.
9. **`docs/memory/decisions/2026-11-28-engine-names-no-domain-knowledge.md`**
   — a note under "The chain" that plans 4, 5 (as the reversal), 6 (B21)
   and 7 (in part) are done or decided by this chain, with a link to the new
   record.
10. **`docs/memory/gaps/2026-12-13-notools-b21-allow-entries-parked.md`** —
    if the file still exists after the B21 plan: it says this chain adds
    temporary `pnpm` and `aube` entries; D1 changed that (the chain adds
    none, and U5 deletes the `uv`, `pnpm` and `aube` entries if they are
    still there). Delete the record with `rm` when U5 deleted the entries or
    they were gone; else correct its text.
11. **`CLAUDE.md`** — "The engine is a platform" and the `cli/` item of the
    layout rule: pack names are domain knowledge, save the frame pack name
    `base`; the test also examines the values of the git tool.
    **`README.md`** — only if docs-sync finds a passage.

## Verification

- `mise x -- mise run code:format --all` and `mise x -- mise run code:lint
  --all` are green.
- `grep -rn 'upgrade:brew\|brew leaves\|mas list' docs/design/cli.md`
  shows only the passages that describe the catalog scripts.

## Guardrails

- Edit only docs. Do not touch `docs/sync/migrate.md`: no consumer step
  changes.
- Do not write a new `docs/memory/gaps/` record: the gaps of a run go to
  `index.json`. Item 10 only corrects or removes an existing record.

## Commit

`docs: the engine names no catalog tool, package backend or branch`
