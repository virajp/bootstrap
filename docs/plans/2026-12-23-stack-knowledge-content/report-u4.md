# Report of U4 — gcloud and firebase

The sources are at `stackgen-v9.0.0`, below `plugins/stackgen/stacks/`. Each
line gives the result of one source file: the kept rules and their target, a
pointer, or a drop. No item of U4 is without customisation, so this unit has no
`NO SKILL` line.

## The targets

- `repo/tools/gcloud/files/.claude/skills/gcloud/`: `SKILL.md.tmpl` (56
  lines), `references/conventions.md` (25), `cloud-run.md` (35),
  `cloud-sql.md` (37), `gke.md` (36), the seed `local.md` (3).
- `repo/tools/firebase/files/.claude/skills/firebase/`: `SKILL.md.tmpl` (52),
  `references/conventions.md` (24), `auth.md` (33), `firestore.md` (29),
  `messaging.md` (29), `storage.md` (33), the seed `local.md` (3).

## cloud-provider/gcp

- `pack.yaml`: metadata. Dropped.
- `conventions.md`: kept lines (one project for each environment with a
  budget, one service account for each workload, no key file, no public
  address, OTLP with no vendor SDK) → gcloud `conventions.md`. The emulator map
  → pointer to the docs.
- `skills/gcp/SKILL.md`: the three rules → gcloud `conventions.md`. The rest is
  an index. Dropped.
- `references/cost-doctrine.md`: kept lines (budget and alerts) → gcloud
  `conventions.md`. The billing models and the review questions → pointer.
- `references/identity-and-iam.md`: kept lines (default account, key file,
  role on the resource, application default credentials, developer login) →
  gcloud `SKILL.md.tmpl` and `conventions.md`. Rules vs IAM → firebase
  `conventions.md`. The role table → pointer.
- `references/local-development-map.md`: kept lines (Emulator Suite as the
  local stack, no Docker wrapper, environment variable, reset between runs,
  index gap) → firebase `SKILL.md.tmpl` and `conventions.md`; Docker Postgres →
  `cloud-sql.md`. The emulator table → pointer.
- `references/networking-and-private-plane.md`: kept lines (no public
  address, internal ingress, private IP, Identity-Aware Proxy) → gcloud
  `conventions.md`; default-deny network policy → `gke.md`. The mechanism
  table → pointer.

## cloud-service/cloud-run

- `pack.yaml`: dropped.
- `conventions.md`, `SKILL.md`: kept lines → `cloud-run.md`, the release
  rules → gcloud `SKILL.md.tmpl`, the digest rule → gcloud `conventions.md`.
- `references/pick-and-trade.md`: kept lines (Cloud Run is the default, when
  to use GKE, no move for cost) → `cloud-run.md`. The client-app rule is about
  vwf: dropped.
- `references/service-doctrine.md`: kept lines (maximum instances against the
  connection limit, minimum instances, concurrency, always-allocated CPU,
  small pool, config from the platform) → `cloud-run.md`.
- `references/cost-shape.md`: kept lines (same as the service doctrine) →
  `cloud-run.md`. The meter → pointer.
- `references/identity-shape.md`: kept lines (one account for each service,
  invoker, deploy identity is not runtime identity) → `cloud-run.md`.
- `references/local-dev.md`: kept line (run the container directly) →
  `cloud-run.md`. The gaps → pointer.
- `references/artifact.md`: kept lines (one image, Artifact Registry, digest,
  rollback) → gcloud `conventions.md`. The image content rules → pointer.
- `references/pipeline.md`: kept lines (release behind a mise task, one
  pipeline, no Cloud Build) → gcloud `SKILL.md.tmpl`; rollback by digest →
  gcloud `conventions.md`. The vwf pipeline contract: dropped.
- `references/health.md`: kept lines (probes on the readiness endpoint, no
  dependency check, request-level alerts) → `cloud-run.md`.

## cloud-service/cloud-sql

- `pack.yaml`: dropped.
- `conventions.md`, `SKILL.md`: kept lines → `cloud-sql.md`.
- `references/pick-and-trade.md`: kept line (the engine is PostgreSQL, no
  client path) → `cloud-sql.md`. The comparison → pointer.
- `references/service-doctrine.md`: kept lines (version column, server time,
  forward-only migrations as a deploy step, constraints, concurrent index,
  pooler decision) → `cloud-sql.md`.
- `references/cost-shape.md`: kept lines (small non-production instances,
  retention, high availability only for a target) → `cloud-sql.md`.
- `references/identity-shape.md`: kept lines (no password, connector, Client
  not Admin, no public IP, DDL identity) → `cloud-sql.md`.
- `references/local-dev.md`: kept lines (Docker Postgres with the major
  version, readiness gate on the migrations, no sleep, seed through the
  product) → `cloud-sql.md`.

## cloud-service/gke

- `pack.yaml`: dropped.
- `conventions.md`, `SKILL.md`: kept lines → `gke.md`.
- `references/pick-and-trade.md`: kept lines (a named need, Autopilot) →
  `gke.md`.
- `references/service-doctrine.md`: kept lines (requests are the bill,
  manifests in the repository, Secret Manager, network policy, data outside
  the cluster) → `gke.md`.
- `references/cost-shape.md`: kept line (requests from measured usage) →
  `gke.md`. The meter → pointer.
- `references/identity-shape.md`: kept lines (Workload Identity Federation, no
  key in a Secret, own service account, cluster-admin) → `gke.md`.
- `references/local-dev.md`: kept lines (run the container, a local cluster
  only for a manifest test, validate in CI) → `gke.md`.
- `references/artifact.md`: kept line (digest in the manifest) → `gke.md`.
- `references/pipeline.md`: kept line (the release task renders and applies)
  → `gke.md`; one pipeline → gcloud `SKILL.md.tmpl`.
- `references/health.md`: kept lines (readiness and liveness, startup probe,
  graceful shutdown) → `gke.md`.

## cloud-service/firebase-auth

- `pack.yaml`: dropped.
- `conventions.md`, `SKILL.md`: kept lines → `auth.md`.
- `references/service-doctrine.md`: kept lines (verify in middleware, claims
  only status, roles in the datastore, own user entity, revocation, MFA and
  linking in the design) → `auth.md`.
- `references/identity-shape.md`: kept lines (separate admin workload, custom
  token audited) → `auth.md`.
- `references/cost-shape.md`: kept lines (phone sign-in protections) →
  `auth.md`. The meter → pointer.
- `references/local-dev.md`: kept line (verification seam, fake principal) →
  `auth.md`; the hygiene → firebase `conventions.md`.
- `references/pick-and-trade.md`: kept line (start on Firebase
  Authentication) → `auth.md`.

## cloud-service/firestore

- `pack.yaml`: dropped.
- `conventions.md`, `SKILL.md`: kept lines → `firestore.md`, firebase
  `SKILL.md.tmpl` and `conventions.md`.
- `references/service-doctrine.md`: kept lines (screens, version field, server
  timestamp, backfill in three deploys, transaction limit, services layer,
  indexes first) → `firestore.md` and firebase `SKILL.md.tmpl`.
- `references/cost-shape.md`: kept lines (limits, no N+1, small listeners,
  counter document, TTL) → `firestore.md`.
- `references/identity-shape.md`: kept lines (data role, separate identity,
  rule rules) → `firestore.md`; default deny and tests → firebase
  `conventions.md`.
- `references/local-dev.md`: kept lines (conflict test) → `firestore.md`; the
  suite and the hygiene → firebase `SKILL.md.tmpl` and `conventions.md`.
- `references/pick-and-trade.md`: comparison → pointer.

## cloud-service/firebase-messaging

- `pack.yaml`: dropped.
- `conventions.md`, `SKILL.md`: kept lines → `messaging.md`.
- `references/service-doctrine.md`: kept lines (signal only, no sensitive
  data, idempotent, token lifecycle, data-only messages, consent first) →
  `messaging.md`.
- `references/identity-shape.md`: kept lines (service account, no server key,
  separate workload, recipients, topics) → `messaging.md`.
- `references/cost-shape.md`: kept lines (batch, stagger, rate limit and
  alert) → `messaging.md`.
- `references/local-dev.md`: kept lines (seam, the three test subjects, the
  device pass) → `messaging.md`.
- `references/pick-and-trade.md`: kept line (topics are public) →
  `messaging.md`. The rest → pointer.

## cloud-service/firebase-storage

- `pack.yaml`: dropped.
- `conventions.md`, `SKILL.md`: kept lines → `storage.md`.
- `references/service-doctrine.md`: kept lines (signed URL, lifecycle at
  creation, prefix layout, resumable, content type, object is not the record,
  no proxy) → `storage.md`.
- `references/identity-shape.md`: kept lines (object role on the bucket, one
  bucket for each class, short signed URLs) → `storage.md`.
- `references/cost-shape.md`: kept lines (CDN, derived images, region,
  listing, tier and expiry together) → `storage.md`.
- `references/local-dev.md`: kept line (orphan rule) → `storage.md`; the
  hygiene → firebase `conventions.md`.
- `references/pick-and-trade.md`: comparison → pointer.

## bundles

- `gcp-cloud-run.md`: kept lines (one pipeline, no Cloud Build, digest) →
  gcloud `SKILL.md.tmpl` and `conventions.md`. The rest repeats the packs.
- `gcp-gke.md`: kept lines (digest in manifests, requests, network policy) →
  `gke.md`. The rest repeats the packs.
- `gcp-cloud-sql.md`: kept lines (connection trap, Docker local stack) →
  `cloud-sql.md`. The rest repeats the packs.
- `gcp-firebase.md`: kept lines (Emulator Suite, services layer, rules vs IAM)
  → firebase `SKILL.md.tmpl` and `conventions.md`. The rest repeats the packs.

## The second source

The `gcp*` skills of `95octane/backend` are copies of the packs, with only the
Context7 sentence different. `linter` and `devops` have no `gcp*` skill. No
`CANDIDATE` line.
