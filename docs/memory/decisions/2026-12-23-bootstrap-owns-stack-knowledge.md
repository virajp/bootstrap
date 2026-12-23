DECISION 2026-12-23 ★5 | repo:bootstrap, repo:claude-plugins, plugin:stackgen,
plugin:vwf | bootstrap owns the stack knowledge: each skill goes to its tool,
the
bundles become packs with values and labels, and a skill keeps only
customisation | reverses the stack knowledge lines of
2026-11-14-bootstrap-plugins-split (B1 to B4, B9, B11) and of
2026-11-28-tool-skills-are-bootstraps (D5, ux-gate) | alt rejected: the stack
knowledge stays in stackgen, a payload or a template file for vwf

# The stack knowledge belongs to bootstrap

The user ruled this on 2026-12-22 and 2026-12-23, in the change-plan interview
of `docs/plans/2026-12-23-pack-values-engine`. The source is the prompt
`docs/prompts/2026-12-22-stackgen-knowledge.md`. The rulings cover three plans.

## Reversals

- **`2026-11-14-bootstrap-plugins-split.md`.** The layer "stack knowledge
  (stackgen)", the "Stack" line of the ownership, and the rulings B1, B2, B3,
  B4, B9 and B11: the bundles, the bundles of a repository, the knowledge packs,
  the templates and the generator.
- **`2026-11-28-tool-skills-are-bootstraps.md`.** The other stack knowledge no
  longer stays in stackgen, `ux-gate` goes to vwf, and a stricter rule replaces
  the content rule D5.

## The rulings

1. **bootstrap owns the copy.** It writes the copied knowledge again at each
   sync. A repository does not edit its copy: its own rules go to
   `references/local.md`.
2. **Each skill goes to its language or tool.** `node` has effect, astro, html,
   tailwindcss, stylex and plain-css. `cloudflare`, `gcloud`, `firebase`,
   `android`, `flutter`, `swift`, `fnox` and `github` own the knowledge of their
   products. Lists in the values select the optional ones.
3. **Only customisation stays.** "I want only customisation to be retained in
   skills. For anything that can be retrieved from documentation must point to
   `context7` or respective documentation sites. Apply this policy across
   board". The rule also applies to the skills that bootstrap already ships.
4. **One skill for each product.** `cloudflare`, `gcloud` and `firebase` have
   one skill each, with a short reference file for each service (`services`).
5. **The bundles become packs,** with values and labels. A repository keeps its
   own packs in `.config/bootstrap/packs.toml`.
6. **A new category `skills`,** which the TUI shows, holds the tools that are
   only a skill: postgres, oidc, otel-lgtm, temporal, container-image and
   audit-store.
7. **`ux-gate` stays with vwf.** The ten neutral contracts of stackgen go to vwf
   too, with the generator and the reputation check.
8. **The task names `p:<project>:<task>` stay.** Lists in the values name the
   projects of each task. bootstrap ships no `wrangler.jsonc`.
9. **The migration is a prompt,** `docs/sync/stackgen.md`, for a repository that
   stackgen shaped. The user runs it after the release of the new vwf.
10. **bootstrap ships** hono, react, refine, turbo, npm-registry, pulumi and the
    framework temporal. The generator is only for a product that bootstrap does
    not know, and the repository owns its result.
11. **vwf reads the packs and the skills directly from bootstrap,** with no
    payload and no template file.
12. **Three plans:** the engine (`docs/plans/2026-12-23-pack-values-engine`),
    the structure with three sample skills
    (`docs/plans/2026-12-23-skill-tools-samples`), and all the other content
    after the user examined the samples.

The rules of the packs are in `docs/design/packs.md`, and the rules of a skill
in `docs/design/tools.md` ("Skills").

## Rejected

- The stack knowledge stays in stackgen, and bootstrap owns only the tool
  knowledge.
- A payload or a template file between bootstrap and vwf.
