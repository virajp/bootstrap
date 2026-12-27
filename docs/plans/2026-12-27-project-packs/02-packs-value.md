# U2 — The packs value of a project

- **Read first:** `cli/internal/schema/schema.go`,
  `cli/internal/selection/own.go`, `cli/internal/repo/resolve.go`,
  `cli/internal/repo/rules.go`, `cli/internal/core/plan.go` (`layout`),
  `cli/internal/cli/values.go`, `cli/internal/cli/ownpacks.go`, and
  `docs/design/packs.md` ("The own packs of a repository").
- **Lazy-load:** the other files of the owned folders.

## Ruling

> D1: The key packs of [projects.<name>] in repo.toml, a list of pack names.
> It is optional. A missing key and an empty list are the same: no recorded
> pack. This reverses the rule "The values file keeps no record of a pack" for
> the repo side only. The rule stays for the Mac, which has no projects.

> D5: The user ruled: "Stop with an error". bootstrap check, the sync, and
> each command that plans a sync stop with code 2, before a write. bootstrap
> check with no clone examines no recorded name, and gives only its warning of
> today. A name is a pack when repo/packs.toml of the clone has it, or
> .config/bootstrap/packs.toml has a [pack.<name>] table, also one that is not
> valid. The message is: [projects.<project>].packs in <file> names <pack>,
> which is not a pack of bootstrap or of this repository - remove it, or add
> the own pack. When packs.toml does not parse and a recorded name is not in
> the catalog, the message is the parse error of packs.toml. The run reads
> packs.toml for this rule only when a recorded name is not in the catalog. So
> a sync with own packs that are broken, and with no such name, continues as
> today. When a later bootstrap renames or removes a pack, the same change
> must have a migration step that corrects the lists. The new names of D16
> need no step, because no released engine records a pack before this plan.

> D6: No. It stops with code 2 and names the projects. When the catalog has a
> pack with the same name, the unset is permitted, because the name stays a
> pack. Without a clone, the command does not know the catalog, so it reads
> the catalog only when a project records the name. When it cannot read the
> catalog then, it stops with the error and the code of the clone, and writes
> nothing.

> D7: With bootstrap config set repo.projects.<name>.packs '<JSON list>' or
> bootstrap config unset repo.projects.<name>.packs. These two commands
> examine the form of the list and not the names, so they need no clone and
> they work when D5 stops the sync. A name that is two times in a list by hand
> is valid and has no effect. There is no remove pack. config unset
> repo.projects.<name> also removes the record of that project, with no stop:
> the record is a part of the project. The guard for a project that a tool
> lists stays as today. The removal of a record removes no tool, and remove
> tool changes no record.

> D14: teams, the default. The units of wave 1 own different paths.

## Edits

Write each test first, and see it fail.

1. **`cli/internal/schema/schema.go`** — add the key `projects.*.packs`, a list
   of strings, `Sync: true`, not required.
2. **`cli/internal/selection/`** — one function that examines the recorded packs
   of the raw values of `repo.toml` against the packs of the clone and the own
   packs file (D5). It reads the own packs only when a name is not in the
   catalog. It gives one error for each wrong name.
3. **`cli/internal/repo/resolve.go`** — call it in `resolve()`, after
   `schema.CheckProjects`, so `check` and the sync have one rule.
4. **`cli/internal/core/plan.go`** — `layout` also copies `packs.toml` to the
   temporary values folder, when it exists. Examine each other place that makes
   a temporary values folder (`migrate`), and do the same there.
5. **`cli/internal/cli/ownpacks.go`** — `unsetPack` stops while a project
   records the pack (D6): `the own pack <name> is in the packs of the projects
   <a, b>, so config unset cannot remove it`, with the hint `remove <name> from
   projects.<project>.packs of each of them first`.
6. **Comments** — correct each comment of the owned files that says that a sync
   does not read the own packs, or that the values file keeps no record of a
   pack: `selection/own.go`, `selection/selection.go:33`, `values/values.go:23`.
7. **Unit tests** — the schema (a list, not a list, a list with a number), the
   function of edit 2, and the unset guard.
8. **`e2e/repo/config/config_test.go`** — the cases:
   - `config set repo.projects.web.packs '["base"]'`, then `config get`, and
     `config unset`.
   - `check` and the sync with a recorded catalog pack, with a recorded own
     pack, and with an own pack that is not valid: code 0.
   - `check` and the sync with an unknown name: code 2, the message of D5, and
     no written file. Then `config unset` of the list, and code 0.
   - `config unset repo.projects.web` with a `packs` list and with no tool that
     lists `web`: code 0, and the table goes.
   - `check` with no clone and an unknown name: code 0 with the warning of
     today.
   - A `packs.toml` that does not parse, with a recorded name that is not in the
     catalog: code 2. With only recorded catalog names: the sync gives code 0.
   - `add tool go --yes` in a repository that records an own pack: code 0. This
     is the proof of edit 4.
   - `config unset packs.mine` while a project records `mine`: code 2. The same
     with no readable clone: the error of the clone, and no change of a file.

## Verification

- In `cli/`: `mise x -- go test ./internal/schema/ ./internal/selection/
  ./internal/values/ ./internal/repo/ ./internal/core/ ./internal/cli/` is
  green.
- `mise x -- go test ./e2e/repo/config/` is green.
- The cases "a sync with a loop of own packs" and "a sync with broken own packs"
  of `e2e/repo/selection` stay green, with no change.
- `mise x -- mise run code:format --all` is green.

## Guardrails

- The engine names no tool: `TestEngineNamesNoTool` stays green.
- Do not add the flag `--project`: it is of U3.
- Do not edit a doc or a file of `repo/`.

## Commit

`feat: record the packs of a project in repo.toml`
