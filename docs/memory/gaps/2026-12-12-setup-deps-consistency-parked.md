GAP 2026-12-12 ★3 | backlog:B21, repo:bootstrap,
repo/tools/*/tasks/setup-deps-*.py
| the setup:deps tasks of the languages differ in behaviour and output |
resolved 2026-12-13: docs/plans/2026-12-13-project-tasks (D4 to D9) closes
each item

**Resolved** The plan `docs/plans/2026-12-13-project-tasks` closes each item
below: D4 (`--upgrade` within the ranges), D5 (the report in each run, a
warning only), D6 (`audit` removed), D9 (one header, error line, exit code
and missing-tool rule; swift prints nothing on a host that is not macOS).

**Source** The change-plan interview of B21, 2026-12-12. The user asked for
consistency of the tasks of all languages ("We must also get consistency in
tasks for all languages") and accepted a chain of plans: engine, catalog
readers, tasks (B21), then this plan, then the gate and test consistency.

What is open, from the consistency survey of that session:

- `--upgrade` has five meanings: within the ranges (node, python, swift),
  minor and patch only (go), new majors (rust, flutter), a wipe of global
  caches (flutter), nothing (android).
- The outdated report is missing in python and swift, and runs only with
  `--upgrade` in kotlin. A report failure stops go and rust, and node and
  flutter ignore it.
- Only node and go have the `audit` value.
- go and rust skip silently when the declared tool is missing (`has_tool`),
  the gates stop with code 1 (`gate_tool`). A missing govulncheck warns, a
  missing cargo-edit stops an upgrade.
- The install headers use three verbs, kotlin writes "the Gradle"; the error
  lines use four styles; only kotlin and android print a success line.
- Exit codes: kotlin changes each Gradle failure to 1; only flutter, kotlin
  and android map a negative return code; only kotlin handles signals.
- swift prints a header and a warning on a host that is not macOS.
