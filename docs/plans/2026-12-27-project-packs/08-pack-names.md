# U8 — The names of the packs, and seven new packs

- **Read first:** `repo/packs.toml`, `docs/design/packs.md` ("The stack packs"),
  and `TestEachCatalogPack` of `e2e/repo/selection/selection_test.go`.
- **Lazy-load:** the commit of U3, `repo/tools/<tool>/tools.toml` of each member
  of a new pack.

## Ruling

> D16: The user approved each name. 25 packs get a new name, 36 packs keep
> theirs, and 7 packs are new: the tables of 08-pack-names.md. The label title
> of each pack is the shown name. The old names go, with no alias, so add pack
> with an old name is code 3 as each unknown pack. No migration step is
> necessary: no repository records a pack before this plan, and no repository
> of the user has an own pack that nests one (examined on 2026-12-27). base
> and the Mac packs do not change.

> D17: The user ruled: <tool>[-<type>] (<tech>). The shown name is the label
> title. The command name is the shown name with " (" changed to "-" and ")"
> removed, because a pack name cannot have a space: go-cli (bubbletea) is
> go-cli-bubbletea. The first part is the language, the tool or the purpose.
> <type> is the kind of program: cli, library, service, worker, webapp, app,
> agent or site. <tech> is the framework, the product or the target that makes
> the pack different. A pack with no such thing has no parentheses, for
> example rust-cli. Each part is lower case with hyphens. The convention is
> for the repo side, not for base, the Mac packs and the own packs of a
> repository. CLAUDE.md states it, and a test refuses a catalog pack that does
> not follow it.

> D18: The user ruled: "Flutter is always written in dart so name it flutter
> (mobile), so that there's scope to add more packs like flutter (desktop) and
> flutter (site)". So flutter-mobile has the member flutter, and its platforms
> are mobile, tablet and auto, with the os of each as today. desktop and its
> os go from the labels, because a later pack flutter (desktop) has them. An
> old pin dart-flutter of a project with the platform desktop gets
> flutter-mobile, and the prompt tells the user that no pack has the desktop
> now. The tool flutter is the same, so the project loses no file and no task.
> This plan does not add flutter (desktop) or flutter (site). The planned
> names of the section "The Flutter packs" of docs/design/packs.md change to
> these two.

> D19: The members and the labels of the table "The new packs" of
> 08-pack-names.md. Each uses only tools and choices that the catalog has.
> They add no skill, no tool, no value and no engine change: a skill holds the
> rules of the user, and the user gave none for these stacks.

## The packs with a new name

| Today                          | New name                      | Title                           |
| ------------------------------ | ----------------------------- | ------------------------------- |
| `typescript-effect`            | `typescript-library-effect`   | `typescript-library (effect)`   |
| `dart-flutter`                 | `flutter-mobile`              | `flutter (mobile)`              |
| `astro-csr`                    | `client-site-astro`           | `client-site (astro)`           |
| `astro-hybrid`                 | `hybrid-site-astro`           | `hybrid-site (astro)`           |
| `astro-ssg`                    | `static-site-astro`           | `static-site (astro)`           |
| `astro-ssr`                    | `server-site-astro`           | `server-site (astro)`           |
| `claude-code-plugin`           | `plugin-claude-code`          | `plugin (claude-code)`          |
| `github-actions`               | `ci-github-actions`           | `ci (github-actions)`           |
| `html`                         | `static-site-html`            | `static-site (html)`            |
| `kotlin-compose`               | `kotlin-app-compose`          | `kotlin-app (compose)`          |
| `npm-package`                  | `package-npm`                 | `package (npm)`                 |
| `plain-css`                    | `css-plain`                   | `css (plain)`                   |
| `pnpm-turbo`                   | `workspace-turbo`             | `workspace (turbo)`             |
| `pnpm-workspace`               | `workspace-pnpm`              | `workspace (pnpm)`              |
| `stylex`                       | `css-stylex`                  | `css (stylex)`                  |
| `swift-package`                | `swift-library`               | `swift-library`                 |
| `swift-swiftui`                | `swift-app-swiftui`           | `swift-app (swiftui)`           |
| `tailwindcss`                  | `css-tailwindcss`             | `css (tailwindcss)`             |
| `typescript-cloudflare-agents` | `typescript-agent-cloudflare` | `typescript-agent (cloudflare)` |
| `typescript-effect-cli`        | `typescript-cli-effect`       | `typescript-cli (effect)`       |
| `typescript-effect-hono`       | `typescript-service-hono`     | `typescript-service (hono)`     |
| `typescript-effect-temporal`   | `typescript-worker-temporal`  | `typescript-worker (temporal)`  |
| `typescript-hono-refine`       | `typescript-webapp-refine`    | `typescript-webapp (refine)`    |
| `typescript-parseargs-cli`     | `typescript-cli-parseargs`    | `typescript-cli (parseargs)`    |
| `typescript-pulumi`            | `iac-pulumi`                  | `iac (pulumi)`                  |

## The packs that keep their name

Only the label `title` of these packs changes.

| Pack                           | Title                            |
| ------------------------------ | -------------------------------- |
| `cloudflare-d1`                | `cloudflare (d1)`                |
| `android-library`              | `android-library`                |
| `audit-store-d1`               | `audit-store (d1)`               |
| `audit-store-postgres`         | `audit-store (postgres)`         |
| `cloudflare-ai-gateway`        | `cloudflare (ai-gateway)`        |
| `cloudflare-ai-search`         | `cloudflare (ai-search)`         |
| `cloudflare-analytics-engine`  | `cloudflare (analytics-engine)`  |
| `cloudflare-browser-rendering` | `cloudflare (browser-rendering)` |
| `cloudflare-containers`        | `cloudflare (containers)`        |
| `cloudflare-durable-objects`   | `cloudflare (durable-objects)`   |
| `cloudflare-email-service`     | `cloudflare (email-service)`     |
| `cloudflare-hyperdrive`        | `cloudflare (hyperdrive)`        |
| `cloudflare-images`            | `cloudflare (images)`            |
| `cloudflare-kv`                | `cloudflare (kv)`                |
| `cloudflare-pipelines`         | `cloudflare (pipelines)`         |
| `cloudflare-queues`            | `cloudflare (queues)`            |
| `cloudflare-r2`                | `cloudflare (r2)`                |
| `cloudflare-realtime`          | `cloudflare (realtime)`          |
| `cloudflare-secrets-store`     | `cloudflare (secrets-store)`     |
| `cloudflare-vectorize`         | `cloudflare (vectorize)`         |
| `cloudflare-workers-ai`        | `cloudflare (workers-ai)`        |
| `cloudflare-workers-ssr`       | `cloudflare (workers-ssr)`       |
| `cloudflare-workers-static`    | `cloudflare (workers-static)`    |
| `cloudflare-workflows`         | `cloudflare (workflows)`         |
| `cloudflare-zero-trust`        | `cloudflare (zero-trust)`        |
| `container-generic`            | `container (generic)`            |
| `datastore-postgres`           | `datastore (postgres)`           |
| `gcp-cloud-run`                | `gcp (cloud-run)`                |
| `gcp-cloud-sql`                | `gcp (cloud-sql)`                |
| `gcp-firebase`                 | `gcp (firebase)`                 |
| `gcp-gke`                      | `gcp (gke)`                      |
| `identity-oidc`                | `identity (oidc)`                |
| `kotlin-library`               | `kotlin-library`                 |
| `observability-otel-lgtm`      | `observability (otel-lgtm)`      |
| `orchestration-temporal`       | `orchestration (temporal)`       |
| `secrets-fnox`                 | `secrets (fnox)`                 |

## The new packs

| Pack                        | Title                         | Members                                         | `axis`    | `kind`            | More labels                    |
| --------------------------- | ----------------------------- | ----------------------------------------------- | --------- | ----------------- | ------------------------------ |
| `go-cli-bubbletea`          | `go-cli (bubbletea)`          | `go`                                            | `project` | `language-bundle` | `platforms = [ "cli" ]`        |
| `rust-cli`                  | `rust-cli`                    | `rust`                                          | `project` | `language-bundle` | `platforms = [ "cli" ]`        |
| `python-cli`                | `python-cli`                  | `python`                                        | `project` | `language-bundle` | `platforms = [ "cli" ]`        |
| `static-site-zola`          | `static-site (zola)`          | `rust`, which installs Zola                     | `project` | `language-bundle` | `platforms = [ "site" ]`       |
| `typescript-service-effect` | `typescript-service (effect)` | `node` with `skills = [ "effect" ]`, and `pnpm` | `project` | `language-bundle` | `platforms = [ "service" ]`    |
| `container-apko`            | `container (apko)`            | `apko`, `melange`, `cosign`, `crane`            | `deploy`  | `deploy-target`   | `artifact = "container-image"` |
| `ci-gitlab`                 | `ci (gitlab)`                 | `gitlab`                                        | `cicd`    | `ci-system`       | None                           |

## Edits

Write the test first, and see it fail.

1. **`e2e/repo/selection/selection_test.go`** — a new test `TestPackNames`. It
   parses `repo/packs.toml` and examines each pack with `labels`:
   - The `title` has the form
     `^[a-z0-9]+(-[a-z0-9]+)*( \([a-z0-9]+(-[a-z0-9]+)*\))?$`.
   - The command name of the title (D17) is the name of the pack.
   - Only `base` has no `labels`.
2. **`repo/packs.toml`** — the new names and titles, and the new packs. Keep the
   order of the names in the file: alphabetical where it is so today. Give each
   new pack a `description` in the form of the others. When the old title
   has a fact that the `description` does not have, add the fact to the
   `description`. Change no member and no other label,
   except D18, which also takes the desktop out of the `description`.
3. **The tests with an old name** — `e2e/repo/selection/selection_test.go`
   (`typescript-effect` is `typescript-library-effect`) and
   `e2e/repo/commands/catalog_test.go`: after `"base":{},` the log now has
   `"ci-github-actions":`. Search `e2e/` for each other old name. The skill
   names
   (`tailwindcss`, `stylex`, `plain-css`, `github-actions`), the file
   `pnpm-workspace.yaml` and the label `artifact = "npm-package"` are not pack
   names: do not change them.

## Verification

- `mise x -- go test ./e2e/repo/selection/ ./e2e/repo/commands/
  ./e2e/repo/files/` is green. `TestEachCatalogPack` runs 68 stack packs and
  `base`.
- `mise x -- mise run code:format --all` is green.

## Guardrails

- Do not touch `cli/`, `macos/` or `repo/tools/`.
- Do not edit a doc: return each old name in a doc as `DOCS FALSIFIED`.

## Commit

`feat: name the packs by one convention, and add seven packs`
