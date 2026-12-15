# U2 — The TypeScript gate

- **Read first:** each owned file, and the lint gate of the same tool, the model
  of the new gate.
- **Lazy-load:** `repo/tools/node/tasks/code-lint-node.py`,
  `repo/tools/mise/tasks/helpers.py`.

## Ruling

> D1: User, 2026-12-15: 'Let's ensure that all languages have `lint` and
> `type-check`. Any language where it cannot be separated, we can have both
> available'. TypeScript, Python, Go, Rust, Dart, Swift, Kotlin and Android each
> have a code:lint gate and a code:check gate. The repeated work in Go, Dart and
> Android is accepted. This reverses the CLAUDE.md rule that bootstrap ships no
> code:check group.

> D8: User, 2026-12-15: 'Always `tsc` with `--no-emit` and it must work whether
> or not `tsc` is installed so leverage `mise` if `tsc` is not installed with
> `node-modules`'. The flag of tsc is --noEmit. The gate runs one time in each
> folder that holds a tsconfig.json and is the nearest such folder of a file of
> the list. tsc is node_modules/.bin/tsc of that folder, else of its nearest
> parent folder up to the repository root, else 'mise x -- tsc'. The pin
> npm:typescript moves from [mise_env.dev.tools] to [mise.tools] with envs dev
> and ci. When the JSON of 'tsc --showConfig' has a non-empty references list,
> the command is 'tsc --build --noEmit', else 'tsc --noEmit': a scratch test
> with TypeScript 7.0.2 showed that plain 'tsc --noEmit' exits 0 for a
> tsconfig.json with files [] and references to a config with a type error. When
> --showConfig fails, the gate runs plain 'tsc --noEmit', which prints the
> error. The same test with correct types exited 0, and --showConfig printed the
> references, also with 5.6.3 and 5.9.3. TypeScript before 5.6 refuses --noEmit
> with --build (TS5094, tested with 5.5.4): the gate then fails with the error
> of tsc and one print_error line, 'a tsconfig.json with references needs
> TypeScript 5.6 or newer'. It does not use the tsc of mise in its place.
> --build writes a .tsbuildinfo file, which the git tool ignores already
> (*.tsbuildinfo).

> D9: Stated, approved at the gate: when the nearest package.json at or above
> the folder of the tsconfig.json has a non-empty dependencies or
> devDependencies, and no folder from there up to the repository root has
> node_modules, the gate prints one print_error line that names the folder and
> 'mise run setup', and exits 1. A project with no dependencies runs as usual.

> D13: Stated: code:check:10-android, 20-dart, 30-kotlin, 40-go, 50-pyrefly,
> 60-swift, 70-cargo and 80-tsc, each file code-check-<name>.py in the folder of
> its tool. A check gate follows each rule of a code:lint gate (gate_tool,
> gate_files, project_folders, project_of, run_tool, the --debug drop lines,
> requires_found as the lint gate of the same tool, except 80-tsc, which needs a
> tsconfig.json), but declares no --fix. Its header is 'Checking the types with
> <tool> ...'.

## Edits

1. **`repo/tools/node/tasks/code-check-tsc.py`** (new) — the gate
   `code:check:80-tsc` of D8 and D9. Its header:
   `# FILES include="*.ts *.tsx *.mts *.cts *.js *.jsx *.mjs *.cjs package.json
   tsconfig*.json"`.
   The folders with a `tsconfig.json` come from the git file list
   (`git ls-files -z --cached --others --exclude-standard`), without a folder
   that has a part `testdata`, `fixtures`, `__fixtures__` or `node_modules`.
   Each file goes to the nearest such folder (`helpers.project_of`); a file
   outside each gets the `--debug` drop line. With no local `tsc`, call
   `helpers.gate_tool("tsc", "npm:typescript")`: False means that this folder
   does not apply. Run a local `tsc` by its path with `mise=False`.
2. **`repo/tools/node/tools.toml`** — `[tasks."code/check/80-tsc.py"]` with
   `requires_found = [ "tsconfig.json" ]`; the pin of D8, with its
   `requires_found`; the comment of the pin; the gate line
   `"code:check:80-tsc" = "tsc --noEmit checks the types of each folder with a
   tsconfig.json."`.
3. **`repo/tools/node/files/.claude/skills/typescript/SKILL.md.tmpl`** — the
   line
   about the `check` script becomes: the gate `code:check:80-tsc` runs
   `tsc --noEmit` with `tsconfig.json`, and the build checks with
   `tsconfig.build.json`.
4. **`e2e/repo/langtasks/node_test.go`** — `TestNodeCheck`: the local `tsc` of
   the folder, of a parent folder, and the one of mise; a `tsconfig.json` with
   and without references; references with an old `tsc` (the line of D8); a
   failed `--showConfig`; the nearest of two nested
   folders; dependencies with no `node_modules` (exit 1 and the line); no
   dependencies; a type error (the code of `tsc`); a drop line; `--all`.

## Verification

- `mise x -- go test ./e2e/repo/langtasks/ -run 'TestNode'`.
- `mise x -- mise run code:format --all` and `mise x -- mise run code:lint
  --all`
  pass.

## Guardrails

- Read the references only from the JSON of `tsc --showConfig`: a
  `tsconfig.json` can have comments.
- Touch no doc below `docs/`, not `CLAUDE.md` and not `README.md`: report each
  false passage as `DOCS FALSIFIED`.
- Do not edit a golden file below `cli/`: U11 makes them again.
- Delete with `rm`, never `git rm`.
- A shipped file has mode 755 when it is a task, and the header
  `# Synced from bootstrap: <path>. Do not edit this file.` with its own path.

## Commit

`feat: add the TypeScript type-check gate`
