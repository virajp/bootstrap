# U1 — The code:check group, the file lists and the warning

- **Read first:** each owned file; `docs/design/mise.md` ("The file sets of the
  gates").
- **Lazy-load:** `repo/tools/linter/tools.toml` (the lint hook, the model).

## Ruling

> D1: User, 2026-12-15: 'Let's ensure that all languages have `lint` and
> `type-check`. Any language where it cannot be separated, we can have both
> available'. TypeScript, Python, Go, Rust, Dart, Swift, Kotlin and Android each
> have a code:lint gate and a code:check gate. The repeated work in Go, Dart and
> Android is accepted. This reverses the CLAUDE.md rule that bootstrap ships no
> code:check group.

> D2: Stated, approved at the gate: code runs code:format, code:check,
> code:lint, code:sec, and stops at the first failure. A type error thus shows
> as a code:check failure.

> D3: User, 2026-12-15: 'Commit and merge'. The mise tool contributes one
> pre-commit hook, id check, entry 'mise x -- mise run code:check',
> pass_filenames = true, require_serial = true, language system.
> git:merge:<branch> runs it on all files, as it does each hook. The place of
> the hook in .pre-commit-config.yaml follows the order of the tools, so it can
> be before the format hook; this is accepted, because pre-commit runs each
> hook.

> D4: User, 2026-12-15: 'By default these tasks will only scan uncommitted files
> (staged or not)' and 'These tasks must work independently (user or AI
> triggered) as well as with `pre-commit` hooks'. code:format, code:lint and
> code:check use the same base set of gate_files: the given files, else with
> --all every file, else the uncommitted files. --all with files stops with
> exit 2. code:check declares --all, --debug and [files], and no --fix, because
> a
> type check fixes nothing.

> D5: User, 2026-12-15: 'If these tasks do not scan any files, they raise a
> warning with exit 0'. The dispatcher of code:format, code:lint and code:check
> makes a temporary file path and gives it to its gates in the environment
> variable BOOTSTRAP_GATE_RAN. print_header of helpers.py creates that file when
> the variable is set and not empty. A gate prints its header only when it has
> work (rule 2 of Task output), so a missing file after the last gate means that
> no gate examined a file. The dispatcher then prints one print_warn line,
> '<group>: no gate had a file to examine.', with ' Use --all to examine every
> file.' after it when the run had no --all and no files, and exits 0 with no
> success line. A single gate that a user runs directly stays silent. A gate of
> a repository that does not use print_header of helpers is not counted; this is
> accepted.

> D6: User, 2026-12-15: 'Global plus group', after 'Can we have exclude pattern
> that are honored by all the checks, linters, formatter ?'. code_files.includes
> and code_files.excludes of [tools.mise] stay the global lists. New:
> code_files.format, code_files.lint and code_files.check, each with includes
> and excludes, default []. config-files.toml gets the tables [format], [lint]
> and [check]. gate_files takes the group from the name of the folder of the
> gate file (code/<group>/) and applies, in this order: the repository filter,
> the global lists, the group lists, the # FILES header. The --debug layer of a
> group drop is 'group'. A missing table gives empty lists, and a gate in
> another folder has no group list. An empty includes means every file. The
> dprint merge spec also renders code_files.format.excludes. A gate that
> compiles a project uses the lists only to decide if it runs for a changed
> file: a pattern cannot hide a file from a compiler.

> D13: Stated: code:check:10-android, 20-dart, 30-kotlin, 40-go, 50-pyrefly,
> 60-swift, 70-cargo and 80-tsc, each file code-check-<name>.py in the folder of
> its tool. A check gate follows each rule of a code:lint gate (gate_tool,
> gate_files, project_folders, project_of, run_tool, the --debug drop lines,
> requires_found as the lint gate of the same tool, except 80-tsc, which needs a
> tsconfig.json), but declares no --fix. Its header is 'Checking the types with
> <tool> ...'.

## Edits

1. **`repo/tools/mise/tasks/code-check.py.tmpl`** (new) — a copy of
   `code-lint.py.tmpl` for the group `code:check`, with no `--fix` (D4) and the
   success line "Type check done".
2. **`code-check.py.tmpl`, `code-lint.py.tmpl`, `code-format.py.tmpl`** — the
   warning of D5. Each dispatcher makes the marker path in a new temporary
   folder, passes `BOOTSTRAP_GATE_RAN` in the environment of each gate, and
   removes the folder in a `finally` block, also when a gate fails.
3. **`repo/tools/mise/tasks/helpers.py`** — `print_header` creates the file of
   `BOOTSTRAP_GATE_RAN` (D5). It never fails the task when it cannot.
4. **`repo/tools/mise/tasks/gate_files.py`** — the group lists of D6, with the
   `--debug` layer `group`. Change the comments that name only `code:format`
   and `code:lint`.
5. **`repo/tools/mise/files/.config/bootstrap/config-files.toml.tmpl`** — the
   tables `[format]`, `[lint]` and `[check]`, after the two global keys.
6. **`repo/tools/mise/tools.toml`** — the port `code:check` (sorted); the
   three tables below `[defaults.code_files]` with empty lists;
   `[tasks."code/check/_default.py"]` with `dispatches = [ "code/check" ]`,
   `mode = "template"` and `source = "code-check.py.tmpl"`; the hook of D3 as
   `[[contributes.pre-commit.repos]]`, with the form of the lint hook of
   `repo/tools/linter/tools.toml`.
7. **`repo/tools/mise/tasks/code.py`** — the order of D2. `--all` and `--debug`
   go to `code:check`. Change the description and the flag text.
8. **`repo/tools/dprint/files/dprint.jsonc.merge.toml`** — `$lists` also gets
   `.all.mise.code_files.format.excludes` (D6).
   **`repo/tools/dprint/tools.toml`** — the comment of `[defaults]` names that
   list too, and the comment of the hook no longer says that format runs before
   each hook that reads the files: the check hook can run first (D3).
9. **`repo/tools/claude/files/CLAUDE.md.merge.toml`** — the list of the
   aggregate tasks names `code:check`.
10. **Tests.** `contract_test.go` and `json_test.go`: the port; the count of the
    ports in the comment of `catalog_test.go`. `e2e/repo/tasks/`:
    the group lists (a file that only the `check` list excludes is still in the
    list of a lint gate; a `group` drop line with `--debug`; a
    `config-files.toml` with no group table; a group `includes`); the warning of
    D5 for each of the three groups (no gate, no changed file, only excluded
    files, with and without `--all`), no warning when one gate runs, and a
    failed gate that keeps its code; `code` runs the four groups in order;
    `code:check --all <file>` exits 2; a `pre-commit` run with the hook.

## Verification

- `mise x -- go test ./e2e/repo/tasks/ ./e2e/repo/commands/` and, in `cli/`,
  `mise x -- go test ./internal/cli/ ./internal/source/`. A failure that only a
  golden file causes is for U11: report it.
- `mise x -- mise run code:format --all` and `mise x -- mise run code:lint
  --all`
  pass.

## Guardrails

- The engine code in `cli/` does not change. If it must, return a QUESTION.
- Touch no doc below `docs/`, not `CLAUDE.md` and not `README.md`: report each
  false passage as `DOCS FALSIFIED`.
- Do not edit a golden file below `cli/`: U11 makes them again.
- Delete with `rm`, never `git rm`.
- A shipped file has mode 755 when it is a task, and the header
  `# Synced from bootstrap: <path>. Do not edit this file.` with its own path.

## Commit

`feat: add the code:check group and the file lists of each group`
