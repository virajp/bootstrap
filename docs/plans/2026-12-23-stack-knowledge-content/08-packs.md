# U8 — The packs that replace the bundles

- **Read first:** `repo/packs.toml`, the 62 bundle files, the choices in the
  `tools.toml` files of wave 1, the `NO SKILL` lines in the report files of wave
  1, D10 of `docs/plans/2026-12-23-skill-tools-samples` (also below
  `docs/plans/archived/`), `docs/design/packs.md`.

## Ruling

> D5: For a skill of its own: the tool does not ship it, its name is not a
> choice, and no pack names it. For a service of cloudflare, gcloud or firebase:
> only its reference file is absent; the choice, the pointer in SKILL.md and the
> pack stay. A pack that loses its one skill keeps the tool with {}, because the
> tool and the labels still have a use; only a pack with no member goes away.
> The unit writes it in its report file as NO SKILL: <name>. For a tool of the
> category skills, the tool folder also goes away, so its pack has no member and
> U8 leaves it out with a line in its report file. Each of the eight skills of
> today stays: the survey read them, and each has choices of the owner. So no
> consumer loses a skill, and no migration script changes.

> D6: The user agreed that bundles become packs. Each bundle becomes one pack
> with the same name, except the names below. labels takes title (the name of
> the bundle), axis, kind, platforms, artifact, default and os from the
> frontmatter of the bundle, each only when the bundle has it, unchanged.
> description is one sentence for a user, and a pack holds no other text.
> Renamed, because a tool has the name: fnox to secrets-fnox, postgres to
> datastore-postgres, oidc to identity-oidc, otel-lgtm to
> observability-otel-lgtm, temporal to orchestration-temporal. bun is dropped,
> because bootstrap has no bun tool. claude-code-plugin gets the member claude =
> {}. web-ui leaves each pack, because ux-gate goes to vwf. Packs with equal
> members (astro-csr and astro-ssg, astro-hybrid and astro-ssr,
> typescript-effect and typescript-effect-cli) stay, because their labels are
> different and a project pins one name. So the result is 61 packs with the
> three of plan 2, less those of D5.

> D13: No. Backlog item B105 of claude-plugins has a gate: it waits until the
> user confirms that Effect HttpApi is good enough. This plan ships the hono
> skill and the packs typescript-effect-hono and typescript-hono-refine, and no
> skill for the Effect HTTP server.

## Edits

1. **`repo/packs.toml`** — the packs of D6. Leave out a skill of a `NO SKILL`
   line,
   and leave out a pack that then has no member.
2. **`e2e/repo/selection/`** — each pack of the file can be added to a scratch
   repository in a dry run with code 0. Read the names from the file, so a new
   pack needs no change of the test.
3. **`e2e/repo/files/`, `e2e/repo/commands/`** — one case for `gcloud` with
   `firebase`, one for `audit-store` with each datastore, and one for the
   conditions of `compose` and `swiftui`.

## Verification

- `mise x -- go test ./e2e/repo/files/ ./e2e/repo/selection/
  ./e2e/repo/commands/` is green.
- The report file `report-u8.md` has a table with the result of each of the 62
  bundles.
- `mise x -- mise run code:format --all` is green.

## Commit

`feat: replace the stackgen bundles with packs`
