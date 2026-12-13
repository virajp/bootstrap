GAP 2026-12-13 ★3 | backlog:B21, repo:bootstrap,
cli/internal/source/notools_test.go, cli/internal/projects/projects.go
| the allow list of TestEngineNamesNoTool keeps `uv`, `pnpm` and `aube` for
projects.go until the Go reader goes | resolved 2026-12-13:
docs/plans/2026-12-13-project-tasks (D12 3, D17 m) removes the Go reader and
the allow entry

**Resolved** The plan `docs/plans/2026-12-13-project-tasks` removes the Go
reader of `cli/internal/projects/projects.go` and the allow entry `uv` of
that file in `notools_test.go`. The entries `pnpm` and `aube` were not in
the list of this branch, so nothing else stays.

**Source** The change-plan interview of the engine-agnostic chain,
2026-12-13. The user ruled: "Yes, leave projects.go to B21 plan 3".

The engine-agnostic chain splits the words of a string literal also on `-`
in `TestEngineNamesNoTool`. Then `pnpm-workspace.yaml` and
`aube-workspace.yaml` of `cli/internal/projects/projects.go` name the tools
`pnpm` and `aube`. That chain does not edit `projects.go`, so it adds two
temporary allow entries for that file, `pnpm` and `aube`, and keeps the
entry `uv` (`[tool.uv.workspace]`). Each entry has the reason "B21 plan 3
removes the Go reader".

What plan 3 of the B21 chain must do: when it removes the Go reader
(`Manifests`, `marker`, `IsManifest`, `Members`, `goWorkUse`, `Glob`), delete
the three allow entries of `projects.go` in `notools_test.go`. The test
does not flag an allow entry with no use, so nothing else removes them.
