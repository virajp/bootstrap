# U7 — Scripts: the tool versions and the tool steps

- **Read first:** `repo/migrations/_migrate.py` and the harness of
  `e2e/migrations/` as U4 left them; the table "The old M items" in
  `index.md`; the text of each item whose home is a tool in
  `docs/sync/migrate.md` (still there: U10 deletes it).
- **Lazy-load:** `git log --follow --stat -- repo/tools/<tool>/
  macos/tools/<tool>/` for each tool; `docs/design/tools.md`.

## Ruling

D14: "Tool level: each tool of repo/tools and macos/tools can have its own
steps, by the version of the tool."

D15: "The version comes from the git history of the tool. A tool with no
structural change since its creation is version 1, with no migration script.
A tool with structural changes is version 1 + the number of its structural
changes, and has one script named for that version (for example
repo/tools/uv/migrations/2.py) that brings any older form of the tool to the
newest form in one run and is idempotent. A consumer with no version record is
at version 1, so each such script runs once on each consumer of today. A
structural change is a change that a sync cannot do alone: a renamed or
removed value key, a renamed or removed shipped file or task, or a moved file;
each old M item that one tool owns is one."

D30: "A top-level integer version in tools.toml. No key means version 1, so
only the tools with a structural history get the key."

D37: "An item whose files and keys all belong to one tool becomes part of the
catch-up step of that tool (D15). [...] a deterministic part is code, a
decision part is an item with a question, and an A item is an item with an
instruction for the AI."

D32 (S1 to S6) as `index.json` records it.

## Edits

1. **The versions** — For each tool folder of `repo/tools/` and
   `macos/tools/`, read its git history (also the history under an old name
   of the folder) and the rows of the M table whose home is that tool. Count
   the structural changes of D15: each M item of the tool is one; each other
   commit that renamed or removed a value key of `[defaults]` or
   `[questions]`, or renamed, moved or removed a shipped file or task of the
   tool, is one, when no M item covers it. A tool with a count of 0 gets no
   key. Each other tool gets `version = 1 + count` as a top-level key of its
   `tools.toml`, after the header comments and before the first table, with
   one comment line above it: "The version of this tool: migrations/<N>.py
   brings an older form to it." Return the count of each tool with a
   version, with the commits and items that it counted, as `DECIDED:` lines.
2. **The catch-up steps** — For each tool with a version N, one
   `<side>/tools/<tool>/migrations/<N>.py` (mode 755, the form and preamble
   of `_migrate.py`). It brings each older form of the tool to the newest
   form in one run: each structural change that step 1 counted, oldest first,
   each part idempotent (a part that finds no old form changes nothing). The
   M items of the tool as `repo-4` in U6: the deterministic part as code, the
   decision part as an item with a question, an A row as an item with an
   instruction, each item id `M<nn>-<short>`. A change that a sync alone
   does (the new file content) is not a part. A Mac step names its home paths
   in `# PATHS`. An item that touches both sides gets one step on each
   side, in the tool of that side: M46 is a step of `repo/tools/python`
   and one of `macos/tools/uv` (`repo/tools/uv` does not exist).
3. **Fixtures** (`e2e/migrations/testdata/tools/<side>/<tool>/<N>/`) — for
   each step: an `old-*` case for each part, a `new-*` case, and one case for
   each item id.

## Verification

- `mise x -- mise run code:format --all` exits 0 (the unit gate).
- `mise x -- go test ./e2e/migrations/` exits 0 (S1 to S6 for each step).
- `cd cli && mise x -- go test ./internal/source/` exits 0 (D30: the version
  key agrees with the highest script of each tool).
- Each tool named in the Home column of the M table has a `version` key and
  a script: `rg -l '^version = ' repo/tools/*/tools.toml
  macos/tools/*/tools.toml`.

## Guardrails

- Change only the top-level `version` line and its comment in each
  `tools.toml`; U3 owns the rest of the file.
- Do not touch the format steps (U5, U6), `_migrate.py` or the harness.
- No removal script (D17: no tool needs one now).
- A step never changes git state and never uses the network.
- Delete with `rm`, never `git rm`.

## Commit

`feat: add a version and a catch-up migration step to each tool with a
structural history`
