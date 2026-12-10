# U2 — An override changes a string package or tool to a table

- **Read first:** `cli/internal/misegen/templates.go` (`defines`, `se_has`,
  `overridesTemplate`, and the apply of the overrides in `miseTemplate`,
  about :90-110) and `cli/internal/misegen/generate.go` (`Overrides`, about
  :153-238), top to bottom, before editing.
- **Lazy-load:** `cli/internal/misegen/extend.go`, the tests of
  `cli/internal/misegen/`, `e2e/mac/mac_test.go` (the case "config: an
  [overrides.mise.<path>] that no selected tool has"),
  `e2e/mac/helpers_test.go`, `docs/design/mise.md` (the overrides).

## Ruling

> D5: An [overrides.mise.<path>] can change a string to a table at the two
> mise paths whose value is a string or a table with version:
> bootstrap.packages.<key> and tools.<name>. For example
> [overrides.mise.bootstrap.packages."brew-cask:slack"] appdir =
> "/Applications" on "brew-cask:slack" = "latest" gives { version = "latest",
> appdir = "/Applications" }. The check of the override accepts the new leaf;
> the apply turns the string into { version = <string> } and merges the leaf.
> User, 2026-12-09: '1'.

> D11: No Go file of cli/ names a tool or a folder such as /Applications.
> The mise paths bootstrap.packages and tools are the mise format, which
> misegen already knows.

> D15 (j): The string-to-table override applies only below [mise]; a string
> only in [mise_env.<env>] keeps the none message.

> D16 (d): The override check of D5 runs against the rendered tools.toml (the
> copy of Generator.read), so an override at a rendered template key such as
> brew-cask:google-chrome@beta is found.

> D18 (e): The override check of D16 (d) reads the rendered tools.toml only
> when the generator has the values (g.All is set: the Mac side, macos.go:332
> after toolValues); the repo side (rules.go:318, before the values) keeps the
> check of today against the raw file.

## Edits

1. **`cli/internal/misegen/templates.go`** — the check of `overridesTemplate`:
   an override leaf at `bootstrap.packages.<key>.<leaf>` or
   `tools.<name>.<leaf>` is found (no `none` problem) when the tool has a
   string at `bootstrap.packages.<key>` or `tools.<name>` of `[mise]`. Each
   other path keeps the rule of today: the tool must have a value that is not
   a table at the same path. The apply (the `se_has` and `coll.Merge` lines,
   about :98-102): for such a leaf, the string becomes `{ version =
   <string> }` before the merge, so the generated TOML has a table with
   `version` and the leaf. A leaf `version` replaces the version. The
   `#@override` mark names the leaf, as for each other override. The rule is
   only for `[mise]`: a string only in `[mise_env.<env>]` keeps the `none`
   message (D15 j).
2. **`cli/internal/misegen/generate.go`** — `Overrides` reads the
   `tools.toml` of each tool through `Generator.read` (the rendered copy)
   when `g.All` is set, else the raw file as today (D18 e), so an override at a
   rendered template key (for example
   `bootstrap.packages."brew-cask:google-chrome@beta"`) is found (D16 d).
   Keep each message of today.
3. **Tests.** `cli/internal/misegen/overridetable_test.go` (new): a string
   package with an `appdir` override gives the table; a string tool with an
   override gives the table; a `version` leaf; a leaf below a path that the
   tool does not have still gives the `none` message; an override at the
   rendered key of a template package key is found (D16 d); a leaf below a
   string at another path (for example `settings.<key>.<leaf>`) still gives the
   `none` message. `e2e/mac/overridetable_test.go` (new, a new `Test`
   function): a fixture tool with `"brew-cask:x" = "latest"` and
   `[overrides.mise.bootstrap.packages."brew-cask:x"] appdir =
   "/Applications"` in `macos.toml`; `bootstrap mac sync` writes
   `conf.d/<tool>/mise.toml` with `{ appdir = "/Applications", version =
   "latest" }` (in the key order that the generator writes) and the override
   note.

## Verification

- In `cli/`: `mise x -- go test ./internal/misegen/` is green, and
  `TestEngineNamesNoTool` stays green.
- `mise x -- go test ./e2e/mac/ -run 'TestOverrideTable|TestMac'` is green.

## Guardrails

- Do not touch `cli/internal/values/`, `cli/internal/source/`,
  `cli/internal/macos/` or `cli/internal/cli/`: other units own them.
- Do not edit `e2e/mac/mac_test.go`, `e2e/mac/helpers_test.go` or
  `macos/fixtures/` (S1).
- The gomplate templates are text in Go strings: keep the `<% %>`
  delimiters and the `-` trims of the lines around your change.
- Delete with `rm`, never `git rm`.

## Commit

`feat: let an override change a string package or tool to a table`
