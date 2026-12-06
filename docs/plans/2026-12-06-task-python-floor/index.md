# Plan — Task scripts follow the Python pin, with a 3.11 floor (2026-12-06)

## Goal

After this plan lands, each Python task and library file runs on any installed
Python 3.11 or later (`python="3"`, `requires-python = ">=3.11"`), so a repo
that pins its Python needs no second Python for the tasks. gcloud runs on the
pinned Python. A repo that pins Python below 3.11, or in a form that cannot be
compared, cannot sync. The e2e task packages run on each Python minor version
from 3.11 to the newest.

The request came from a reviewer finding: every task pinned `python="latest"`,
which is wrong for a repo built on Python with its own version. This is a
**reversal** of D4 and D29 of
`docs/memory/decisions/2026-11-18-python-tasks.md`, confirmed by the user.

## Facts the survey established

- **The task files.** 153 files have `python="latest"` in the one
  `# MISE tools={...}` line and `requires-python = ">=3.14"`: 74 below
  `repo/tools/*/tasks/`, 28 below `macos/tools/*/tasks/`, 4 own tasks
  (`test/10-go.py`, `test/50-local.py`, `vorssaint/diff.py`, `p/cli/local.py`)
  and 47 synced copies below `.config/mise/tasks/`, which the self-sync writes.
  The tools line has five forms, all starting `uv="latest", python="latest"`.
- **No test or engine code checks the task header.**
  `cli/internal/header/header.go` checks only the Synced lines.
- **mise behaviour (tested on mise 2026.12.3, 2026-12-06).** A task header
  `python=""` acts as no entry; `python={}` is refused with a warning;
  `python=">=3.12"` is refused, and the task has no Python; `python="3"` picks
  the newest installed Python 3, not the config pin. `depends = ["python"]` on
  `uv` only orders the install. Inside a task, `mise x --` and `mise where`
  resolve the config pin, not the header, so `setup:deps:50-python`,
  `code:lint:90-uv`, `70-ruff` and `50-pyrefly` already use the pin.
- **The floor.** Six source files import `tomllib` (3.11) — `helpers.py`,
  `gate_files.py`,
  `release.py`, `setup-deps-pinact.py`, `vorssaint-backup.py.tmpl` and
  `vorssaint/diff.py`; nine with the synced copies — so 3.10 cannot work. The
  syntax of all 153 files compiles on 3.9.6, 3.11.18 and 3.12.13. The 220
  standard-library uses resolve on 3.11.18. `mise run test --all` passed (1103
  tests, 4 skipped for a missing claude-plugins clone) in a scratch clone with
  each script locked to `==3.11.*` and, separately, `==3.12.*`, with
  `UV_PYTHON` set.
- **The pin.** A consumer pins Python with `[overrides.mise.tools.python]`
  (or `[overrides.mise_env.<env>.tools.python]`) in
  `.config/bootstrap/tools.toml`; the sync writes it into
  `conf.d/python/mise.<env>.toml`.
- **Check scripts.** A tool's `scripts/check` needs no declaration; the engine
  runs it with `bash` in the repo root for each selected tool, before any
  write, and `bootstrap check` runs it too. Its stdin has the merged tool
  values only, without `[overrides.mise*]`. `bootstrap config show tools
  --format json` prints the raw `tools.toml` with `[overrides]` and honours
  `BOOTSTRAP_VALUES`. Exit 2 with one line per problem stops the sync with
  code 2. Model: `repo/tools/git/scripts/check`; its e2e cases are in
  `e2e/repo/config/config_test.go` (`TestLanding`, `TestCheck`). No existing
  script compares versions.
- **gcloud.** `repo/tools/gcloud/tools.toml` sets `CLOUDSDK_PYTHON` to
  `{{ xdg_data_home }}/mise/installs/python/latest/bin/python`.
  `{ tools = true, value = "{{ tools.python.path }}/bin/python" }` gave the
  pinned 3.11.18 in a test. On the repo side, only `_.path` of
  `repo/tools/node/tools.toml:75` uses `tools = true`; the one `[mise.env]`
  key with a `{ value = …, tools = true }` table is on the Mac side
  (`macos/tools/gcloud/tools.toml:20`). U2's gcloud case proves that the repo
  generator writes it.
- **`python="3"` with no Python installed.** mise resolves `3` against its
  remote list: `mise install --dry-run python@3` gave `python@3.15.2`. With no
  Python installed and no network, a task fails, as with `latest` today.
- **The e2e harness.** `trackedVars` in `e2e/internal/harness/harness.go`
  lists the variables the Go test cache keys on; `UV_PYTHON` is not in it. The
  packages that run Python task or library files include `e2e/repo/tasks`,
  `e2e/repo/commands`, `e2e/repo/pylib`, `e2e/mac` and `e2e/macostools`.
- **Falsified docs.** `CLAUDE.md` (about lines 344, 381-389, 615),
  `docs/sync/tools/python.md:64-75`, `docs/sync/tools/gcloud.md:35-37`,
  `docs/setup/tools.md:62-65` and `:1264-1265`, `docs/design/mac.md:50-52`,
  `docs/sync/migrate.md:1474-1482` (already stale), and the comment of
  `repo/tools/python/tools.toml:41-44`. The last migrate item is M67.
- **Gates.** `mise tasks` lists `code:format`, `code:lint`, `code:precommit`,
  `code:sec` and `test`. CI runs only the engine release workflow. Commit
  types come from `.config/git-conventional-commits.yaml`, with no scopes.
- **Backlog and plans.** No backlog item covers this change; B33 (P0) was
  added for the `zz-repo` pins. The plan index has no active row.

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

- A Python pin in the consumer's own `zz-repo` seed: the check reads only
  `[overrides.mise*]`. The user accepted this for now and asked for backlog
  item B33.
- A Python pin in a consumer's root `mise.toml`, `.tool-versions` or
  `.python-version`: the same reason. The user ruled that a bootstrap tool is
  pinned through overrides, and CLAUDE.md already forbids a Python pin in uv.
- The Mac python tool and the Mac gcloud tool: the Mac Python is not the
  Python a repo wants, so they stay on `latest`.
- The e2e calls `mise x python@latest` in `e2e/mac/commands_test.go` and
  `e2e/repo/tasks/gate_test.go`: they run on the latest Python, which is above
  the floor.
- The shell scripts of `repo/tools/*/scripts/` other than the new check: the
  parked gap `docs/memory/gaps/2026-11-18-engine-scripts-python-parked.md`.

## Parked

- Backlog B33 (P0): refuse a `zz-repo` pin of a tool that bootstrap provides,
  and force the user to pin it with `overrides`. Not a piece of this plan.

## Launch

This folder is already committed and pushed on the branch it was planned on, so
the run's worktree — cut from the integration branch — can see it.

Run in a fresh context — a fresh session, or a runner that `all` dispatches —
whichever kind the plan is:

/vwf:execute docs/plans/2026-12-06-task-python-floor

or let the queue pick it, by priority:

/vwf:execute next

or run every runnable plan, highest priority first:

/vwf:execute all
