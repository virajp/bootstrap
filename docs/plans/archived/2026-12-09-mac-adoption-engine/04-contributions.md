# U4 — A contribution is a template with the values and packages of its own tool

- **Read first:** `cli/internal/values/merge.go` (`Merge`, `contributorsMerge`,
  `contributionMerge`, the pick rule of U1) and the three callers of
  `values.Merge`: `cli/internal/macos/macos.go` (about :533),
  `cli/internal/cli/values.go` (about :366) and
  `cli/internal/repo/context.go` (about :18), top to bottom, before editing.
- **Lazy-load:** `cli/internal/tmpl/` (`Render`, `Options`),
  `cli/internal/misegen/generate.go` (`read`: the render context of a
  `tools.toml`, `.config`, `.env`, `MissingKey: "default"`),
  `cli/internal/misegen/templates.go` (the string-to-table rule of U2),
  `cli/internal/values/values.go`, `e2e/mac/helpers_test.go`,
  `docs/design/cli.md` ("The values of a tool").

## Ruling

> D10: A string in a [contributes.<owner>] table can be a template (<% %>).
> The engine renders it with the values of its own tool, the contributing
> tool: .config is that tool's merged values in a first pass of the merge
> (with the contributions of other tools not rendered), .env holds HOME and
> USER, and .packages is a map of each package key of that tool's
> [mise.bootstrap.packages] to its value after the render of the key and the
> [overrides.mise.bootstrap.packages] of the values file, a string or a
> table. The rendered contributions then merge as today. User, 2026-12-09:
> 'option 1, render the contribution'; '1, expose the packages to the
> template'.

> D5: An [overrides.mise.<path>] can change a string to a table at
> bootstrap.packages.<key> and tools.<name>: the string becomes { version =
> <string> } and the leaf merges.

> D11: No Go file of cli/ names a tool or a folder such as /Applications.

> D15 (h): The derive scripts run once, in pass 1, and pass 2 reuses their
> output; pass 1 reports no contributor conflict and no choice problem (pass
> 2 reports them).

> D16 (e): misegen renders [contributes] strings too when it reads a
> tools.toml, so its render context also gets packages, the same map that U4
> computes for the contribution render; U4 puts the function where both
> values and misegen can call it with no import cycle.

> D18 (g): The context of a contribution render is .config, .env and .packages
> only (D10); U4 adds no .all.

## Edits

1. **`cli/internal/values/contrib.go`** (new) — the render of the
   contributions:
   - A contribution needs a render when one of its strings holds `<%`. With
     none, the merge is the same as today, with no second pass.
   - Pass 1: run the merge of today with the contributions as they are,
     with no contributor-conflict and no choice problem. The derive scripts
     run here only; pass 2 reuses their output (D15 h).
   - Render each string of each contribution of tool T with
     `tmpl.Render`, `MissingKey: "default"`, and the context `config` (the
     pass-1 values of T), `env` (`HOME` and `USER`) and
     `packages` (below). A render error or a `<no value>` in the output is
     code 2: `<root>/<T>/tools.toml: [contributes.<owner>] <path>: cannot
     render: <reason>`.
   - `packages` of T: each key and value of `[mise.bootstrap.packages]` of
     T's manifest, the key rendered with the same context (without
     `packages`), then the override of `Input.MiseOverrides` at
     `bootstrap.packages.<rendered key>` merged with the rule of D5 (a
     string becomes `{ version = <string> }`). A value is a string or a
     table.
   - Pass 2: run the merge again with the rendered contributions. The pick
     rule of U1 runs in pass 2 only.
2. **`cli/internal/values/merge.go`** — `Input` gets `MiseOverrides
   *source.Obj`, the `[overrides.mise]` table of the values file (nil when
   there is none). `Merge` calls the render of item 1. Keep each message of
   today.
3. **`cli/internal/macos/macos.go`**, **`cli/internal/cli/values.go`** and
   **`cli/internal/repo/context.go`** — set `MiseOverrides` from the values
   file that each one already reads. In `macos.go`, keep the `picks` field
   that U3 adds. Change nothing else in these files.
4. **`cli/internal/misegen/generate.go`** — `Generator.read` gives the
   render context of a `tools.toml` a `packages` key, the same map as item 1
   for that tool, so a `[contributes]` template that reads `.packages` does
   not stop the mise render (D16 e). misegen does not import a package that
   imports misegen; put the map function where both can call it.
5. **Tests.** `cli/internal/misegen/contribctx_test.go` (new): a tool whose
   contribution reads `.packages` renders its `[mise]` with no error.
   `cli/internal/values/contrib_test.go` (new): a contribution
   that reads `.config.<key>` of its tool, one that reads `.packages` with
   and without an override (string and table), a key that is a template, a
   render error, no template (the result is the same as today).
   `e2e/mac/contribrender_test.go` (new, a new `Test` function): a fixture
   tool with a value `channel`, a package `"brew-cask:x<% with .config.channel
   %>@<% . %><% end %>" = "latest"` and a contribution `[contributes.<owner>]
   path = "<% (index .packages \"brew-cask:x\").appdir | default
   \"~/Applications\" %>"` (write the template so it works for a string and
   a table); the owner renders the value into a file. Run `bootstrap mac
   sync` without and with the override `appdir = "/Applications"`, and
   examine the file.

## Verification

- In `cli/`: `mise x -- go test ./internal/values/ ./internal/macos/
  ./internal/cli/ ./internal/repo/` is green, `TestEngineNamesNoTool`
  included.
- `mise x -- go test ./e2e/mac/ ./e2e/repo/...` is green: the repo side
  sees no change.

## Guardrails

- Do not touch `cli/internal/scripts/` or `cli/internal/source/`. In
  `cli/internal/misegen/`, change only the render context of `read`.
- In `macos/macos.go`, change only the `values.Input` of the merge: U3 owns
  the rest of the file in this run.
- Do not edit `e2e/mac/mac_test.go`, `e2e/mac/helpers_test.go` or
  `macos/fixtures/` (S1).
- Delete with `rm`, never `git rm`.

## Commit

`feat: render a contribution with the values and packages of its tool`
