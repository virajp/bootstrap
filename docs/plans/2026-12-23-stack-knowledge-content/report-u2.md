# Report of U2 — the other skills of node

The sources are at `stackgen-v9.0.0` of claude-plugins, below
`plugins/stackgen/stacks/`. Each skill is in
`repo/tools/node/files/.claude/skills/<skill>/`.

## The sources and their results

| Source                                        | Result                                                                                                              |
| --------------------------------------------- | ------------------------------------------------------------------------------------------------------------------- |
| `framework/astro/pack.yaml`                   | Pointer only (summary).                                                                                             |
| `framework/astro/conventions.md`              | Kept lines: astro `SKILL.md` (mode, config, islands), `references/head.md`.                                         |
| `framework/astro/skills/astro/SKILL.md`       | Kept lines: the Vite plugin in the `vite` block. Rest: pointer `/withastro/docs`.                                   |
| `.../astro/references/framework-doctrine.md`  | Kept lines: the four modes, no adapter with nothing on demand. Rest: pointer.                                       |
| `.../astro/references/ssg.md`                 | Kept lines: `site`, `trailingSlash`, the CSP settings, the search index. Rest: pointer.                             |
| `.../astro/references/ssr.md`                 | Kept lines: the adapter of the deploy target, cache policy in middleware, no datastore from the browser.            |
| `.../astro/references/hybrid.md`              | Kept lines: the Hybrid form, the switch to SSR. Rest: pointer.                                                      |
| `.../astro/references/csr.md`                 | Kept lines: the shell, the catch-all, single-page mode (astro); the router (react skill).                           |
| `.../astro/references/build-output.md`        | Kept lines: `./dist`, no change of `outDir`, post-build steps into `dist/`. Rest: pointer.                          |
| `.../astro/references/content-and-routing.md` | Kept lines: `src/pages/` only routes, collections, failing remark plugin, heading ids (conventions).                |
| `.../astro/references/layouts.md`             | Kept lines: the outermost layout owns the head, the head is not a slot, collection over `layout` key.               |
| `.../astro/references/head.md`                | Kept lines: `references/head.md` (props, canonical, tag order, JSON-LD, sitemap filter, `public/`).                 |
| `.../astro/references/images.md`              | Kept lines: `src/` or `public/`, eager hero, remote hosts, `sharp` with pnpm (conventions). Rest: pointer.          |
| `.../astro/references/mdx.md`                 | Kept lines: MDX only for a component, `extendMarkdownConfig`, the `.mdx` glob (conventions). Rest: pointer.         |
| `.../astro/references/testing.md`             | Kept lines: `astro check` beside `code:check:80-tsc`, Vitest node and jsdom, coverage. Rest: pointer.               |
| `framework/astro/config/.../icons.py`         | Pointer: the task `p:<project>:icons` of the node tool (Edit 3).                                                    |
| `framework/html/pack.yaml`                    | Pointer only (summary).                                                                                             |
| `framework/html/conventions.md`               | Kept lines: html `SKILL.md` (tree, `input`, scripts, build, opt-out, tests), `references/conventions.md` (head).    |
| `framework/html/skills/html/SKILL.md`         | Kept lines: each page in `input`. Rest: pointer `/vitejs/vite`.                                                     |
| `.../html/references/framework-doctrine.md`   | Kept lines: no include, no router, no content model; move to Astro. Rest: pointer.                                  |
| `.../html/references/pages-and-navigation.md` | Kept lines: two edits to add a page, root-absolute links, one URL form, `404.html`.                                 |
| `.../html/references/build-output.md`         | Kept lines: `./dist`, the copy-only opt-out and its cost. Rest: pointer.                                            |
| `.../html/references/head.md`                 | Kept lines: the head checklist, `SITE_ORIGIN`, hand-written sitemap and `robots.txt` (conventions).                 |
| `.../html/references/scripts.md`              | Kept lines: one module for each page, `.js` first, the import limits.                                               |
| `.../html/references/testing.md`              | Kept lines: `html-validate` with quotes, the recommended preset, Vitest node. Rest: pointer.                        |
| `framework/html/config/.../icons.py`          | Pointer: the task `p:<project>:icons` (Edit 3).                                                                     |
| `stylesheet/tailwindcss/pack.yaml`            | Pointer only.                                                                                                       |
| `stylesheet/tailwindcss/conventions.md`       | Kept lines: tailwindcss `SKILL.md` (v4, two layers, `data-theme`, classes, wiring), the dprint tie.                 |
| `.../tailwindcss/skills/tailwindcss/SKILL.md` | Kept lines: `@theme inline`. Rest: pointer `/tailwindlabs/tailwindcss.com`.                                         |
| `.../tailwindcss/references/tokens.md`        | Kept lines: namespaces, `@theme static`, many-property token (conventions). Rest: pointer.                          |
| `.../tailwindcss/references/theming.md`       | Kept lines: the attribute, first paint, no theme test in a component. Rest: pointer.                                |
| `stylesheet/stylex/pack.yaml`                 | Pointer only.                                                                                                       |
| `stylesheet/stylex/conventions.md`            | Kept lines: stylex `SKILL.md` (groups, `.stylex.ts`, constants, merge order, themes, wiring).                       |
| `.../stylex/skills/stylex/SKILL.md`           | Kept lines: the two rules. Rest: pointer `/meta/stylex`.                                                            |
| `.../stylex/references/authoring.md`          | Kept lines: static, conditional, dynamic; the style prop last; shared style objects.                                |
| `.../stylex/references/tokens.md`             | Kept lines: the token map (conventions). Rest: pointer.                                                             |
| `stylesheet/plain-css/pack.yaml`              | Pointer only.                                                                                                       |
| `stylesheet/plain-css/conventions.md`         | Kept lines: plain-css `SKILL.md` (token module, layers, no `!important`, theme, linter tie).                        |
| `.../plain-css/skills/plain-css/SKILL.md`     | Kept lines: layers, the browser baseline (to `local.md`). Rest: pointer `/mdn/content`.                             |
| `.../plain-css/references/tokens.md`          | Kept lines: `color-scheme` in both blocks, the prefixes (conventions). Rest: pointer.                               |
| `bundles/astro-ssg.md`                        | Kept lines: SSG as the start, React mostly unused, `site`. Rest: vwf selection text, dropped.                       |
| `bundles/astro-hybrid.md`                     | Kept lines: the Hybrid form. Effect config: already in the effect skill.                                            |
| `bundles/astro-ssr.md`                        | Kept lines: the adapters (astro), Radix-style primitives and one icon set (react), the `AppLayer` (effect).         |
| `bundles/astro-csr.md`                        | Kept lines: the shell (astro), React Router Data mode, TanStack, layout, tests (react).                             |
| `bundles/html.md`                             | Kept lines: the stylesheet rule of the opt-out (html). Rest: vwf selection text, dropped.                           |
| `bundles/tailwindcss.md`                      | Pointer only: the pack gives each rule.                                                                             |
| `bundles/stylex.md`                           | Pointer only: the pack gives each rule.                                                                             |
| `bundles/plain-css.md`                        | Kept lines: the browser baseline (to `local.md`). Rest: pointer.                                                    |
| `bundles/typescript-effect-hono.md`           | Kept lines: hono `SKILL.md` and conventions; `ManagedRuntime` and `Effect.Service` (effect). Workflow client: U7.   |
| `bundles/typescript-hono-refine.md`           | Kept lines: refine `SKILL.md` and conventions; the admin-only rule (hono).                                          |
| `bundles/pnpm-turbo.md`                       | Kept lines: turbo `SKILL.md` and conventions. pnpm guards: U1. dprint, mise, secrets, compose: bootstrap or others. |
| `bundles/npm-package.md`                      | Kept lines: npm-registry `SKILL.md` and conventions; the release task of the `git` tool. vwf health text: dropped.  |

No item of U2 is without customisation, so no line `NO SKILL` applies: each
of the ten names got a skill.

## The second source

The generated skills of `95octane/backend` (`astro`, `hono`, `react`,
`refine`, `tailwindcss`) and of `linter` (`npm-registry`) are not copied. These
rules look like customisation; the user decides.

CANDIDATE: hono: the app uses `RegExpRouter` explicitly and `strict: true`.
CANDIDATE: hono: the global middleware order is body limit, secure headers,
compress, then timeout; `logger()` only in development.
CANDIDATE: hono: the body-limit error, `notFound` and `onError` return the one
coded error envelope; `onError` maps `HTTPException` to the coded error.
CANDIDATE: hono: no CORS for a native-client service; a browser client gets an
explicit origin list, never `*`.
CANDIDATE: hono: each route declares `response`, `cacheTtl` and `openapi`
metadata; `cacheTtl: 0` gives `no-store`, else `private, max-age` with
`Vary: Authorization`.
CANDIDATE: hono: do not add `@hono/zod-validator`, `c.set`/`c.var`,
`app.route()` sub-apps or the `hc` RPC client.
CANDIDATE: hono: register the API routes before the static fallback; a
browser-facing app keeps `xFrameOptions: "DENY"`.
CANDIDATE: hono: tests use one `TestAppInstance` for each file, no mock of
`Context`, and `app.request` only in `_testUtils`.
CANDIDATE: react: `StrictMode` stays on; providers at the root once, in
dependency order (router, UI kit, then the rest).
CANDIDATE: react: keep the filters, the page and the selected id in the URL.
CANDIDATE: react: React 19 forms only (`ref` as a prop, `<Ctx value>`), no
`forwardRef`.
CANDIDATE: react: tests use `userEvent.setup()` and `findBy…` after an action.
CANDIDATE: refine: one hand-written data provider in `client/dataProvider.ts`;
`total` is `0`, the cursor is opaque, and sorters and filters map only where
the contract declares them.
CANDIDATE: refine: `can` is a UI hint, never the authorization decision.
CANDIDATE: refine: a mutation re-reads, never patches; one resource for each
contract operation family; routes follow the flow numbers.
CANDIDATE: refine: pages use the Refine page wrappers with `useTable` and
`useForm`; a reason-bearing operation is a modal form; layout `ThemedLayout`.
CANDIDATE: npm-registry: a release packs the tarball once and replays the same
file; a version on the registry with another integrity stops the run.
CANDIDATE: npm-registry: the publish fields of `package.json` are a separate
skill (`npm-package-manifest`).

The generated `astro` and `tailwindcss` skills of `backend` repeat the pack
and add no rule.

## Notes

- The effect skill got two rules from U2 bundles (the `ManagedRuntime` of a
  server, the `AppLayer` of an Astro server). Its entries did not change.
- U1 got a message about the pnpm rules of `pnpm-turbo`, and U7 about the
  workflow client of `typescript-effect-hono`.
- `html-validate` has no Context7 library: the skill points to its site.
