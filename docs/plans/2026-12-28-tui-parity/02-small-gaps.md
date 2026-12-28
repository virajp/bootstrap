# U2 — Small gaps: the time limit of the tests and a pack description

- **Read first:** `.config/mise/tasks/test/50-local.py`,
  `.config/mise/tasks/test/60-python.py`, and `[pack.typescript-webapp-refine]`
  of `repo/packs.toml`.

## Ruling

> D19: -timeout=30m for each go test call of test:50-local and test:60-python,
> with and without --all. -timeout is a cacheable flag, so the cache operates
> as today. Its value is a part of the cache key, so each package runs again
> one time after this change, which is accepted.

> D20: All six open gaps of 2026-12-27-tui-screen-tests and all three of
> 2026-12-27-project-packs. G1 of tui-screen-tests closes with no change:
> TestScreenHelper is harmless and examines rulings of that plan. Its G3
> closes with D4 to D9, G4 with U5, G7 with D16, G8 with U7 and G9 with D19.
> Of project-packs, G1 closes with D15, G2 with U2 and G3 with U7. The parked
> record 2026-12-09-tui-defaults-screen closes with D1.

## Edits

1. **`50-local.py`, `60-python.py`** — `go_flags` starts with `-timeout=30m`,
   and gets `-count=1` with `--all` as today.
2. **`repo/packs.toml`** — the description of `typescript-webapp-refine` starts
   with `A TypeScript service with Hono and Effect, and a React and Refine web
   app:`; the rest of the text stays.

## Verification

- `mise x -- go test ./e2e/repo/selection/ -run TestPackNames` is green.
- `grep -c 'timeout=30m'` gives 1 for each of the two task files.
- `mise x -- mise run code:format --all` and `mise x -- mise run code:lint
  --all` are green.

## Guardrails

- Touch no path outside `owns`.
- The two task files are own files of this repository, not synced copies.

## Commit

`fix: a 30 minute limit for the go tests`
