# Plan — The engine of the Mac adoption on a used Mac (2026-12-09)

## Goal

After this plan lands, the engine has four generic rules that the catalog
folder `2026-12-09-mac-adoption-catalog` needs. A `[choices]` entry
`{ from = "<path>" }` picks one of the tools that contribute to a key, and
`bootstrap mac detect --add` asks for the pick. An `[overrides.mise.<path>]`
can change a string package or tool to a table, which records an app that
the user adopts in `/Applications`. The Mac sync runs the
`default-<feature>` script of each pick, which reports warnings and errors
and never stops the sync. A contribution can be a template with the values
and packages of its own tool. No catalog tool uses a rule yet, so no
consumer sees a difference.

The framing: the user adopted bootstrap on a Mac that already had Homebrew,
a Homebrew mise and apps in `/Applications`, and the adoption was difficult.
The rulings of 2026-12-09 are in the memory file
`project-mac-adoption-existing-mac.md` and in `decisions` of `index.json`.
This is plan 1 of 2: the user cuts an engine release by hand, then the
catalog folder runs (D14).

No recorded decision is reversed.

## Facts the survey established

The line numbers are of `main` at `66f8110`. A unit finds each site by its
literal.

- **The choices.** `source.Choices` and `source.ChoicesMessages`
  (`cli/internal/source/check.go:606-680`) accept only a list of strings, by
  a top-level key. `values.choiceProblems`
  (`cli/internal/values/merge.go:459-481`) examines `v.Has(k)` at the top
  level. `mac detect` renders a template package key once for each list
  choice (`cli/internal/core/packages.go:230-281`).
- **The merge.** `values.Merge` (`cli/internal/values/merge.go:285-457`)
  merges defaults, contributions (`contributorsMerge`, :120-146), the derive
  output, the user values and the overrides file, then examines the choices.
  A contribution is never rendered. The callers are
  `cli/internal/macos/macos.go:533`, `cli/internal/cli/values.go:366` and
  `cli/internal/repo/context.go:18`.
- **The overrides.** `misegen.Overrides`
  (`cli/internal/misegen/generate.go:162-238`) runs `overridesTemplate`
  (`cli/internal/misegen/templates.go:21-73`); `se_has` (:14) is true only
  for a value that is not a table at the same path, so an override below a
  string package gives "no selected tool has …". The apply is in
  `miseTemplate` (about :98-102). The render of a `tools.toml` is
  `Generator.read` (`generate.go:416-462`), with `.config`, `.all` and
  `.env`.
- **The scripts.** `source.ScriptNames` is `derive`, `check`, `after`,
  `detect`, plus `migrate-<tool>`
  (`cli/internal/source/inventory.go:25-38`). The runner runs each script
  with bash and the input JSON on stdin (`cli/internal/scripts/scripts.go`);
  `Restart` reads `{ "restart": "<reason>" }` of an after script, and a
  failed after script stops the sync with code 2.
- **The sync order.** `state.run` (`cli/internal/macos/macos.go:240-438`):
  render, stale files, dry-run exit, manifest, `after("all")`, restart
  (exit 4, `fail.Terminal`, no `recordCommit`), `recordCommit`, summary.
  `firstSetup` (:460-494) runs the init stage and exits 4. No step gathers
  errors and exits 1 at the end today.
- **The prompts.** `app.interactive`, `app.readLine` and `app.consent`
  (`cli/internal/cli/git.go:36-80`). `detect` is
  `cli/internal/cli/select.go:134-262`.
- **The e2e cases.** `e2e/mac/mac_test.go` holds one `TestMac` with a case
  list; `e2e/mac/sync_test.go` has the helpers `expect`, `prepend` and
  `appendTo` (:21-45), and `e2e/mac/helpers_test.go` has `useConfig` (:480); the
  fixtures are `macos/fixtures/config/` and
  `macos/fixtures/repo/`.
- **The agnostic rule.** `TestEngineNamesNoTool`
  (`cli/internal/source/notools_test.go:105-158`) fails on a tool name in an
  engine string literal. The decision
  `docs/memory/decisions/2026-11-28-engine-names-no-domain-knowledge.md`
  also bans feature and folder names.
- **Outside facts.** mise: a `brew-cask` package accepts `appdir` and
  `adopt`; `[bootstrap.brew] adopt` sets the default (Context7,
  `/jdx/mise`). `ssh-keygen -Y sign` reads `SSH_AUTH_SOCK`, not
  `IdentityAgent` (the reason for `sign_program` in the catalog).
- **The docs that this folder falsifies:** `docs/design/tools.md` (the
  `[choices]` and `[contributes]` rules, the script names),
  `docs/design/cli.md` (the values of a tool, the exit codes),
  `docs/design/mac.md` ("The run order", :249, and "The first setup and
  exit 4", :289), `docs/design/mise.md` (the
  overrides), `CLAUDE.md` ("Tests").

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
assumption.

A unit completes every edit that does not depend on an answer, never builds on
a part an answer can change, then returns all its open questions in one block.
Its edits stay uncommitted in the worktree. The orchestrator asks the user,
records each answer in `decisions`, and resumes the unit with the question ids
and answers; the resumed unit applies them and returns the whole block again.

## Out of scope

- Any change to `macos/tools/`, `docs/setup/` or `docs/sync/`: the catalog
  folder `2026-12-09-mac-adoption-catalog` owns them (D14).
- `mac detect` reports of the apps in `/Applications` and of a Homebrew
  mise: the user ruled that the AI steps find them (no Homebrew knowledge in
  the engine).
- Nested question keys (`[questions."github.email"]`): the user ruled flat
  forge values with a prefix, so no engine change is necessary.
- A pass of `--skip` through the `[runner]`: the user runs the sync command
  in a terminal.

## Parked

- The TUI defaults screen: a screen that shows and changes the picks. It
  comes after the test on the Mac, in the artifact `QGqhhDrKesC3N2Kz7x1nr5`
  (`docs/memory/gaps/2026-12-09-tui-defaults-screen-parked.md`).
- The categories: `[tools.mise.defaults.categories]`, the script
  `scripts/default` and its candidates rule, with the first category script
  (`docs/memory/gaps/2026-12-09-category-defaults-parked.md`).

## Launch

This folder is already committed and pushed on the branch it was planned on, so
the run's worktree — cut from the integration branch — can see it.

Run in a fresh context — a fresh session, or a runner that `all` dispatches —
whichever kind the plan is:

/vwf:execute docs/plans/2026-12-09-mac-adoption-engine

or let the queue pick it, by priority:

/vwf:execute next

or run every runnable plan, highest priority first:

/vwf:execute all
