# Plan — The skill tools and three sample skills (2026-12-23)

## Goal

After this plan, the catalog has the category `skills` with six tools, and a
repository can select skills, services and project tasks with lists. Three lean
skills show the content rule: `effect`, `flutter` and `cloudflare` with `d1`.
This is plan 2 of 3 of the move of the stack knowledge. The rulings of the user
are in `docs/memory/decisions/2026-12-23-bootstrap-owns-stack-knowledge.md`,
which plan 1 writes.

**Before the run.** The engine of `docs/plans/2026-12-23-pack-values-engine`
must be released by hand:
the user approves the tag, and the workflow writes `cli/VERSION`. An older
engine
stops each sync on the new forms.

**After the landing.** The user examines the three skills (D12).

## Facts the survey established

The survey ran on 2026-12-23 at `f944e20`.

**The sources** are in the clone of claude-plugins, at
`$HOME/Projects/github.com/virajp/claude-plugins`, tag `stackgen-v9.0.0`, below
`plugins/stackgen/stacks/`. Read them with `git -C <clone> show <tag>:<path>`.
Never edit that repository.

| Sample       | Packs                                                                       | Size of the source |
| ------------ | --------------------------------------------------------------------------- | ------------------ |
| `effect`     | `framework/effect`, `bundles/typescript-effect*.md`                         | 20 KB              |
| `cloudflare` | `cloud-provider/cloudflare`, `cloud-service/d1`, `bundles/cloudflare-d1.md` | 64 KB              |
| `flutter`    | `app-framework/flutter` (without `ux-gate`), `bundles/dart-flutter.md`      | 230 KB             |

**The skill model** is the `typescript` skill of `repo/tools/node/`, with three
`[files]` entries. The rules are in `docs/design/tools.md` ("Skills").

**The task model** is `release/{project}/{kind}.py` of `repo/tools/git/`: a
template file and the library `_scripts/release.py`. The old tasks are
`cloud-service/workers-ssr/config/.config/mise/tasks/p/_project/deploy.py` and
`framework/astro/config/.config/mise/tasks/p/_project/icons.py`.

**The port.** `repo/tools/mise/tools.toml` declares the port `p:<id>:deploy`,
which
no tool ships today.

**Local use.** Three local projects have a `wrangler.jsonc`: `site/` of
claude-status and of claude-plugins, and `backend/projects/web/` of 95octane.
`virajp.dev` has an own `p/site/deploy.py`, which uses `cf` with a mode and a
password for staging, and an own `icons.py`; claude-plugins has an own
`p/site/icons.py`. No project uses the new tasks until it is in a list (D6).

**Tests.** No Go test holds the full list of the tools or the packs. Each folder
name in `repo/tools/` becomes a word that the engine cannot use
(`cli/internal/source/notools_test.go`); the survey found no hit for the six
names. `e2e/repo/*` runs on a copy of the real `repo/`. The tests append packs
with the names `extra`, `outer`, `odd`, `x` and `y`.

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

- Each other skill, and the cut of the skills of today: plan 3.
- `docs/sync/vwf.md` as the way of work of vwf: plan 3.
- `ux-gate`, `web-ui` and the ten neutral contracts: they go to vwf.

## Parked

none

## Launch

This folder is already committed and pushed on the branch it was planned on, so
the run's worktree, cut from the integration branch, can see it.

Run in a fresh context:

/vwf:execute docs/plans/2026-12-23-skill-tools-samples

or let the queue pick it, by priority:

/vwf:execute next

or run every runnable plan, highest priority first:

/vwf:execute all
