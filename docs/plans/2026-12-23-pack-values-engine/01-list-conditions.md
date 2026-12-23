# U1 — List conditions and list choices

- **Read first:** `cli/internal/source/{when,each,inventory,manifest,check}.go`,
  `cli/internal/values/merge.go`, `cli/internal/schema/schema.go`,
  `cli/internal/repo/{repo,scripts}.go`, `cli/internal/macos/plan.go`.
- **Lazy-load:** the entry `release/{project}/{kind}.py` of
  `repo/tools/git/tools.toml`; `docs/design/tools.md` ("The `[files]` table",
  "The `[tasks]` table", "The `[defaults]`, `[questions]` and `[contributes]`
  tables").

## Ruling

> D1: The key when also accepts a non-empty list of conditions, and the entry
> applies only when each condition is true. A condition of the list is a value
> path as today (true, or not true with !), or <path>:<item>, which is true when
> the value at <path> is a list that holds the string <item>. With ! it is true
> when the list does not hold it. A value that is missing or is not a list holds
> no item. The engine cuts the condition at its first colon, before it splits
> the path on dots. <item> matches [a-z0-9][a-z0-9-]*, or it is one {name} of
> the each path of the same entry; the engine then tests the condition for each
> expanded table, with the name of that table. The string form of when stays as
> it is, and a colon in the string form stops the sync with code 2: <entry>: a
> test of a list item needs the list form of when. Both sides get the list form;
> {name} is repo-only, as each is.

> D2: [choices] also limits a list: when the merged value of a value key with a
> literal choice list is a list, each item must be one of the choices, else the
> sync stops with code 2 and names each wrong item and the choices. The
> [defaults] value of such a key follows the same rule. For a key with a literal
> choice list, a value of another shape than the [defaults] value (a string for
> a list, or a list for a string) also stops the sync with code 2, because a
> string at a list key ships nothing. A { from } choice stays for a string only.
> The package scan of mac detect does not change: no Mac tool has a list with
> choices, and a templated [install] key cannot use one. The TUI has no editor
> for a list today and gets none in this plan: a user changes a list with add
> pack, with bootstrap config set or in the file.

> D3: Yes. A task entry can use each = "projects.{project}", so the schema keys
> projects, `projects.*` and projects.*.folder get Sync: true, and bootstrap
> config tells the user to run a sync after a change of them.

> D8: No file of repo/ or macos/ uses the new forms in this plan, save the
> header comments of the two packs files. The user approved: the engine lands
> first, then the release of bootstrap by hand, then
> docs/plans/2026-12-23-skill-tools-samples. An engine of today stops each sync
> with code 2 on a member value.

## Edits

1. **`cli/internal/source/`** — read `when` as a string or as a list, keep the
   conditions in the manifest type, and validate each condition. Refuse an empty
   list, a double condition, a bad item, a colon in the string form, and a
   `{name}` that the `each` path of the entry does not have. `When` takes the
   conditions and the names of the expanded table.
2. **`cli/internal/repo/`** — test the conditions with no `{name}` where `when`
   is
   tested today, and the conditions with a `{name}` after `Expand`, for each
   table. A table that fails gives no file, so the stale rule removes an old
   one.
3. **`cli/internal/macos/`** — the same list form, without `{name}`.
4. **`cli/internal/values/merge.go`**, and the check of `[choices]` and
   `[defaults]` in `cli/internal/source/` — the list rule of D2.
5. **`cli/internal/schema/schema.go`** — D3.
6. **Tests.** Unit cases for each accepted and refused form of D1 and D2. In
   `e2e/repo/files/`, a case with a scratch tool: a skill file with
   `when = ["<a>.on", "<a>.items:one"]`, and a task `p/{project}/x.py` with
   `each = "projects.{project}"` and `when = ["<a>.run:{project}"]`, with two
   projects of which one is in the list; then the item leaves the list and the
   sync removes the file. In `e2e/repo/config/`, `config set` of a project
   folder
   says that a sync is necessary.

## Verification

- `mise x -- go test ./...` in `cli/` is green.
- `mise x -- go test ./e2e/repo/files/ ./e2e/repo/config/ ./e2e/mac/` is green.
- `mise x -- mise run test:10-go` is green.
- `mise x -- mise run code:format --all` is green.

## Guardrails

- Change no file of `repo/`, and no TOML file of `macos/fixtures/`: a case
  writes
  its own files, so the golden of U6 stays green. Each string `when` of the
  catalog gives the same
  result as before.
- No engine string names a tool.

## Commit

`feat: a condition of an entry can test an item of a list`
