# U3 — The e2e task packages on each Python minor version

- **Read first:** `.config/mise/tasks/test/50-local.py` (the model: the PATH
  sort, gotestsum, the JSON log, `--all`), `.config/mise/tasks/test/10-go.py`,
  `e2e/internal/harness/harness.go` (`trackedVars`, `prepare`), `CLAUDE.md`
  section "Tests" and "Task output: headers and subheaders".
- **Lazy-load:** the `_test.go` files of the candidate packages, to confirm
  which of them run a Python task or library file.

## Ruling

D7: "A new own test part, .config/mise/tasks/test/60-python.py (task
test:60-python), runs the e2e packages that run Python task or library files
once for each minor version from 3.11 to the newest minor. The newest minor is
the major.minor of `mise latest python`; when that command fails or takes more
than 30 s (no network), the part uses the newest installed minor and prints one
print_warn line. The user ruled the patch: \"excluding patch which can be
latest\" — the part reads the installed patches from `mise ls --installed
--json python` (version and install_path of each entry) and uses the newest
installed patch of each minor; only when no patch of that minor is installed,
it runs `mise install python@3.N` and reads the list again (that run needs the
network). Each run sets UV_PYTHON to <install_path>/bin/python3 and puts
<install_path>/bin first on PATH, because some cases
(e2e/repo/pylib/main_test.go, e2e/macostools/vorssaint_test.go) run python3
from PATH, not through uv. The user ruled the scope: the task packages only
(\"Task packages only\"). The harness adds UV_PYTHON to trackedVars, so the Go
test cache keeps one result for each minor (PATH is already tracked). The run
on the latest Python by test/50-local stays."

D13: "mise passes the arguments after the task name to the task" — the gate
lines take `--all` with no `--`.

This unit waits for U1: its Verification runs the task scripts on Python 3.11,
which uv refuses until U1 lowers `requires-python` to `>=3.11`.

D2: "requires-python = \">=3.11\". 3.11 is the lowest Python that runs every
task."

## Edits

1. **`.config/mise/tasks/test/60-python.py`** (new, mode 755) — an own Python
   task of this repository, in the form of `50-local.py`: shebang, the
   `# /// script` block with `requires-python = ">=3.11"` and
   `dependencies = []`, `# MISE description="Run the e2e task packages on each
   Python minor version from 3.11"`,
   `# MISE tools={uv="latest", python="3", gotestsum="latest",
   gomplate="latest"}`,
   `# USAGE flag "--all" help="…"` (same meaning as in 50-local), the import
   preamble. No `Synced from bootstrap` header (an own task). It:
   - sets `BOOTSTRAP_CONFIG` and sorts the mise tool folders of PATH as
     50-local does;
   - finds the newest minor with `mise latest python` (major.minor of its
     answer, with a 30 s timeout); when it fails or times out, uses the newest
     installed minor and prints one `print_warn` line; builds the list 3.11 …
     that minor;
   - counts only plain `X.Y.Z` versions of `mise ls --installed --json python`
     and skips a prerelease, an rc or a free-threaded build (D16);
   - when the list of minors is empty (`mise latest python` failed and no
     installed minor is 3.11 or later), fails with exit 1 and one
     `print_error` line (D16);
   - reads `mise ls --installed --json python` and, for each minor, takes the
     entry with the newest installed patch of that minor (its
     `install_path`); only when no patch of the minor is installed,
     `mise install python@3.N`, then reads the list again; a failure of the
     install stops the task with exit 1 and a `print_error` line;
   - for each minor, with `UV_PYTHON=<install_path>/bin/python3` in the
     environment
     and `<install_path>/bin` put first on `PATH` (after the PATH sort),
     prints a `print_subheader` such as "Testing on Python 3.N ...", then runs
     gotestsum over the packages `./e2e/repo/tasks/ ./e2e/repo/commands/
     ./e2e/repo/pylib/ ./e2e/mac/ ./e2e/macostools/` in the root module, with
     `-count=1` under `--all`; add any other e2e package that you confirm runs
     a Python task or library file, and name it in `DECIDED:`;
   - writes no JSON log and prints no slowest list (D14: "It prints the
     gotestsum result of each minor and one error line per failed minor. The
     run log and the slowest list stay with test/50-local, the run of the whole
     suite.");
   - prints one `print_header` first ("Testing the tasks on each Python minor
     version ..."), and exits non-zero when any minor fails, after it ran all
     of them, with one `print_error` line per failed minor.
     The dispatcher `test` runs the parts in number order, so this part runs
     after `test/50-local`.
2. **`e2e/internal/harness/harness.go`** — add `"UV_PYTHON"` to
   `trackedVars`, so `go test` keys the cache on it.

## Verification

- `mise run test:60-python` runs each minor from 3.11 to the newest and
  passes; its output names each minor.
- Run it again: the second run reports cached package results for each
  minor (the cache keys on UV_PYTHON).
- With a temporary probe (not committed) that prints `sys.version` from a
  task run and from a `python3` of PATH inside one case, or with `-v` output
  that names the Python, confirm that a 3.11 run uses 3.11.x for both. Delete
  the probe before you return.
- `mise x -- go vet ./e2e/...` and a `gofmt -l e2e/internal/harness` with no
  output.
- The unit gate: `mise x -- mise run code:format --all`.

## Guardrails

- Do not touch `test/50-local.py` or `test/10-go.py`: U1 owns them.
- Do not change any e2e case; only the harness list.
- Do not touch a doc; report a falsified passage (CLAUDE.md "Tests" lists the
  parts of `test`) as `DOCS FALSIFIED:`.
- A minor that mise cannot install (no network) is a failure, never a skip.

## Commit

`test: run the e2e task packages on each Python minor version from 3.11`
