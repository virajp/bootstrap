# U2 — The python check script and the gcloud Python

- **Read first:** `repo/tools/git/scripts/check` (the model),
  `repo/tools/python/tools.toml`, `repo/tools/gcloud/tools.toml`, and in
  `e2e/repo/config/config_test.go` the constant `pythonValues`, `TestOverrides`
  and `TestCheck` with its helper `check`.
- **Lazy-load:** `docs/design/cli.md` ("The scripts of a tool", "config"),
  `cli/internal/scripts/scripts.go` (how a check script runs and stops the
  sync), `cli/internal/cli/values.go` (`config show`),
  `e2e/internal/repocase/repocase.go` (`Spec`),
  `e2e/repo/migrate/b2_test.go` (`TestScripts`).

## Ruling

D4: "A bash check script of the python tool, repo/tools/python/scripts/check,
on the model of repo/tools/git/scripts/check. It reads the raw values with
`bootstrap config show tools --format json` (BOOTSTRAP_BIN, else mise x --
bootstrap), so it honours BOOTSTRAP_VALUES, and examines
[overrides.mise.tools.python] and each [overrides.mise_env.<env>.tools.python].
Each problem is one line on stdout, then exit 2. The sync and bootstrap check
run it. A failure of the read follows the git check: exit code 1 of the engine
exits 1; any other non-zero code prints one line (bootstrap config show tools
failed - it needs bootstrap 4.0.0 or newer: mise use -g
github:virajp/bootstrap) and exits 2."

D5: "No override, or latest: pass. 3: pass (the newest installed Python 3). A
number X.Y or X.Y.Z: pass when (X, Y) >= (3, 11), else stop. prefix:<number>:
compared as the number. A version table { version = \"<v>\" } is compared as
<v>. Every other form — ref:..., path:..., sub-N:..., a table with path,
prefix (other than a number), ref or any other key, a string that is not one of
the forms above, and a value that is not a string (a TOML number such as
version = 3.10, an array, a boolean) — the check cannot compare, and the user
ruled: refuse it
(\"Refuse it\"); the message asks for a version number of 3.11 or later."

D6: "The pinned Python of the python tool: in repo/tools/gcloud/tools.toml,
CLOUDSDK_PYTHON = { tools = true, value = \"{{ tools.python.path }}/bin/python\"
}
(keys in sorted order, because dprint.jsonc sets sortInlineTables). Tested on
2026-12-06: with python = \"3.11\" in the config, mise env
and mise x -- give .../installs/python/3.11.18/bin/python. Without a pin it
follows the latest of the python tool."

## Edits

1. **`repo/tools/python/scripts/check`** (new, mode 755, `#!/usr/bin/env bash`,
   `set -euo pipefail`, no `Synced from bootstrap` header — a script is never
   copied). Follow the git check: read stdin to `/dev/null`; `jq_` (jq of the
   PATH, else `mise x jq@latest -- jq`); the engine as `BOOTSTRAP_BIN`, else
   `mise x -- bootstrap`. Run `"${bin[@]}" config show tools --format json`.
   Collect the value at `.overrides.mise.tools.python` and at each
   `.overrides.mise_env.<env>.tools.python`; a missing one is skipped. Apply
   D5 to each value. A string: `latest` and `3` pass; strip a leading
   `prefix:`; then it must match `^[0-9]+\.[0-9]+(\.[0-9]+)?$` (or be exactly
   `3`) and compare as (major, minor) against (3, 11). A table: only the form
   with exactly one key `version` whose value is a string is compared, as that
   string; every other table, and every value that is not a string (a TOML
   number such as `3.10`, an array, a boolean), is refused as not a version
   number. For each refused value print one line that names the place
   (`[overrides.mise.tools.python]` or
   `[overrides.mise_env.<env>.tools.python]`),
   the value, and the rule, for example
   `[overrides.mise.tools.python] version "3.10" is below 3.11, the lowest
   Python of the bootstrap tasks: pin 3.11 or later (M68 of
   docs/sync/migrate.md)`,
   and for a form it cannot compare
   `... "ref:abc" is not a version number: pin a version number of 3.11 or later
   (M68 of docs/sync/migrate.md)`.
   An override can be a plain string (`python = "3.10"` below the table) or a
   table (`[overrides.mise.tools.python] version = "3.10"`); handle both. After
   all values, exit 2 when any line was printed, else 0. A header comment says
   what the script examines and why (the task scripts need Python 3.11).
2. **`repo/tools/python/tools.toml`** — replace the comment above
   `[mise.tools.python]` (today: "The latest Python of mise. CLOUDSDK_PYTHON …
   use the same version …") with: the default is the latest Python of mise; a
   repo pins its own with `[overrides.mise.tools.python]`; the check script
   refuses a pin below 3.11, the floor of the task scripts; the task headers
   use `python="3"`; docs/sync/tools/python.md lists each place. Change no
   key.
3. **`repo/tools/gcloud/tools.toml`** — set
   `CLOUDSDK_PYTHON = { tools = true, value = "{{ tools.python.path
   }}/bin/python" }`
   and rewrite its comment: gcloud runs on the Python of the python tool (the
   pin of the repo, else the latest); `tools = true` resolves it after the
   tools load. Keep the remark about the system python3 and the gcloud updater.
4. **`e2e/repo/config/config_test.go`** (and `testdata/` only when a case
   needs a file) — add cases in the style of the neighbours:
   - a sync (`rc.Run`, dry run) with `[overrides.mise.tools.python] version =
     "3.10"`
     stops with code 2 and the message line of the check;
   - the same with `"ref:abc"` stops with code 2;
   - `[overrides.mise_env.ci.tools.python] version = "3.9"`, with `ci` added
     to `environments` of the case's values (D17), stops with code 2 and the
     message line of the check;
   - `version = 3.10` (a TOML number) stops with code 2;
   - `version = "3.11"` passes and writes the pin into
     `conf.d/python/mise.<env>.toml`, and `"3"` and `"prefix:3.12"` pass;
   - `bootstrap check` (the local `check` helper) with `"3.10"` exits 2;
   - a case with the `gcloud` tool selected whose written
     `conf.d/gcloud/mise.<env>.toml` holds the new `CLOUDSDK_PYTHON` table.
     No repo tool has a `[mise.env]` key with a `{ value = …, tools = true }`
     table yet (the Mac gcloud tool has one,
     `macos/tools/gcloud/tools.toml:20`), so this case is the proof that the
     repo generator writes it. If the generator cannot write it, return a
     QUESTION; do not change `cli/`.

## Verification

- `bash -n repo/tools/python/scripts/check` exits 0, and
  `mise x -- shellcheck -S warning repo/tools/python/scripts/check` prints
  nothing.
- `mise x -- go test ./e2e/repo/config/ -run 'TestOverrides|TestCheck' -count=1`
  passes, with the new cases listed in `-v` output.
- `mise x -- go test ./e2e/repo/config/ ./e2e/repo/sync/ ./e2e/repo/files/
  -count=1`
  passes (python is selected in most cases through pre-commit, so the check
  runs in each sync).
- The unit gate: `mise x -- mise run code:format --all`.

## Guardrails

- No Go file of `cli/` changes: the engine names no tool.
- The script reads values only through `bootstrap config show`, never by
  reading `.config/bootstrap/` directly (docs/design/cli.md, "config").
- Do not touch `macos/tools/gcloud/tools.toml` or `macos/tools/python/`: the
  Mac side is out of scope (D10).
- Do not touch a doc; report a falsified passage as `DOCS FALSIFIED:`.

## Commit

`feat: stop the sync on a Python pin below 3.11, and run gcloud on the pinned
Python`
