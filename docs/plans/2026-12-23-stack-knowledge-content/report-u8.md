# U8 — The packs that replace the bundles

The sources are the 62 bundles of `plugins/stackgen/stacks/bundles/` at
`stackgen-v9.0.0`. Each pack takes the labels `title` (the `name` of the
bundle), `axis`, `kind`, `platforms`, `artifact`, `default` and `os` of the
frontmatter, each only when the bundle has it. `framework/web-ui` leaves each
pack (D6). The reports of U1 to U7 have no `NO SKILL` item, so no skill and no
pack is left out for D5. `repo/packs.toml` has 61 stack packs and `base`.

## The result of each bundle

| Bundle                         | Result                         | Members                                                    |
| ------------------------------ | ------------------------------ | ---------------------------------------------------------- |
| `android-library`              | pack                           | `kotlin`, `android`                                        |
| `astro-csr`                    | pack                           | `node` (astro, react), `pnpm`                              |
| `astro-hybrid`                 | pack                           | `node` (astro, effect, react), `pnpm`                      |
| `astro-ssg`                    | pack                           | `node` (astro, react), `pnpm`                              |
| `astro-ssr`                    | pack                           | `node` (astro, effect, react), `pnpm`                      |
| `audit-store-d1`               | pack                           | `audit-store` (datastore = d1)                             |
| `audit-store-postgres`         | pack                           | `audit-store` (datastore = postgres)                       |
| `bun`                          | dropped (D6: no `bun` tool)    | —                                                          |
| `claude-code-plugin`           | pack                           | `claude`                                                   |
| `cloudflare-ai-gateway`        | pack                           | `cloudflare` (ai-gateway)                                  |
| `cloudflare-ai-search`         | pack                           | `cloudflare` (ai-search)                                   |
| `cloudflare-analytics-engine`  | pack                           | `cloudflare` (analytics-engine)                            |
| `cloudflare-browser-rendering` | pack                           | `cloudflare` (browser-rendering)                           |
| `cloudflare-containers`        | pack                           | `cloudflare` (containers)                                  |
| `cloudflare-d1`                | pack of plan 2, unchanged      | `cloudflare` (d1)                                          |
| `cloudflare-durable-objects`   | pack                           | `cloudflare` (durable-objects)                             |
| `cloudflare-email-service`     | pack                           | `cloudflare` (email-service)                               |
| `cloudflare-hyperdrive`        | pack                           | `cloudflare` (hyperdrive)                                  |
| `cloudflare-images`            | pack                           | `cloudflare` (images)                                      |
| `cloudflare-kv`                | pack                           | `cloudflare` (kv)                                          |
| `cloudflare-pipelines`         | pack                           | `cloudflare` (pipelines)                                   |
| `cloudflare-queues`            | pack                           | `cloudflare` (queues)                                      |
| `cloudflare-r2`                | pack                           | `cloudflare` (r2)                                          |
| `cloudflare-realtime`          | pack                           | `cloudflare` (realtime)                                    |
| `cloudflare-secrets-store`     | pack                           | `cloudflare` (secrets-store)                               |
| `cloudflare-vectorize`         | pack                           | `cloudflare` (vectorize)                                   |
| `cloudflare-workers-ai`        | pack                           | `cloudflare` (workers-ai)                                  |
| `cloudflare-workers-ssr`       | pack                           | `cloudflare` (workers-ssr)                                 |
| `cloudflare-workers-static`    | pack                           | `cloudflare` (workers-static-assets)                       |
| `cloudflare-workflows`         | pack                           | `cloudflare` (workflows)                                   |
| `cloudflare-zero-trust`        | pack                           | `cloudflare` (zero-trust-access)                           |
| `container-generic`            | pack                           | `container-image`                                          |
| `dart-flutter`                 | pack of plan 2, unchanged      | `flutter`                                                  |
| `fnox`                         | pack `secrets-fnox`            | `fnox`                                                     |
| `gcp-cloud-run`                | pack                           | `gcloud` (cloud-run)                                       |
| `gcp-cloud-sql`                | pack                           | `gcloud` (cloud-sql), `firebase` (auth, storage)           |
| `gcp-firebase`                 | pack                           | `gcloud`, `firebase` (auth, firestore, messaging, storage) |
| `gcp-gke`                      | pack                           | `gcloud` (gke)                                             |
| `github-actions`               | pack                           | `github`                                                   |
| `html`                         | pack                           | `node` (html), `pnpm`                                      |
| `kotlin-compose`               | pack                           | `kotlin`, `android` (compose)                              |
| `kotlin-library`               | pack                           | `kotlin`                                                   |
| `npm-package`                  | pack                           | `node` (npm-registry)                                      |
| `oidc`                         | pack `identity-oidc`           | `oidc`                                                     |
| `otel-lgtm`                    | pack `observability-otel-lgtm` | `otel-lgtm`                                                |
| `plain-css`                    | pack                           | `node` (plain-css)                                         |
| `pnpm-turbo`                   | pack                           | `pnpm`, `node` (turbo)                                     |
| `pnpm-workspace`               | pack                           | `pnpm`                                                     |
| `postgres`                     | pack `datastore-postgres`      | `postgres`                                                 |
| `stylex`                       | pack                           | `node` (stylex)                                            |
| `swift-package`                | pack                           | `swift`                                                    |
| `swift-swiftui`                | pack                           | `swift` (swiftui)                                          |
| `tailwindcss`                  | pack                           | `node` (tailwindcss)                                       |
| `temporal`                     | pack `orchestration-temporal`  | `temporal`                                                 |
| `typescript-cloudflare-agents` | pack                           | `node` (effect), `pnpm`, `cloudflare` (agents)             |
| `typescript-effect-cli`        | pack                           | `node` (effect), `pnpm`                                    |
| `typescript-effect-hono`       | pack                           | `node` (effect, hono), `pnpm`                              |
| `typescript-effect-temporal`   | pack                           | `node` (effect), `pnpm`, `temporal`                        |
| `typescript-effect`            | pack of plan 2, unchanged      | `node` (effect), `pnpm`                                    |
| `typescript-hono-refine`       | pack                           | `node` (effect, hono, react, refine), `pnpm`               |
| `typescript-parseargs-cli`     | pack                           | `node`, `pnpm`                                             |
| `typescript-pulumi`            | pack                           | `node`, `pnpm`, `pulumi`                                   |

A name in parentheses is an item of `skills` (node, android, swift) or of
`services` (cloudflare, gcloud, firebase). The skills `android`,
`github-actions`
and the skill of each other tool are no choice: the tool gives them.

## The tests

- `e2e/repo/selection/selection_test.go`, `TestEachCatalogPack`: it reads the
  pack names of `repo/packs.toml` and runs `bootstrap add pack <name>
  --dry-run` for each, with code 0.
- `e2e/repo/files/stack_skills_test.go`, `TestStackSkills`: gcloud with
  firebase (the references of the selected services only, and gcloud stays
  when firebase goes), audit-store with `d1` and with `postgres` (only the part
  of the datastore), compose with skills of android (and no android skill with
  no Gradle settings), and swiftui with skills of swift.
