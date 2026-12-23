# Plan — The stack knowledge as lean skills and packs (2026-12-23)

## Goal

After this plan, bootstrap owns all the stack knowledge of stackgen: each skill
is lean, 61 packs replace the 62 bundles, and three prompts tell vwf, each
repository and claude-plugins what to do. This is plan 3 of 3. The rulings of
the user are in
`docs/memory/decisions/2026-12-23-bootstrap-owns-stack-knowledge.md`.

**Before the run.** The user must accept the three sample skills of
`docs/plans/2026-12-23-skill-tools-samples`. The record is
`docs/memory/decisions/2026-12-23-lean-skill-samples.md`. Each unit of wave 1
stops without it.

**After the landing.** A session in claude-plugins does the handoff prompt, and
releases vwf. Then the user runs `docs/sync/stackgen.md` in each repository that
stackgen shaped. The survey found six: `95octane` with its members `backend`,
`frontend` and `devops`, `linter` and `virajp.dev`. A GitLab product of six
repositories (`dnl/incident-guardian`) also has the lockfile. The prompt works
there too, and the user decides if and when to run it.

## Facts the survey established

The survey ran on 2026-12-23. bootstrap was at `f944e20`.

**The sources** are in `$HOME/Projects/github.com/virajp/claude-plugins`, tag
`stackgen-v9.0.0`, below `plugins/stackgen/stacks/`: 52 packs, about 43,000
lines,
and 62 bundles. Read them with `git -C <clone> show <tag>:<path>`.

**The packs by unit.** `fw` is `framework`, `cs` is `cloud-service`, `cp` is
`capability-provider`.

| Unit | Packs                                                                                                                                                |
| ---- | ---------------------------------------------------------------------------------------------------------------------------------------------------- |
| U2   | `fw/astro`, `fw/html`, `stylesheet/tailwindcss`, `stylesheet/stylex`, `stylesheet/plain-css`; bundles only: hono, react, refine, turbo, npm-registry |
| U3   | `cloud-provider/cloudflare`, `fw/cloudflare-agents`, each `cs/` pack of Cloudflare except `d1`                                                       |
| U4   | `cloud-provider/gcp`, `cs/cloud-run`, `cs/cloud-sql`, `cs/gke`, `cs/firebase-auth`, `cs/firebase-messaging`, `cs/firebase-storage`, `cs/firestore`   |
| U5   | `fw/android`, `app-framework/compose`, `app-framework/swiftui` (without `ux-gate`)                                                                   |
| U6   | `cp/fnox`, `ci-system/github-actions`; bundle only: pulumi                                                                                           |
| U7   | `datastore/postgres`, `cp/oidc`, `cp/otel-lgtm`, `cp/temporal`, `deploy-target/container-image`, `cp/audit-store-d1`, `cp/audit-store-postgres`      |

**The members of each bundle.** The frontmatter keys `tools:` and `packs:` of a
bundle name them. A pack `framework/<x>` or `stylesheet/<x>` is a skill of
`node`
(`android` for `android`), a `cloud-service` is a service of its provider, and
`firebase-*` and `firestore` are services of `firebase`. `gcp-cloud-sql` gives
`gcloud` (cloud-sql) and `firebase` (auth, storage). `gcp-firebase` gives
`gcloud`
and `firebase` (firestore, auth, storage, messaging).
`typescript-cloudflare-agents`
gives `node` (effect), `pnpm` and `cloudflare` (agents).
`typescript-effect-temporal` gives `node` (effect), `pnpm` and `temporal`.
`pnpm-turbo` gives `pnpm` and `node` (turbo).

**The skills of today.** Repo: `typescript`, `pnpm`, `kotlin`, `gradle` (`java`)
and
`swift`. Mac: `secrets` (`fnox`), `mac-setup` (`mise`) and `git-identity`
(`git`).
Each has 47 to 100 lines in three files.

**Places in claude-plugins outside `plugins/stackgen`** (branch `develop`,
`d75ec4f9`), for the handoff prompt:

- Contract and vwf: `plugins/vwf/assets/` (`stack-adapter.md`,
  `bootstrap-contract.md`, `harness.md`, `stack-vocabulary.md`, `vwf-config.md`,
  `execute-stages.md`), `plugins/vwf/agents/execute-ux-reviewer.md`,
  `plugins/vwf/skills/architecture/` (`SKILL.md`, `references/stack-menu.md`,
  `references/derive-from-product.md`),
  `plugins/vwf/skills/setup/references/materialize.md`,
  `plugins/vwf/skills/doctor/references/stack-checks.md`,
  `plugins/vwf/.claude-plugin/plugin.json`, `.claude-plugin/marketplace.json`.
- Code: `scripts/src/check.ts` (lines 1009 and 1050),
  `scripts/src/inventory.ts`,
  their tests, `.config/mise/tasks/p/plugins/inventory.py`,
  `.config/pre-commit-config.yaml`,
  `.config/mise/tasks/release/stackgen/{local,production}.py`.
- Docs: `readme.md:349`, `.claude/docs/repo-shape.md`, `.claude/skills/`
  (`plugin-authoring`, `skill-kit`, `stackgen-plugin`, `vwf-plugin`), and in
  `site/src/content/docs/`: `plugins/stackgen.md`, `plugins/vwf.md`,
  `how-to/operate/choosing-your-stack.md`, `how-to/greenfield/*.md`,
  `how-to/brownfield/onboard-existing-codebase.md` and
  `how-to/brownfield/migrate-old-vwf-repo.md`.

## Unit contract

Every unit prompt carries, in order: its ruling quoted from this plan, its
owned paths plus "touch nothing outside this list", the facts section, the
plan's shared files, and the return block below. A unit never bumps a version,
never runs a generator, never edits a doc, never adds a dependency the plan
does not list, never commits. A unit deletes with plain `rm`, never `git rm` —
it stages nothing. A unit never writes a lock file — the file a package
manager or a toolchain manager writes to pin what it resolved — with Write,
Edit, `sed` or a script: a lock file changes only as the output of the CLI
that owns it, the command the stack's package-manager conventions name, and
the unit keeps what that CLI wrote. A unit whose manifest change moves a lock
file lists that lock file in its `owns` beside the manifest.

A unit returns exactly this block and nothing else — no file contents, no diff:

    CHANGED: <path> — <one line>            (one per file)
    DECIDED: <what> — <why>                 (choices made inside scope, or none)
    DOCS FALSIFIED: <path> — <passage>      (reported, never edited; or none)
    QUESTION Q<n>: <the question, readable alone>
    OPTIONS Q<n>: <option 1, the recommendation> — <consequence> | <option 2> — <consequence> [| <option 3> | <option 4>]
    WHY Q<n>: <path:line or plan section> — <why the plan does not decide it>

The three QUESTION lines repeat per question, `n` counting from 1 in the
block, with two to four options; a block with no question carries the one
line `QUESTION: none`. A question is a point the plan does not decide and the
unit cannot settle inside its scope; the unit never proceeds on an
assumption. A `GAP:`, `GAPS:` or `UNRESOLVED:` line from a folder written
before this rule is read as a question with no options, and the orchestrator
writes the options itself.

A unit completes every edit that does not depend on an answer, never builds on
a part an answer can change, then returns all its open questions in one block.
Its edits stay uncommitted in the worktree. The orchestrator asks the user,
records each answer in `decisions`, and resumes the unit with the question ids
and answers; the resumed unit applies them and returns the whole block again
(the execute skill's `references/questions.md`).

## Out of scope

- An edit of claude-plugins, and the release of vwf.
- The run of the migration prompt in a repository.
- A `bun` tool.
- A skill for the HTTP server of Effect: B105 of claude-plugins waits for the
  user.
- The six `flutter-*` packs of `docs/design/packs.md`.

## Parked

none

## Launch

This folder is already committed and pushed on the branch it was planned on, so
the run's worktree, cut from the integration branch, can see it.

Run in a fresh context:

/vwf:execute docs/plans/2026-12-23-stack-knowledge-content

or let the queue pick it, by priority:

/vwf:execute next

or run every runnable plan, highest priority first:

/vwf:execute all
