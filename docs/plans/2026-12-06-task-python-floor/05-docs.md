# U5 — Docs

- **Read first:** the plan's `index.md` (facts) and `index.json` decisions D1
  to D10; then each owned doc at the lines below.
- **Lazy-load:** `docs/memory/decisions/2026-11-18-python-tasks.md`,
  `${CLAUDE_PLUGIN_ROOT}/assets/memory.md` (the record format),
  `docs/sync/migrate.md` M66 and M67 (the item format).

## Ruling

D3: "Confirmed by the user (\"Yes, confirm\"). U5 writes
docs/memory/decisions/2026-12-06-task-python-floor.md; the old record stays as
history."

D9: "Yes, M68: a repo whose [overrides.mise.tools.python] or
[overrides.mise_env.<env>.tools.python] is below 3.11, or in a form the check
refuses, raises it to a version number of 3.11 or later; optional: an own
Python task of the repo changes python=\"latest\" to python=\"3\" and
requires-python to \">=3.11\". Plus its row in the index table of migrate.md."

D1, D2, D4 to D8 as written in `index.json`.

## Edits

Run `/vwf:docs-sync` over the branch delta and apply its findings, every
`DOCS FALSIFIED:` line of U1 to U3, and these passages the survey found:

0. **`README.md`** — lines 319-320 ("need no network when gomplate, jq, yq,
   uv and the latest Python are installed") and line 322 (what `mise run
   test` runs): the first run of `test:60-python` installs each missing Python
   minor from 3.11 and needs the network; `mise run test` also runs the task
   packages on each minor.
1. **`CLAUDE.md`** — the example tools line (about line 344,
   `# MISE tools={uv="latest", python="latest", pre-commit="latest"}`) and the
   Python task form (about lines 381-389: `requires-python = ">=3.14"`,
   `# MISE tools={uv="latest", python="latest"}`) take `python="3"` and
   `">=3.11"`, with one sentence: 3.11 is the lowest Python of the tasks, and
   `python="3"` uses the newest installed Python 3, so a repo with a pin needs
   no second Python. "Tests": the list of the parts of `test` names the
   new part `test:60-python` and what it runs (D7, D14), and line 615 ("The
   tests need no network when … the latest Python are installed") adds that
   the first run of `test:60-python` installs each missing Python minor from
   3.11 and needs the network. Only the own
   text, never the bootstrap section at the top.
2. **`docs/sync/tools/python.md`** — replace lines 64-75 ("These places use
   the same Python version … Change them together") with: the default Python
   is the latest of mise; a repo pins its own with
   `[overrides.mise.tools.python]` (or `[overrides.mise_env.<env>…]`); the
   check script refuses a pin below 3.11 and a form it cannot compare (D5,
   with the accepted forms); the task headers use `python="3"` and
   `requires-python = ">=3.11"`; gcloud follows the pin (D6). Add the check
   script to the list of the files of the tool.
3. **`docs/sync/tools/gcloud.md`** (about lines 35-37) — `CLOUDSDK_PYTHON` is
   the Python of the python tool, the pin of the repo, else the latest.
4. **`docs/setup/tools.md`** — lines 62-65 (each Mac task has
   `python="latest"`) become `python="3"`; lines 1264-1265 ("the latest
   Python, the version of the Mac tasks"): the Mac python tool installs the
   latest Python, which the Mac tasks use through `python="3"`. The
   `CLOUDSDK_PYTHON` lines of the Mac gcloud tool stay true.
5. **`docs/design/mac.md`** (about lines 50-52) — the Mac tasks need uv and a
   Python of 3.11 or later; the Mac python tool gives the latest.
6. **`docs/design/mise.md`** — only where a passage on `CLOUDSDK_PYTHON` or
   the task Python is now false.
7. **`docs/sync/migrate.md`** — new item `## M68: …` after M67, in the format
   of M66 and M67 (D9), and its row in "Find the items that apply". Also fix
   the stale example of an own task (about lines 1474-1482:
   `requires-python = ">=3.14"`, `python="3.14"`) to `">=3.11"` and
   `python="3"`.
8. **`docs/memory/decisions/2026-12-06-task-python-floor.md`** (new) — the
   decision record per `memory.md`: the reversal of D4 and D29 of
   `2026-11-18-python-tasks.md`, the rulings D1, D2, D4 to D9, D14 and D15 with
   the
   rejected alternatives and the user's words ("Yes, confirm", "Refuse it",
   "Task packages only"), and the test evidence (the runs on 3.11.18 and
   3.12.13, and the mise behaviour of `""`, `{}`, ranges and `3`).

## Verification

- `grep -rn 'python="latest"' CLAUDE.md docs/sync docs/setup docs/design`
  prints nothing, save a passage that names the Mac python tool's own
  `latest` pin.
- `grep -rn '>=3.14' CLAUDE.md docs/sync docs/setup docs/design` prints
  nothing.
- `grep -n 'M68' docs/sync/migrate.md` finds the item and its index row.
- The unit gate: `mise x -- mise run code:format --all`.

## Guardrails

- Do not edit the bootstrap section at the top of `CLAUDE.md` (between its
  markers): the sync writes it.
- Do not edit the old decision record or an archived plan: they are history.
- Do not edit code, a `tools.toml`, a task or a test.

## Commit

`docs: the task Python floor of 3.11, the python check and the gcloud Python`
