# Report of U7: the skills of the category skills

The sources are at `stackgen-v9.0.0`, below `plugins/stackgen/stacks/`. Each of
the six tools ships one skill with its name (D4): `SKILL.md.tmpl`,
`references/conventions.md` and the seed `references/local.md`. No reference
file beyond these three: the kept lines fit in the limits of D1.

## The results for each source file

"Kept" means that the owner's choices of the file are in the skill, in shorter
words. "Pointer" means that the file only explains what the docs give, and the
Context7 id and the URL of the skill replace it. "Dropped" means that the text
is about the stackgen contracts or the pick of the store, with no rule for code.

### postgres (Context7 `/websites/postgresql`)

| Source                                        | Result                                                          |
| --------------------------------------------- | --------------------------------------------------------------- |
| `bundles/postgres.md`                         | Kept: services-only access. Rest dropped (contract text)        |
| `datastore/postgres/pack.yaml`                | Dropped (metadata)                                              |
| `datastore/postgres/conventions.md`           | Kept: access, version column, pools, migrations, local          |
| `datastore/postgres/skills/postgres/SKILL.md` | Kept: the services-only rule; paths frontmatter                 |
| `.../references/access-shape.md`              | Kept: pool decisions, roles, credentials                        |
| `.../references/contract-satisfaction.md`     | Kept: version column, one transaction, now(), forward           |
| `.../references/cost-shape.md`                | Kept in conventions.md: idle staging, storage, indexes          |
| `.../references/data-model.md`                | Kept: NOT NULL, jsonb, enum, denormalize. Index theory: pointer |
| `.../references/local-stack.md`               | Kept: Compose, major version, migrations task, seeds            |
| `.../references/pick-and-trade.md`            | Kept in conventions.md: record the server shape. Rest dropped   |

### oidc (Context7 `/websites/openid_net_specs_openid-connect-core-1_0`)

| Source                                    | Result                                                         |
| ----------------------------------------- | -------------------------------------------------------------- |
| `bundles/oidc.md`                         | Kept: the revocation window as a guarantee. Rest dropped       |
| `capability-provider/oidc/conventions.md` | Kept: middleware, aud, ID token, sub, (iss, sub), JWKS         |
| `.../skills/oidc/SKILL.md`                | Kept: the two rules; paths frontmatter                         |
| `.../references/access-shape.md`          | Kept: three touchpoints, caching, PKCE, operator audience      |
| `.../references/contract-satisfaction.md` | Kept: verification, status from the datastore, operator plane  |
| `.../references/cost-shape.md`            | Kept in conventions.md: shape, availability, MAU               |
| `.../references/local-stack.md`           | Kept: readiness on discovery, seeded principals, the fake      |
| `.../references/pick-and-trade.md`        | Dropped (the pick of the provider)                             |
| `.../references/revocation-window.md`     | Kept: short lifetime, refresh, revoke-now, (iss, sub) up front |

### otel-lgtm (Context7 `/websites/opentelemetry_io`, `/open-telemetry/opentelemetry-collector`, `/grafana/docker-otel-lgtm`)

| Source                                         | Result                                                          |
| ---------------------------------------------- | --------------------------------------------------------------- |
| `bundles/otel-lgtm.md`                         | Kept: OTLP only, cardinality. Rest dropped                      |
| `capability-provider/otel-lgtm/conventions.md` | Kept: OTLP, collector, budget, back-pressure, cardinality       |
| `.../skills/otel-lgtm/SKILL.md`                | Kept: the OTLP rule; paths frontmatter                          |
| `.../references/access-shape.md`               | Kept: tail sampling, redaction, collector alert, credentials    |
| `.../references/cardinality.md`                | Kept: label test, spans, exemplars, series limit, log level     |
| `.../references/contract-satisfaction.md`      | Kept: library bridge, correlation, counted drops                |
| `.../references/cost-shape.md`                 | Kept in conventions.md: capacity up front, disk, backups        |
| `.../references/local-stack.md`                | Kept: same stack and processors, committed dashboard            |
| `.../references/pick-and-trade.md`             | Kept in conventions.md: the sink is a destination. Rest dropped |

### temporal (Context7 `/temporalio/documentation`, `/temporalio/sdk-typescript`)

| Source                                        | Result                                                                                                                                                                                      |
| --------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `bundles/temporal.md`                         | Kept: state across steps, not a queue. Rest dropped                                                                                                                                         |
| `bundles/typescript-effect-temporal.md`       | Kept: worker, workflow imports, contract, Effect bridge, layout, config, tests. Dropped: the deletion workflow of the vwf foundations, the common-package rules (the effect skill has them) |
| `capability-provider/temporal/conventions.md` | Kept: determinism, idempotency, versioning, client seam, payloads                                                                                                                           |
| `.../skills/temporal/SKILL.md`                | Kept: the replay rule; paths frontmatter                                                                                                                                                    |
| `.../references/access-shape.md`              | Kept: lazy client, already-started, record in test, payloads, outbound only                                                                                                                 |
| `.../references/contract-satisfaction.md`     | Kept: idempotency, bounded retry, non-retryable, search attributes, traces                                                                                                                  |
| `.../references/cost-shape.md`                | Kept: continue-as-new; in conventions.md: datastore, batching. Rest dropped                                                                                                                 |
| `.../references/determinism.md`               | Kept: the forbidden calls, the versioning decision, small bodies                                                                                                                            |
| `.../references/local-stack.md`               | Kept: dev server, time skipping, compensation, replay, second start                                                                                                                         |
| `.../references/pick-and-trade.md`            | Dropped (the pick and the ladder)                                                                                                                                                           |

### container-image (Context7 `/websites/docker`)

| Source                                                 | Result                                                           |
| ------------------------------------------------------ | ---------------------------------------------------------------- |
| `deploy-target/container-image/pack.yaml`              | Dropped (metadata)                                               |
| `deploy-target/container-image/conventions.md`         | Kept: one build file, no config, ignore file, task, readiness    |
| `.../skills/container-image/SKILL.md`                  | Kept: one digest; the local stack is not the subject             |
| `.../container-image/references/config-and-secrets.md` | Kept: env config, host secrets, no build-arg secret, fail closed |
| `.../container-image/references/health-and-reach.md`   | Kept: readiness, liveness, private network, shutdown             |
| `.../container-image/references/pick-and-trade.md`     | Kept in conventions.md: no cloud features. Rest dropped          |
| `.../container-image/references/promotion.md`          | Kept: promote, tags, retention, release task, one pipeline       |
| `.../skills/container-build-file/SKILL.md`             | Kept (merged into the one skill, D4)                             |
| `.../container-build-file/references/artifact.md`      | Kept: stages, pinned base, cache order, non-root, no tests       |
| `.../container-build-file/references/hygiene.md`       | Kept: deny by default, exclusions, examine the context           |

No bundle of stackgen names `container-image`.

### audit-store (D1: Context7 `/llmstxt/developers_cloudflare_d1_llms-full_txt`; PostgreSQL: `/websites/postgresql`)

The template gives the part of `datastore` only (D4). The rules of both
datastores are in `references/conventions.md`.

| Source                                                         | Result                                                                                     |
| -------------------------------------------------------------- | ------------------------------------------------------------------------------------------ |
| `bundles/audit-store-d1.md`                                    | Kept: own database, event first. Rest dropped                                              |
| `bundles/audit-store-postgres.md`                              | Kept: own schema, one transaction, roles. Rest dropped                                     |
| `capability-provider/audit-store-d1/conventions.md`            | Kept: database, binding, seam, ordering, triggers, purge, ids, time                        |
| `capability-provider/audit-store-postgres/conventions.md`      | Kept: schema, three roles, triggers, refusals, purge, RLS, ids, time                       |
| `audit-store-d1/.../SKILL.md`                                  | Kept: the binding rule; paths frontmatter                                                  |
| `audit-store-postgres/.../SKILL.md`                            | Kept: no process connects as the owner                                                     |
| `audit-store-d1/.../references/access-shape.md`                | Kept: append endpoint, no token reads, indexes, keyset, replication                        |
| `audit-store-d1/.../references/contract-satisfaction.md`       | Kept: ordering, reconciliation, trigger test, purge, record shape. The fact table: pointer |
| `audit-store-d1/.../references/cost-shape.md`                  | Kept: three indexes, keyset, small purges. Rest: pointer                                   |
| `audit-store-d1/.../references/local-stack.md`                 | Kept: two local databases, the acceptance tests, reset                                     |
| `audit-store-d1/.../references/no-roles.md`                    | Kept: one module, WHERE filter, stored flag, D1:Edit                                       |
| `audit-store-d1/.../references/pick-and-trade.md`              | Kept: tamper-evidence out of scope. Rest dropped                                           |
| `audit-store-postgres/.../references/access-shape.md`          | Kept: second connection, no observer, partition window, keyset, no FK                      |
| `audit-store-postgres/.../references/contract-satisfaction.md` | Kept: grants, SECURITY DEFINER, TRUNCATE, RLS, purge shapes. The fact table: pointer       |
| `audit-store-postgres/.../references/cost-shape.md`            | Kept: indexes, partition drop, small purges, pools. Rest: pointer                          |
| `audit-store-postgres/.../references/local-stack.md`           | Kept: roles exist locally, the app connects as the writer, the tests                       |
| `audit-store-postgres/.../references/pick-and-trade.md`        | Kept: tamper-evidence out of scope. Rest dropped                                           |
| `audit-store-postgres/.../references/three-roles.md`           | Kept: three roles, owner, pools or SET LOCAL ROLE, two reader roles, BYPASSRLS             |

## NO SKILL

None. Each of the six tools has customisation, so each ships its skill.

## Candidates from the generated skills of the local repositories

The generated skills of `linter`, `backend` and `devops` are a second source
(D2). `backend/.claude/skills/temporal` and `otel-lgtm` are copies of the packs.
The generated `backend/.claude/skills/temporal-sdk` has these rules that look
like customisation. The skills copy nothing from it.

- CANDIDATE: temporal: one shared `_worker/runActivity(program,
  nonRetryableCodes)` helper translates the failure of each activity, with a
  table of the permanent codes.
- CANDIDATE: temporal: the `workflowId` is derived from the domain key
  (`<kind>-<id>`); a random `workflowId` is a smell.
- CANDIDATE: temporal: a cron workflow has one stable id, registered at worker
  start, with `WorkflowExecutionAlreadyStartedError` as a no-op.
- CANDIDATE: temporal: production uses a prebuilt `workflowBundle` (a
  `build:workflows` step after the compile); development uses `workflowsPath`.
- CANDIDATE: temporal: `setHandler` for each signal comes before the first
  `await`; a wait is `condition(..., timeout)`, never a polling loop.
- CANDIDATE: temporal: each proxy states `startToCloseTimeout` and `retry`; one
  `proxyActivities` call for each policy.
- CANDIDATE: temporal: `shutdownForceTime` is below the kill grace period of the
  deploy target.
- CANDIDATE: temporal: `debugMode` only in the local environment.
- CANDIDATE: temporal: a workflow test uses one shared time-skipping environment
  for each file, a task queue and a `workflowId` for each test, and
  `makeActivityStubs` that throws for a stub that the test did not give.
- CANDIDATE: temporal: an activity test asserts `ApplicationFailure` with
  `nonRetryable === true`, not only a rejection.
- CANDIDATE: temporal: a change to the command sequence of a deployed workflow
  goes behind `patched("<change-id>")`, then `deprecatePatch`.

`linter` and `devops` have no skill for a tool of U7.
