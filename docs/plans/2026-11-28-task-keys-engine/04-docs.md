# U4 — Docs

- **Read first:** `docs/design/tools.md` and `docs/design/cli.md`, the
  sections the edits name.
- **Lazy-load:** the vwf `docs-sync` skill
  (`/Users/virajpatel/Projects/github.com/virajp/claude-plugins/.dev-marketplace/plugins/vwf/skills/docs-sync/SKILL.md`).

## Ruling

> D1: All 12 themes of docs/scratchpad/engine-hardcoding/report.md leave the
> engine before B31, as a chain of plan folders. User, 2026-11-28: 'Option B'.
> This folder is plan 1 (T1: task groups, task paths and ports), engine half.

> D2, D3, D5, D6, D7, D9, D15 of `index.json`: the five keys, their sides and
> their syntax.

> D4: contract opens the clone, as describe does, with the clone settings that
> describe takes: the flags --config, --cache-dir, --url and --clone, and the
> config file (applySettings); cli/internal/cli/cli.go:395 and :445 skip them
> for contract today. The ports field and contract version 1 stay. A first
> contract with no cached clone fetches it. contract never fails because of
> the clone: when the clone is missing, cannot be fetched, does not open, or
> needs a newer engine (core.OpenClone runs CheckVersion, clone.go:138),
> contract still exits 0, prints versions and cli_version, gives the fallback
> list contract.Ports in this folder (an empty list in the catalog folder),
> and adds one warning that says why: in the envelope with --json, else one
> line on stderr. contract uses its own open path that returns the error and
> records nothing; catalogIndex (cli/internal/cli/values.go:473-494), which
> describe, lsp and config call, does not change. A config file that does not
> parse is not a clone failure: contract stops with code 2 on it, as each
> other command does. User, 2026-11-28: 'Option A', then 'A'; the open path,
> stderr and the config file: planner, rulings review round 2. When the fetch
> fails but the cached clone opens (the c.Warning path of catalogIndex),
> contract gives the declared ports of the cached clone and adds the fetch
> warning (envelope or stderr). The help text of the clone flags
> (cli/internal/cli/cli.go:123-128, 'each command except version and
> contract') changes to 'each command except version'. (Round 3.) contract
> shows no spinner and no Note line, with or without --json: its only output
> besides the result is the one warning. (Round 4; user, 2026-11-29: 'agree'.)

> D8: Two folders for each plan, with a release by hand between them. This
> engine folder accepts and reads each new key, and keeps the old fixed list
> or text when no tool declares the key, so nothing changes for a consumer.
> The user cuts a release. The catalog folder 2026-11-28-task-keys-catalog
> declares the keys and drops the fixed lists. User, 2026-11-28: 'Option A'.

> D10: check opens the catalog index before its old-forms stage when
> BOOTSTRAP_CLONE is set. UnnamedParts takes the groups of dispatches of all
> tools of the catalog (a file in a group folder with no NN- name is wrong
> whatever the selection), and the pattern from part_pattern. HeaderCopies
> (migrate) takes the groups of dispatches of the selected tools only, as
> today. Each group joins the declared tasks_root, else oldform.TasksDir. When
> the index cannot open (a bad catalog, a BOOTSTRAP_CLONE with no repo/tools),
> old-forms reports no catalog error (the scripts stage reports it once, as
> today) and treats it as no catalog. In this folder, no catalog or no
> declared key means the fixed list DispatcherDirs and the fixed pattern: the
> NN- warnings still run on them. HeaderCopies removes the old copy <tasks
> root>/<group>/_default of each group, as today; for a group with no_default
> (setup/deps, setup/secrets) it removes nothing, and it never looks at the
> target of the declaring entry. migrate removes only what bootstrap wrote: a
> file with the bootstrap header, or a file that the manifest lists; a file of
> the user stays. (Round 4; user, 2026-11-29: 'migrate only removes the
> files/content bootstrap created'.)

## Edits

1. Run `/vwf:docs-sync` over the branch delta and apply its findings, plus
   each `DOCS FALSIFIED:` line of U1 and U2.
2. **`docs/design/tools.md`** — the top-level key table (:46-68): rows for
   `ports`, `tasks_root`, `part_pattern` and `[hints]`, with the side of each
   (D9). The `[tasks]` key table (:284-293): a row for `dispatches`. The task
   rules (:297-306): the groups and the `NN-` warning come from `dispatches`
   and `part_pattern`, with the fixed list as the fallback while no tool
   declares them. The `_scripts/` rule is gone: `library = true` is the one
   marker.
3. **`docs/design/cli.md`** — `contract` opens the clone (:119, :998); the
   ports come from the declared `ports` of the catalog, sorted, else the
   fixed list (:1054-1066); the dispatcher folders of `migrate` step 4
   (:330-366) and of `old-forms` (:1022-1033) come from `dispatches`, else
   the fixed list; `check` opens the catalog before `old-forms`.
4. **`docs/design/repo.md`** (:499-504) — the `NN-` warning of the local
   rules reads the groups and the pattern from the catalog when a clone is
   set, else the fixed list.
5. **`CLAUDE.md`** and **`README.md`** — only a passage that the change
   falsifies, if docs-sync finds one.

## Verification

- `mise x -- mise run code:format --all` and `mise x -- mise run code:lint
  --all` are green.
- `grep -n "ports\|dispatches\|tasks_root\|part_pattern\|hints"
  docs/design/tools.md`
  finds each new key.

## Guardrails

- Edit only the owned docs. Describe the fallback as temporary: the catalog
  folder `2026-11-28-task-keys-catalog` removes it.
- Write in the style of the docs (ASD-STE100).

## Commit

`docs: the task keys of tools.toml`
