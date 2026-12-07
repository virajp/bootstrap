DECISION 2026-12-07 ★3 | repo:bootstrap, setup:configs, the engine
`github:virajp/bootstrap`, `cli/VERSION` | the engine of a consumer is always
the latest release: setup:configs upgrades it before each sync, the engine
stays in minimum_release_age_excludes, the clone stays at main HEAD, and
cli/VERSION of the clone is the one minimum | alt rejected: an exact pin
`engine_version` in repo.toml (with a clone at the tag bootstrap@X.Y.Z); a
minimum key `engine_min_version`

# The engine is always the latest release

A code review of a consumer repository (PR #20, synced at bootstrap
`81a34e0`) reported finding 6: `setup:configs` always runs
`mise upgrade --yes --inactive github:virajp/bootstrap`, and
`minimum_release_age_excludes` names the engine, so a new release runs in each
consumer with no wait and no review. The review asked for an engine version
that a repository can pin. The user ruled on 2026-12-07 to keep the current
behaviour. No plan changes it.

## The current behaviour stays

- `setup:configs` upgrades the engine to the latest release before each sync
  (`repo/tools/mise/tasks/setup-configs.py.tmpl`, `upgrade_engine`).
- `minimum_release_age_excludes` of `.config/mise.toml` keeps the engine, so a
  new release has no wait (`docs/sync/tools/mise.md`).
- The engine fetches the clone at `main` HEAD
  (`cli/internal/core/clone.go`), and `cli/VERSION` of that clone is the
  minimum engine version: an older engine stops with exit 2.

## Rejected: an exact pin

An `engine_version` key in `repo.toml`, with the exact engine version and a
clone at the tag `bootstrap@X.Y.Z`. A pin of the engine alone cannot work,
because `cli/VERSION` at `main` refuses an older engine, so the clone must be
pinned too. The design then needed a version comparison in the engine, a
`.repo` key in the render context of `tools.toml`, one engine for each member
with its own pin, and two plans with a release between them. The user changed
the ruling to a minimum key, to avoid these edge cases.

## Rejected: a minimum key

An `engine_min_version` key. The user ruled that `setup:configs` always
upgrades to the latest release, also when the installed engine is newer than
the minimum. A minimum key then adds nothing: `cli/VERSION` of the clone is
already the minimum. The user: "Now I don't really see any value for this
key".

## For a later review

A review that reports again that the engine upgrades with no pin repeats
finding 6. Point it to this record.
