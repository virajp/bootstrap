DECISION 2026-12-06 ★4 | repo:bootstrap, the Python task and library files,
repo/tools/python, repo/tools/gcloud, test:60-python | each task runs on
python="3" with requires-python ">=3.11"; a check of the python tool refuses
a pin below 3.11 or a form it cannot compare; gcloud follows the pin; the e2e
task packages run on each minor from 3.11, each with its own Go build cache |
alt rejected: python="latest", "", {}, a range, a pin written by the sync;
`>=3.12`; keep `>=3.14`; a rule in the engine; the full suite for each minor

# The task Python floor of 3.11

The user ruled this in the plan `docs/plans/2026-12-06-task-python-floor`
(its decisions D1 to D18). A reviewer found that every task pinned
`python="latest"`, which is wrong for a repository built on Python with its
own version: such a repository got a second Python for the tasks.

## Reversal (D3)

The user confirmed ("Yes, confirm") the reversal of D4 and D29 of
`2026-11-18-python-tasks.md`: the `# /// script` block no longer has
`requires-python = ">=3.14"`, and the one tools line no longer names a fixed
Python (`python="3.14"`, later `python="latest"`). The old record stays as
history. Rejected: keep D4 and D29.

## The task header (D1, D2, D8)

- **The tools line (D1).** `python="3"`. mise resolves the prefix to the
  newest installed Python 3; on a machine with only the pin installed, that
  is the pin, with no second Python. The project tasks keep the pin through
  `mise x --`. With no Python 3 installed, mise resolves `3` against its
  remote list and installs the newest Python 3; with no Python and no
  network a task fails, as with `latest` before. Rejected: `python="latest"`
  (always a second Python next to a pin); `python=""` (mise treats it as no
  entry); `python={}` (mise refuses the tools line); `python=">=3.12"` (mise
  refuses a range, and the task has no Python); a pin that the sync writes
  into each header (155 templates or an engine rule).
- **The floor (D2).** `requires-python = ">=3.11"`. Six source files import
  `tomllib` (3.11): `helpers.py`, `gate_files.py`, `release.py`,
  `setup-deps-pinact.py`, `vorssaint-backup.py.tmpl` and `vorssaint/diff.py`.
  `bootstrap` supports no repository that pins Python below 3.11. Rejected:
  `>=3.12` (needlessly high); keep `>=3.14` (refuses a pin of 3.11 to 3.13).
- **The Mac tasks (D8).** They change too, so one rule covers every Python
  task. The Mac `python` tool stays on `latest`, so on the Mac `python="3"`
  gives the same Python as before. Rejected: leave the Mac tasks on
  `python="latest"`.
- **An old mise Python (D15).** Before the `python` tool of a repository is
  installed, the newest mise Python 3 of a machine can be below 3.11, so
  `python="3"` picks it and uv refuses the task. Accepted as an edge case:
  the Mac `python` tool installs the latest Python, and a fresh CI runner has
  no Python, so mise installs the newest. `mise install python@latest` fixes
  it. Rejected: an extra guard in each task or in `setup:configs`.

## The pin of a repository (D4, D5, D9)

- **Where the rule lives (D4).** A check script of the `python` tool,
  `repo/tools/python/scripts/check`, on the model of the `git` check. It reads
  the raw values with `bootstrap config show tools --format json`
  (`BOOTSTRAP_BIN`, else `mise x -- bootstrap`), so it honours
  `BOOTSTRAP_VALUES`, and examines `[overrides.mise.tools.python]` and each
  `[overrides.mise_env.<env>.tools.python]`. Each problem is one line, then
  exit 2. The sync and `bootstrap check` run it. Rejected: a rule in the Go
  engine (the engine names no tool); a derive script (it does not stop the
  sync).
- **The accepted values (D5).** No override, `latest` and `3` pass. `X.Y` and
  `X.Y.Z` pass from 3.11. `prefix:<number>` and `{ version = "<number>" }`
  compare as the number. Each other form (`ref:`, `path:`, `sub-N:`, a table
  with another key, another string, a value that is not a string) cannot be
  compared, and the user ruled "Refuse it": the message asks for a version
  number of 3.11 or later. Rejected: let such a form pass.
- **The migration (D9).** M68 of `docs/sync/migrate.md`: raise a pin below
  3.11, or in a refused form, to a version number of 3.11 or later;
  optionally move an own Python task to `python="3"` and `">=3.11"`.
  Rejected: no item (a consumer with an old pin meets a stopped sync with no
  guide).

## gcloud (D6)

`CLOUDSDK_PYTHON = { tools = true, value = "{{ tools.python.path }}/bin/python"
}`
in `repo/tools/gcloud/tools.toml`: the pinned Python of the `python` tool,
else its latest. Rejected: keep
`{{ xdg_data_home }}/mise/installs/python/latest/bin/python` (wrong with a
pin, and missing on a CI runner with only the pin). The Mac `gcloud` tool
stays on `latest`.

## The tests on each minor (D7, D14, D16, D18)

- **The part (D7).** The own part `test:60-python` runs the e2e packages that
  run a Python task or library file (`e2e/repo/tasks`, `e2e/repo/commands`,
  `e2e/repo/pylib`, `e2e/repo/migrate`, `e2e/mac`, `e2e/macostools`) once for
  each minor from 3.11 to the major.minor of `mise latest python` (30 s
  timeout; without it, the newest installed minor and one warning). The user
  ruled the patch ("excluding patch which can be latest"): the newest
  installed patch of each minor, and `mise install python@3.N` only when none
  is installed. Each run sets `UV_PYTHON` and puts that Python first on PATH,
  because some cases run `python3` from PATH. The user ruled the scope: "Task
  packages only". The harness adds `UV_PYTHON` to `trackedVars`. The run on
  the latest Python by `test/50-local` stays. Rejected: the full suite for
  each minor (about 15 minutes more for each run); no cache key.
- **No log (D14).** The part prints the gotestsum result of each minor and one
  error line for each failed minor, and writes no JSON log and no slowest
  list; those stay with `test/50-local`. Rejected: one log for each minor;
  one log in total.
- **The versions that count (D16).** The user accepted ("Accept all four"):
  only a plain `X.Y.Z` counts; a prerelease, an rc or a free-threaded build is
  skipped. With no minor of 3.11 or later, the part fails with exit 1; it
  never passes with no run. Rejected: count every entry; pass with nothing
  run.
- **A Go build cache for each minor (D18).** `go test` keeps one input log for
  each package, so a shared cache keeps the result of the minor that ran
  last only, and each run tested each minor again. The user ruled: "Give
  each minor its own Go build cache": each run sets
  `GOCACHE=<go env GOCACHE>-py3.N`. Rejected: accept it and reword the cache
  claim; make the harness open files in the same order on each run (a deeper
  harness change).

## The evidence

Tested on mise 2026.12.3, 2026-12-06: a header `python=""` acts as no entry;
`python={}` is refused with a warning; `python=">=3.12"` is refused, and the
task has no Python; `python="3"` picks the newest installed Python 3, not the
config pin; `mise install --dry-run python@3` gave `python@3.15.2`. The syntax
of all 153 task files compiles on 3.9.6, 3.11.18 and 3.12.13, and the 220
standard-library uses resolve on 3.11.18. `mise run test --all` passed (1103
tests, 4 skipped) in a scratch clone with each script locked to `==3.11.*`
(3.11.18) and, separately, `==3.12.*` (3.12.13), with `UV_PYTHON` set. With
`python = "3.11"` in the config, `mise env` gave
`.../installs/python/3.11.18/bin/python` for `CLOUDSDK_PYTHON`.
