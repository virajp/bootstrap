# U3 — Engine: a dependency has no table

- **Read first:** `cli/internal/core/plan.go` (`Plan`, `item`, `add`, `addPack`,
  `remove`, `replace`), `state.go`, `effect.go`, and the text of `add` and
  `remove` in `docs/design/cli.md`.

## Ruling

> D4: The user ruled: "No table". add tool writes a [tools.<name>] table only
> for a tool that the command names, and add pack only for a member of the
> pack. A new dependency gets no table, on both sides, also from replace tool
> and detect --add. So a table means that the user selected the tool, and a
> dependency with no table leaves the selection when no tool needs it. A
> member of a pack that is selected only as a dependency gets its table and
> the note select <tool>, so a pack that gives only such a table is not
> already selected. In the Packs tab, a pack with such a member has the mark
> [~], and space adds the pack; the bottom pane counts that member as a tool
> to add. Its member row has the status dependency (in place of installed),
> the counter <n>/<all> of the pack leaves it out, and the status of such a
> pack is <n> tools are only dependencies (for one, 1 tool is only a
> dependency) when no member is missing. A required member never counts as
> only a dependency. There is no new key and no new format, and no migration
> step.

> D5: The user ruled: "Keep and tell". remove tool and replace tool never
> delete the table of a tool that the command does not name. For each unneeded
> tool, one line says: <tool> stays: no other tool needs it - run <command>
> <tool> to remove it, where <command> is bootstrap remove tool or bootstrap
> mac remove tool. This reverses the rule of today, that a removal deletes the
> table of a dependency that no other tool needs.

> D6: Each tool that has a [tools.<name>] table after the command, that no
> other selected tool needs, directly or through other tools, and that at
> least one tool of the catalog names in depends. It never names a required
> member of base, a member of a pack that repo.toml records on a project (also
> a member of a nested pack), or a tool that the same command adds. A tool
> that is unneeded since before the command is also named. A tool that only
> another unneeded tool needs is not named: it shows after that tool is
> removed. The order is by name. A recorded pack that is unknown or not valid
> is skipped here with no message: check and the sync report it, and it never
> stops a removal.

> D7: It writes the empty table and shows select <tool>, so the tool is then a
> tool of the user. A tool that has a table, a required member and a tool that
> a [packs.*] table of an old file selects stay as today: <tool> is already
> selected. Each question of the tool that has no answer is asked, as for a
> new tool. In the TUI, space on a row selected as a dependency does the same
> through the same item, and opens the form of its questions with no answer,
> as for a new tool. When only a pack of the change list gives such a tool its
> table, space on its row does nothing and the bottom pane says <pack> on the
> change list selects it. The Packs tab shows the same text for that member,
> in place of To remove <tool>, use the Tools tab.

> D8: An answer, a pick or a project link of a dependency writes its table as
> today, and the tool then counts as a tool of the user. This is true only for
> a table of the file: an answer, a pick or a link that is only on the change
> list of the TUI does not keep a dependency, and leaves the list with it. The
> change list of add shows a dependency with no table as select <tool> (a
> dependency), and its questions are asked as today.

> D9: It is a removed tool as each other: Effect.Removed and the dropped tools
> of Plan hold it, so its removal script runs, its version record and its
> overrides go, its seeds are listed, and the change list shows remove <tool>
> (a dependency that no tool needs). The remove dialog of the TUI lists it as
> today. A dependency with selectable = false is dropped too, with its removal
> script, but no dialog and no change list names it, as today. Only a tool
> that is selected in the files and not after the last item of the list is a
> removed tool. A tool that one item adds and a later item drops only leaves
> the list: no removal script, no line and no open item (D3). When a later
> item names it or needs it again, no removal script runs for it. A dependency
> that a later item needs again has no line that says that it leaves: the
> review compares each item with the Effect of the whole list. A tool that one
> item removes by its name and a later item names again shows both lines and
> starts with an empty table, as today.

> D22: teams, the default. U3, U4 and U5 run one after the other, because each
> one edits Go files of the unit before it, and a file that is half written
> stops each test of the package.

> D24: The user ruled: "Follow kotlin". A dependency with no table gets the
> environments of the tools that need it, as step 2 of the environments of a
> mise tool in docs/design/mise.md says. So add tool kotlin gives java only
> dev; for a JDK in CI, the user sets env on kotlin or runs add tool java.
> Only java, for kotlin, gets fewer environments than its default_envs. The
> engine rule does not change. A test in e2e shows the environments of java
> with and without env on kotlin.

## Edits

1. **`planner.add`** — a table only for a named tool or a pack member (D4). A
   new dependency stays in `added` and in `AskOnly`, with the note of D8. A
   named tool that is selected only as a dependency gets its table (D7).
2. **`planner.remove`** — no table of a tool that the command does not name goes
   (D5). A tool with no table that leaves the selection is a removed tool (D9).
   A tool that an earlier item of the same list added leaves with no trace, when
   the files do not select it (D9). `replace` follows, because it uses `remove`.
3. **`PlanResult.Unneeded`** — a sorted list by D6, filled only for a list with
   a `RemoveTool` or a `Replace` item. `Effect` gets the same field. The text of
   the line is an exported function of `internal/core`.
4. **`cli/internal/cli`** — print the line of D5 with the info lines before the
   change list, and as a warning of the envelope with `--json`, as the line of a
   missing pick. In `cli.go`, the help text of `remove tool` says: remove the
   tools and the dependencies with no table that no other tool needs, and name
   the tools that stay, then sync.
5. **Tests** — change each test that expects the table of a dependency or its
   removal. New cases in `cli/internal/core`: D4 to D9 one by one, a removal of
   a chain of three dependencies with tables and with no tables, `add` then
   `remove` in one list, `replace`. In `e2e/repo/detect` and `e2e/mac`: a real
   `add tool` and `remove tool` with the bytes of the values file, the line of
   D5, and a removed dependency whose files leave the repository.

## Verification

- In `cli/`: `mise x -- go test ./...` is green.
- `mise x -- go test ./e2e/...` is green.
- `mise x -- mise run code:format --all` and `mise x -- mise run code:lint
  --all` are green.

## Guardrails

- Touch no path outside `owns`. Edit no document: report it as DOCS FALSIFIED.
- No Go file of the engine names a tool (`TestEngineNamesNoTool`).
- Delete with `rm`, never `git rm`.
- Do not change the frozen packs or a migration step: an old file keeps its
  tables.

## Commit

`feat: a dependency gets no table, and a removal names the unneeded tools`
