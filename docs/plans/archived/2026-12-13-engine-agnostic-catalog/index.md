# Plan — The Mac backend tools ship their inventory scripts and kinds (2026-12-13)

## Goal

After this folder lands, `bootstrap mac detect` scans the Homebrew formulas,
the casks and the App Store apps again, through the inventory scripts of the
`homebrew` and `mas` tools, and the TUI shows the kind of each Mac tool and
its uninstall line from the `[kinds]` tables. This is folder 2 of 2. It
requires `docs/plans/2026-12-13-engine-agnostic-engine` and the release of
that folder by hand (keep K1). No reversal.

## Facts the survey established

**The engine folder** gave the engine the script name `inventory` (Mac side
only) and the table `[kinds."<prefix>"]` (Mac side only), with the reserved
name `"[mise.tools]"`; see its `index.md` and decisions D2, D3 and D12. The
released engine before it refuses both, so this folder waits for the
release.

**The scan of today** (before the engine folder,
`cli/internal/core/packages.go:156-202`): `brew leaves --installed-on-request`
and `brew list --cask` gave the offered packages, `brew list --formula` the
dependencies, `mas list` the App Store apps (the leading number of each
line). A catalog key `brew:<tap>/<name>` matched the brew name `<name>`. A
missing command gave the notes "brew is not installed, so Homebrew packages
are not scanned" and "mas is not installed, so App Store apps are not
scanned". `KindOf`: `brew:` or a `[mise.tools]` key is a terminal app,
`brew-cask:` or `mas:` a desktop app, which wins.

**The tools.** `macos/tools/homebrew/` has `files/`, `tasks/` and
`tools.toml`, no `scripts/`. `macos/tools/mas/` has only `tools.toml`
(`"brew:mas" = "latest"`). The only Mac scripts today are
`macos/tools/1password/scripts/default-ssh-agent` and
`macos/tools/bitwarden/scripts/default-ssh-agent`.

**Tests.** `e2e/macostools/` runs the catalog of `macos/tools/` in a scratch
`HOME`; `sshkey_test.go` runs a catalog script with fake commands. The TOML
golden `cli/internal/source/testdata/toml-yq.golden` hashes each TOML file of
`repo/` and `macos/` (`cli/internal/source/toml_test.go:16-17,36`), so U4
regenerates it.

**Docs.** `docs/setup/tools.md` (`:94-100` the key format, `:961-964` the
prune of `upgrade:brew`, and the sections of `homebrew`, `mas`, `mise`).

**Commit convention.** `.config/git-conventional-commits.yaml`: `feat`,
`fix`, `perf`, `refactor`, `revert`, `test`, `ops`, `docs`, `merge`, `wip`;
no scopes.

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

- Any change to `cli/`: the engine folder did it, and it is released. The
  one exception is the test data `cli/internal/source/testdata/toml-yq.golden`
  (U4), which ships in no release.
- A change to a package key of a Mac tool.

## Parked

None.

## Launch

This folder is already committed and pushed on the branch it was planned on, so
the run's worktree — cut from the integration branch — can see it.

Run in a fresh context — a fresh session, or a runner that `all` dispatches —
whichever kind the plan is:

/vwf:execute docs/plans/2026-12-13-engine-agnostic-catalog

or let the queue pick it, by priority:

/vwf:execute next

or run every runnable plan, highest priority first:

/vwf:execute all
