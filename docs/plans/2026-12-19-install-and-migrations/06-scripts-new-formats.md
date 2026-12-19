# U6 — Scripts: the format steps repo 4 and Mac 3

- **Read first:** `repo/migrations/_migrate.py` and the harness of
  `e2e/migrations/` as U4 left them; the `[install]` model of U2
  (`cli/internal/source/`, `cli/internal/values/`) and the converted catalog
  of U3 (two or three `repo/tools/*/tools.toml` and `macos/tools/*/tools.toml`
  files) for the exact form; the table "The old M items" in `index.md`; the
  text of each item whose home is `repo-4` or `mac-3` in
  `docs/sync/migrate.md` (still there: U10 deletes it).
- **Lazy-load:** `cli/internal/oldform/{tasks,rename,copies}.go` and their
  tests (D42), `repo/tools/mise/scripts/check` (the zz-repo rules),
  `docs/design/mise.md` ("The rule of zz-repo").

## Ruling

D1, D3, D4, D5 as `index.json` records them. D3: "the repo format step 4
moves the own [tools] entries there."

D11: "Each deterministic part of an item moves to a script; only the
non-deterministic parts stay with AI, as items that the scripts print."

D22: "[mise.bootstrap.brew.taps] goes away."

D27: "The Mac format step 3 moves [mise.bootstrap.packages] and [mise.tools]
of macos.toml to the own [install], [overrides.mise.bootstrap.packages] and
[overrides.mise.tools] to [overrides.install], and the own taps to tap_url
properties." (The package scan after the steps is U8.)

D32 (S1 to S6) and D34 as `index.json` records them.

D37: "An item whose files and keys all belong to one tool becomes part of the
catch-up step of that tool (D15). Each other item becomes part of the new
format step of its side (repo 4, Mac 3). [...] a deterministic part is code, a
decision part is an item with a question, and an A item is an item with an
instruction for the AI."

D42: "taskMoves, renameWorktree and dropCopies of oldform (tasks.go, rename.go,
copies.go) also move to the repo format step 4, with parity (S7) in
cli/internal/core/parity_tasks_test.go (package core, because the functions are
methods of core.PlanResult). U8 deletes oldform and the two parity tests of
cli/internal/core/ with it."

S1: "a delete needs the Synced from bootstrap header or a manifest row, else
the script prints an item for the AI."

D45: "On the repo side, an own [install] or [install_env.<env>] key that a
selected tool also ships stops the sync and bootstrap check with code 2, with
the fix \"use [overrides.install.\"<key>\"]\" (or
[overrides.install_env.<env>.\"<key>\"]). An own key that no selected tool ships
stays in the own table (D3). The Mac side keeps its rule: an own entry of
macos.toml wins (D4)."

D47: "An entry is identified by its key and its via together: node with via
formula and node with via mise are two entries, and both stay. D33 counts a
collision only for the same key with the same via, on one side. D4: an own Mac
entry wins only over a tool entry with the same key and the same via. D45: an
own repo entry is refused only when a selected tool ships the same key with the
same via. An override names a key and changes only the entry of a selected tool
with that key; it never changes an own entry. The package scan of D27 matches by
key and via (D43)."

## Edits

1. **`repo/migrations/4.py`** — the repo step 3 to 4, on
   `.config/bootstrap/tools.toml` and the files of the repository:
   - `[overrides.mise.tools."<key>"]` → `[overrides.install."<key>"]`;
     `[overrides.mise_env.<env>.tools."<key>"]` →
     `[overrides.install_env.<env>."<key>"]`. Comments move with them.
   - The `[tools]` entries of `.config/mise/conf.d/zz-repo/`: an entry of
     `mise.toml` moves to the own `[install."<key>"]` of `tools.toml`, and
     an entry of `mise.<env>.toml` moves to the own
     `[install_env.<env>."<key>"]`, each with `via = "mise"` first and its
     options. This is the same scope that mise gives each file. The selected
     tools and their keys come from `_migrate.selection()`. A key that a
     selected tool ships is not moved: it becomes an `[overrides.install]`
     (or `[overrides.install_env.<env>]`) of the changed properties, as the
     check script of today says (M76). Then the `[tools]` table is deleted
     from the zz-repo file (the file stays; an empty file keeps its
     header). The local files (`mise.local.toml`, `mise.<env>.local.toml`)
     are user files that git ignores and the check skips: the step does not
     read or change them.
   - An `[overrides.mise.tools]` or `[overrides.mise_env.<env>.tools]` entry
     whose key no selected tool ships does not move to `[overrides.install]`
     (D4 refuses it): it becomes an item, with the choice to drop it or to
     make it an own entry.
   - The port of `taskMoves`, `renameWorktree`, `dropCopies` and
     `knownCopies` (D42), with the decision points as items (a move target
     that exists).
   - Each item of the `repo-4` rows of the table in `index.md`: the
     deterministic part as code through `_migrate`, the decision part as an
     item with a question, an A row as an item with an instruction that
     holds the condensed text of the M item (what to change and the rule
     that decides it). Each item id is `M<nn>-<short>` (for example
     `M17-ci-only-env`), so the source of each item stays traceable after
     `migrate.md` is deleted. A delete of a file with no header and no
     manifest row is an item (S1), never a delete.
   - `set_format` to 4, last, on each TOML file of `.config/bootstrap/`
     that has a `format` key (`repo.toml`, `tools.toml`, `releases.toml`
     and each other one): the schema of each file refuses a format that is
     not the newest.
2. **`macos/migrations/3.py`** — the Mac step 2 to 3, on `macos.toml`: the
   moves of D27; `[overrides.mise.bootstrap.packages."<prefix:name>"]` →
   `[overrides.install."<name>"]` (the via from the prefix: `brew:` formula,
   `brew-cask:` cask, `mas:` mas), or an item when no selected tool
   ships the key (as in step 4); `[mise.bootstrap.brew.taps]` of the own
   config → `tap_url` on the own entries of that tap, or an item when no
   entry names the tap; the `mac-3` rows of the table (M32, M35, M36, M56,
   M72). Each home path that a part changes is in the `# PATHS` header
   (for example `.cache/sync-engine`, `.cache/bootstrap.lock`,
   `.config/mise/conf.d/mise/mise.toml`). `/etc/shells` (M72) is an item with
   the `sudo` command for the owner, never a write. `set_format` to 3, last.
3. **Fixtures** (`e2e/migrations/testdata/repo-4/`, `mac-3/`) — for each
   script: an `old-*` case for each transformation and each item home row
   with a deterministic part, a `new-*` case, one case for each item id. One
   case of each script starts from a values file that the U5 step before it
   wrote (format 3, or Mac format 2), so the chain is tested.
4. **`cli/internal/core/parity_tasks_test.go`** (new; package `core`,
   because the three are methods of `core.PlanResult`) — S7 for the task
   moves of D42: run `taskMoves`, `renameWorktree` and `dropCopies` of today
   and `4.py` on copies of the inputs of `tasks_test.go`, `rename_test.go`,
   `copies_test.go` and `taskmoves_test.go`, and assert that the task files,
   `.config/wt.toml` and the member values agree (D34). Skip with one line
   when `uv` is not on PATH.

## Verification

- `mise x -- mise run code:format --all` exits 0 (the unit gate).
- `mise x -- go test ./e2e/migrations/` exits 0 (S1 to S6 for the two
  scripts).
- `cd cli && mise x -- go test ./internal/core/ -run Parity` exits 0.
- `rg -c 'item\("M[0-9]+' repo/migrations/4.py macos/migrations/3.py` names
  each `repo-4` and `mac-3` row of the table that has a decision part.
- `test -x repo/migrations/4.py && test -x macos/migrations/3.py`.

## Guardrails

- Do not touch the tool steps (U7) or the format steps 2 and 3 of the repo
  and 2 of the Mac (U5). Do not edit `_migrate.py` or the harness: when the
  library lacks an operation, return a QUESTION.
- A script never changes git state (no commit, no merge, no push, no branch
  change): M49 and M58 are items.
- A script never uses the network: M67 is an item.
- Delete with `rm`, never `git rm`.

## Commit

`feat: add the format steps repo 4 and Mac 3 for the [install] table`
