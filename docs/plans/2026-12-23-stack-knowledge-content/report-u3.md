# Report of U3 — the services of the cloudflare skill

Sources: claude-plugins tag `stackgen-v9.0.0`, below `plugins/stackgen/stacks/`.
Each line: the source file, then its result (kept rules, a pointer, or dropped).
UNSURE lines name a rule that was kept out because it can be a fact of the docs.

## The provider and the shared files

```text
cloud-provider/cloudflare/pack.yaml: dropped (metadata, no rules)
cloud-provider/cloudflare/conventions.md: kept 5 rules (conventions.md: not used, one host, one token, secrets; zero-trust-access.md: Access rules)
cloud-provider/cloudflare/skills/cloudflare/SKILL.md: pointer (SKILL.md.tmpl: Context7 and the docs of cf)
cloud-provider/cloudflare/skills/cloudflare/references/cost-doctrine.md: dropped (seat billing is a docs fact; offboarding covered in zero-trust-access.md)
cloud-provider/cloudflare/skills/cloudflare/references/identity-and-iam.md: kept 2 rules (account token, Access role)
cloud-provider/cloudflare/skills/cloudflare/references/local-development-map.md: kept 1 rule (no local Access proxy; each service file has its local rules)
cloud-provider/cloudflare/skills/cloudflare/references/networking-and-private-plane.md: kept 2 rules (no public origin, examined from outside; project verifies assertion)
cloud-service/workers-ssr/conventions.md + workers-static-assets/conventions.md: kept 2 rules in conventions.md (GLB_CLOUDFLARE_* secret names; run_worker_first off)
```

## agents

```text
framework/cloudflare-agents/pack.yaml: dropped (metadata only, no rules)
framework/cloudflare-agents/conventions.md: kept 6 rules | pointer
framework/cloudflare-agents/skills/cloudflare-agents/SKILL.md: pointer
framework/cloudflare-agents/skills/cloudflare-agents/references/agent-model.md: kept 4 rules
framework/cloudflare-agents/skills/cloudflare-agents/references/durable-object-wiring.md: kept 3 rules
framework/cloudflare-agents/skills/cloudflare-agents/references/connections.md: kept 4 rules
framework/cloudflare-agents/skills/cloudflare-agents/references/scheduling.md: kept 5 rules
framework/cloudflare-agents/skills/cloudflare-agents/references/testing.md: kept 4 rules
bundles/typescript-cloudflare-agents.md: kept 4 rules (Effect in the Agent, tests)
RESULT: file 40 lines
CONTEXT7: /cloudflare/agents
DROPPED-EFFECT: Use Effect for the typed error channel, Schedule around a model or gateway call, Config + Schema over env, and OpenTelemetry — generic Effect use, not about agents
DROPPED-EFFECT: Merge the instance layer with the common layers of the workspace — generic layer composition
UNSURE: Add `durable-objects` to `services` when `agents` is selected — the old bundle paired them, but it is not clear that the owner wants a services rule; kept out
UNSURE: Test config reads the bindings from the project config — the vitest plugin takes a wrangler configPath; unsure whether it reads cloudflare.config.ts, so the file states the rule with no path
UNSURE: Keep the declaration form that cloudflare.config.ts uses — the source names two wrangler forms (migrations vs exports); not verified that cloudflare.config.ts exposes both; kept in the file as the owner's "detection decides" rule
UNSURE: Clear the persisted local dev storage when a local failure reproduces nowhere else — likely a docs fact; kept out
```

## ai-gateway

```text
bundles/cloudflare-ai-gateway.md: kept 3 rules
cloud-service/ai-gateway/pack.yaml: dropped (metadata, no rule inside)
cloud-service/ai-gateway/conventions.md: kept 4 rules
cloud-service/ai-gateway/skills/cloudflare-ai-gateway/SKILL.md: kept 3 rules
cloud-service/ai-gateway/skills/cloudflare-ai-gateway/references/pick-and-trade.md: kept 2 rules
cloud-service/ai-gateway/skills/cloudflare-ai-gateway/references/identity-shape.md: kept 3 rules
cloud-service/ai-gateway/skills/cloudflare-ai-gateway/references/cost-shape.md: kept 2 rules
cloud-service/ai-gateway/skills/cloudflare-ai-gateway/references/local-dev.md: kept 2 rules
cloud-service/ai-gateway/skills/cloudflare-ai-gateway/references/service-doctrine.md: kept 6 rules
RESULT: file 34 lines
CONTEXT7: /llmstxt/developers_cloudflare_ai-gateway_llms-full_txt
UNSURE: stub the model call at one product module for tests — also in workers-ai; kept only there, gateway file has the cache rule
UNSURE: send gateway telemetry (otel/logpush) to the product's own sink — no sink choice of the owner known
```

## ai-search

```text
bundles/cloudflare-ai-search.md: kept 5 rules
cloud-service/ai-search/pack.yaml: dropped (metadata, no rule inside)
cloud-service/ai-search/conventions.md: kept 2 rules
cloud-service/ai-search/skills/cloudflare-ai-search/SKILL.md: kept 3 rules
cloud-service/ai-search/skills/cloudflare-ai-search/references/pick-and-trade.md: kept 1 rules
cloud-service/ai-search/skills/cloudflare-ai-search/references/identity-shape.md: kept 3 rules
cloud-service/ai-search/skills/cloudflare-ai-search/references/cost-shape.md: kept 1 rules
cloud-service/ai-search/skills/cloudflare-ai-search/references/local-dev.md: kept 1 rules
cloud-service/ai-search/skills/cloudflare-ai-search/references/service-doctrine.md: kept 8 rules
RESULT: file 38 lines
CONTEXT7: /websites/developers_cloudflare_ai-search
UNSURE: end each item key with its real extension — docs fact (Markdown conversion) or owner trap
UNSURE: wait for an upload to be searchable before a query (uploadAndPoll) — async indexing is a docs fact
UNSURE: ask for a generated answer only where the product shows it — generic cost advice
```

## analytics-engine

```text
bundles/cloudflare-analytics-engine.md: kept 1 rule (product metrics, not traces and logs); rest dropped (stackgen composition text)
cloud-service/analytics-engine/pack.yaml: dropped (stackgen metadata, no rule)
cloud-service/analytics-engine/conventions.md: kept 3 rules (dataset per environment, write not a record, billing counts elsewhere)
cloud-service/analytics-engine/skills/cloudflare-analytics-engine/SKILL.md: dropped (index and repeats of references)
cloud-service/analytics-engine/skills/cloudflare-analytics-engine/references/pick-and-trade.md: kept 1 rule (raw events to Pipelines); rest pointer
cloud-service/analytics-engine/skills/cloudflare-analytics-engine/references/identity-shape.md: kept 2 rules (query server-side with product authorization, read token per consumer)
cloud-service/analytics-engine/skills/cloudflare-analytics-engine/references/cost-shape.md: kept 2 rules (aggregate then write once, cached result and one query for many panels)
cloud-service/analytics-engine/skills/cloudflare-analytics-engine/references/local-dev.md: kept 3 rules (one mapping function tested with fake binding, unweighted query found only by review, remote run to dev dataset)
cloud-service/analytics-engine/skills/cloudflare-analytics-engine/references/service-doctrine.md: kept 4 rules (positional contract append-only, index choice, weight by _sample_interval, bounded window and export)
RESULT: file 35 lines
CONTEXT7: /websites/developers_cloudflare_analytics
UNSURE: no secret, token or personal data in a data point — added from the owner's logging rule; the source has no such rule (kept out of the file)
UNSURE: retention of three months and the SQL weighting formulas — docs facts, left to the docs; the file keeps only "weight each query"
```

## browser-rendering

```text
bundles/cloudflare-browser-rendering.md: kept 5 rules
cloud-service/browser-rendering/pack.yaml: dropped (metadata, no rule inside)
cloud-service/browser-rendering/conventions.md: kept 5 rules
cloud-service/browser-rendering/skills/cloudflare-browser-rendering/SKILL.md: kept 3 rules
cloud-service/browser-rendering/skills/cloudflare-browser-rendering/references/pick-and-trade.md: kept 2 rules
cloud-service/browser-rendering/skills/cloudflare-browser-rendering/references/identity-shape.md: kept 3 rules
cloud-service/browser-rendering/skills/cloudflare-browser-rendering/references/cost-shape.md: kept 3 rules
cloud-service/browser-rendering/skills/cloudflare-browser-rendering/references/local-dev.md: kept 3 rules
cloud-service/browser-rendering/skills/cloudflare-browser-rendering/references/service-doctrine.md: kept 8 rules
RESULT: file 35 lines
CONTEXT7: /websites/developers_cloudflare_browser-run
UNSURE: do not use a local Docker Chrome as a stand-in — owner advice or generic fidelity point
UNSURE: keep a reused session in a Durable Object — docs worked example, not clearly a choice
```

## containers

```text
bundles/cloudflare-containers.md: kept 3 rules (tag per commit; Docker on runner; sleepAfter decision; SSR exclusion is in conventions.md)
cloud-service/containers/pack.yaml: dropped (metadata only, no rules)
cloud-service/containers/conventions.md: kept 3 rules (small max_instances and default type; observability on; no registry credential)
cloud-service/containers/config/wrangler.jsonc: kept 1 rule | dropped (cf config replaces wrangler file)
cloud-service/containers/config/.config/mise/tasks/p/_project/deploy.py: dropped (bootstrap ships own deploy task)
cloud-service/containers/skills/cloudflare-containers/SKILL.md: dropped (repeats conventions and references)
cloud-service/containers/skills/cloudflare-containers/references/pipeline.md: kept 3 rules (preview Worker; retention for rollback; state in rollback plan)
cloud-service/containers/skills/cloudflare-containers/references/pick-and-trade.md: pointer (fit and alternatives are docs)
cloud-service/containers/skills/cloudflare-containers/references/artifact.md: kept 3 rules (tag by commit; no env config; EXPOSE ports)
cloud-service/containers/skills/cloudflare-containers/references/identity-shape.md: kept 3 rules (no zone permission; no secrets in image; tenant id review)
cloud-service/containers/skills/cloudflare-containers/references/cost-shape.md: kept 1 rule (probe rarely; rest is docs)
cloud-service/containers/skills/cloudflare-containers/references/local-dev.md: kept 1 rule (wake cold once)
cloud-service/containers/skills/cloudflare-containers/references/service-doctrine.md: kept 2 rules (Worker is project code; measured sleepAfter)
cloud-service/containers/skills/cloudflare-containers/references/health.md: kept 3 rules (forwarding readiness path; reserved id; cold-start timeout; awake-count alert)
RESULT: file 38 lines
CONTEXT7: /llmstxt/developers_cloudflare_containers_llms-full_txt
UNSURE: config keys max_instances, image_vars, observability, sleepAfter in cloudflare.config.ts — names come from wrangler.jsonc and the Container class; cf form not checked
UNSURE: GLB_CLOUDFLARE_API_TOKEN / GLB_CLOUDFLARE_ACCOUNT_ID — from deploy.py; go to the shared conventions file, not here
UNSURE: EXPOSE for each port — source says Sandbox documents it, Containers does not; kept as owner choice ("declare regardless")
```

## durable-objects

```text
cloud-service/durable-objects/conventions.md: kept 3 rules | pointer (binding, migration, id API to docs)
cloud-service/durable-objects/pack.yaml: dropped (metadata, no rule)
cloud-service/durable-objects/skills/cloudflare-durable-objects/SKILL.md: kept 2 rules | pointer
cloud-service/durable-objects/skills/cloudflare-durable-objects/references/pick-and-trade.md: kept 1 rule | pointer (comparisons, limits to docs)
cloud-service/durable-objects/skills/cloudflare-durable-objects/references/identity-shape.md: kept 2 rules | dropped rest (provider conventions cover tokens)
cloud-service/durable-objects/skills/cloudflare-durable-objects/references/cost-shape.md: kept 2 rules | dropped rest (pricing is documentation)
cloud-service/durable-objects/skills/cloudflare-durable-objects/references/local-dev.md: kept 2 rules | dropped rest (dev modes are documentation)
cloud-service/durable-objects/skills/cloudflare-durable-objects/references/service-doctrine.md: kept 7 rules | pointer (API, alarms, storage to docs)
bundles/cloudflare-durable-objects.md: kept 1 rule | dropped rest (stackgen composition terms)
RESULT: file 39 lines
CONTEXT7: /websites/developers_cloudflare_durable-objects
UNSURE: blockConcurrencyWhile in the constructor; in-memory state is a cache — generic docs best practice, not clearly owner choice
UNSURE: shard a hot id (counter:<bucket>) — generic advice, maybe owner choice
UNSURE: migration that deletes a class runs with the CI token nobody uses from a laptop — may repeat provider token rule
```

## email-service

```text
cloud-service/email-service/conventions.md: kept 2 rules | pointer (send API, DNS, binding to docs)
cloud-service/email-service/pack.yaml: dropped (metadata, no rule)
cloud-service/email-service/skills/cloudflare-email/SKILL.md: kept 2 rules | pointer
cloud-service/email-service/skills/cloudflare-email/references/pick-and-trade.md: dropped (product comparison is documentation)
cloud-service/email-service/skills/cloudflare-email/references/identity-shape.md: kept 3 rules | dropped rest (provider conventions cover secrets)
cloud-service/email-service/skills/cloudflare-email/references/cost-shape.md: kept 1 rule | dropped rest (pricing is documentation)
cloud-service/email-service/skills/cloudflare-email/references/local-dev.md: kept 4 rules | dropped rest (dev endpoints are documentation)
cloud-service/email-service/skills/cloudflare-email/references/service-doctrine.md: kept 10 rules | pointer (API, limits, DNS to docs)
bundles/cloudflare-email-service.md: kept 2 rules | dropped rest (stackgen composition terms)
RESULT: file 40 lines
CONTEXT7: /websites/developers_cloudflare_email-service
UNSURE: send both html and text — generic best practice, dropped for length
UNSURE: check the suppression list before a send to a stored address — Cloudflare guidance, not clearly owner choice
UNSURE: marketing mail uses a second provider — follows from a docs statement
UNSURE: "remote mode of the send binding" — the cloudflare.config.ts form of wrangler remote: true is not verified
```

## hyperdrive

```text
bundles/cloudflare-hyperdrive.md: kept 3 rules (never the only datastore, second cache-off binding, credential never in the Worker)
cloud-service/hyperdrive/pack.yaml: dropped (stackgen metadata, no rule)
cloud-service/hyperdrive/conventions.md: kept 1 rule (migrations on a direct connection); rest pointer (binding shape, nodejs_compat, cache defaults, client in handler)
cloud-service/hyperdrive/skills/cloudflare-hyperdrive/SKILL.md: dropped (index and repeats of references)
cloud-service/hyperdrive/skills/cloudflare-hyperdrive/references/pick-and-trade.md: kept 1 rule (only an existing outside database; edge data to D1); rest pointer
cloud-service/hyperdrive/skills/cloudflare-hyperdrive/references/identity-shape.md: kept 4 rules (application role, private origin, separate migration credential, config per environment deleted when gone)
cloud-service/hyperdrive/skills/cloudflare-hyperdrive/references/cost-shape.md: kept 0 rules; dropped (quota and egress are docs); cache-off-everywhere trap folded into cache rule
cloud-service/hyperdrive/skills/cloudflare-hyperdrive/references/local-dev.md: kept 2 rules (local string in env variable on prod major version, pool and cache tested deployed)
cloud-service/hyperdrive/skills/cloudflare-hyperdrive/references/service-doctrine.md: kept 1 rule (short transactions); rest pointer (TLS modes, versions, drivers, limits)
RESULT: file 36 lines
CONTEXT7: /websites/developers_cloudflare_hyperdrive
UNSURE: rotate the origin credential with a new configuration, repoint, deploy, delete old — this is the procedure of the Cloudflare docs, not clearly an owner choice
UNSURE: compute NOW() in code and pass it as a parameter so the query stays cacheable — docs advice or owner rule not clear
UNSURE: name of the local connection string variable (CLOUDFLARE_HYPERDRIVE_LOCAL_CONNECTION_STRING_<BINDING>) — a wrangler variable; not known if cf reads it, so the file says only "an environment variable"
```

## images

```text
bundles/cloudflare-images.md: kept 2 rules (R2 holds originals; never both)
cloud-service/images/pack.yaml: dropped (metadata only, no rules)
cloud-service/images/conventions.md: kept 2 rules | pointer (two halves, binding block are docs)
cloud-service/images/skills/cloudflare-images/SKILL.md: kept 2 rules (fixed widths; allowed origins)
cloud-service/images/skills/cloudflare-images/references/pick-and-trade.md: kept 3 rules (one pipeline; binding vs URL; storage choice)
cloud-service/images/skills/cloudflare-images/references/identity-shape.md: kept 3 rules (Images Write split; signing in one module; minutes expiry)
cloud-service/images/skills/cloudflare-images/references/cost-shape.md: kept 3 rules (fixed widths; format=auto only; delete code and orphans)
cloud-service/images/skills/cloudflare-images/references/local-dev.md: kept 2 rules (fixture image; declared test mode)
cloud-service/images/skills/cloudflare-images/references/service-doctrine.md: kept 4 rules (zone fence; fit/quality per variant; variant names; one access module)
RESULT: file 39 lines
CONTEXT7: /llmstxt/developers_cloudflare_images_llms-full_txt
UNSURE: custom id at direct upload forecloses signed URLs — documented platform fact, kept out
UNSURE: set Cache-Control when a Worker returns transformed bytes — docs guidance, kept out
```

## kv

```text
bundles/cloudflare-kv.md: kept 2 rules (cache not system of record, namespace per environment)
cloud-service/kv/pack.yaml: dropped (stackgen metadata, no rule)
cloud-service/kv/conventions.md: kept 3 rules (no read-own-write, same binding name per mode, id not secret)
cloud-service/kv/skills/cloudflare-kv/SKILL.md: dropped (index and repeats of references)
cloud-service/kv/skills/cloudflare-kv/references/pick-and-trade.md: kept 1 rule (no counters, locks; use Durable Object or D1); rest pointer
cloud-service/kv/skills/cloudflare-kv/references/identity-shape.md: kept 2 rules (deploy that binds gets no KV permission, read token apart; personal data only with TTL)
cloud-service/kv/skills/cloudflare-kv/references/cost-shape.md: kept 1 rule (list is operator step); rest dropped (prices, allowances are docs)
cloud-service/kv/skills/cloudflare-kv/references/local-dev.md: kept 4 rules (dev namespace in default mode, local writes, no empty-store test, consistency tested deployed)
cloud-service/kv/skills/cloudflare-kv/references/service-doctrine.md: kept 5 rules (miss path, key order, no secondary index, versioned key, TTL on cache)
RESULT: file 38 lines
CONTEXT7: /llmstxt/developers_cloudflare_kv_llms_txt
UNSURE: bindings are not inherited into an environment block, so each environment declares the namespace — a wrangler `env` fact; how cf modes of cloudflare.config.ts inherit bindings is not known
UNSURE: seed with `--local` and the same `--persist-to` as the dev server — kept as a rule without the command; the cf form of the flags is not known
```

## pipelines

```text
bundles/cloudflare-pipelines.md: kept 2 rules (needs r2 selected, records not work or aggregates)
cloud-service/pipelines/pack.yaml: dropped (stackgen metadata, no rule)
cloud-service/pipelines/conventions.md: kept 1 rule (resources created per environment, only stream id in config); rest pointer
cloud-service/pipelines/skills/cloudflare-pipelines/SKILL.md: dropped (index and repeats of references)
cloud-service/pipelines/skills/cloudflare-pipelines/references/pick-and-trade.md: kept 1 rule (low volume stays in project database); rest pointer
cloud-service/pipelines/skills/cloudflare-pipelines/references/identity-shape.md: kept 3 rules (binding for Workers, Send-only token per producer, browser through Worker and open stream untrusted)
cloud-service/pipelines/skills/cloudflare-pipelines/references/cost-shape.md: kept 1 rule (retention decided by bucket rule); rest dropped (pricing is docs)
cloud-service/pipelines/skills/cloudflare-pipelines/references/local-dev.md: kept 2 rules (stub send seam by default, end-to-end test waits for roll)
cloud-service/pipelines/skills/cloudflare-pipelines/references/service-doctrine.md: kept 6 rules (schema, required fields, stream per family, transform shapes only, producer id and timestamp, batch send, format against reads)
RESULT: file 37 lines
CONTEXT7: /cloudflare/cloudflare-docs
UNSURE: the binding field is `stream`, not the old `pipeline` — a rename fact of the docs; in cloudflare.config.ts the key may differ anyway
UNSURE: no secret, token or personal data in an event — added from the owner's logging rule; the source has no such rule, and personal data in records may be intended (kept out of the file)
```

## queues

```text
cloud-service/queues/conventions.md: kept 4 rules | pointer (binding blocks, limits to docs)
cloud-service/queues/pack.yaml: dropped (metadata, no rule)
cloud-service/queues/skills/cloudflare-queues/SKILL.md: kept 2 rules | pointer
cloud-service/queues/skills/cloudflare-queues/references/pick-and-trade.md: kept 1 rule | pointer (comparisons to docs)
cloud-service/queues/skills/cloudflare-queues/references/identity-shape.md: kept 1 rule | dropped rest (provider conventions cover tokens)
cloud-service/queues/skills/cloudflare-queues/references/cost-shape.md: dropped (pricing is documentation)
cloud-service/queues/skills/cloudflare-queues/references/local-dev.md: kept 4 rules | dropped rest (wrangler commands, dev modes)
cloud-service/queues/skills/cloudflare-queues/references/service-doctrine.md: kept 8 rules | pointer (API, batching, limits to docs)
bundles/cloudflare-queues.md: kept 1 rule | dropped rest (stackgen composition terms)
RESULT: file 39 lines
CONTEXT7: /websites/developers_cloudflare_queues
UNSURE: a job table in D1 for "one step, later, retried" — stated as a legitimate option, unclear if owner prefers it
UNSURE: set max_concurrency only for a named downstream constraint — docs recommend unset by default
UNSURE: one message per entity, not per field, to cut cost — generic cost advice
```

## r2

```text
bundles/cloudflare-r2.md: kept 1 rule (bucket per environment); rest dropped (stackgen composition text)
cloud-service/r2/pack.yaml: dropped (stackgen metadata, no rule)
cloud-service/r2/conventions.md: kept 3 rules (binding over S3 API, no r2.dev, no large file through code)
cloud-service/r2/skills/cloudflare-r2/SKILL.md: dropped (index and repeats of references)
cloud-service/r2/skills/cloudflare-r2/references/pick-and-trade.md: pointer (neighbours, limits, Data Catalog facts are docs)
cloud-service/r2/skills/cloudflare-r2/references/identity-shape.md: kept 2 rules (object token scoped to buckets, catalog read vs write; presigned URL limits)
cloud-service/r2/skills/cloudflare-r2/references/cost-shape.md: kept 2 rules (no list or poll, lifecycle at creation with multipart abort and tier set against expiry)
cloud-service/r2/skills/cloudflare-r2/references/local-dev.md: kept 3 rules (S3 seam and endpoint by env variable, seed through product, lifecycle purpose written)
cloud-service/r2/skills/cloudflare-r2/references/service-doctrine.md: kept 5 rules (sensitivity-class buckets, key layout, record names key, orphans, explicit type and disposition)
RESULT: file 40 lines
CONTEXT7: /websites/developers_cloudflare_r2
UNSURE: development bucket name distinct enough that a typo does not resolve to production — dropped for length; owner habit or generic advice not clear
UNSURE: reset the local persistence directory between runs — dropped for length; cf local state location not known
UNSURE: partition a catalog table on what queries filter on before enabling Data Catalog or R2 SQL — reads as generic Iceberg practice
```

## realtime

```text
cloud-service/realtime/conventions.md: kept 4 rules | pointer (API, naming to docs)
cloud-service/realtime/pack.yaml: dropped (metadata, no rule)
cloud-service/realtime/skills/cloudflare-realtime/SKILL.md: kept 2 rules | pointer
cloud-service/realtime/skills/cloudflare-realtime/references/pick-and-trade.md: kept 2 rules | pointer (comparisons, RealtimeKit to docs)
cloud-service/realtime/skills/cloudflare-realtime/references/identity-shape.md: kept 3 rules | dropped rest (provider conventions cover tokens)
cloud-service/realtime/skills/cloudflare-realtime/references/cost-shape.md: kept 1 rule | dropped rest (pricing is documentation)
cloud-service/realtime/skills/cloudflare-realtime/references/local-dev.md: kept 2 rules | dropped rest (no local mode, docs)
cloud-service/realtime/skills/cloudflare-realtime/references/service-doctrine.md: kept 5 rules | pointer (endpoints, limits, DataChannels)
bundles/cloudflare-realtime.md: kept 2 rules | dropped rest (stackgen composition terms)
RESULT: file 37 lines
CONTEXT7: /websites/developers_cloudflare_realtime
UNSURE: non-production apps in a separate account for a smaller blast radius — conventional advice, not clearly a choice
```

## secrets-store

```text
bundles/cloudflare-secrets-store.md: kept 1 rule (name carries the environment)
cloud-service/secrets-store/pack.yaml: dropped (metadata only, no rules)
cloud-service/secrets-store/conventions.md: kept 2 rules | pointer (ids not secrets; rotation order)
cloud-service/secrets-store/skills/cloudflare-secrets-store/SKILL.md: kept 1 rule (rotation; rest repeats conventions)
cloud-service/secrets-store/skills/cloudflare-secrets-store/references/pick-and-trade.md: kept 1 rule (vars vs secret line)
cloud-service/secrets-store/skills/cloudflare-secrets-store/references/identity-shape.md: kept 3 rules (role split; deploy token Edit; offboarding rotation)
cloud-service/secrets-store/skills/cloudflare-secrets-store/references/cost-shape.md: kept 1 rule (count across all modes)
cloud-service/secrets-store/skills/cloudflare-secrets-store/references/local-dev.md: kept 2 rules (dev values from secrets tool; no account change in loop)
cloud-service/secrets-store/skills/cloudflare-secrets-store/references/service-doctrine.md: kept 5 rules (naming; same binding name; one read module; no logging; workers scope)
RESULT: file 39 lines
CONTEXT7: /cloudflare/cloudflare-docs
UNSURE: per-Worker secret stays right for a value of one Worker — conflicts with conventions.md "a deployed Worker reads Secrets Store", kept out
UNSURE: <REPO>_<KEY> / GLB_<KEY> naming — maybe belongs in conventions.md beside the GLB_CLOUDFLARE_* names; kept in file with the environment rule
UNSURE: where the environment goes in the secret name (prefix or suffix) — source never says, file does not fix it
```

## vectorize

```text
bundles/cloudflare-vectorize.md: kept 4 rules
cloud-service/vectorize/pack.yaml: dropped (metadata, no rule inside)
cloud-service/vectorize/conventions.md: kept 4 rules
cloud-service/vectorize/skills/cloudflare-vectorize/SKILL.md: kept 2 rules
cloud-service/vectorize/skills/cloudflare-vectorize/references/pick-and-trade.md: dropped (generic pick trade, docs give)
cloud-service/vectorize/skills/cloudflare-vectorize/references/identity-shape.md: kept 4 rules
cloud-service/vectorize/skills/cloudflare-vectorize/references/cost-shape.md: kept 2 rules
cloud-service/vectorize/skills/cloudflare-vectorize/references/local-dev.md: kept 2 rules
cloud-service/vectorize/skills/cloudflare-vectorize/references/service-doctrine.md: kept 9 rules
RESULT: file 34 lines
CONTEXT7: /llmstxt/developers_cloudflare_vectorize_llms-full_txt
UNSURE: prefer a vector column in an existing Postgres for a small corpus — design choice, but names no tool of the repository
UNSURE: partition into several indexes to cut query cost — generic cost advice from the pricing page
```

## workers-ai

```text
bundles/cloudflare-workers-ai.md: kept 3 rules
cloud-service/workers-ai/pack.yaml: dropped (metadata, no rule inside)
cloud-service/workers-ai/conventions.md: kept 3 rules
cloud-service/workers-ai/skills/cloudflare-workers-ai/SKILL.md: kept 3 rules
cloud-service/workers-ai/skills/cloudflare-workers-ai/references/pick-and-trade.md: dropped (generic pick trade, docs give)
cloud-service/workers-ai/skills/cloudflare-workers-ai/references/identity-shape.md: kept 3 rules
cloud-service/workers-ai/skills/cloudflare-workers-ai/references/cost-shape.md: kept 1 rules
cloud-service/workers-ai/skills/cloudflare-workers-ai/references/local-dev.md: kept 2 rules
cloud-service/workers-ai/skills/cloudflare-workers-ai/references/service-doctrine.md: kept 9 rules
RESULT: file 36 lines
CONTEXT7: /llmstxt/developers_cloudflare_workers-ai_llms-full_txt
UNSURE: do not stream a structured output — follows from docs, not clearly a choice
UNSURE: "each other token has Workers AI Read" — source says only that write goes to fine-tune management; the read default is my wording, as in d1.md
```

## workers-ssr

```text
cloud-service/workers-ssr/pack.yaml: dropped (metadata, no rules)
cloud-service/workers-ssr/conventions.md: kept 5 rules
cloud-service/workers-ssr/skills/workers-ssr/SKILL.md: pointer
cloud-service/workers-ssr/skills/workers-ssr/references/pick-and-trade.md: kept 1 rules
cloud-service/workers-ssr/skills/workers-ssr/references/service-doctrine.md: kept 3 rules
cloud-service/workers-ssr/skills/workers-ssr/references/artifact.md: kept 3 rules
cloud-service/workers-ssr/skills/workers-ssr/references/pipeline.md: kept 2 rules
cloud-service/workers-ssr/skills/workers-ssr/references/health.md: kept 2 rules
cloud-service/workers-ssr/skills/workers-ssr/references/cost-shape.md: kept 1 rules
cloud-service/workers-ssr/skills/workers-ssr/references/identity-shape.md: kept 3 rules
cloud-service/workers-ssr/skills/workers-ssr/references/local-dev.md: kept 1 rules
cloud-service/workers-ssr/config/wrangler.jsonc: kept 2 rules
cloud-service/workers-ssr/config/.config/mise/tasks/p/_project/deploy.py: dropped (bootstrap ships own deploy task)
bundles/cloudflare-workers-ssr.md: kept 1 rules
RESULT: file 40 lines
CONTEXT7: /llmstxt/developers_cloudflare_workers_llms-full_txt
UNSURE: give the deploy token an expiry; re-issue, do not extend — provider-wide, not service; maybe conventions.md
UNSURE: a separate account where one token must not publish both production and preview — provider-wide, not service; maybe conventions.md
UNSURE: a deploy is a deliberate act, never a branch push; tested and branch-validated first — pipeline contract, not Cloudflare
UNSURE: custom domain by hand vs routes with custom_domain in config — sources disagree; kept "by hand" from identity-shape
```

## workers-static-assets

```text
cloud-service/workers-static-assets/pack.yaml: dropped (metadata, no rules)
cloud-service/workers-static-assets/conventions.md: kept 5 rules
cloud-service/workers-static-assets/skills/workers-static-assets/SKILL.md: pointer
cloud-service/workers-static-assets/skills/workers-static-assets/references/pick-and-trade.md: kept 1 rules
cloud-service/workers-static-assets/skills/workers-static-assets/references/service-doctrine.md: kept 2 rules
cloud-service/workers-static-assets/skills/workers-static-assets/references/artifact.md: kept 4 rules
cloud-service/workers-static-assets/skills/workers-static-assets/references/pipeline.md: kept 1 rules
cloud-service/workers-static-assets/skills/workers-static-assets/references/health.md: kept 1 rules
cloud-service/workers-static-assets/skills/workers-static-assets/references/cost-shape.md: dropped (repeats artifact caching rules)
cloud-service/workers-static-assets/skills/workers-static-assets/references/identity-shape.md: kept 1 rules
cloud-service/workers-static-assets/skills/workers-static-assets/references/local-dev.md: kept 1 rules
cloud-service/workers-static-assets/config/wrangler.jsonc: kept 1 rules
cloud-service/workers-static-assets/config/.config/mise/tasks/p/_project/deploy.py: dropped (bootstrap ships own deploy task)
bundles/cloudflare-workers-static.md: kept 1 rules
RESULT: file 33 lines
CONTEXT7: /llmstxt/developers_cloudflare_workers_llms-full_txt
UNSURE: give the deploy token an expiry; re-issue, do not extend — provider-wide, not service; maybe conventions.md
UNSURE: a separate account where one token must not publish both production and preview — provider-wide, not service; maybe conventions.md
UNSURE: one build for each environment (bundle) vs one build uploaded, not rebuilt for each environment (pipeline.md) — sources disagree; kept the bundle form
UNSURE: custom domain by hand vs routes with custom_domain in config — sources disagree; kept "by hand" from identity-shape
```

## workflows

```text
cloud-service/workflows/conventions.md: kept 4 rules | pointer (binding, step API to docs)
cloud-service/workflows/pack.yaml: dropped (metadata, no rule)
cloud-service/workflows/skills/cloudflare-workflows/SKILL.md: kept 1 rule | pointer
cloud-service/workflows/skills/cloudflare-workflows/references/pick-and-trade.md: kept 2 rules | pointer (comparisons, limits to docs)
cloud-service/workflows/skills/cloudflare-workflows/references/identity-shape.md: kept 3 rules | dropped rest (provider conventions cover tokens)
cloud-service/workflows/skills/cloudflare-workflows/references/cost-shape.md: kept 3 rules | dropped rest (pricing is documentation)
cloud-service/workflows/skills/cloudflare-workflows/references/local-dev.md: kept 2 rules | dropped rest (wrangler commands, dev modes)
cloud-service/workflows/skills/cloudflare-workflows/references/service-doctrine.md: kept 9 rules | pointer (API, lifecycle, limits to docs)
bundles/cloudflare-workflows.md: kept 1 rule | dropped rest (stackgen composition terms)
RESULT: file 40 lines
CONTEXT7: /websites/developers_cloudflare_workflows
UNSURE: the environment is the deployed script; script_name owner must follow the split — mostly docs fact, covered by "an environment is a mode"
UNSURE: observers hold only a read permission — may repeat provider token rule
```

## zero-trust-access

```text
cloud-service/zero-trust-access/pack.yaml: dropped (metadata only, no rules)
cloud-service/zero-trust-access/conventions.md: kept 2 rules (named group; app keeps authorization; rest in conventions.md)
cloud-service/zero-trust-access/skills/zero-trust-access/SKILL.md: dropped (repeats conventions and references)
cloud-service/zero-trust-access/skills/zero-trust-access/references/pick-and-trade.md: kept 1 rule (no many-caller machine API)
cloud-service/zero-trust-access/skills/zero-trust-access/references/identity-shape.md: kept 4 rules (group per mode; group not role; service token; app maps role)
cloud-service/zero-trust-access/skills/zero-trust-access/references/cost-shape.md: kept 1 rule (seat and privilege review)
cloud-service/zero-trust-access/skills/zero-trust-access/references/local-dev.md: dropped (already in conventions.md)
cloud-service/zero-trust-access/skills/zero-trust-access/references/service-doctrine.md: kept 4 rules (few rules, no Block; health probe; pre-production token; no Bypass for automation)
RESULT: file 31 lines
CONTEXT7: /cloudflare/cloudflare-docs
UNSURE: verify the audience of the assertion for this application — docs guidance of JWT validation, kept out
UNSURE: each pre-production environment goes behind Access — source lists it as a fit, not as a rule, kept out
```

## Second source

CANDIDATE: none. The cloudflare and workers-ssr skills of 95octane/backend are
copies of the stackgen-v9.0.0 sources (one line differs: a pointer to
CLAUDE.md). The cloudflare skill of 95octane/devops is the bootstrap skill of
plan 2. linter has no Cloudflare skill.
