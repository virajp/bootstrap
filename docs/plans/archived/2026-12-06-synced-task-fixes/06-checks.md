# U6 — has_uncommitted_changes ignores untracked files

- **Read first:** every owned file, top to bottom, before editing.
- **Lazy-load:** `e2e/repo/pylib/main_test.go:197-200,253` (`same()` and the
  frozen shell results), `repo/tools/git/tasks/merge.py:195-205,430-446`.

## Ruling

D8: "Add --untracked-files=no to that call: git status --porcelain
--untracked-files=no --ignore-submodules=dirty. The inline status call of
merge.py:201 does not change: it lists the files that a hook rewrote, and a new
file from a hook must also show there. The only caller, merge.py:440, runs
after the untracked check of merge.py:433, so the merge output does not
change."

## Edits

1. **`repo/tools/mise/tasks/checks.py`** (lines 42-44) — the call becomes
   `["git", "status", "--porcelain", "--untracked-files=no",
   "--ignore-submodules=dirty"]`. The docstring stays true.
2. **`e2e/repo/pylib/libs_test.go`** — a new case next to `TestChecks`
   (`:27-89`): a scratch repository with one commit and one untracked file, no
   other change. The probe prints `has_uncommitted_changes`; expect `0`
   (false) with `harness.Check` and an inline expected value, not `same()` and
   no new `shell.json` key (the shell results are frozen). Before edit 1 it
   prints `1`. The existing four cases stay byte-equal to `shell.json`.

## Verification

- `mise x -- go test ./e2e/repo/pylib/` passes (also the merge case at
  `libs_test.go:337`).
- The unit gate: `mise x -- mise run code:format --all`.

## Guardrails

- Do not touch `merge.py`, `shell.json` or another test file.
- Do not edit a doc; report a falsified passage as `DOCS FALSIFIED:`.

## Commit

`fix: has_uncommitted_changes does not count untracked files`
