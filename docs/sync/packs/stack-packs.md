# The stack packs

The packs of `repo/packs.toml` that add the tools and the values of one stack.
They share this file. The `base` pack has its own file, [`base.md`](base.md).

| Pack                           | Members                                                                                       | Labels                                                                                                                                                                                  |
| ------------------------------ | --------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `android-library`              | `kotlin` and `android`                                                                        | `title = "android-library"`, `axis = "project"`, `kind = "language-bundle"`, `platforms`: `packages`                                                                                    |
| `audit-store-d1`               | `audit-store` with `datastore = "d1"`                                                         | `title = "audit-store (d1)"`, `axis = "backing"`, `kind = "capability-provider"`                                                                                                        |
| `audit-store-postgres`         | `audit-store` with `datastore = "postgres"`                                                   | `title = "audit-store (postgres)"`, `axis = "backing"`, `kind = "capability-provider"`                                                                                                  |
| `ci-github-actions`            | `github`                                                                                      | `title = "ci (github-actions)"`, `axis = "cicd"`, `kind = "ci-system"`                                                                                                                  |
| `ci-gitlab`                    | `gitlab`                                                                                      | `title = "ci (gitlab)"`, `axis = "cicd"`, `kind = "ci-system"`                                                                                                                          |
| `client-site-astro`            | `node` with `skills = ["astro", "react"]` and `pnpm`                                          | `title = "client-site (astro)"`, `axis = "project"`, `kind = "language-bundle"`, `platforms`: `site`                                                                                    |
| `cloudflare-ai-gateway`        | `cloudflare` with `services = ["ai-gateway"]`                                                 | `title = "cloudflare (ai-gateway)"`, `axis = "backing"`, `kind = "cloud-provider"`                                                                                                      |
| `cloudflare-ai-search`         | `cloudflare` with `services = ["ai-search"]`                                                  | `title = "cloudflare (ai-search)"`, `axis = "backing"`, `kind = "cloud-provider"`                                                                                                       |
| `cloudflare-analytics-engine`  | `cloudflare` with `services = ["analytics-engine"]`                                           | `title = "cloudflare (analytics-engine)"`, `axis = "backing"`, `kind = "cloud-provider"`                                                                                                |
| `cloudflare-browser-rendering` | `cloudflare` with `services = ["browser-rendering"]`                                          | `title = "cloudflare (browser-rendering)"`, `axis = "backing"`, `kind = "cloud-provider"`                                                                                               |
| `cloudflare-containers`        | `cloudflare` with `services = ["containers"]`                                                 | `title = "cloudflare (containers)"`, `axis = "deploy"`, `kind = "cloud-provider"`, `artifact = "container-image"`                                                                       |
| `cloudflare-d1`                | `cloudflare` with `services = ["d1"]`                                                         | `title = "cloudflare (d1)"`, `axis = "backing"`, `kind = "cloud-provider"`                                                                                                              |
| `cloudflare-durable-objects`   | `cloudflare` with `services = ["durable-objects"]`                                            | `title = "cloudflare (durable-objects)"`, `axis = "backing"`, `kind = "cloud-provider"`                                                                                                 |
| `cloudflare-email-service`     | `cloudflare` with `services = ["email-service"]`                                              | `title = "cloudflare (email-service)"`, `axis = "backing"`, `kind = "cloud-provider"`                                                                                                   |
| `cloudflare-hyperdrive`        | `cloudflare` with `services = ["hyperdrive"]`                                                 | `title = "cloudflare (hyperdrive)"`, `axis = "backing"`, `kind = "cloud-provider"`                                                                                                      |
| `cloudflare-images`            | `cloudflare` with `services = ["images"]`                                                     | `title = "cloudflare (images)"`, `axis = "backing"`, `kind = "cloud-provider"`                                                                                                          |
| `cloudflare-kv`                | `cloudflare` with `services = ["kv"]`                                                         | `title = "cloudflare (kv)"`, `axis = "backing"`, `kind = "cloud-provider"`                                                                                                              |
| `cloudflare-pipelines`         | `cloudflare` with `services = ["pipelines"]`                                                  | `title = "cloudflare (pipelines)"`, `axis = "backing"`, `kind = "cloud-provider"`                                                                                                       |
| `cloudflare-queues`            | `cloudflare` with `services = ["queues"]`                                                     | `title = "cloudflare (queues)"`, `axis = "backing"`, `kind = "cloud-provider"`                                                                                                          |
| `cloudflare-r2`                | `cloudflare` with `services = ["r2"]`                                                         | `title = "cloudflare (r2)"`, `axis = "backing"`, `kind = "cloud-provider"`                                                                                                              |
| `cloudflare-realtime`          | `cloudflare` with `services = ["realtime"]`                                                   | `title = "cloudflare (realtime)"`, `axis = "backing"`, `kind = "cloud-provider"`                                                                                                        |
| `cloudflare-secrets-store`     | `cloudflare` with `services = ["secrets-store"]`                                              | `title = "cloudflare (secrets-store)"`, `axis = "backing"`, `kind = "cloud-provider"`                                                                                                   |
| `cloudflare-vectorize`         | `cloudflare` with `services = ["vectorize"]`                                                  | `title = "cloudflare (vectorize)"`, `axis = "backing"`, `kind = "cloud-provider"`                                                                                                       |
| `cloudflare-workers-ai`        | `cloudflare` with `services = ["workers-ai"]`                                                 | `title = "cloudflare (workers-ai)"`, `axis = "backing"`, `kind = "cloud-provider"`                                                                                                      |
| `cloudflare-workers-ssr`       | `cloudflare` with `services = ["workers-ssr"]`                                                | `title = "cloudflare (workers-ssr)"`, `axis = "deploy"`, `kind = "cloud-provider"`, `artifact = "worker-script"`                                                                        |
| `cloudflare-workers-static`    | `cloudflare` with `services = ["workers-static-assets"]`                                      | `title = "cloudflare (workers-static)"`, `axis = "deploy"`, `kind = "cloud-provider"`, `artifact = "static-assets"`                                                                     |
| `cloudflare-workflows`         | `cloudflare` with `services = ["workflows"]`                                                  | `title = "cloudflare (workflows)"`, `axis = "backing"`, `kind = "cloud-provider"`                                                                                                       |
| `cloudflare-zero-trust`        | `cloudflare` with `services = ["zero-trust-access"]`                                          | `title = "cloudflare (zero-trust)"`, `axis = "deploy"`, `kind = "cloud-provider"`, `artifact = "n/a"`                                                                                   |
| `container-apko`               | `apko`, `melange`, `cosign` and `crane`                                                       | `title = "container (apko)"`, `axis = "deploy"`, `kind = "deploy-target"`, `artifact = "container-image"`                                                                               |
| `container-generic`            | `container-image`                                                                             | `title = "container (generic)"`, `axis = "deploy"`, `kind = "deploy-target"`, `artifact = "container-image"`                                                                            |
| `css-plain`                    | `node` with `skills = ["plain-css"]`                                                          | `title = "css (plain)"`, `axis = "stylesheet"`, `kind = "stylesheet"`                                                                                                                   |
| `css-stylex`                   | `node` with `skills = ["stylex"]`                                                             | `title = "css (stylex)"`, `axis = "stylesheet"`, `kind = "stylesheet"`                                                                                                                  |
| `css-tailwindcss`              | `node` with `skills = ["tailwindcss"]`                                                        | `title = "css (tailwindcss)"`, `axis = "stylesheet"`, `kind = "stylesheet"`                                                                                                             |
| `datastore-postgres`           | `postgres`                                                                                    | `title = "datastore (postgres)"`, `axis = "backing"`, `kind = "database"`                                                                                                               |
| `flutter-mobile`               | `flutter`                                                                                     | `title = "flutter (mobile)"`, `axis = "project"`, `kind = "app-framework"`, `platforms`: `mobile`, `tablet`, `auto`, and `os` for each platform                                         |
| `gcp-cloud-run`                | `gcloud` with `services = ["cloud-run"]`                                                      | `title = "gcp (cloud-run)"`, `axis = "deploy"`, `kind = "cloud-provider"`, `artifact = "container-image"`                                                                               |
| `gcp-cloud-sql`                | `gcloud` with `services = ["cloud-sql"]` and `firebase` with `services = ["auth", "storage"]` | `title = "gcp (cloud-sql)"`, `axis = "backing"`, `kind = "cloud-provider"`                                                                                                              |
| `gcp-firebase`                 | `gcloud` and `firebase` with `services = ["auth", "firestore", "messaging", "storage"]`       | `title = "gcp (firebase)"`, `axis = "backing"`, `kind = "cloud-provider"`                                                                                                               |
| `gcp-gke`                      | `gcloud` with `services = ["gke"]`                                                            | `title = "gcp (gke)"`, `axis = "deploy"`, `kind = "cloud-provider"`, `artifact = "container-image"`                                                                                     |
| `go-cli-bubbletea`             | `go`                                                                                          | `title = "go-cli (bubbletea)"`, `axis = "project"`, `kind = "language-bundle"`, `platforms`: `cli`                                                                                      |
| `hybrid-site-astro`            | `node` with `skills = ["astro", "effect", "react"]` and `pnpm`                                | `title = "hybrid-site (astro)"`, `axis = "project"`, `kind = "language-bundle"`, `platforms`: `site`                                                                                    |
| `iac-pulumi`                   | `node`, `pnpm` and `pulumi`                                                                   | `title = "iac (pulumi)"`, `axis = "project"`, `kind = "language-bundle"`, `platforms`: `iac`                                                                                            |
| `identity-oidc`                | `oidc`                                                                                        | `title = "identity (oidc)"`, `axis = "backing"`, `kind = "capability-provider"`                                                                                                         |
| `kotlin-app-compose`           | `kotlin` and `android` with `skills = ["compose"]`                                            | `title = "kotlin-app (compose)"`, `axis = "project"`, `kind = "app-framework"`, `platforms`: `mobile`, `tablet`, `watch`, `tv`, `auto`, and `os` for each platform                      |
| `kotlin-library`               | `kotlin`                                                                                      | `title = "kotlin-library"`, `axis = "project"`, `kind = "language-bundle"`, `platforms`: `packages`                                                                                     |
| `observability-otel-lgtm`      | `otel-lgtm`                                                                                   | `title = "observability (otel-lgtm)"`, `axis = "backing"`, `kind = "capability-provider"`                                                                                               |
| `orchestration-temporal`       | `temporal`                                                                                    | `title = "orchestration (temporal)"`, `axis = "backing"`, `kind = "capability-provider"`                                                                                                |
| `package-npm`                  | `node` with `skills = ["npm-registry"]`                                                       | `title = "package (npm)"`, `axis = "deploy"`, `kind = "deploy-target"`, `artifact = "npm-package"`                                                                                      |
| `plugin-claude-code`           | `claude`                                                                                      | `title = "plugin (claude-code)"`, `axis = "project"`, `kind = "language-bundle"`, `platforms`: `plugin`                                                                                 |
| `python-cli`                   | `python`                                                                                      | `title = "python-cli"`, `axis = "project"`, `kind = "language-bundle"`, `platforms`: `cli`                                                                                              |
| `rust-cli`                     | `rust`                                                                                        | `title = "rust-cli"`, `axis = "project"`, `kind = "language-bundle"`, `platforms`: `cli`                                                                                                |
| `secrets-fnox`                 | `fnox`                                                                                        | `title = "secrets (fnox)"`, `axis = "backing"`, `kind = "capability-provider"`                                                                                                          |
| `server-site-astro`            | `node` with `skills = ["astro", "effect", "react"]` and `pnpm`                                | `title = "server-site (astro)"`, `axis = "project"`, `kind = "language-bundle"`, `platforms`: `site`                                                                                    |
| `static-site-astro`            | `node` with `skills = ["astro", "react"]` and `pnpm`                                          | `title = "static-site (astro)"`, `axis = "project"`, `kind = "language-bundle"`, `default = true`, `platforms`: `site`                                                                  |
| `static-site-html`             | `node` with `skills = ["html"]` and `pnpm`                                                    | `title = "static-site (html)"`, `axis = "project"`, `kind = "language-bundle"`, `platforms`: `site`                                                                                     |
| `static-site-zola`             | `rust`                                                                                        | `title = "static-site (zola)"`, `axis = "project"`, `kind = "language-bundle"`, `platforms`: `site`                                                                                     |
| `swift-app-swiftui`            | `swift` with `skills = ["swiftui"]`                                                           | `title = "swift-app (swiftui)"`, `axis = "project"`, `kind = "app-framework"`, `platforms`: `mobile`, `tablet`, `desktop`, `auto`, `watch`, `tv`, `spatial`, and `os` for each platform |
| `swift-library`                | `swift`                                                                                       | `title = "swift-library"`, `axis = "project"`, `kind = "language-bundle"`, `platforms`: `packages`                                                                                      |
| `typescript-agent-cloudflare`  | `node` with `skills = ["effect"]`, `pnpm` and `cloudflare` with `services = ["agents"]`       | `title = "typescript-agent (cloudflare)"`, `axis = "project"`, `kind = "language-bundle"`, `platforms`: `service`                                                                       |
| `typescript-cli-effect`        | `node` with `skills = ["effect"]` and `pnpm`                                                  | `title = "typescript-cli (effect)"`, `axis = "project"`, `kind = "language-bundle"`, `platforms`: `cli`                                                                                 |
| `typescript-cli-parseargs`     | `node` and `pnpm`                                                                             | `title = "typescript-cli (parseargs)"`, `axis = "project"`, `kind = "language-bundle"`, `platforms`: `cli`                                                                              |
| `typescript-library-effect`    | `node` with `skills = ["effect"]` and `pnpm`                                                  | `title = "typescript-library (effect)"`, `axis = "project"`, `kind = "language-bundle"`, `platforms`: `packages`                                                                        |
| `typescript-service-effect`    | `node` with `skills = ["effect"]` and `pnpm`                                                  | `title = "typescript-service (effect)"`, `axis = "project"`, `kind = "language-bundle"`, `platforms`: `service`                                                                         |
| `typescript-service-hono`      | `node` with `skills = ["effect", "hono"]` and `pnpm`                                          | `title = "typescript-service (hono)"`, `axis = "project"`, `kind = "language-bundle"`, `platforms`: `service`                                                                           |
| `typescript-webapp-refine`     | `node` with `skills = ["effect", "hono", "react", "refine"]` and `pnpm`                       | `title = "typescript-webapp (refine)"`, `axis = "project"`, `kind = "language-bundle"`, `platforms`: `service`, `webapp`                                                                |
| `typescript-worker-temporal`   | `node` with `skills = ["effect"]`, `pnpm` and `temporal`                                      | `title = "typescript-worker (temporal)"`, `axis = "project"`, `kind = "language-bundle"`, `platforms`: `worker`                                                                         |
| `workspace-pnpm`               | `pnpm`                                                                                        | `title = "workspace (pnpm)"`, `axis = "repo"`, `kind = "workspace"`                                                                                                                     |
| `workspace-turbo`              | `pnpm` and `node` with `skills = ["turbo"]`                                                   | `title = "workspace (turbo)"`, `axis = "repo"`, `kind = "workspace"`                                                                                                                    |

The labels are facts about the stack for a reader of the catalog, for example a
plugin. `bootstrap catalog --json` gives them, and the engine does not use them.
The label `title` is the shown name of the pack, by the convention of
[`docs/design/packs.md`](../../design/packs.md) ("The stack packs"). The table
of the bundles in [`../stackgen.md`](../stackgen.md) gives the pack that
replaces each bundle of stackgen. Some packs have equal members and different
labels, for example `client-site-astro` and `static-site-astro`.

## When a pack is relevant

A pack is relevant when the repository uses the stack of its `title`:

- A project pack (`axis = "project"`): the language and the framework of a
  project, for example a `package.json` with `astro` (`client-site-astro`,
  `hybrid-site-astro`, `server-site-astro`, `static-site-astro`), `effect`
  (`typescript-library-effect`, `typescript-cli-effect`,
  `typescript-service-effect`) or `hono` (`typescript-service-hono`), a
  `pubspec.yaml` (`flutter-mobile`), a Gradle build (`kotlin-*`,
  `android-library`), a `Package.swift` or an Xcode project (`swift-*`), a
  Pulumi project (`iac-pulumi`), or a Claude Code plugin
  (`plugin-claude-code`).
- `typescript-service-effect`: an HTTP service with the `HttpApi` of Effect and
  without Hono.
- `go-cli-bubbletea`: a `go.mod` with a command line program that uses Bubble
  Tea.
- `rust-cli`: a `Cargo.toml` with a command line program.
- `python-cli`: a `pyproject.toml` with a command line program.
- `static-site-zola`: a `config.toml` of Zola.
- A workspace pack (`axis = "repo"`): a pnpm workspace (`workspace-pnpm`), and
  Turborepo with it (`workspace-turbo`).
- A stylesheet pack (`axis = "stylesheet"`): Tailwind CSS, StyleX or plain CSS.
- A backing or deploy pack: a binding or a service of the provider in the
  config of the repository, for example a D1 binding (`cloudflare-d1`), a Cloud
  Run service (`gcp-cloud-run`) or `firebase.json` (`gcp-firebase`), or a
  product that the user selects, for example PostgreSQL
  (`datastore-postgres`), an OIDC issuer (`identity-oidc`) or Temporal
  (`orchestration-temporal`).
- `container-apko`: an apko config, which builds an image from apk packages.
- `ci-github-actions`: the repository has `.github/workflows`.
- `ci-gitlab`: the repository has `.gitlab-ci.yml`.
- `secrets-fnox`: the repository keeps its secrets with fnox.

No stack pack is necessary. Ask the user before you add one, and ask for its
projects.

## What a pack adds

`bootstrap add pack <pack> --project <name>` writes a `[tools.<name>]` table for
each member, and
the values of the pack. The values also go to a member that the repository
already selects: an item goes at the end of its list, and the other items stay.

The command also records the pack in `packs` of `[projects.<name>]` of
`repo.toml`. `--project` is mandatory, and it can repeat. The table of the
project must exist. A pack of the whole repository, for example
`ci-github-actions` or `workspace-pnpm`, goes on the project of the root: see
"The project of the root" in step 5 of [`../index.md`](../index.md). The rules
are in
[`docs/design/packs.md`](../../design/packs.md).

The tool files are in [`../tools/`](../tools/), one for each member. The
`depends` of the members add more tools: for example `cloudflare` and
`firebase` add `node`, `gcloud` adds `python`, `flutter` adds `android`, and
`android` adds `java` and `kotlin`.

The skills of the members also need the `claude` tool with `skills = true`.
Only `plugin-claude-code` adds `claude`.

## Environments

Each tool of a pack gets the `env` of its table, else its own `default_envs`,
limited by `environments` of the values file.

## Questions

None. A pack with the member `pnpm` adds that package manager. A repository
that uses `aube` must leave out that member, because a repository selects one
package manager:

```bash
bootstrap add pack typescript-library-effect --exclude pnpm --project <name>
```

`audit-store-d1` and `audit-store-postgres` give the answer `datastore` of
`audit-store`, so `add pack` asks no question.

## Adapt to the repository

Do the items in "Adapt to the repository" and "Migration" of each tool file
of the pack.
