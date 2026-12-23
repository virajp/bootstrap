# U2 — Pack labels and member values

- **Read first:** `cli/internal/source/packs.go`,
  `cli/internal/selection/selection.go`, `cli/internal/core/plan.go` (`addPack`,
  `walk`, `add`, `SetValue`), `cli/internal/cli/catalog.go`,
  `cli/internal/tui/{packs,review}.go`.
- **Lazy-load:** `cli/internal/schema/schema.go` (`ToolKey`, `CheckTools`),
  `cli/internal/cli/plandata.go`, `docs/design/packs.md`.

## Ruling

> D4: A [pack.<name>] table gets one more reserved key, labels: a TOML table
> that the engine never interprets and only passes on. A member table can hold
> values, for example node = { skills = ["effect"] }: each key is a value key of
> that tool, with a string, a boolean, an integer or a list of strings. The keys
> env, files and projects are refused in a member, and a pack: member stays {}.
> A member of base takes no value. required keeps its meaning and stays for base
> only. The check of the catalog refuses a value key that the tool does not
> have, a value outside its [choices] and a value of another type than the
> [defaults] value of the key. A key with no [defaults] value, for example a
> question, takes a string only. Both sides get the form. The rule that a pack
> cannot have the name of a tool folder stays.

> D5: For a member that add pack selects or that is selected already: a list
> value adds each missing item at the end of the list of the values file, in the
> order of the pack, and never removes an item; a value in the file that is not
> a list stops the command with code 2. Another value is written only when the
> values file has no value at that key. When the file has a different value,
> that value stays, and the plan shows one warning with the two values. A pack
> that brings only new values is not 'already selected': that message appears
> only when the pack changes nothing. An answer of --answer wins over the value
> of the pack for a key that the file does not have. A member that --exclude, a
> host rule, selectable = false or root_only skips gives no value. A nested pack
> gives its values too. When two packs of one command give different values for
> one key that is not a list, the first one of the walk wins (the named packs in
> the order of the command, and a pack before its nested packs), with one
> warning. When [overrides.tools.<tool>] sets the key (in tools.toml, or in the
> overrides file of the Mac), the value is written and a warning says that the
> override wins. The dry run, the review of the TUI and the JSON plan show each
> value change.

> D7: bootstrap catalog --json gives labels (an object, {} when none) for each
> pack and values (an object, {} when none) for each member; it still needs no
> repository and gives only the packs of the clone. bootstrap describe --json
> gets the key packs: the own packs of the repository in the same shape. The
> contract stays version 1, because the change only adds fields.

> D8: No file of repo/ or macos/ uses the new forms in this plan, save the
> header comments of the two packs files. The user approved: the engine lands
> first, then the release of bootstrap by hand, then
> docs/plans/2026-12-23-skill-tools-samples. An engine of today stops each sync
> with code 2 on a member value.

## Edits

1. **`cli/internal/source/packs.go`** — read `labels` and the member values,
   keep
   them outside the member order, and keep each rule of today for the other
   forms. `labels` is never a member.
2. **`cli/internal/selection/`** — `CheckPacks` accepts the new form and refuses
   `env`, `files`, `projects`, a value on a `pack:` member and a value of
   another
   type. The check that has the index of the catalog refuses an unknown value
   key
   and a value outside `[choices]`.
3. **`cli/internal/core/plan.go`** — D5. Write a list as a TOML array and keep
   the
   comments and the other keys of the table.
4. **`cli/internal/cli/`** — `labels` and `values` in the JSON of `catalog`, and
   the value changes in the JSON plan and in the text plan.
5. **`cli/internal/tui/`** — a pack counts as selected when `add pack` changes
   nothing for it, so a different value that stays also counts. For a pack
   with a member value, a second key press takes back only the changes that this
   session of the TUI made for the pack, and removes no tool and no value that
   the
   file had before; a pack with no value works as today. The review shows the
   value changes.
6. **Tests.** Change the cases that refuse a member value, on both sides. Add: a
   new tool with a list; a selected tool with a part of the list; a pack that
   changes nothing; a different string value that stays with a warning; a pack
   value against `--answer`; `--exclude`; a nested pack; an unknown key; a wrong
   item; and `labels` with a string, a list and a nested table in
   `catalog --json`.

## Verification

- `mise x -- go test ./...` in `cli/` is green, with the goldens written by the
  test itself.
- `mise x -- go test ./e2e/repo/files/ ./e2e/repo/selection/
  ./e2e/repo/commands/
  ./e2e/mac/` is green.
- `mise x -- mise run code:format --all` is green.

## Guardrails

- Do not change a TOML file of `macos/fixtures/`.
- Do not give a label a meaning: no Go literal names `axis` or `platforms`.
- `members[].state` and `bad` of the JSON stay as they are.

## Commit

`feat: a pack gives labels, and values to its members`
