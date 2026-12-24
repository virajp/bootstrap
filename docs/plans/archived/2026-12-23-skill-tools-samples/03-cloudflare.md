# U3 — cloudflare: the services list, the skill with d1 and the deploy task

- **Read first:** `repo/tools/cloudflare/`,
  `repo/tools/git/tasks/release.py.tmpl`,
  the skill `typescript` of `repo/tools/node/files/`, and the sources of
  `cloudflare` and `d1`.
- **Lazy-load:** the docs of `cf` in Context7
  (`/websites/developers_cloudflare_cf`), `repo/tools/git/scripts/check`,
  `repo/tools/mise/tasks/helpers.py` (`run_tool`).

## Ruling

> D1: The user ruled: "I want only customisation to be retained in skills. For
> anything that can be retrieved from documentation must point to `context7` or
> respective documentation sites. Apply this policy across board so that we have
> leaner and more relevant skills". A skill keeps only: a choice of the owner, a
> tie to bootstrap (a task, a value, a seed, a file location) and a trap that
> comes from the setup of the owner. A fact that the docs of the product give is
> removed, also when it is useful, and a pointer to the docs replaces it: the
> Context7 library id, which the unit finds with resolve-library-id, and the URL
> of the docs. An item with no customisation gets only its pointer. No code
> example stays, except the shape of an own helper that no docs can give. The
> full old text stays at the tag stackgen-v9.0.0 of claude-plugins. All text is
> ASD-STE100.

> D3: The user agreed on one skill for each product. The tool ships one skill,
> cloudflare, whenever claude.skills is true. [tools.cloudflare] services is a
> list with the default [] and the choices of all services: ai-gateway,
> ai-search, analytics-engine, browser-rendering, containers, d1,
> durable-objects, email-service, hyperdrive, images, kv, pipelines, queues, r2,
> realtime, secrets-store, vectorize, workers-ai, workers-ssr,
> workers-static-assets, workflows, zero-trust-access and agents. SKILL.md gives
> one line for each selected service with its pointer to the docs. A service
> with customisation also has references/<service>.md with when =
> ["claude.skills", "cloudflare.services:<service>"]. This plan ships the
> reference file of d1 only; plan 3 does the others.

> D4: The user keeps the names p:<project>:<task>. The entry
> p/{project}/deploy.py has mode = "template", each = "projects.{project}" and
> when = ["cloudflare.deploy:{project}"]; [tools.cloudflare] deploy is a list
> with the default []. The file calls main(project, folder) of the library
> _scripts/cloudflare.py. The library uses cf, not wrangler, because the tool
> installs npm:cf. It first stops with code 1 when the folder of the project has
> no cloudflare.config.ts, and names cf migrate: cf reads only
> cloudflare.config.ts, and the Cloudflare docs tell a user with a wrangler
> config to run cf migrate before cf deploy. The docs differ about what cf
> deploy does before that (a stop, or a new config for the wrong Worker), so the
> task never calls it there. Then it runs, with helpers.run_tool in the folder,
> env NODE_ENV=production cf deploy: mise x sets the env of the mise config
> again, and the global config of the owner sets development, so the value must
> be set inside mise x. The libraries ship with their tool in each repository,
> as `_scripts/release.py` does. The flags --mode <mode> and --dry-run go to cf
> unchanged; there is no list of modes in bootstrap. cf builds the project
> itself and reports a missing credential itself. No wrangler.jsonc and no
> cloudflare.config.ts is shipped.

> D6: The check script of the tool (scripts/check of cloudflare and of node)
> stops the sync with code 2 and names the project and the names of
> [projects.*]. The engine only tests the names that exist, so without this
> check a wrong name gives no task and no message. The script also stops with
> code 2 when the repository has an own file at p/<project>/deploy.py or
> p/<project>/icons.py, or the same name without .py, or a folder
> p/<project>/deploy/ or p/<project>/icons/ with a _default file, with no Synced
> from bootstrap header: the user removes the own file or takes the project off
> the list. So the sync never writes over an own task. virajp.dev and
> claude-plugins have such own tasks, and keep them until their owner changes
> them. A task in a [tasks] table of the mise config is not examined.

> D8: One skill, flutter, for each repository with a pubspec.yaml
> (requires_found) and claude.skills: the tool is selected only in a Flutter
> repository, so no list is necessary. The knowledge of flutter-ios and
> flutter-android of stackgen goes into this skill when it is customisation.
> ux-gate of the flutter pack does not come: it goes to vwf. A repository with
> an own copy of stackgen at the path of a new skill (95octane has cloudflare,
> effect and flutter) gets the skill of bootstrap at its next sync. This is
> accepted: git has the old text, and the migration prompt of plan 3 reads it
> from there and removes the old reference files.

> D9: The form of today (docs/design/tools.md, Skills): SKILL.md as a template
> with the two header lines in the frontmatter, references/conventions.md as a
> copy, and the seed references/local.md. conventions.md holds at most 25 lines.
> The source of SKILL.md has at most 60 lines, and for cloudflare also one
> pointer line for each service, and a reference file of a service at most 40.
> The frontmatter and the lines of the Synced from bootstrap header do not
> count.

## Edits

0. **Precondition.** Read `cli/VERSION`. It must be newer than `7.0.1`, and
   `git tag --list 'bootstrap@*'` must have a tag that contains the commits of
   `2026-12-23-pack-values-engine`. If not, change nothing and return a gap: the
   user must release the engine first.
1. **`repo/tools/cloudflare/tools.toml`** — `services`, `deploy`, the choices,
   the
   skill entries, the library and the task.
2. **`repo/tools/cloudflare/files/.claude/skills/cloudflare/`** —
   `SKILL.md.tmpl`,
   which gives a line for each item of `services`, `references/conventions.md`,
   `references/local.md` and `references/d1.md`. In `d1.md`, keep the choices of
   the owner, for example one database id for each environment and an explicit
   step for the migrations. The size limit, the dialect and the prices are docs.
   Where the source names a `wrangler` command, name the `cf` command only when
   the docs of `cf` give it, else point to the docs.
3. **`repo/tools/cloudflare/tasks/`** — the template and the library of D4.
4. **`repo/tools/cloudflare/scripts/check`** — D6 for `deploy`.
5. **`repo/tools/cloudflare/scripts/detect`** — also match
   `cloudflare.config.ts`,
   at the root as today, because `cf migrate` replaces the wrangler file.
6. **`repo/tools/mise/tools.toml`** — only the comment that no tool ships
   `p:<id>:deploy`. The port stays declared there, because the task name has a
   `{project}`. `icons` gets no port.

## Verification

- `mise x -- shellcheck repo/tools/cloudflare/scripts/check` is green.
- With the real mise, and a fake `cf` first on PATH that prints `NODE_ENV`, the
  task runs `cf deploy` in the folder of the
  project with `NODE_ENV=production`, passes `--mode` and `--dry-run`, and exits
  with the code of `cf`. Without `cloudflare.config.ts`, `cf` does not run.
- `mise x -- mise run code:format --all` is green.

## Guardrails

- Never run a real deploy.

## Commit

`feat: a cloudflare skill by service, and the deploy task of a project`
