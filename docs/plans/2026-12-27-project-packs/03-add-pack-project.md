# U3 — The flag --project of add pack

- **Read first:** `cli/internal/cli/cli.go`, `cli/internal/cli/select.go`,
  `cli/internal/core/plan.go`, `cli/internal/cli/grammar_test.go`, and
  `TestOwnPacks` of `e2e/repo/selection/selection_test.go`.
- **Lazy-load:** the commit of U2, `cli/internal/tui/packs.go`.

## Ruling

> D2: The user ruled: "Only with --project", and then: "Let's make `project`
> mandatory, even if the repo is itself a project". So bootstrap add pack
> <pack...> --project <name> records each named pack on each named project,
> and the flag can repeat. On the repo side, add pack without the flag is code
> 2 and writes nothing: add pack needs --project <name>, with the hint to name
> the project of the pack, or the project of the root (folder = ".") for a
> pack of the whole repository. This is also so for a repository with one
> project, for a dry run and for --json. A repository with no project adds one
> first: bootstrap config set repo.projects.<name>.folder <folder>. No info
> line exists. mac add pack does not change. migrate adds the pack base by
> itself, with no flag and no record.

> D3: Yes. An existing repository records its packs with the same command, so
> no migration step is necessary. A pack that the list has already is not
> added again. The reason "<pack> is already selected" shows only when the
> pack adds no tool, no value and no record.

> D4: Only the names that the user gives, in the order of the command, at the
> end of the list. A nested pack is not recorded. --exclude does not change
> the record.

> D8: Each is code 2 and writes nothing: a name with no [projects.<name>]
> table in repo.toml, an empty value, --project with add tool, remove or
> replace, and --project on the Mac side. So a prompt of docs/sync/ makes the
> project tables before it records a pack, with bootstrap config set
> repo.projects.<name>.folder <folder> for each project. It reads the projects
> from bootstrap detect --json and asks the user for the others. It does not
> use detect --add --yes for this, because that command also selects tools. In
> docs/sync/index.md this is in step 5: after bootstrap migrate, and before
> add pack. detect --add stays in step 8 and gives the tools their projects.

> D9: No. It does not write [tools.<tool>].projects: detect --add does that.

> D10: The user ruled: "Show a project list". On the repo side, the select of
> a pack on the Packs screen opens a window with each project of repo.toml, by
> name with its folder. The user marks one or more. Enter takes the marked
> projects, does nothing with none marked, and puts the pack into the change
> list with them. Esc closes the window with no change. With exactly one
> project, no window opens: the pack gets that project, and the change shows
> its name. With no project, a window shows the command that adds one,
> bootstrap config set repo.projects.<name>.folder <folder>, and the pack is
> not added. The review screen shows the note of the record. The text "Same
> as:" on the repo side shows the command with --project <name> for each
> marked project of a pack in the change list. No other mark gets the text.
> The undo of a pack that is only in the change list removes its record too. A
> deselect of a pack in the file removes its tools as today, and changes no
> record, as remove tool does (D7). A pack whose members are all selected
> already gets its record only with the CLI, because its select key is a
> deselect. The Mac TUI does not change.

> D11: No new field and no new contract version. data.plan.changes has the
> change of repo.toml with its note, and the part repo of describe --json
> already shows the project tables.

> D21: No. The rule stays, and it examines only the files that the plan
> writes. add pack now also writes repo.toml when it adds a record, so it
> stops with code 2 when repo.toml then has a change that is not committed.
> The second of two add pack commands stops today for the same reason, because
> the first one writes tools.toml. So the prompts of docs/sync/ write all the
> project tables first, commit them, and commit the result of each add pack
> before the next one. Packs with the same projects go in one command. This is
> for the prompts that a user runs and for an init instruction; a tools
> instruction has D20. The prompts commit only when the user agreed to
> commits; else they ask the user to commit and wait.

## Edits

Write each test first, and see it fail.

1. **`cli/internal/cli/cli.go`** — the flag `--project <name>`: the help text,
   `flagUsage`, `allowed` of `add`, `parse` (repeatable, an empty value is an
   error) and `kindWord`: `--project is only for add pack`. The need for the
   flag (D2) is also a rule of the command line, not of the planner, because
   `migrate` adds `base` with no project. On the Mac side:
   `mac add pack has no flag --project`, code 2.
2. **`cli/internal/core/plan.go`** — a field `Projects []string` of `Item`, for
   `AddPack`. An unknown project is code 2: `<name> is not a project of
   <repo.toml>`, with the hint `add it with bootstrap config set
   repo.projects.<name>.folder <folder>`. The change of `repo.toml` follows
   `addProjects`, and keeps the comments of the file. The note of the change is
   `record the pack <pack> on the project <name>`. When one plan also has
   other changes of `repo.toml`, the file gets all of them.
3. **`cli/internal/cli/select.go`** — `itemOf` gives the projects to the item.
4. **`repo/packs.toml`** — the comment at its top: a project of the repository
   can record the pack, with `add pack --project`.
5. **Unit tests** — the grammar, the usage line, and the plan of an item with
   projects.
6. **`e2e/repo/selection/selection_test.go`** — the cases:
   - `add pack <pack> --project web --yes`: the tools, the list, and the
     comments
     of `repo.toml` stay.
   - The same command again: `is already selected`, and no change of a file.
   - A repository that has the tools already: only the record is written.
   - Two packs with two projects: each project has the two names, in order.
   - An own pack, and a pack with a nested pack: only the given name.
   - `--dry-run`: the note shows, and no file changes. With `--json`,
     `data.plan.changes` has the change of `repo.toml`.
   - No flag: code 2 with the hint, also with one project, with `--dry-run` and
     with `--json`, and no change of a file.
   - A pack on the project of the root (`folder = "."`): code 0.
   - An unknown project, an empty value, `add tool --project`, and
     `mac add pack --project`: code 2, and no change of a file.
   - In a git repository, a `repo.toml` with a change that is not committed:
     code
     2, and no change of a file.
   - A sync that fails after the write puts `repo.toml` back.
7. **The other callers** — give `--project`, and a project table, to each
   `add pack` of `e2e/repo/files/packs_test.go`,
   `e2e/repo/commands/catalog_test.go`, `e2e/repo/selection/` and the unit tests
   of `cli/internal/cli/`. The cases of `mac add pack` do not change.

## Verification

- In `cli/`: `mise x -- go test ./internal/core/ ./internal/cli/
  ./internal/tui/` is green.
- `mise x -- go test ./e2e/repo/selection/ ./e2e/repo/commands/
  ./e2e/repo/files/` is green.
- `mise x -- mise run code:format --all` is green.

## Guardrails

- `migrate` uses the item `AddPack` too, with no project. The planner accepts
  that. Do not touch `cli/internal/tui/`: it is of U7.
- Change only the comment of `repo/packs.toml`. The golden file is of U6.
- Do not edit a doc.

## Commit

`feat: add pack records the pack on a project`
