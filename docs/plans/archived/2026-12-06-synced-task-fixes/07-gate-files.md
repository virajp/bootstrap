# U7 — gate_files reads a leading ] in a class as a literal and turns each regex error into exit 2

- **Read first:** every owned file, top to bottom, before editing.
- **Lazy-load:** `docs/design/tools.md` ("The `#FILES` header of a gate");
  `docs/memory/decisions/2026-11-15-gate-file-sets.md`.

## Ruling

D9: "A ] directly after [, [! or [^ is a literal ] inside the class, as in
gitignore and fnmatch: the search for the closing ] starts one character later.
In the class body, ] is escaped as \] and \ as \ in the regex. A [ with no
closing ] stays a literal [, as today. compile_pattern also catches re.error
and raises Malformed(f'pattern \"{pattern}\": invalid pattern: {e}'), in the
form of the other Malformed messages, so compile_list prints gate_files:
<where>: pattern \"<p>\": invalid pattern: <message> and exits 2."

## Edits

1. **`repo/tools/mise/tasks/gate_files.py`, `glob_to_regex`** (lines 96-105) —
   compute the start of the body: `i + 1`, plus one for a leading `!` or `^`;
   then, if the character at that start is `]`, start the search for the
   closing `]` one character later. Build the regex class from the body with
   `\` escaped as `\\` and `]` escaped as `\]`; the leading `!` becomes `^` as
   today.
2. **`compile_pattern`** (line 128) — wrap `re.compile` in `try`/`except
   re.error as e: raise Malformed(f'pattern "{pattern}": invalid
   pattern: {e}')`.
3. **`e2e/repo/tasks/gate_test.go`**, `TestGateFiles` — in `"the patterns"`
   (`:396-410`) add files `a`, `]` and `b` and the header
   `#FILES include="[]a]"`: the list is `]` and `a`. Add `[!]a]`: the list
   is `b` and the other files that are not `]` or `a`. After the
   malformed-header checks (`:361-373`), a case for a pattern that still fails
   to compile, if one exists after edit 1 (search for one; if no glob can
   reach `re.error` after edit 1, test edit 2 with a direct probe of
   `compile_pattern` in the same file's style, or report it in `DECIDED:`):
   exit 2 and `pattern "`. Before edit 1, `[]a]` gives a traceback and exit 1.

## Verification

- `mise x -- go test ./e2e/repo/tasks/ -run 'TestGateFiles'` passes.
- `mise x -- go test ./e2e/repo/pylib/` passes (the pylib `gate_files-*` cases
  must not change).
- The unit gate: `mise x -- mise run code:format --all`.

## Guardrails

- Do not change the meaning of any other pattern form (`*`, `**`, `?`, a
  class without a leading `]`).
- Do not touch another test file of `e2e/repo/tasks/`.
- Do not edit a doc; report a falsified passage as `DOCS FALSIFIED:`.

## Commit

`fix: gate_files reads a leading ] of a class and reports a bad pattern`
