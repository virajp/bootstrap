# U1 — Task headers: python="3" and requires-python >=3.11

- **Read first:** `CLAUDE.md`, section "Task scripts", the Python task rules;
  then one owned file of each form (below) before the bulk edit.
- **Lazy-load:** `docs/memory/decisions/2026-11-18-python-tasks.md` (D4, D29),
  only to see the form this unit changes.

## Ruling

D1: "python=\"3\". mise resolves the prefix to the newest installed Python 3:
on a machine with only the pin installed, that is the pin, with no second
Python install. The project tasks keep the pin through mise x --."

D2: "requires-python = \">=3.11\". 3.11 is the lowest Python that runs every
task: six source files import tomllib (3.11) — helpers.py, gate_files.py,
release.py, setup-deps-pinact.py, vorssaint-backup.py.tmpl and
vorssaint/diff.py; with the three synced copies, nine files. The full mise run
test --all passed
with each script locked to ==3.11.*and to ==3.12.*; the syntax and the 220
standard-library uses check on 3.11.18. Bootstrap supports no repo that pins
Python below 3.11."

D8: "Yes, so one rule covers every Python task. The Mac python tool stays on
latest, so on the Mac python=\"3\" gives the same Python as today."

## Edits

The owned files are the 106 source Python task and library files: 74 below
`repo/tools/*/tasks/` (`.py` and `.py.tmpl`), 28 below `macos/tools/*/tasks/`,
and the four own tasks `.config/mise/tasks/test/10-go.py`,
`.config/mise/tasks/test/50-local.py`, `.config/mise/tasks/vorssaint/diff.py`
and `.config/mise/tasks/p/cli/local.py`. Each has exactly one
`# MISE tools={...}` line with `python="latest"` and exactly one
`requires-python = ">=3.14"` line. The tools line has five forms, all with
`uv="latest", python="latest"` first; the other entries stay as they are.

1. **Each owned file** — in the `# MISE tools={...}` line, replace
   `python="latest"` with `python="3"`. Change nothing else on the line.
2. **Each owned file** — replace the line `# requires-python = ">=3.14"` with
   `# requires-python = ">=3.11"`.

Use one `sed -i ''` (BSD sed) pass over the file list from
`grep -rl 'python="latest"' repo/tools/*/tasks macos/tools/*/tasks` plus the
four own tasks. Keep the mode of each file (755).

## Verification

- `grep -rn 'python="latest"' repo/tools/*/tasks macos/tools/*/tasks
  .config/mise/tasks/test/10-go.py .config/mise/tasks/test/50-local.py
  .config/mise/tasks/vorssaint/diff.py .config/mise/tasks/p/cli/local.py`
  prints nothing.
- `grep -rn 'requires-python = ">=3.14"'` over the same paths prints nothing.
- `grep -rl 'python="3"'` over the same paths lists 106 files, and
  `grep -rl 'requires-python = ">=3.11"'` lists the same 106.
- Each changed non-template `.py` file compiles on Python 3.11:
  `$(mise where python@3.11)/bin/python3 -I -B -c "import sys;
  [compile(open(p).read(), p, 'exec') for p in sys.argv[1:]]" <files>`
  exits 0. Install `python@3.11` with `mise install python@3.11` when it is
  missing.
- `git diff --stat` shows only owned paths, two changed lines for each file.
- The unit gate: `mise x -- mise run code:format --all`.

## Guardrails

- Do not touch a synced copy below `.config/mise/tasks/` (a file with the
  `Synced from bootstrap` header): the self-sync after landing writes them.
  Only the four own tasks above are yours there.
- Do not touch any doc, `CLAUDE.md`, a `tools.toml` or a test: other units
  own them. Report a falsified passage as `DOCS FALSIFIED:`.
- Do not change any other entry of a tools line, for example
  `uv="latest"` or `pre-commit="latest"`.
- BSD sed: `sed -i ''`. Do not retype a file.

## Commit

`ops: run each Python task on Python 3 with a 3.11 floor`
