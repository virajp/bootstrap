GAP 2026-12-19 ★3 | repo:claude-plugins, vwf, stackgen, docs/sync/vwf.md |
the plugins do not know the new exit code 6 of bootstrap migrate | parked: a
plan in the claude-plugins repository, after
docs/plans/2026-12-19-install-and-migrations lands and the engine is released

**Source** The change-plan interview of B34 and B32, 2026-12-19
(`docs/plans/2026-12-19-install-and-migrations`, D9 and D12).

What changes in the engine: `bootstrap migrate` and `bootstrap mac migrate`
exit 6 ("needs a decision") when a migration script prints open items. With
`--json`, the envelope holds the rendered prompt in `.data.prompt` and the
items in `.data.items` (`id`, `file`, `key`, `question`, `instruction`). A
sync with a pending migration step stops with code 2 and "run bootstrap
migrate" (D29).

What is open: the vwf and stackgen plugins read the exit code of the engine
through the JSON envelope (`docs/sync/vwf.md`). They must show the prompt, ask
the user each item, write each answer with `bootstrap toml`, and run migrate
again. They must also run `bootstrap migrate` when a sync stops with the hint.
