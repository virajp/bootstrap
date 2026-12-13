# U2 — The values, the schema and the core branches

- **Read first:** every owned file that the edits name, top to bottom.
- **Lazy-load:** `docs/design/cli.md` and `docs/design/bootstrap-config.md`
  (the rules of today); `cli/internal/source/taskkeys.go` (how the top-level
  key `tasks_root` is read and checked once for each side; U2 owns it and
  can put the rule of `core_branch_candidates` there).

The plan `2026-12-13-project-tasks` changed `cli/` before this folder. Find
each function by its name, not by a line number of the facts section.

## Ruling

> D6 (more 4): The user: "refuse duplicates". The source check refuses a
> name that the list core_branch_candidates holds twice.

> D6 (more 3): An empty list core_branch_candidates = [] is refused: the
> list has at least one non-empty string.

> D5: compat goes completely [...] "Yes, move Moved into oldform". The Moved
> map moves into cli/internal/oldform, its one reader that stays.
> CheckToolsShape drops the message 'is a key of repo.toml now'; an old key
> in [tools.git] or [tools.mise] then gets the generic error of an unknown
> tool key. CheckTools no longer skips the moved keys.

> D6: "Yes, add core_branch_candidates to the git tool". The repo git tool
> gets the top-level key core_branch_candidates = ["main", "develop"]. The
> key is repo side only (the Mac side refuses it with 'is for repo tools
> only'), a list of strings, and only one tool of a side can declare it. On
> migrate and init, the engine writes into a new repo.toml each candidate
> that exists (locally or on origin), in the order of the list, else the
> current branch (born or unborn); a detached HEAD stays an error. With no
> tool that declares the key, the engine writes the current branch. The
> default "main" of release.*.*.branch goes (release.py applies its own).
> The two rules of branchRules that name branches [...] move into
> repo/tools/git/scripts/check. The generic rules stay in the engine: each
> [branches.<b>] is a core branch, default_branch is a core branch, a
> release branch is a core branch. The example '["main","develop"]' of the
> usage message in cli/values.go becomes a neutral example.

> D6 (more): With no clone, or with an index that opened with a problem
> (the cases initEnv handles), the list is empty, so the engine writes the
> current branch. The detached-HEAD error names no branch: '<root> has no
> branch of core_branch_candidates, and HEAD is not on a branch' with a key,
> '<root>: HEAD is not on a branch' with no key, and the same fix line as
> today. schema.Landing stays: oldform uses it.

> D5 (more): An old key in [overrides.tools.git] or [overrides.tools.mise]
> gets no error: the overrides keep their own rules and no reader uses the
> key; the b2_test case of that key goes.

> D6 (more 2): The migrate of an old values file goes through oldform,
> which keeps main and develop (out of scope, D9); that path ignores
> core_branch_candidates, and this is accepted.

> D4: The engine accepts a version of [release.<project>.<kind>] that is
> "tag" or a relative path in the project folder with no empty, . or ..
> part.

> D12: The catalog changes that the released engine accepts (the git check
> script, core_branch_candidates, the worktree template) land in this
> folder, before the engine units.

## Edits

1. **`cli/internal/values/values.go`** — delete `compat` and its call in
   `ReadRepo`. `Repo.User` then holds only the tables of `tools.toml`.
   Delete `TestReadRepoCompat` in `values_test.go`.
2. **`cli/internal/schema/schema.go`** —
   - Move the `Moved` map and its helper (`sortedMoved` or what reads it)
     into `cli/internal/oldform/` (a new unexported or exported name there,
     as `oldform/folder.go` needs). Delete `moved()` and its two uses in
     `CheckToolsShape`, and the skip of the moved keys in `CheckTools`.
   - Delete `Default: "main"` of `release.*.*.branch`.
   - In `branchRules`, delete the two rules that name `main` and `develop`.
     Keep each generic rule.
   - `versionFileOK`: accept any relative path with no empty, `.` or `..`
     part. Change the message so it names no file form.
   - Keep `Landing()`: `oldform` uses it.
     Update `schema_test.go` to match.
3. **`cli/internal/oldform/`** — take the `Moved` map; keep its tests green.
   The test exempts `oldform/oldform.go` and `oldform/folder.go`; put the
   map in one of them.
4. **`cli/internal/source/manifest.go`, `cli/internal/source/check.go`** —
   read the top-level key `core_branch_candidates` (a list of strings) of a
   repo tool. Refuse a value that is not a list of non-empty strings, a
   second tool of the side that declares it, an empty list, a name that
   the list holds twice, and the key on the Mac side
   (add it to the `is for repo tools only` case of `macosRules`). Expose the
   list of the side to `core` (for example on the index, as `tasks_root` is).
5. **`cli/internal/core/git.go`, `cli/internal/core/plan.go`** —
   `CoreBranches` takes the candidates as a parameter in place of the
   literal `{"main", "develop"}`; `initFolder` passes the list of the
   catalog, and an empty list with no clone or with an index that opened
   with a problem (the cases of `initEnv`). Keep the order of the list and
   the current-branch fallback. The detached-HEAD error becomes
   `<root> has no branch of core_branch_candidates, and HEAD is not on a
   branch` when the list is not empty, else `<root>: HEAD is not on a
   branch`, with the same fix line as today.
   Update `core_test.go` and `migrate_test.go`.
6. **`cli/internal/cli/values.go`** — the usage example
   `'["main","develop"]'` becomes a neutral example, for example
   `'["trunk","next"]'`. Update `values_test.go` if it compares the text.
7. **`e2e/repo/migrate/migrate_test.go`, `e2e/repo/config/config_test.go`,
   `e2e/repo/sync/sync_test.go`** — update the expected output of the cases
   that the edits change: the old-key message of `Moved` (now the generic
   unknown-key error, also in `TestOldKeys` of `b2_test.go`; delete its case
   of an old key in `[overrides.tools.git]`, which gets no error now), the
   release
   branch default, the version file message, and the detached-HEAD
   message of `migrate_test.go`. Add one migrate case with a values folder
   where only `develop` exists, and expect `core_branches = ["develop"]`.
   In `b2_test.go`, next to `TestBranches`, add a failing and a passing case
   for each of the three new checks of the git check script (U1): the two
   branch rules and the version file form.

## Verification

- In `cli/`: `mise x -- go test ./internal/values/ ./internal/schema/
  ./internal/oldform/ ./internal/source/ ./internal/core/ ./internal/cli/` is
  green, save `TestTOMLMatchesYq` (U8 regenerates the golden) and
  `TestEngineNamesNoTool` (U5).
- `mise x -- go test ./e2e/repo/migrate/ ./e2e/repo/config/
  ./e2e/repo/sync/` is green.
- `grep -n 'main\|develop' cli/internal/core/git.go
  cli/internal/schema/schema.go cli/internal/cli/values.go` shows no string
  literal (a comment is not a hit).

## Guardrails

- Do not touch `repo/` or `macos/`: U1 changed the catalog.
- Do not touch `cli/internal/core/packages.go`, `detect.go` or
  `cli/internal/selection/`: U3 and U4 own them.
- `core/clone.go` keeps `main`: it is the branch of the clone of bootstrap
  itself (D8).
- Delete with `rm`, never `git rm`.

## Commit

`refactor: remove the git tool keys and the branch names from the engine`
