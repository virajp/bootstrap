# The stack packs

The packs of `repo/packs.toml` that add the tools and the values of one stack.
They share this file. The `base` pack has its own file, [`base.md`](base.md).

| Pack                           | Members                                                                                       | Labels                                                                                                                                                                              |
| ------------------------------ | --------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `android-library`              | `kotlin` and `android`                                                                        | `title = "Android · library"`, `axis = "project"`, `kind = "language-bundle"`, `platforms`: `packages`                                                                              |
| `astro-csr`                    | `node` with `skills = ["astro", "react"]` and `pnpm`                                          | `title = "Astro (CSR)"`, `axis = "project"`, `kind = "language-bundle"`, `platforms`: `site`                                                                                        |
| `astro-hybrid`                 | `node` with `skills = ["astro", "effect", "react"]` and `pnpm`                                | `title = "Astro (Hybrid)"`, `axis = "project"`, `kind = "language-bundle"`, `platforms`: `site`                                                                                     |
| `astro-ssg`                    | `node` with `skills = ["astro", "react"]` and `pnpm`                                          | `title = "Astro (SSG)"`, `axis = "project"`, `kind = "language-bundle"`, `default = true`, `platforms`: `site`                                                                      |
| `astro-ssr`                    | `node` with `skills = ["astro", "effect", "react"]` and `pnpm`                                | `title = "Astro (SSR)"`, `axis = "project"`, `kind = "language-bundle"`, `platforms`: `site`                                                                                        |
| `audit-store-d1`               | `audit-store` with `datastore = "d1"`                                                         | `title = "Audit store · Cloudflare D1"`, `axis = "backing"`, `kind = "capability-provider"`                                                                                         |
| `audit-store-postgres`         | `audit-store` with `datastore = "postgres"`                                                   | `title = "Audit store · PostgreSQL"`, `axis = "backing"`, `kind = "capability-provider"`                                                                                            |
| `claude-code-plugin`           | `claude`                                                                                      | `title = "Claude Code plugin"`, `axis = "project"`, `kind = "language-bundle"`, `platforms`: `plugin`                                                                               |
| `cloudflare-ai-gateway`        | `cloudflare` with `services = ["ai-gateway"]`                                                 | `title = "Cloudflare AI Gateway"`, `axis = "backing"`, `kind = "cloud-provider"`                                                                                                    |
| `cloudflare-ai-search`         | `cloudflare` with `services = ["ai-search"]`                                                  | `title = "Cloudflare AI Search"`, `axis = "backing"`, `kind = "cloud-provider"`                                                                                                     |
| `cloudflare-analytics-engine`  | `cloudflare` with `services = ["analytics-engine"]`                                           | `title = "Cloudflare Analytics Engine"`, `axis = "backing"`, `kind = "cloud-provider"`                                                                                              |
| `cloudflare-browser-rendering` | `cloudflare` with `services = ["browser-rendering"]`                                          | `title = "Cloudflare Browser Rendering"`, `axis = "backing"`, `kind = "cloud-provider"`                                                                                             |
| `cloudflare-containers`        | `cloudflare` with `services = ["containers"]`                                                 | `title = "Cloudflare Containers"`, `axis = "deploy"`, `kind = "cloud-provider"`, `artifact = "container-image"`                                                                     |
| `cloudflare-d1`                | `cloudflare` with `services = ["d1"]`                                                         | `title = "Cloudflare D1"`, `axis = "backing"`, `kind = "cloud-provider"`                                                                                                            |
| `cloudflare-durable-objects`   | `cloudflare` with `services = ["durable-objects"]`                                            | `title = "Cloudflare Durable Objects"`, `axis = "backing"`, `kind = "cloud-provider"`                                                                                               |
| `cloudflare-email-service`     | `cloudflare` with `services = ["email-service"]`                                              | `title = "Cloudflare Email Service"`, `axis = "backing"`, `kind = "cloud-provider"`                                                                                                 |
| `cloudflare-hyperdrive`        | `cloudflare` with `services = ["hyperdrive"]`                                                 | `title = "Cloudflare Hyperdrive"`, `axis = "backing"`, `kind = "cloud-provider"`                                                                                                    |
| `cloudflare-images`            | `cloudflare` with `services = ["images"]`                                                     | `title = "Cloudflare Images"`, `axis = "backing"`, `kind = "cloud-provider"`                                                                                                        |
| `cloudflare-kv`                | `cloudflare` with `services = ["kv"]`                                                         | `title = "Cloudflare Workers KV"`, `axis = "backing"`, `kind = "cloud-provider"`                                                                                                    |
| `cloudflare-pipelines`         | `cloudflare` with `services = ["pipelines"]`                                                  | `title = "Cloudflare Pipelines"`, `axis = "backing"`, `kind = "cloud-provider"`                                                                                                     |
| `cloudflare-queues`            | `cloudflare` with `services = ["queues"]`                                                     | `title = "Cloudflare Queues"`, `axis = "backing"`, `kind = "cloud-provider"`                                                                                                        |
| `cloudflare-r2`                | `cloudflare` with `services = ["r2"]`                                                         | `title = "Cloudflare R2"`, `axis = "backing"`, `kind = "cloud-provider"`                                                                                                            |
| `cloudflare-realtime`          | `cloudflare` with `services = ["realtime"]`                                                   | `title = "Cloudflare Realtime"`, `axis = "backing"`, `kind = "cloud-provider"`                                                                                                      |
| `cloudflare-secrets-store`     | `cloudflare` with `services = ["secrets-store"]`                                              | `title = "Cloudflare Secrets Store"`, `axis = "backing"`, `kind = "cloud-provider"`                                                                                                 |
| `cloudflare-vectorize`         | `cloudflare` with `services = ["vectorize"]`                                                  | `title = "Cloudflare Vectorize"`, `axis = "backing"`, `kind = "cloud-provider"`                                                                                                     |
| `cloudflare-workers-ai`        | `cloudflare` with `services = ["workers-ai"]`                                                 | `title = "Cloudflare Workers AI"`, `axis = "backing"`, `kind = "cloud-provider"`                                                                                                    |
| `cloudflare-workers-ssr`       | `cloudflare` with `services = ["workers-ssr"]`                                                | `title = "Cloudflare Workers SSR"`, `axis = "deploy"`, `kind = "cloud-provider"`, `artifact = "worker-script"`                                                                      |
| `cloudflare-workers-static`    | `cloudflare` with `services = ["workers-static-assets"]`                                      | `title = "Cloudflare Workers Static Assets"`, `axis = "deploy"`, `kind = "cloud-provider"`, `artifact = "static-assets"`                                                            |
| `cloudflare-workflows`         | `cloudflare` with `services = ["workflows"]`                                                  | `title = "Cloudflare Workflows"`, `axis = "backing"`, `kind = "cloud-provider"`                                                                                                     |
| `cloudflare-zero-trust`        | `cloudflare` with `services = ["zero-trust-access"]`                                          | `title = "Cloudflare Zero Trust Access"`, `axis = "deploy"`, `kind = "cloud-provider"`, `artifact = "n/a"`                                                                          |
| `container-generic`            | `container-image`                                                                             | `title = "OCI image · any container host"`, `axis = "deploy"`, `kind = "deploy-target"`, `artifact = "container-image"`                                                             |
| `dart-flutter`                 | `flutter`                                                                                     | `title = "Dart · Flutter"`, `axis = "project"`, `kind = "app-framework"`, `platforms`: `mobile`, `tablet`, `desktop`, `auto`, and `os` for each platform                            |
| `datastore-postgres`           | `postgres`                                                                                    | `title = "PostgreSQL"`, `axis = "backing"`, `kind = "database"`                                                                                                                     |
| `gcp-cloud-run`                | `gcloud` with `services = ["cloud-run"]`                                                      | `title = "Google Cloud · Cloud Run · Artifact Registry"`, `axis = "deploy"`, `kind = "cloud-provider"`, `artifact = "container-image"`                                              |
| `gcp-cloud-sql`                | `gcloud` with `services = ["cloud-sql"]` and `firebase` with `services = ["auth", "storage"]` | `title = "Google Cloud · Cloud SQL"`, `axis = "backing"`, `kind = "cloud-provider"`                                                                                                 |
| `gcp-firebase`                 | `gcloud` and `firebase` with `services = ["auth", "firestore", "messaging", "storage"]`       | `title = "Google Cloud · Firebase"`, `axis = "backing"`, `kind = "cloud-provider"`                                                                                                  |
| `gcp-gke`                      | `gcloud` with `services = ["gke"]`                                                            | `title = "Google Cloud · GKE Autopilot · Artifact Registry"`, `axis = "deploy"`, `kind = "cloud-provider"`, `artifact = "container-image"`                                          |
| `github-actions`               | `github`                                                                                      | `title = "GitHub Actions"`, `axis = "cicd"`, `kind = "ci-system"`                                                                                                                   |
| `html`                         | `node` with `skills = ["html"]` and `pnpm`                                                    | `title = "HTML"`, `axis = "project"`, `kind = "language-bundle"`, `platforms`: `site`                                                                                               |
| `identity-oidc`                | `oidc`                                                                                        | `title = "OIDC issuer"`, `axis = "backing"`, `kind = "capability-provider"`                                                                                                         |
| `kotlin-compose`               | `kotlin` and `android` with `skills = ["compose"]`                                            | `title = "Kotlin · Compose"`, `axis = "project"`, `kind = "app-framework"`, `platforms`: `mobile`, `tablet`, `watch`, `tv`, `auto`, and `os` for each platform                      |
| `kotlin-library`               | `kotlin`                                                                                      | `title = "Kotlin · library"`, `axis = "project"`, `kind = "language-bundle"`, `platforms`: `packages`                                                                               |
| `npm-package`                  | `node` with `skills = ["npm-registry"]`                                                       | `title = "Package registry · npm"`, `axis = "deploy"`, `kind = "deploy-target"`, `artifact = "npm-package"`                                                                         |
| `observability-otel-lgtm`      | `otel-lgtm`                                                                                   | `title = "OpenTelemetry · Grafana OTel-LGTM"`, `axis = "backing"`, `kind = "capability-provider"`                                                                                   |
| `orchestration-temporal`       | `temporal`                                                                                    | `title = "Temporal"`, `axis = "backing"`, `kind = "capability-provider"`                                                                                                            |
| `plain-css`                    | `node` with `skills = ["plain-css"]`                                                          | `title = "Plain CSS"`, `axis = "stylesheet"`, `kind = "stylesheet"`                                                                                                                 |
| `pnpm-turbo`                   | `pnpm` and `node` with `skills = ["turbo"]`                                                   | `title = "pnpm · Turborepo"`, `axis = "repo"`, `kind = "workspace"`                                                                                                                 |
| `pnpm-workspace`               | `pnpm`                                                                                        | `title = "pnpm · workspace"`, `axis = "repo"`, `kind = "workspace"`                                                                                                                 |
| `secrets-fnox`                 | `fnox`                                                                                        | `title = "fnox"`, `axis = "backing"`, `kind = "capability-provider"`                                                                                                                |
| `stylex`                       | `node` with `skills = ["stylex"]`                                                             | `title = "StyleX"`, `axis = "stylesheet"`, `kind = "stylesheet"`                                                                                                                    |
| `swift-package`                | `swift`                                                                                       | `title = "Swift · package"`, `axis = "project"`, `kind = "language-bundle"`, `platforms`: `packages`                                                                                |
| `swift-swiftui`                | `swift` with `skills = ["swiftui"]`                                                           | `title = "Swift · SwiftUI"`, `axis = "project"`, `kind = "app-framework"`, `platforms`: `mobile`, `tablet`, `desktop`, `auto`, `watch`, `tv`, `spatial`, and `os` for each platform |
| `tailwindcss`                  | `node` with `skills = ["tailwindcss"]`                                                        | `title = "Tailwind CSS"`, `axis = "stylesheet"`, `kind = "stylesheet"`                                                                                                              |
| `typescript-cloudflare-agents` | `node` with `skills = ["effect"]`, `pnpm` and `cloudflare` with `services = ["agents"]`       | `title = "TypeScript · Cloudflare Agents · Effect"`, `axis = "project"`, `kind = "language-bundle"`, `platforms`: `service`                                                         |
| `typescript-effect`            | `node` with `skills = ["effect"]` and `pnpm`                                                  | `title = "TypeScript · Effect"`, `axis = "project"`, `kind = "language-bundle"`, `platforms`: `packages`                                                                            |
| `typescript-effect-cli`        | `node` with `skills = ["effect"]` and `pnpm`                                                  | `title = "TypeScript · Effect CLI"`, `axis = "project"`, `kind = "language-bundle"`, `platforms`: `cli`                                                                             |
| `typescript-effect-hono`       | `node` with `skills = ["effect", "hono"]` and `pnpm`                                          | `title = "TypeScript · Hono · Effect"`, `axis = "project"`, `kind = "language-bundle"`, `platforms`: `service`                                                                      |
| `typescript-effect-temporal`   | `node` with `skills = ["effect"]`, `pnpm` and `temporal`                                      | `title = "TypeScript · Temporal · Effect"`, `axis = "project"`, `kind = "language-bundle"`, `platforms`: `worker`                                                                   |
| `typescript-hono-refine`       | `node` with `skills = ["effect", "hono", "react", "refine"]` and `pnpm`                       | `title = "TypeScript · Hono + Effect · React + Refine"`, `axis = "project"`, `kind = "language-bundle"`, `platforms`: `service`, `webapp`                                           |
| `typescript-parseargs-cli`     | `node` and `pnpm`                                                                             | `title = "TypeScript · parseArgs CLI"`, `axis = "project"`, `kind = "language-bundle"`, `platforms`: `cli`                                                                          |
| `typescript-pulumi`            | `node`, `pnpm` and `pulumi`                                                                   | `title = "TypeScript · Pulumi"`, `axis = "project"`, `kind = "language-bundle"`, `platforms`: `iac`                                                                                 |

The labels are facts about the stack for a reader of the catalog, for example a
plugin. `bootstrap catalog --json` gives them, and the engine does not use them.
Each pack replaces the bundle of stackgen with the same name, except
`secrets-fnox` (`fnox`), `datastore-postgres` (`postgres`), `identity-oidc`
(`oidc`), `observability-otel-lgtm` (`otel-lgtm`) and `orchestration-temporal`
(`temporal`), because a tool has the old name. The bundle `bun` has no pack.
Some packs have equal members and different labels, for example `astro-csr`
and `astro-ssg`.

## When a pack is relevant

A pack is relevant when the repository uses the stack of its `title`:

- A project pack (`axis = "project"`): the language and the framework of a
  project, for example a `package.json` with `astro` (`astro-*`), `effect`
  (`typescript-effect*`) or `hono` (`typescript-effect-hono`), a
  `pubspec.yaml` (`dart-flutter`), a Gradle build (`kotlin-*`,
  `android-library`), a `Package.swift` or an Xcode project (`swift-*`), a
  Pulumi project (`typescript-pulumi`), or a Claude Code plugin
  (`claude-code-plugin`).
- A workspace pack (`axis = "repo"`): a pnpm workspace (`pnpm-workspace`), and
  Turborepo with it (`pnpm-turbo`).
- A stylesheet pack (`axis = "stylesheet"`): Tailwind CSS, StyleX or plain CSS.
- A backing or deploy pack: a binding or a service of the provider in the
  config of the repository, for example a D1 binding (`cloudflare-d1`), a Cloud
  Run service (`gcp-cloud-run`) or `firebase.json` (`gcp-firebase`), or a
  product that the user selects, for example PostgreSQL
  (`datastore-postgres`), an OIDC issuer (`identity-oidc`) or Temporal
  (`orchestration-temporal`).
- `github-actions`: the repository has `.github/workflows`.
- `secrets-fnox`: the repository keeps its secrets with fnox.

No stack pack is necessary. Ask the user before you add one.

## What a pack adds

`bootstrap add pack <pack>` writes a `[tools.<name>]` table for each member, and
the values of the pack. The values also go to a member that the repository
already selects: an item goes at the end of its list, and the other items stay.
The values file keeps no record of the pack. The rules are in
[`docs/design/packs.md`](../../design/packs.md).

The tool files are in [`../tools/`](../tools/), one for each member. The
`depends` of the members add more tools: for example `cloudflare` and
`firebase` add `node`, `gcloud` adds `python`, `flutter` adds `android`, and
`android` adds `java` and `kotlin`.

The skills of the members also need the `claude` tool with `skills = true`.
Only `claude-code-plugin` adds `claude`.

## Environments

Each tool of a pack gets the `env` of its table, else its own `default_envs`,
limited by `environments` of the values file.

## Questions

None. A pack with the member `pnpm` adds that package manager. A repository
that uses `aube` must leave out that member, because a repository selects one
package manager:

```bash
bootstrap add pack typescript-effect --exclude pnpm
```

`audit-store-d1` and `audit-store-postgres` give the answer `datastore` of
`audit-store`, so `add pack` asks no question.

## Adapt to the repository

Do the items in "Adapt to the repository" and "Migration" of each tool file
of the pack.
