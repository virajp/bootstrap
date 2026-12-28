# U7 — Docs

- **Read first:** "The TUI", "The picks", "`add` and `remove`", "The change
  list" and "The tables of the required members" of `docs/design/cli.md`.

## Ruling

> D1: The user ruled: "Ask and change". Apply asks for each missing or wrong
> pick, as the CLI does, and e on the tool that owns the { from } choices
> changes a pick at any time.

> D2: The user ruled: "One row each". The tab gets a category Projects with
> one row for each project. space accepts one project, a accepts all, and the
> links of an accepted project follow.

> D3: The user ruled: "Show and stop". When PlanResult.Stopped() is true, the
> review shows each open item and the CLI command to run, Apply is off, and
> the change list stays. It shows a command only for an item whose tool the
> files select, because the command refuses each other tool. After the
> commands, the review says Then open the TUI again, because the TUI reads the
> values only at its start and after Apply.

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

> D10: The TUI follows the CLI. A pick that the overrides file sets gets no
> question: the warning of the plan shows. A missing or wrong pick with 2 or
> more candidates gets a field in a form with the title Apply · <owner> needs
> <n> picks. The field starts empty. Under the label of a wrong pick, the form
> says <tool> is not one of the tools that give <from>. An empty answer means
> no pick. A wrong pick with an empty answer, or with fewer than 2 candidates,
> is cleared. Apply asks the picks one time, after the questions, and plans
> again; it never asks the same pick again in that Apply. Each enter apply in
> the review starts a new Apply, so a pick that is still missing is asked
> again after a no to Write <n changes>?. Cancel stops Apply, keeps the change
> list and goes to the main screen, as for a question. The review shows one
> line under Warnings for each pick that needs an answer and that the
> overrides file does not set: the line of D14 for a pick with no tool; for a
> wrong pick, <key> of <owner> is <tool>, which is not one of the tools that
> give <from>, and then Apply asks for a new pick or, with fewer than 2
> candidates, Apply clears it. Apply is still permitted.

> D11: e works on a selected tool that has questions, { from } choices, or
> both. For a tool with { from } choices, a dialog Reading the picks ... with
> the spinner runs core.PicksOf in the background; esc cancels it. The form
> then has the fields of the questions, then one field for each pick that has
> 2 or more candidates or is wrong, and that the overrides file does not set.
> The label is Which tool is the default for <key>?, the field starts with the
> pick of now, and ctrl+n and ctrl+p move through the candidates. The text
> must be a candidate, else Accept refuses the field with the text Give one
> of: <candidates>. For a wrong pick with no candidate, the form says under
> the label No selected tool gives <from>, and Accept refuses a text with
> Leave it empty. An empty text is accepted only when no layer sets the pick
> without the change list, or when that pick is wrong (so it takes back a pick
> of the list), because a cleared pick stops the next sync: a wrong pick is
> then cleared, and a pick with no tool stays as it is. When no field is left,
> a dialog says No pick to change: a pick needs 2 or more selected tools, and
> the overrides file must not set it. When PicksOf gives an error, a dialog
> shows it, and after a key the form opens with the questions alone, or no
> form when the tool has none. Read-only mode refuses e as today.

> D14: There is no bootstrap mac config, so on the Mac the line is: <key> of
> <owner> has no pick - set <last> = "<candidate>" in the table
> [tools.<owner>.<path>] of <values file>, or press e on <owner> in bootstrap
> mac tui (the candidates are <list>). <candidate> is the first candidate,
> <last> the last part of the dotted key and <path> the parts before it:
> chromium in [tools.mise.defaults.features]. With a key of one part, the
> table is [tools.<owner>]. On the repo side the line stays as today. With
> --json, both are warnings as today. Two more hints name a config command
> that is not for the Mac: the refusal of sync --answer
> (cli/internal/cli/cli.go) and the pending question with --json
> (cli/internal/cli/plandata.go). On the Mac, with the placeholders of today,
> they say use: add <key> = <value> to [tools.<tool>] of <values file>, and
> add each to its [tools.<tool>] table of <values file>, or give it with
> --answer <tool>.<key>=<value>. On the repo side they stay as today.

> D15: Apply returns one struct, ApplyResult: Code, Synced (the sync or the
> first setup ran), Feature (the code is not 0 or 4, and only feature scripts
> gave errors, so the changes stay), PutBack (the absolute path of each file
> that went back, sorted, empty when none), Outcomes and Err. A failed restore
> after the sync gives Synced true, an empty PutBack and Err. When a step
> before the sync fails and its changes cannot go back, Err holds both
> problems, the second as cannot put <file> back, and Synced is false. When
> Synced is false, PutBack is always empty, and the CLI prints no Put back
> line, as today. The CLI prints one line Put back <file> as it was before the
> command for each path of PutBack. After a migration of the repo side,
> PutBack holds the values folder only, as the line of today. PutBack has each
> path that Apply wrote, moved or deleted before the sync, also through a
> removal script, and the edited file when the sync changed it. A new file
> that goes away again is in it too, with the same line.

> D16: Four failures, and the success as today. (1) Synced false: the error
> lines, then Apply stopped before the sync. <n changes are kept>. (2) Synced
> true, no Err, Feature false and a code that is not 0 or 4: the exit code
> line, one line for each path of PutBack, also none, then The sync failed. <n
> changes are kept>. as today. (3) Synced true and Err set: the error lines,
> then The sync failed, and a file did not go back. <n changes are kept>. With
> code 4, the success of today also shows one line for each failed outcome.
> (4) Feature true, only on the Mac: the exit code line, one line <mark>
> <path>: <message> for each failed outcome, with the mark of an error line,
> then Your changes are written, but a script failed. Press any key to go
> back. In case 4 the TUI reads the values again and clears the change list,
> as after a success. Each result line of a failure ends with Press any key to
> go back., as today. An error of tea.Exec before Apply ends is case 1. When
> Apply ended and only the restore of the terminal failed, the TUI shows the
> result of Apply, with the error as its first line.

> D17: Only a link to a tool that is selected after the change list. A link to
> another tool would write its table, and a table selects the tool. The links
> are computed again after each change of the list. An accepted project that
> is new in repo.toml is written also when no link is left. A project that
> repo.toml has already gives a row only for its new links; when none of its
> tools is selected, space does nothing and the bottom pane says Select
> <tools> first. When the last link of such a project leaves with a tool, the
> project is no longer accepted; a new project stays accepted with no link.
> Each opening of the tab detects again: an accepted project stays when the
> new detection gives the same name and folder, with the new links, else it
> leaves the list.

> D18: The category is the last one of the left pane, with the count
> accepted/total. A row shows the mark [?] or [+], the name and the folder.
> The bottom pane shows the folder, new or already in repo.toml, and the tools
> that get the link, each with not selected when it is not. Same as: is not
> shown, because no command adds one project of a detection. The warnings of
> the detection show with its notes, also when there is a proposal. The Mac
> has no projects. An accepted project counts as one change. The review has a
> section Projects after Tools: + <name>, the folder, and linked to <tools>,
> or no link when it has none. a puts the tools on the list first, then
> accepts each project, so the links of the new tools count. When the form of
> a tool is cancelled, a still accepts each project that is new or that has a
> selected tool.

> D19: -timeout=30m for each go test call of test:50-local and test:60-python,
> with and without --all. -timeout is a cacheable flag, so the cache operates
> as today. Its value is a part of the cache key, so each package runs again
> one time after this change, which is accepted.

> D20: All six open gaps of 2026-12-27-tui-screen-tests and all three of
> 2026-12-27-project-packs. G1 of tui-screen-tests closes with no change:
> TestScreenHelper is harmless and examines rulings of that plan. Its G3
> closes with D4 to D9, G4 with U5, G7 with D16, G8 with U7 and G9 with D19.
> Of project-packs, G1 closes with D15, G2 with U2 and G3 with U7. The parked
> record 2026-12-09-tui-defaults-screen closes with D1.

> D24: The user ruled: "Follow kotlin". A dependency with no table gets the
> environments of the tools that need it, as step 2 of the environments of a
> mise tool in docs/design/mise.md says. So add tool kotlin gives java only
> dev; for a JDK in CI, the user sets env on kotlin or runs add tool java.
> Only java, for kotlin, gets fewer environments than its default_envs. The
> engine rule does not change. A test in e2e shows the environments of java
> with and without env on kotlin.

## Edits

1. **`docs/design/cli.md`** — "The TUI": the picks, `e`, the projects, a stopped
   removal and the four results. "The picks": the TUI and the line on the Mac.
   "`add` and `remove`", "`replace`" and the table of the commands: D4 to D9.
   The text of what goes back after a failed sync: one line for each file.
2. **`docs/design/bootstrap-config.md`, `packs.md`, `tools.md`, `mac.md`** —
   each passage that says that a dependency gets a table, or that a removal
   deletes one.
3. **`docs/setup/index.md`, `docs/setup/tools.md`, `docs/sync/index.md`,
   `docs/sync/vwf.md`, `README.md`** — the same. In
   `docs/sync/tools/claude-tool.md`, the TUI now shows the item of the removal
   script.
4. **`docs/sync/vwf.md`, "Before a command that writes"** — only a file that the
   next command writes must be committed: `tools.toml`, and `repo.toml` when the
   command writes a record or a project. The correct form is in
   `docs/sync/index.md`, step 5, item 7.
5. **`CLAUDE.md`**, outside the bootstrap section — the time limit of the tests,
   the changed e2e cases, and the line that holds only `TestEngineNamesNoTool`:
   wrap the item again.
6. **`docs/memory/decisions/2026-12-28-dependency-has-no-table.md`** — the
   reversal of D5, with D4, the reason and the rejected alternatives.
7. **`docs/memory/gaps/`** — rename `2026-12-09-tui-defaults-screen-parked.md`
   to `2026-12-09-tui-defaults-screen-resolved.md`, in the form of the other
   resolved records, with a line that names this plan.
8. Run `vwf:docs-sync` over the delta of the run, with each `DOCS FALSIFIED:`
   line. Return a QUESTION for a passage outside `owns`.

## Verification

- `grep -rnF 'mac] config set' docs/design docs/setup docs/sync README.md
  CLAUDE.md` and the same with `mac config set` print no advice to run it.
- `mise x -- mise run code:format --all` and `mise x -- mise run code:lint
  --all` are green.

## Guardrails

- Do not edit a plan folder, an older decision record, or the bootstrap section
  of `CLAUDE.md`.
- Write STE100 text, wrapped at 80 columns.

## Commit

`docs: the picks, the projects and the dependencies of the tui and the cli`
