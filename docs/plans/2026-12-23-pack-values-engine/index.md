# Plan — Pack values, pack labels and list conditions in the engine (2026-12-23)

## Goal

After this plan, a pack can select skills and give labels, a repository can have
its own packs, and an entry of a tool can depend on an item of a list. No
shipped
file uses it yet. This is plan 1 of 3 of the move of the stack knowledge of
stackgen to bootstrap (`docs/prompts/2026-12-22-stackgen-knowledge.md`). A
release of the engine by hand comes next, then
`docs/plans/2026-12-23-skill-tools-samples`.

**Reversals** of
`docs/memory/decisions/2026-11-28-tool-skills-are-bootstraps.md`:
the other stack knowledge no longer stays in stackgen, `ux-gate` goes to vwf,
and a stricter content rule replaces its D5. U5 writes the new record.

## Rulings of the user

The user ruled these points on 2026-12-22 and 2026-12-23. They cover the three
plans. U5 writes them to the decision record.

1. bootstrap owns the copied knowledge and writes it again at each sync. A
   repository does not edit its copy; its own rules go to
   `references/local.md`.
2. Each skill goes to its language or tool. `node`: effect, astro, html,
   tailwindcss, stylex, plain-css. `cloudflare`, `gcloud`, `firebase`,
   `android`, `flutter`, `swift`, `fnox` and `github` own the knowledge of their
   products. Lists in the values select the optional ones.
3. "I want only customisation to be retained in skills. For anything that can
   be retrieved from documentation must point to `context7` or respective
   documentation sites. Apply this policy across board". This replaces D5 of
   `2026-11-28-tool-skills-are-bootstraps.md`, and it also applies to the
   skills of today.
4. One skill for each product. `cloudflare`, `gcloud` and `firebase` have one
   skill each, with a short reference file for each service (`services`).
5. The bundles become packs, with values and labels. A repository keeps its own
   packs in `.config/bootstrap/packs.toml`.
6. A new category `skills`, visible in the TUI, holds the tools that are only a
   skill: postgres, oidc, otel-lgtm, temporal, container-image, audit-store.
7. `ux-gate` stays with vwf. The ten neutral contracts of stackgen go to vwf
   too, with the generator and the reputation check.
8. The task names `p:<project>:<task>` stay. Lists in the values name the
   projects of each task. No `wrangler.jsonc` is shipped.
9. The migration of a repository that stackgen shaped is a prompt,
   `docs/sync/stackgen.md`, to run after the release of the new vwf.
10. bootstrap ships hono, react, refine, turbo, npm-registry, pulumi and the
    framework temporal. The generator is only for a product that bootstrap does
    not know, and the repository owns its result.
11. vwf reads the packs and the skills directly from bootstrap, with no payload
    and no template file.
12. Three plans: the engine, then the structure with three sample skills, then
    all the other content after the user examined the samples.

## Facts the survey established

The survey ran on 2026-12-23 at `f944e20`. Find each function by its name when a
line number is old.

**when.** `cli/internal/source/when.go:8` `When` reads a boolean at a path split
on dots. `whenOK` (`source/inventory.go:140`) refuses only empty parts,
whitespace and `!`, so an engine of today accepts `node.skills:effect` and does
not ship the entry. A `when` that is not a string stops with code 2
(`inventory.go:321`), so the list form fails cleanly in an old engine. Permitted
entry keys: `inventory.go:180`, `:187`. `FileEntry.When` and `Each` are strings
(`source/manifest.go:28-39`), copied to `File` at `inventory.go:102`. Callers:
`repo/scripts.go:157`, called at `repo/repo.go:429`, before the expansion of
`each` at `:441`; `macos/plan.go:32`. `when` reads the merged values; `each`
reads the raw values folder (`repo/rules.go:49`).

**each.** `source/each.go:40`: `projects.{project}` is a valid path. `Expand`
gives one file for each table, sorted. It is repo-only and needs
`mode = "template"` (`inventory.go:403-419`). `.each.value` of a project holds
`folder`. The model is the entry `release/{project}/{kind}.py` of
`repo/tools/git/tools.toml`.

**choices.** `choiceProblems` (`values/merge.go:541`) refuses each value that is
not a string. Lists merge by append (`merge.go:495`).

**schema.** The keys `projects*` have no `Sync` (`schema/schema.go:92-94`).
`needsSync` is in `cli/internal/cli/values.go`. `ToolKey` (`schema.go:593`)
tells
if a tool has a value key.

**Packs.** `ReadPacks` (`source/packs.go:103-168`) accepts only `{}` and
`required`; `description` is the one reserved key (`:48`, `:128`); the order
comes
from a line scan (`:183`). `CheckPacks` (`selection/selection.go:125-182`) runs
on
each sync. Callers of `ReadPacks`: `selection.go:38`, `core/state.go:157`,
`source/check.go:631`, `cli/catalog.go:111`. `addPack` is
`core/plan.go:1185-1275`, with the stop "is already selected" at `:1248`, `walk`
at `:1155`, `add` at `:1114`; `SetValue` (`:1094`) writes only strings.

**The values folder.** Three named files (`values/values.go:20-41`,
`cli/values.go` `fileNames`); `config show` lists them. Nothing refuses another
file there. The headers are at `core/plan.go:32-33`.

**The JSON.** `cli/catalog.go:62-139`; lists are `[]`, never null
(`catalog_test.go:71`). New fields keep contract version 1
(`contract/contract.go:14`).

**The TUI.** `tui/packs.go:93-135`, `:210-241`, `:359-390`; the review lines are
at
`tui/review.go:420`.

**The tests of today that refuse the new form.** `selection/form_test.go:22-50`,
`:135-145`; `e2e/repo/files/packs_test.go:52-77`; `e2e/mac/mac_test.go:45-99`;
`e2e/repo/selection/selection_test.go:140-165`; the goldens
`selection/testdata/*pack*.golden`.

**No tool names.** `TestEngineNamesNoTool` (`source/notools_test.go:276`) scans
the
string literals of non-test Go files. No help text or message can name `node`,
`cloudflare` or another tool.

**Release.** `cli/VERSION` is the minimum engine of a clone, 7.0.1 today. The
workflow writes it after the tag `bootstrap@X.Y.Z`. `docs/design/cli.md` ("The
release of the engine") gives the order: engine, tag, pin commit, catalog.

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

- The catalog files that use the new forms: plans 2 and 3 (D8).
- Own packs on the Mac side: no plugin composes a stack there.
- A record of an added pack in the values file: vwf keeps the pin.
- The release itself: the user starts it by hand.

## Parked

none

## Launch

This folder is already committed and pushed on the branch it was planned on, so
the run's worktree, cut from the integration branch, can see it.

Run in a fresh context:

/vwf:execute docs/plans/2026-12-23-pack-values-engine

or let the queue pick it, by priority:

/vwf:execute next

or run every runnable plan, highest priority first:

/vwf:execute all
