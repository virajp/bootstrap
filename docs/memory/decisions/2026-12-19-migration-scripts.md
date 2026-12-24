DECISION 2026-12-19 ★5 | repo:bootstrap, cli/, repo/migrations/,
macos/migrations/ |
all migrations run as tested, idempotent Python scripts in the clone: the
format steps of bootstrap (`repo/migrations/<N>.py`, `macos/migrations/<N>.py`)
and the version steps of each tool (`<tool>/migrations/<N>.py`); the engine
runs them in a scratch copy, applies them after consent, and stops with exit
code 6 and a ready prompt when a decision is necessary | reverses the model in
which the Go package `oldform` and the item list `docs/sync/migrate.md` held
the migration knowledge, and settles the questions Q4 to Q7 of B32 | alt
rejected: Go migration code in the engine, JSON edit ops, repair folders,
tomlkit, exit code 3 or 2 for the hand-over

# The migration scripts

The user settled this in the interview of
`docs/plans/2026-12-19-install-and-migrations` (D7 to D21, D29 to D32, D34 to
D37, D40 to D42, D44, D48) and in its run (D50 to D62, D64, D69, D70, D72, D73,
D75, D76). The
install table
of the same plan has its own record:
`docs/memory/decisions/2026-12-19-install-table.md`.

## The reason

The old forms were Go code (`oldform`) and 76 hand items (M1 to M76) of
`docs/sync/migrate.md` that an AI agent did. The user said: "I would like a
new feature in bootstrap which will deterministically do this migration using
scripts [...] We will use AI only for non-deterministic migrations".

## The rulings

- **D7, D10, the format steps.** One script for each format step, in
  `repo/migrations/` (2, 3, 4) and `macos/migrations/` (2, 3). Each side has
  its own numbers. Each step sets `format = N` last. D59: on a file at format
  N, step N runs again, then each step above it, so a format-2 file with old
  parts still migrates (D54).
- **D8, the TOML writer.** The hidden command `bootstrap toml set|delete|table`
  over `cli/internal/tomledit` keeps the comments. It is not in `--help`.
- **D9, D12, D36, the hand-over.** A step prints one JSON item line for each
  open point and exits 6. The engine applies the steps that finished, after
  consent, discards the step that stopped, exits 6 and prints a prompt from
  `<side>/migrations/prompt.md.tmpl`. With `--json`, the prompt is in
  `.data.prompt` and the items are in `.data.items`. Code 3 keeps its meaning.
- **D11, D37, the old items.** Each deterministic part of an old item is code
  in a script; each other part is an item with a question or an instruction.
  An item of one tool goes in the catch-up step of that tool; each other item
  goes in the format step 4 (repo) or 3 (Mac).
- **D14, D15, D30, the tool steps.** A tool with structural changes has the
  top-level `version = N` in `tools.toml` and one script `migrations/<N>.py`
  that brings each older form to the newest form. No key is version 1.
- **D16, the order.** The format steps first, then the tool steps in the order
  of the tool names.
- **D17, removal.** A tool can ship `migrations/remove.py`, which runs before
  `remove tool` and `replace tool` delete the files of the tool. No tool ships
  one now. D62: the TUI does not handle it yet; a separate plan does that.
- **D18, the run.** The engine runs a script through its shebang, with the
  runner exec prefix, the root (or HOME) as the working folder, no stdin, and
  `BOOTSTRAP_BIN`, `BOOTSTRAP_CLONE`, `BOOTSTRAP_VALUES`, `BOOTSTRAP_SIDE`,
  `BOOTSTRAP_MANIFEST` and `BOOTSTRAP_SELECTION` (D50) in the environment.
- **D19, the frozen packs.** The old pack copies are in
  `<side>/migrations/packs-v2/`.
- **D20, D64, the protection.** On the repo side, the steps run in a scratch
  copy, and the engine writes only after consent. On the Mac side, a step
  declares its home paths in `# PATHS` lines; the engine saves them and puts
  them back after a failure, a code 6 or a signal. A forced stop kills the
  process group of the step before the put-back. D60: an error names the real
  path, not the scratch path.
- **D21, no item list.** `docs/sync/migrate.md` is deleted. Each doc says: run
  `bootstrap migrate`, and when it exits 6, paste the prompt. A structural
  change needs a migration step: a format step for the structure of
  bootstrap, a tool step for one tool.
- **D29, the stop of a sync.** A sync (also its dry run, `setup:configs` and
  `updateall:configs`) stops with code 2 and writes nothing when a step is
  pending, with the hint "run bootstrap migrate, then bootstrap sync". This
  replaces the automatic migrate before a sync. Since 2026-12-24, the Mac task
  `updateall` runs `bootstrap mac migrate` before its sync, in a terminal only
  and with the consent of the user. The sync itself did not change.
- **D31, D44, the version record.** The manifest holds one line
  `#version<TAB><tool><TAB><N>` for each selected tool. A new tool gets the
  current version and runs no catch-up step.
- **D32, the safety.** One guarded library, `repo/migrations/_migrate.py`, is
  the only writer of a script. A static test refuses each other write, a
  network module and each other subprocess call. Each script has fixtures (an
  old form, an already-new form and each item id), each case runs two times
  and compares the whole tree, and the tests run on each Python minor from
  3.11. Engine tests prove that a failure leaves the real tree unchanged.
- **D35, the release window.** An engine of today stops on the new catalog
  keys. The docs say: run `mise upgrade github:virajp/bootstrap`.
- **D42, the old non-values steps.** The task moves, the rename of the
  worktree command and the drop of the known copies are part of the format
  step 4. `oldform` is deleted.
- **D48, keep.** `[migrations] keep = [...]` in `repo.toml` and `macos.toml`
  lists the item ids that the user answered with "keep it as is".
- **D69, the keep answers and the clean-target rule.** `migrate` and
  `mac migrate` do not stop on a values file whose only uncommitted change,
  staged or not, is in `[migrations] keep`: the parsed TOML equals `HEAD` with
  `migrations.keep` removed, and the lines outside `[migrations]` equal `HEAD`.
  Each other change still stops the run, so the keep answers go into the commit
  of the migrate result.
- **D70, a shipped zz-repo setting.** The format step 4 moves a `[settings]` key
  of `zz-repo/mise.<env>.toml` that a selected tool ships for `<env>` to
  `[overrides.mise_env.<env>.settings]` of `tools.toml`, with no item. The
  effective value stays, and the check script of `mise` passes.
- **D72, a shipped zz-repo env value.** The format step 4 also moves such an
  `[env]` key to `[overrides.mise_env.<env>.env]`, with no item: a string as
  `K = v`, and as `K.value = v` when the tool ships a table. The item of a
  shipped zz-repo key is gone.
- **D73, an exit-6 round writes nothing.** A round of `migrate`, `mac migrate`,
  `remove tool` or `replace tool` that stops with exit 6 writes nothing: the
  repo side discards the scratch copy, and the Mac side puts each saved path
  back. It shows no change list, and `data.plan` has no changes. Only a round
  that exits 0 writes the changes of all steps and the version records.
- **D75, keep answers of a removal script.** `remove tool` and `replace tool`
  accept a keep-only change of the values file, as `migrate` does (D69).
- **D76, the clean-target stop stays.** It is not a warning. It counts only the
  target files of a run, and git is the only undo of an uncommitted edit that
  a run overwrites. D69, D73 and D75 remove the stops that the engine itself
  caused.

## Rejected

- D7: Go migration code in the engine (`oldform`); JSON edit ops that the
  engine applies.
- D8: tomlkit (its reputation check gave warn); TOML text by hand in each
  script.
- D9: exit 3 for the hand-over (it is `fail.Missing`); code 2.
- D10: one numbering for both sides; scripts copied into the consumer.
- D11: keep the old items with AI and park the scripts.
- D12: each script writes its own prompt text.
- D14: repair scripts in `repo/repairs` and `macos/repairs` that run on each
  migrate; tool steps only.
- D15: version 0 for no record; the newest version for no record.
- D16: tool steps first.
- D17: no removal step.
- D20: a run in place with a git restore on the repo side.
- D21: keep `docs/sync/migrate.md` as a history list.
- D29: the automatic migrate before a sync.
- D31: a table in the values file.
- D32: fixture tests only.
- D34: byte equality with `oldform`.
- D35: a probe of `bootstrap toml --help` in the check script of `mise`.
- D42: keep the old non-values steps in the engine.
- D44: run the catch-up steps of each newly selected tool.
- D48: each item must have a fix in a file.
- D59: keep the order from format + 1 and refuse a format-2 file with old parts.
- D64: accept the forced-stop finding as contested.
- D69: the prompt tells the AI to commit the answers before it runs migrate
  again.
- D70: the check script accepts a kept key whose item id is in
  `[migrations].keep`.
- D72: keep the `[env]` item and have the prompt move it by hand.
- D73: record the own output of migrate by hash and skip the clean rule for
  it; the prompt tells the AI to commit after each round.
- D75: migrate only; the AI commits the keep answer before it runs remove
  again.
- D76: a warning in place of the stop; an `--allow-dirty` flag.
