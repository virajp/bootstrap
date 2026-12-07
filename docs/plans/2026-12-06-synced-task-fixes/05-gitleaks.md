# U5 — gitleaks redacts each secret in full

- **Read first:** every owned file, top to bottom, before editing.
- **Lazy-load:** `docs/sync/migrate.md` M63 (why the flag is one argument).

## Ruling

D18 (U5): "TestGitleaksStaged sets usage_debug=true for the new assertion,
so the task passes --verbose and gitleaks prints the finding; without it,
gitleaks prints no secret at any redaction."

D4: "--redact (100%) in both calls, the --staged call and the dir call. The
flag stays one argument, never --redact 100 as two arguments (M63: gitleaks
read a second argument as the path to scan)."

## Edits

1. **`repo/tools/gitleaks/tasks/code-sec-gitleaks.py`** (lines 70 and 91) —
   replace `"--redact=50"` with `"--redact"`.
2. **`e2e/repo/tasks/failopen_test.go`**, `TestGitleaksStaged` — in the "a
   staged secret" subtest, set `usage_debug=true` in the environment
   of the scan (D18), and assert that the log does not contain the
   secret value (`key`, built at about line 72) and does not contain its first
   half. Before edit 1, the first half is in the log (50% redaction shows it),
   so the case fails. Keep the existing `leaks found: 1` assertion.

## Verification

- `mise x -- go test ./e2e/repo/tasks/ -run 'TestGitleaksStaged'` passes
  (gitleaks must be on PATH; if the test skips, report it in `DECIDED:`).
- `grep -n 'redact' repo/tools/gitleaks/tasks/code-sec-gitleaks.py` shows two
  `"--redact"` and no `=50`.
- The unit gate: `mise x -- mise run code:format --all`.

## Guardrails

- Do not touch another test file of `e2e/repo/tasks/`.
- Do not touch `.config/gitleaks.toml` or a synced copy.
- Do not edit a doc; report a falsified passage as `DOCS FALSIFIED:`.

## Commit

`fix: code:sec:10-gitleaks redacts each secret in full`
