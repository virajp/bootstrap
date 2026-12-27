# Move a repository from stackgen to the packs of bootstrap

These instructions are for an AI agent that works in a consumer repository
that the stackgen plugin shaped: the repository has
`.claude/stackgen/lock.yaml`. bootstrap now owns the stack knowledge: each
skill of a stackgen pack is a skill of a bootstrap tool, and each stackgen
bundle is a pack of `repo/packs.toml`. Run this prompt one time in each such
repository, after the release of the new vwf. The work lands as one merge of
one work branch.

In this file, "the clone" is a clone of `bootstrap`, as step 1 of "How a plugin
uses this file" of [`vwf.md`](vwf.md) makes it. "The lockfile" is
`.claude/stackgen/lock.yaml`. A "row" is one item of `entries:` of the
lockfile, with its `path`, `slug`, `component`, `source` and `hash`.

## Before you start

`bootstrap add pack --project` needs `bootstrap` 8.0.0 or newer
(`bootstrap --version`). With an older one, stop, and tell the user to update
it.

Do these checks first. If a check stops, change nothing, and tell the user.

| Condition                                                                                                | Message                                                                               |
| -------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------- |
| The repository has no `.claude/stackgen/lock.yaml`.                                                      | stackgen did not shape this repository. Nothing to move.                              |
| The installed vwf is not the release that reads `bootstrap` directly. Ask the user when you cannot tell. | Install the new vwf first: its `/vwf:setup` takes over the generated skills (step 6). |
| The repository has no `.config/bootstrap/`, or `bootstrap check` does not exit 0.                        | Adopt `bootstrap` first, or bring it up to date: see [`index.md`](index.md).          |
| `git status --porcelain` is not empty.                                                                   | The tree has changes that are not committed. Commit them or remove them first.        |

Then open a work branch from the default branch with the `git-workflow` skill,
or with `mise run git:worktree:create <branch>`. Do each step below on that
branch.

Ask the user whether you can commit on that branch. Without a yes, ask the user
to commit at each place that tells you to commit, and wait.

## The table

Each row of the lockfile gets its result from the `component` of the row and
from these tables. A pack row has the source `pack/<type>/<slug>@<version>`,
and its component is `<type>/<slug>`.

### The 52 packs of `stackgen-v9.0.0`

"Tool and value" is what the repository selects in step 5. "Files of the row"
are the paths that stackgen wrote for the pack; `<id>` is a project of the
repository. "The file of bootstrap" is the file that the sync writes in place
of the old file, and its skill gets the own rules of step 2. Step 3 deletes
the old files below `.claude/`.

| Component of the row                       | Tool and value                                        | Files of the row                                                                                                       | The file of bootstrap                                                                                        |
| ------------------------------------------ | ----------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------ |
| `app-framework/compose`                    | `android`, `skills` gets `compose`                    | `.claude/skills/compose/`, `.claude/skills/ux-gate/`                                                                   | `.claude/skills/compose/`; `ux-gate`: delete, no replacement                                                 |
| `app-framework/flutter`                    | `flutter`                                             | `.claude/skills/flutter/`, `.claude/skills/flutter-android/`, `.claude/skills/flutter-ios/`, `.claude/skills/ux-gate/` | `.claude/skills/flutter/` (also for `flutter-android` and `flutter-ios`); `ux-gate`: delete, no replacement  |
| `app-framework/swiftui`                    | `swift`, `skills` gets `swiftui`                      | `.claude/skills/swiftui/`, `.claude/skills/ux-gate/`                                                                   | `.claude/skills/swiftui/`; `ux-gate`: delete, no replacement                                                 |
| `capability-provider/audit-store-d1`       | `audit-store`, `datastore = "d1"`                     | `.claude/skills/audit-store-d1/`                                                                                       | `.claude/skills/audit-store/`                                                                                |
| `capability-provider/audit-store-postgres` | `audit-store`, `datastore = "postgres"`               | `.claude/skills/audit-store-postgres/`                                                                                 | `.claude/skills/audit-store/`                                                                                |
| `capability-provider/fnox`                 | `fnox`                                                | `.claude/skills/fnox/`                                                                                                 | `.claude/skills/fnox/`                                                                                       |
| `capability-provider/oidc`                 | `oidc`                                                | `.claude/skills/oidc/`                                                                                                 | `.claude/skills/oidc/`                                                                                       |
| `capability-provider/otel-lgtm`            | `otel-lgtm`                                           | `.claude/skills/otel-lgtm/`                                                                                            | `.claude/skills/otel-lgtm/`                                                                                  |
| `capability-provider/temporal`             | `temporal`                                            | `.claude/skills/temporal/`                                                                                             | `.claude/skills/temporal/`                                                                                   |
| `ci-system/github-actions`                 | `github`                                              | `.claude/skills/github-actions/`                                                                                       | `.claude/skills/github-actions/`                                                                             |
| `cloud-provider/cloudflare`                | `cloudflare`                                          | `.claude/skills/cloudflare/`                                                                                           | `.claude/skills/cloudflare/`                                                                                 |
| `cloud-provider/gcp`                       | `gcloud`                                              | `.claude/skills/gcp/`                                                                                                  | `.claude/skills/gcloud/`                                                                                     |
| `cloud-service/ai-gateway`                 | `cloudflare`, `services` gets `ai-gateway`            | `.claude/skills/cloudflare-ai-gateway/`                                                                                | `.claude/skills/cloudflare/references/ai-gateway.md`                                                         |
| `cloud-service/ai-search`                  | `cloudflare`, `services` gets `ai-search`             | `.claude/skills/cloudflare-ai-search/`                                                                                 | `.claude/skills/cloudflare/references/ai-search.md`                                                          |
| `cloud-service/analytics-engine`           | `cloudflare`, `services` gets `analytics-engine`      | `.claude/skills/cloudflare-analytics-engine/`                                                                          | `.claude/skills/cloudflare/references/analytics-engine.md`                                                   |
| `cloud-service/browser-rendering`          | `cloudflare`, `services` gets `browser-rendering`     | `.claude/skills/cloudflare-browser-rendering/`                                                                         | `.claude/skills/cloudflare/references/browser-rendering.md`                                                  |
| `cloud-service/cloud-run`                  | `gcloud`, `services` gets `cloud-run`                 | `.claude/skills/gcp-cloud-run/`                                                                                        | `.claude/skills/gcloud/references/cloud-run.md`                                                              |
| `cloud-service/cloud-sql`                  | `gcloud`, `services` gets `cloud-sql`                 | `.claude/skills/gcp-cloud-sql/`                                                                                        | `.claude/skills/gcloud/references/cloud-sql.md`                                                              |
| `cloud-service/containers`                 | `cloudflare`, `services` gets `containers`            | `.claude/skills/cloudflare-containers/`, `wrangler.jsonc`, `.config/mise/tasks/p/<id>/deploy.py`                       | `.claude/skills/cloudflare/references/containers.md`; `wrangler.jsonc` and the task stay (step 3)            |
| `cloud-service/d1`                         | `cloudflare`, `services` gets `d1`                    | `.claude/skills/cloudflare-d1/`                                                                                        | `.claude/skills/cloudflare/references/d1.md`                                                                 |
| `cloud-service/durable-objects`            | `cloudflare`, `services` gets `durable-objects`       | `.claude/skills/cloudflare-durable-objects/`                                                                           | `.claude/skills/cloudflare/references/durable-objects.md`                                                    |
| `cloud-service/email-service`              | `cloudflare`, `services` gets `email-service`         | `.claude/skills/cloudflare-email/`                                                                                     | `.claude/skills/cloudflare/references/email-service.md`                                                      |
| `cloud-service/firebase-auth`              | `firebase`, `services` gets `auth`                    | `.claude/skills/gcp-firebase-auth/`                                                                                    | `.claude/skills/firebase/references/auth.md`                                                                 |
| `cloud-service/firebase-messaging`         | `firebase`, `services` gets `messaging`               | `.claude/skills/gcp-firebase-messaging/`                                                                               | `.claude/skills/firebase/references/messaging.md`                                                            |
| `cloud-service/firebase-storage`           | `firebase`, `services` gets `storage`                 | `.claude/skills/gcp-firebase-storage/`                                                                                 | `.claude/skills/firebase/references/storage.md`                                                              |
| `cloud-service/firestore`                  | `firebase`, `services` gets `firestore`               | `.claude/skills/gcp-firestore/`                                                                                        | `.claude/skills/firebase/references/firestore.md`                                                            |
| `cloud-service/gke`                        | `gcloud`, `services` gets `gke`                       | `.claude/skills/gcp-gke/`                                                                                              | `.claude/skills/gcloud/references/gke.md`                                                                    |
| `cloud-service/hyperdrive`                 | `cloudflare`, `services` gets `hyperdrive`            | `.claude/skills/cloudflare-hyperdrive/`                                                                                | `.claude/skills/cloudflare/references/hyperdrive.md`                                                         |
| `cloud-service/images`                     | `cloudflare`, `services` gets `images`                | `.claude/skills/cloudflare-images/`                                                                                    | `.claude/skills/cloudflare/references/images.md`                                                             |
| `cloud-service/kv`                         | `cloudflare`, `services` gets `kv`                    | `.claude/skills/cloudflare-kv/`                                                                                        | `.claude/skills/cloudflare/references/kv.md`                                                                 |
| `cloud-service/pipelines`                  | `cloudflare`, `services` gets `pipelines`             | `.claude/skills/cloudflare-pipelines/`                                                                                 | `.claude/skills/cloudflare/references/pipelines.md`                                                          |
| `cloud-service/queues`                     | `cloudflare`, `services` gets `queues`                | `.claude/skills/cloudflare-queues/`                                                                                    | `.claude/skills/cloudflare/references/queues.md`                                                             |
| `cloud-service/r2`                         | `cloudflare`, `services` gets `r2`                    | `.claude/skills/cloudflare-r2/`                                                                                        | `.claude/skills/cloudflare/references/r2.md`                                                                 |
| `cloud-service/realtime`                   | `cloudflare`, `services` gets `realtime`              | `.claude/skills/cloudflare-realtime/`                                                                                  | `.claude/skills/cloudflare/references/realtime.md`                                                           |
| `cloud-service/secrets-store`              | `cloudflare`, `services` gets `secrets-store`         | `.claude/skills/cloudflare-secrets-store/`                                                                             | `.claude/skills/cloudflare/references/secrets-store.md`                                                      |
| `cloud-service/vectorize`                  | `cloudflare`, `services` gets `vectorize`             | `.claude/skills/cloudflare-vectorize/`                                                                                 | `.claude/skills/cloudflare/references/vectorize.md`                                                          |
| `cloud-service/workers-ai`                 | `cloudflare`, `services` gets `workers-ai`            | `.claude/skills/cloudflare-workers-ai/`                                                                                | `.claude/skills/cloudflare/references/workers-ai.md`                                                         |
| `cloud-service/workers-ssr`                | `cloudflare`, `services` gets `workers-ssr`           | `.claude/skills/workers-ssr/`, `wrangler.jsonc`, `.config/mise/tasks/p/<id>/deploy.py`                                 | `.claude/skills/cloudflare/references/workers-ssr.md`; `wrangler.jsonc` and the task stay (step 3)           |
| `cloud-service/workers-static-assets`      | `cloudflare`, `services` gets `workers-static-assets` | `.claude/skills/workers-static-assets/`, `wrangler.jsonc`, `.config/mise/tasks/p/<id>/deploy.py`                       | `.claude/skills/cloudflare/references/workers-static-assets.md`; `wrangler.jsonc` and the task stay (step 3) |
| `cloud-service/workflows`                  | `cloudflare`, `services` gets `workflows`             | `.claude/skills/cloudflare-workflows/`                                                                                 | `.claude/skills/cloudflare/references/workflows.md`                                                          |
| `cloud-service/zero-trust-access`          | `cloudflare`, `services` gets `zero-trust-access`     | `.claude/skills/zero-trust-access/`                                                                                    | `.claude/skills/cloudflare/references/zero-trust-access.md`                                                  |
| `datastore/postgres`                       | `postgres`                                            | `.claude/skills/postgres/`                                                                                             | `.claude/skills/postgres/`                                                                                   |
| `deploy-target/container-image`            | `container-image`                                     | `.claude/skills/container-image/`, `.claude/skills/container-build-file/`                                              | `.claude/skills/container-image/` (also for `container-build-file`)                                          |
| `framework/android`                        | `android`                                             | `.claude/skills/android/`                                                                                              | `.claude/skills/android/`                                                                                    |
| `framework/astro`                          | `node`, `skills` gets `astro`                         | `.claude/skills/astro/`, `.config/mise/tasks/p/<id>/icons.py`                                                          | `.claude/skills/astro/`; the task stays (step 3)                                                             |
| `framework/cloudflare-agents`              | `cloudflare`, `services` gets `agents`                | `.claude/skills/cloudflare-agents/`                                                                                    | `.claude/skills/cloudflare/references/agents.md`                                                             |
| `framework/effect`                         | `node`, `skills` gets `effect`                        | `.claude/skills/effect/`                                                                                               | `.claude/skills/effect/`                                                                                     |
| `framework/html`                           | `node`, `skills` gets `html`                          | `.claude/skills/html/`, `.config/mise/tasks/p/<id>/icons.py`                                                           | `.claude/skills/html/`; the task stays (step 3)                                                              |
| `framework/web-ui`                         | no tool                                               | `.claude/skills/ux-gate/`                                                                                              | delete, no replacement                                                                                       |
| `stylesheet/plain-css`                     | `node`, `skills` gets `plain-css`                     | `.claude/skills/plain-css/`                                                                                            | `.claude/skills/plain-css/`                                                                                  |
| `stylesheet/stylex`                        | `node`, `skills` gets `stylex`                        | `.claude/skills/stylex/`                                                                                               | `.claude/skills/stylex/`                                                                                     |
| `stylesheet/tailwindcss`                   | `node`, `skills` gets `tailwindcss`                   | `.claude/skills/tailwindcss/`                                                                                          | `.claude/skills/tailwindcss/`                                                                                |

A `ux-gate` row is a row of a dropped skill: delete, no replacement. vwf ships
`ux-gate` now.

### The 62 bundles of `stackgen-v9.0.0`

A template entry is the row of `.claude/stackgen/templates/<slug>.md`. Its
source is `bundle/<slug>`, or `generated` for an older entry, and its
component is `bundle` or `bundle/<slug>`. Its `slug` names the bundle that a
project pinned, and this table gives the pack that replaces the bundle. The
members are the tools and, in parentheses, the items of `skills` or
`services`. The pack `flutter-mobile` has no platform `desktop`: when a project
with the platform `desktop` pinned `dart-flutter`, tell the user that no pack
has the desktop now. The tool `flutter` is the same, so the project loses no
file and no task.

| Bundle (`slug`)                | Pack                           | Members of the pack                                        |
| ------------------------------ | ------------------------------ | ---------------------------------------------------------- |
| `android-library`              | `android-library`              | `kotlin`, `android`                                        |
| `astro-csr`                    | `client-site-astro`            | `node` (astro, react), `pnpm`                              |
| `astro-hybrid`                 | `hybrid-site-astro`            | `node` (astro, effect, react), `pnpm`                      |
| `astro-ssg`                    | `static-site-astro`            | `node` (astro, react), `pnpm`                              |
| `astro-ssr`                    | `server-site-astro`            | `node` (astro, effect, react), `pnpm`                      |
| `audit-store-d1`               | `audit-store-d1`               | `audit-store` (datastore = d1)                             |
| `audit-store-postgres`         | `audit-store-postgres`         | `audit-store` (datastore = postgres)                       |
| `bun`                          | `workspace-pnpm`               | `pnpm` (bootstrap has no `bun` tool)                       |
| `claude-code-plugin`           | `plugin-claude-code`           | `claude`                                                   |
| `cloudflare-ai-gateway`        | `cloudflare-ai-gateway`        | `cloudflare` (ai-gateway)                                  |
| `cloudflare-ai-search`         | `cloudflare-ai-search`         | `cloudflare` (ai-search)                                   |
| `cloudflare-analytics-engine`  | `cloudflare-analytics-engine`  | `cloudflare` (analytics-engine)                            |
| `cloudflare-browser-rendering` | `cloudflare-browser-rendering` | `cloudflare` (browser-rendering)                           |
| `cloudflare-containers`        | `cloudflare-containers`        | `cloudflare` (containers)                                  |
| `cloudflare-d1`                | `cloudflare-d1`                | `cloudflare` (d1)                                          |
| `cloudflare-durable-objects`   | `cloudflare-durable-objects`   | `cloudflare` (durable-objects)                             |
| `cloudflare-email-service`     | `cloudflare-email-service`     | `cloudflare` (email-service)                               |
| `cloudflare-hyperdrive`        | `cloudflare-hyperdrive`        | `cloudflare` (hyperdrive)                                  |
| `cloudflare-images`            | `cloudflare-images`            | `cloudflare` (images)                                      |
| `cloudflare-kv`                | `cloudflare-kv`                | `cloudflare` (kv)                                          |
| `cloudflare-pipelines`         | `cloudflare-pipelines`         | `cloudflare` (pipelines)                                   |
| `cloudflare-queues`            | `cloudflare-queues`            | `cloudflare` (queues)                                      |
| `cloudflare-r2`                | `cloudflare-r2`                | `cloudflare` (r2)                                          |
| `cloudflare-realtime`          | `cloudflare-realtime`          | `cloudflare` (realtime)                                    |
| `cloudflare-secrets-store`     | `cloudflare-secrets-store`     | `cloudflare` (secrets-store)                               |
| `cloudflare-vectorize`         | `cloudflare-vectorize`         | `cloudflare` (vectorize)                                   |
| `cloudflare-workers-ai`        | `cloudflare-workers-ai`        | `cloudflare` (workers-ai)                                  |
| `cloudflare-workers-ssr`       | `cloudflare-workers-ssr`       | `cloudflare` (workers-ssr)                                 |
| `cloudflare-workers-static`    | `cloudflare-workers-static`    | `cloudflare` (workers-static-assets)                       |
| `cloudflare-workflows`         | `cloudflare-workflows`         | `cloudflare` (workflows)                                   |
| `cloudflare-zero-trust`        | `cloudflare-zero-trust`        | `cloudflare` (zero-trust-access)                           |
| `container-generic`            | `container-generic`            | `container-image`                                          |
| `dart-flutter`                 | `flutter-mobile`               | `flutter`                                                  |
| `fnox`                         | `secrets-fnox`                 | `fnox`                                                     |
| `gcp-cloud-run`                | `gcp-cloud-run`                | `gcloud` (cloud-run)                                       |
| `gcp-cloud-sql`                | `gcp-cloud-sql`                | `gcloud` (cloud-sql), `firebase` (auth, storage)           |
| `gcp-firebase`                 | `gcp-firebase`                 | `gcloud`, `firebase` (auth, firestore, messaging, storage) |
| `gcp-gke`                      | `gcp-gke`                      | `gcloud` (gke)                                             |
| `github-actions`               | `ci-github-actions`            | `github`                                                   |
| `html`                         | `static-site-html`             | `node` (html), `pnpm`                                      |
| `kotlin-compose`               | `kotlin-app-compose`           | `kotlin`, `android` (compose)                              |
| `kotlin-library`               | `kotlin-library`               | `kotlin`                                                   |
| `npm-package`                  | `package-npm`                  | `node` (npm-registry)                                      |
| `oidc`                         | `identity-oidc`                | `oidc`                                                     |
| `otel-lgtm`                    | `observability-otel-lgtm`      | `otel-lgtm`                                                |
| `plain-css`                    | `css-plain`                    | `node` (plain-css)                                         |
| `pnpm-turbo`                   | `workspace-turbo`              | `pnpm`, `node` (turbo)                                     |
| `pnpm-workspace`               | `workspace-pnpm`               | `pnpm`                                                     |
| `postgres`                     | `datastore-postgres`           | `postgres`                                                 |
| `stylex`                       | `css-stylex`                   | `node` (stylex)                                            |
| `swift-package`                | `swift-library`                | `swift`                                                    |
| `swift-swiftui`                | `swift-app-swiftui`            | `swift` (swiftui)                                          |
| `tailwindcss`                  | `css-tailwindcss`              | `node` (tailwindcss)                                       |
| `temporal`                     | `orchestration-temporal`       | `temporal`                                                 |
| `typescript-cloudflare-agents` | `typescript-agent-cloudflare`  | `node` (effect), `pnpm`, `cloudflare` (agents)             |
| `typescript-effect-cli`        | `typescript-cli-effect`        | `node` (effect), `pnpm`                                    |
| `typescript-effect-hono`       | `typescript-service-hono`      | `node` (effect, hono), `pnpm`                              |
| `typescript-effect-temporal`   | `typescript-worker-temporal`   | `node` (effect), `pnpm`, `temporal`                        |
| `typescript-effect`            | `typescript-library-effect`    | `node` (effect), `pnpm`                                    |
| `typescript-hono-refine`       | `typescript-webapp-refine`     | `node` (effect, hono, react, refine), `pnpm`               |
| `typescript-parseargs-cli`     | `typescript-cli-parseargs`     | `node`, `pnpm`                                             |
| `typescript-pulumi`            | `iac-pulumi`                   | `node`, `pnpm`, `pulumi`                                   |

A `slug` that is not in this table is an own bundle of the repository when
`.claude/stackgen/bundles/<slug>.md` exists (step 4). Else it is an old bundle
with no pack: it gives no pack and no tool, and its template entry goes with
`.claude/stackgen/` in step 7.

### The other parts of the lockfile

| Part of the lockfile                                                                                                                                                                                                                                                       | Result                                                                                                                                                           |
| -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| A row with `source: generated` that is not a template entry                                                                                                                                                                                                                | Step 6.                                                                                                                                                          |
| A row whose source is not a pack or a bundle of `stackgen-v9.0.0`, for example `tool/<slug>@<v>`, `pack/language/<slug>@<v>`, `pack/package-manager/…`, `pack/toolchain-gate/…`, `pack/toolchain-manager/…`, `pack/repo-hygiene/…`, `pack/design-tool/…` or `pack/addon/…` | No tool and no value. A file below `.claude/` goes through steps 2 and 3. A file outside `.claude/` stays: the sync handles it, and the report lists it.         |
| A row of a file below `.claude/stackgen/` (a template entry, a citation file)                                                                                                                                                                                              | Step 7.                                                                                                                                                          |
| `bootstrap:`                                                                                                                                                                                                                                                               | Nothing: the repository already selected these tools. The report lists them.                                                                                     |
| `settings_keys`, `mcp_servers`, `required_mcp_servers` and `local_plugin`                                                                                                                                                                                                  | They stay in place: the settings keys in `.claude/settings.json`, the MCP servers and the local plugin where the user installed them. The report lists each one. |
| `declined:` and `conflicts:`                                                                                                                                                                                                                                               | Nothing: stackgen did not write these files. The report lists them.                                                                                              |

## Step 1: Read the lockfile

Read the lockfile. Give each row and each part its result from "The table".
Show the user the list: the tools and the values of step 5, the packs of the
template entries, the own bundles, the generated skills, and the files that
stay.

## Step 2: Compare each file with its hash

Do this before any sync. For each row of a file below `.claude/`, outside
`.claude/stackgen/`:

1. Find the text to compare:
   - When the file has no `Synced from bootstrap` header, use the file.
   - When the file has that header, a sync already wrote over the stackgen
     copy. Use the last version of the file before that sync, from git: the
     newest version in `git log --format=%H -- <path>` with no
     `Synced from bootstrap` header.
   - When the file is gone, the result is "gone": nothing to delete.
2. Compute `shasum -a 256` of that text, and compare it with `hash` of the row.
   A hash can start with `sha256:`; compare only the hex digits.
3. The same hash is "unchanged". Another hash is "different".

For each different file, show the user the change: the diff from the version in
`git log` whose hash is the hash of the row, else the whole text. Ask the user
for each own rule of the change: move it to `references/local.md` of the skill
in "The file of bootstrap", or drop it. Move it only with a yes of the user.
For a file with no bootstrap skill to take its rules ("delete, no
replacement", or a skill folder that bootstrap does not ship), show the change
to the user, then drop it. git keeps the old text.

## Step 3: Delete the recorded files

Delete each file of a row below `.claude/`, outside `.claude/stackgen/`, with
plain `rm`:

- an unchanged file at once;
- a different file after the user answered for its rules, with a yes or a no.

Do not delete:

- a file with the `Synced from bootstrap` header: the sync owns it now, and
  step 2 compared its old version;
- a file of a row with `source: generated` at a path that bootstrap does not
  ship (step 6);
- a file outside `.claude/`, for example `wrangler.jsonc`, `renovate.json` or
  a task `.config/mise/tasks/p/<id>/deploy.py`. It stays as a file of the
  repository, and the report lists it.

Remove each folder below `.claude/skills/` that is empty after the deletes.

## Step 4: Convert the own bundles

For each file of `.claude/stackgen/bundles/`, read the keys `tools:` and
`packs:` of its frontmatter. Convert it to an own pack when each part has a
row in "The table": each pack ref `<type>/<slug>@<version>` is a component of
the 52 packs, and each tool is a folder of `repo/tools/` of the clone. Write
the pack with one command:

```text
bootstrap config set packs.<slug> '<JSON>' --json
```

The JSON has the members of the table for each part, with their values
merged (two `skills` lists give one list), and the labels of the frontmatter:
`title` (the `name` of the bundle), `axis`, `kind`, `platforms`, `artifact`,
`default` and `os`, each only when the bundle has it. `description` is one
sentence for a user. See "The stack of a project" of [`vwf.md`](vwf.md) for
the form.

Show the user each bundle that you cannot convert, with the parts that have no
row, for example a pack ref `<type>/<slug>@generated`, and the name when
`config set` refuses it. Do not write a pack for it.

Then commit the deletes, each change of a `references/local.md` and
`.config/bootstrap/packs.toml` on the work branch. `bootstrap` writes no
target that has a change that is not committed.

## Step 5: Select the tools and the values

1. Find the projects of each pack of the template entries, and of each own pack
   of step 4, as "The projects of the packs" below tells you. Write each project
   table that is missing, all of them before the first `add pack`, with
   `bootstrap config set repo.projects.<name>.folder <folder>`. Commit
   `.config/bootstrap/repo.toml` on the work branch. Then do "Add" of
   [`vwf.md`](vwf.md) for a stack pack:
   `bootstrap add pack <pack…> --project <name> --dry-run`, then with `--yes`,
   with one `--project` for each project of the packs. Put the packs with the
   same projects in one command, and commit the result of each command before
   the next one.
2. For each tool and value of a pack row that the packs did not give, run
   `bootstrap add tool <tool> --dry-run`, then with `--yes`, and write a value
   with `bootstrap config set tools.<tool>.<key> '<JSON>' --json`. Write a list
   value with each item that it had before. Commit the result of each `add tool`
   and each written value before the next `bootstrap add`: it stops with code 2
   when `tools.toml` has a change that is not committed.
3. A row of `.config/mise/tasks/p/<id>/deploy` or `icons`, with or without
   `.py`, names a project that had a stackgen task. The task file stays. Ask the
   user whether the
   project gets the task of bootstrap: `tools.cloudflare.deploy` for `deploy`,
   `tools.node.icons` for `icons`. The check script of the tool refuses an own
   task at that path, so the user removes the old file first, or keeps it and
   leaves the project off the list. See `docs/sync/tools/cloudflare.md` and
   `docs/sync/tools/node.md` of the clone.
4. Only in the repository that has `.config/vwf.yaml`, after item 1: remove the
   old stack pins from this vwf config. vwf
   keeps no stack pin, and reads the stack of a project from the config of
   `bootstrap`. Remove the item `stackgen` of `stacks:`, and each value that
   names a bundle of the table or an own bundle, or that is `unresolved` in
   place of a bundle: in `repo.stack` and `projects.<name>.stack` (`template`,
   `services` and `deploy`), and in `projects.<name>.cicd` and
   `projects.<name>.stylesheet`. Do not rename a pin and do not add one. Show
   the user the change.
5. Commit on the work branch. Then run `mise run setup:configs`, which needs a
   clean tree, and commit again.

### The projects of the packs

The pins of `.config/vwf.yaml` give the projects of a pack. Read them before
item 4 removes them. The table of the bundles gives the pack of each pin, and a
pin of an own bundle gives the own pack of step 4.

| Pin                                                                                            | Project                                                                                     |
| ---------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------- |
| `projects.<name>`: `stack.template`, `stack.services`, `stack.deploy`, `cicd` and `stylesheet` | `<name>`                                                                                    |
| `repo.stack`                                                                                   | The project of the root: see "The project of the root" in step 5 of [`index.md`](index.md). |
| None names the pack, or the repository has no such file                                        | Ask the user for the project.                                                               |

A pin and a project agree by their folder, not by their name. The name in
`repo.toml` wins, then the name that `bootstrap detect --json` proposes
(`data.projects`), then the name of the pin. When you do not know the folder of
a pin, ask the user.

In a product with more than one repository, the pins are in the base repository,
and `projects.<name>.repo` names the member that holds the project:

- Do the members first, then the base repository, because the run in the base
  repository removes the pins.
- The run in a member reads the pins from `.config/vwf.yaml` of its base
  repository, the folder of `bootstrap config get repo.home`. It uses only the
  pins of its own projects, and changes no file of the base repository.
- A member with the type `folder` is a folder of the base repository, so its
  projects are projects of the run in the base repository.
- The run in the base repository does not add a pack that only projects of a
  submodule or a sibling pin. It reports the pack, and the run in that member
  adds it.

## Step 6: The generated skills

A row with `source: generated` is a skill that the generator of stackgen
wrote.

- When its path is below a skill folder that bootstrap now ships (a folder of
  `repo/tools/*/files/.claude/skills/` of the clone), handle it as a different
  file: do step 2 for it before step 3, and the bootstrap skill replaces it.
- Each other generated skill stays. `/vwf:setup` of the new vwf takes over its
  record from the lockfile. Run `/vwf:setup` before step 7, and tell the user
  when it did not take over a record.

## Step 7: Remove `.claude/stackgen/`

Remove `.claude/stackgen/` last, with plain `rm -r`. Commit on the work branch.
Then land the branch with `mise run git:merge:<default branch> <branch>`.

## The check at the end

Each item must be true:

- `bootstrap check` exits 0.
- The repository has no `.claude/stackgen/lock.yaml` and no
  `.claude/stackgen/`.
- No path of the old lockfile (`git show <start of the
  branch>:.claude/stackgen/lock.yaml`)
  is below `.claude/`, except a file with the `Synced from bootstrap` header
  and a generated skill that step 6 kept. stackgen writes no header of its
  own, so the paths of the lockfile are the test.

Then give the user the report: the tools and the values of step 5, the packs
with their projects, each pack that a member must add, the stack
pins removed from the vwf config, the own
packs of step 4 and the bundles that you did not convert, the generated skills
that stay, each file outside `.claude/` that stays, and the settings keys, MCP
servers and local plugin that stay.
