# U4 — The pack base is optional

- **Read first:** `cli/internal/selection/repo.go`, `selection/macos.go`,
  `selection/selection.go` (`Select`, `Required`, `MissingTables`), the uses of
  `BasePack` in `cli/internal/core/plan.go`, `core/state.go` (`PackOf`),
  `cli/internal/tui/packs.go`, `cli/internal/macos/macos.go` and
  `cli/internal/repo/rules.go` (`requiredTables`).
- **Lazy-load:** `cli/internal/selection/cases_test.go`, `form_test.go`;
  `docs/design/packs.md`.

## Ruling

> D7: "Keep `base` as a frame name of the engine" and "Yes, confirm the
> reversal for base" [...] The amendment of the user: "ensure that if there
> is no pack with `base` as name, it must be allowed and engine must not
> raise an error". selection.BasePack stays. If a side has no pack base, the
> engine raises no error and selects no pack automatically, and the TUI
> shows no locked row. A new values file gets add pack base only when that
> pack exists. A required = true member outside the pack base stays an
> error; with no pack base no member can be required.

## Edits

1. **`cli/internal/selection/`** — `ResolveRepo` and the Mac resolve select
   the pack `base` only when the packs file has it (`Packs.HasPack`); with
   no pack `base`, select nothing automatically and raise no error. The
   rule of `required` stays.
2. **`cli/internal/core/plan.go`** — a new values file gets `add pack base`
   only when the pack exists; `requiredTables` and the remove error handle
   a side with no pack `base` (no required table, no message).
3. **`cli/internal/core/state.go`** — `PackOf` maps the source `default` to
   `base` only when the pack exists.
4. **`cli/internal/tui/packs.go`** — no locked row when the pack does not
   exist.
5. **`cli/internal/macos/macos.go`, `cli/internal/repo/rules.go`** —
   `requiredTables` handles a side with no pack `base`.
6. **Tests** — add a selection case with a packs file without `[pack.base]`
   (no error, no automatic pack), a case of a required member in another
   pack with no pack `base` (error), and a case of a new values file with
   no pack `base` (no `add pack base`). Put the unit cases in
   `cli/internal/selection/` and `cli/internal/core/core_test.go`, and an
   e2e case in `e2e/repo/selection/selection_test.go`.

## Verification

- In `cli/`: `mise x -- go test ./internal/selection/ ./internal/core/
  ./internal/tui/ ./internal/macos/ ./internal/repo/` is green, save
  `TestTOMLMatchesYq` (U8).
- `mise x -- go test ./e2e/repo/selection/ ./e2e/mac/` is green.

## Guardrails

- Do not rename `BasePack`, and do not change `repo/packs.toml` or
  `macos/packs.toml`.
- Do not touch `cli/internal/source/notools_test.go`: U5 owns it.
- Delete with `rm`, never `git rm`.

## Commit

`feat: a side with no pack base selects no pack automatically`
