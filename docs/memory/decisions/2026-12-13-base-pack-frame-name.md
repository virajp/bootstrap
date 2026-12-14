DECISION 2026-12-13 ★4 | repo:bootstrap, cli/internal/selection, cli/,
repo/packs.toml, macos/packs.toml | the pack name `base` stays in the engine
as a frame name; a side with no pack `base` is no error and selects no pack
automatically | reverses the pack name part of
2026-11-28-engine-names-no-domain-knowledge (plan 5) | alt rejected: the base
pack is the pack with the required members (no name), an explicit
`always = true` key on the pack

# The pack name `base` is a frame name of the engine

The user settled this in the change-plan interview of
`docs/plans/2026-12-13-engine-agnostic-engine` (D7).

## Reversal

`docs/memory/decisions/2026-11-28-engine-names-no-domain-knowledge.md` and
`CLAUDE.md` listed pack names as domain knowledge that the engine does not
name, and plan 5 of that chain was to move the pack `base` out of the engine.
The user said: "Keep `base` as a frame name of the engine" and "Yes, confirm
the reversal for base". `selection.BasePack` stays. The rule of the
2026-11-28 record holds for each other pack name.

## The ruling

- The engine selects the required members of the pack `base` of each side,
  and a new values file gets `add pack base`.
- The amendment of the user: "ensure that if there is no pack with `base` as
  name, it must be allowed and engine must not raise an error". A side whose
  packs file has no `[pack.base]` raises no error: the engine selects no pack
  automatically, the TUI shows no locked row, and a new values file gets
  `add pack base` only when that pack exists.
- A `required = true` member outside the pack `base` stays an error. With no
  pack `base`, no member can be required.
- A missing packs file still stops with code 3 (D15 of the same plan): the
  user kept that stop.

## Rejected

- The base pack is the pack with the required members, with no name.
- An explicit `always = true` key on the pack.
