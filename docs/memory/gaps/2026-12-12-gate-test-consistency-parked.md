GAP 2026-12-12 ★3 | backlog:B21, repo:bootstrap, repo/tools/*/tasks/,
repo/tools/*/tools.toml, docs/sync/tools/ | the gate and test tasks of the
languages differ in flags, output, gating and names | resolved 2026-12-13:
docs/plans/2026-12-13-project-tasks (D9, D10) closes each item

**Resolved** The plan `docs/plans/2026-12-13-project-tasks` closes each item
below with D9 (1 to 13) and D10 (the gates `91-node`, `92-cargo` and
`93-pub`). The prefixes are not renamed (D9 10): `docs/design/tools.md` says
"an order number; tens by convention". A Gradle task for the java tool stays
out of scope.

**Source** The change-plan interview of B21, 2026-12-12 (see
`2026-12-12-setup-deps-consistency-parked.md`).

What is open, from the consistency survey of that session:

- The `--debug` and `--fix` help texts follow several patterns; the
  `--debug` of `code:lint:20-dart` promises debug logs and does nothing.
- The gate headers: dart and android name no tool; a format gate says
  "Formatting" in check mode.
- `requires_found` on the `[tasks]` entries is uneven: `90-uv` and
  `45-gomod` are not gated, the setup tasks of node, python and flutter have
  none.
- Only python (`90-uv`) and go (`45-gomod`) have a lockfile gate; rust has no
  lint gate.
- The prefixes `25`, `45` and `55` break the "tens" rule of
  `docs/design/tools.md:438-439` (a rename needs a migrate item); task names
  mix language and tool names.
- `test:golden --record`: swift records then compares, android only records.
- `claude_md.deps` is missing for node, aube, go, rust and android; java ships
  no Gradle task.
- Docs: `kotlin.md` has no gate rows, `go.md` lists setup last, swift and
  flutter order lint and format differently, the audit and outdated
  behaviour is missing for python, swift, kotlin and android.
