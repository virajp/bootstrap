# U1 — Engine: the [packages] table

- **Read first:** every owned file that you edit, top to bottom, before editing.
  Read `docs/design/cli.md` ("The engine knows features, not tools", and the
  package scan at 980-1035), `docs/design/tools.md:275-311,863-913` and
  `docs/design/mise.md:400-418,510-552` before the first edit. Do not edit
  them.
- **Lazy-load:** `cli/internal/source/notools_test.go` (the no-tool rule),
  `docs/memory/decisions/2026-11-28-engine-names-no-domain-knowledge.md`.

## Ruling

D3: "In a generic top-level [packages] table of tools.toml, Mac side only,
with the keys and values of today's [mise.bootstrap.packages]. Detect,
KindOf, .packages, the override lift and the error text read [packages]. An
override is [overrides.packages."<key>"] (a leaf below a string lifts it to a
table, as today). Own packages go in the [packages] table of macos.toml.
Templates get the new value .all_packages: the merged [packages] of each
selected tool, after overrides, plus the own [packages] of macos.toml, each
key rendered. The mise render writes no package. The repo side refuses
[packages] with 'is for Mac tools only'."

D17: "An own key of macos.toml wins over a tool key. Between two selected
tools, the later tool in name order wins, as the other merges of the engine
do. The value is the value after [overrides.packages]."

D1: "mise installs no brew:, brew-cask: or mas: package after this change."

D11: "The engine and the catalog cannot land apart." The catalog changes in
U3 and U4. This unit changes no file of `macos/tools/`, so the tests of
`e2e/macostools` fail after this unit until wave 3. That is expected.

## Edits

1. **`cli/internal/source/**` and `cli/internal/schema/**`** — Accept a
   top-level `[packages]` table in a Mac `tools.toml`: a table of string keys,
   each value a string or a table (the shapes that
   `[mise.bootstrap.packages]` accepts today, template keys included). A repo
   `tools.toml` with `[packages]` stops with `[packages] is for Mac tools
   only`, in the form of the other side refusals. Accept `[packages]` as a
   top-level key of `macos.toml`, and `[overrides.packages]` as a key of
   `[overrides]` of the Mac values (with `[overrides.mise.*]`). Keep
   `MiseToolsKind` (`manifest.go:776-777`), and change its comment to name
   `[packages]`.
2. **`cli/internal/core/packages.go`** — `packageKeys` reads `packages` (and
   `mise.tools`, unchanged) in place of `mise.bootstrap.packages`.
   `Package.Table()` returns `[packages]`, and `expr()` writes
   `.packages[<key>] = "latest"`. `toolKeys`, `scanMac`, `installedPackages`
   (the `packages` input of the inventory scripts) and `KindOf` work on these
   keys. Update the comments at 6 and 24.
3. **`cli/internal/core/plan.go`** — `AddPackage` (1302-1306) writes the own
   key into `[packages]` of `macos.toml`.
4. **`cli/internal/values/**`** — `Packages` and `liftMerge`
   (`contrib.go:204-270`) read the tool's `[packages]` and the overrides at
   `[overrides.packages.<key>]`, with the same lift rule (a leaf below a string
   value turns `"latest"` into `{ version = "latest" }`, then merges; a
   non-table override replaces). The message at `contrib.go:111` names
   `[packages]`. `merge.go:35`: the same. Add one function that gives the
   merged packages of a whole selection: for each selected tool, its
   `Packages` result; then the own `[packages]` of `macos.toml` (an own key
   wins over a tool key with the same name). Two selected tools with the same
   key: the later tool in name order wins (D17); write a test for it. The
   tools are the tools of the current render. D23: "in the init render of the
   first setup, the init-stage tools and their depends, plus the own
   [packages] of macos.toml; in a mac sync, each selected tool plus the own
   [packages]."
5. **`cli/internal/misegen/**`** — The `.packages` of `toolContext` and of a
   contribution template comes from item 4. Add `.all_packages` (the merged map
   of item 4, key → value, the value a string or a table) to the context of
   each tool template and file template of the Mac side; it is absent on the
   repo side. The mise render writes no `[packages]`: `[packages]` is not below
   `[mise]`, so `miseTemplate` never sees it. D22: "[mise.bootstrap.*] stays
   plain mise config that the engine passes through" on both sides, unchanged.
   `packageShape` (615-640) and the render error
   (376-393) apply to `[packages]` and name it. The override check of
   `overridesTemplate` (`templates.go:27`) refuses an
   `[overrides.packages.<key>]` whose key no selected tool has, with the
   message form of today. D27: "The override check refuses a key that no
   selected tool has, as today", also a key of the own `[packages]` only. A tool
   that still has `[mise.bootstrap.packages]`
   gets no error: it is plain mise config, and `mise bootstrap` reads it.
6. **`cli/internal/cli/**`, `cli/internal/tui/**`** — The messages at
   `select.go:214,265`, `tui/detected.go:373-377` and `tui/review.go:435` name
   `[packages]`.
7. **`cli/internal/tmpl/**`** — Only when `.all_packages` needs a function
   that the template library does not have (for example to sort the keys of a
   map). Add no function that names a prefix.
8. **Unit tests and goldens** — Change each test of the facts list ("Unit
   tests") to the `[packages]` path, and add: a repo `tools.toml` with
   `[packages]` (refused), `.all_packages` with two tools, an own key and an
   override, and `[overrides.packages]` with a key of no tool (refused).
   Regenerate each `macos-package-key-*` golden (`-default`, `-channel`,
   `-collapses`) and `macos-all-sections.golden` of `misegen` with the update
   flag of their test.
9. **`macos/fixtures/**`** — Move the package keys of `pkgtool`, `chantool`,
   `appcmd` and each other fixture tool below `macos/fixtures/repo/tools` that
   has them from `[mise.bootstrap.packages]` to `[packages]` (`fmlaback` has
   only `[kinds]`). The tools `crapp` and `crowner` are inline in
   `e2e/mac/contribrender_test.go`: change them there (item 10). Add one fixture
   tool that
   renders a file from `.all_packages` (for example one line for each key), so
   `e2e/mac` can assert on it.
10. **`e2e/mac/**`** — Change the cases of the facts list to `[packages]`:
    `caseMacDetect` expects the lines in `[packages]` of `macos.toml` and no
    package in `conf.d/chantool/mise.toml`; the override table and contribution
    render cases use `[overrides.packages]`. Add a case for the
    `.all_packages` fixture file: the keys of two selected tools and one own
    key, with one override applied.

11. **`cli/internal/macos/file.go`, `cli/internal/macos/macos.go`,
    `cli/internal/repo/context.go`** — The input of `.packages` and
    `.all_packages` (audit, 2026-12-18). In `file.go:199-224`,
    `func (s *state) context(tool string)` builds the context of each Mac file
    template: add `.all_packages` there, so the Brewfile template of U4 gets
    it. At `macos.go:566-571`, `MiseOverrides:
    values.MiseOverridesFile(s.valFile)` gives `[overrides.mise]` for
    `.packages`: give the `[overrides.packages]` and the own `[packages]` of
    `macos.toml` in its place. `repo/context.go:28-30` calls
    `values.MiseOverridesOf(s.vals.Raw)` for `.packages` on the repo side: keep
    it compiling and keep the repo output unchanged (the repo side has no
    `[packages]`). In `cli/internal/macos`, change only these two places.
12. **`cli/internal/selection/**`, `e2e/mac/mac_test.go:53`** — The error texts
    that U1 changes: the `macosKeys` text of `values/values.go:273` ("backup,
    bootstrap_commit, format, [tools.<name>], [overrides.mise.<path>] and
    [mise.*]") gets `[packages]` and `[overrides.packages]`; the key list of
    `source/check.go:542` ("... [hints] and [kinds]") gets `[packages]`.
    Change the tests that compare them: `selection/form_test.go:150`, the
    goldens `selection/testdata/macos-values-unknown-key.golden`,
    `macos-values-many.golden`, `macos-values-overrides-str.golden` and
    `macos-values-packs-list.golden` (regenerate with the update flag of their
    test), and the assertion at `e2e/mac/mac_test.go:53`.

## Verification

- `mise x -- mise run code:format --all` exits 0 (the unit gate).
- `cd cli && mise x -- go test ./...` exits 0.
- `mise x -- go test ./e2e/mac/` exits 0. Do not run `./e2e/macostools/`: it
  fails until U3 and U4.
- `mise x -- go vet ./...` in `cli/` exits 0.
- `rg -n 'mise\.bootstrap\.packages' cli/internal/core cli/internal/values
  cli/internal/cli cli/internal/tui --glob '!*_test.go'`
  finds nothing: detect, `KindOf`, `.packages` and `.all_packages` read
  `[packages]`. The pass-through of `[mise.bootstrap.*]` in `misegen`
  (`se_lift`, `packageShape`) stays (D22).
- `cd cli && mise x -- go test ./internal/source/ -run
  'TestEngineNamesNoTool|TestEngineNamesNoGitValue|TestKindPrefixes'`
  exits 0.

## Guardrails

- Do not touch `cli/internal/oldform/**` or `cli/internal/scripts/**`, and in
  `cli/internal/macos/**` touch only the two places of item 11: U2 owns the
  format, the migrate and the script kinds.
- Do not touch `macos/tools/**`, `macos/examples/**` or `e2e/macostools/**`.
- No Go string literal names `brew`, `brew-cask`, `mas`, `homebrew` or a
  Brewfile. The engine knows `[packages]` as a generic table.
- Do not change `cli/VERSION`.
- Delete with `rm`, never `git rm`.

## Commit

`feat: read the Mac packages from a generic [packages] table`
