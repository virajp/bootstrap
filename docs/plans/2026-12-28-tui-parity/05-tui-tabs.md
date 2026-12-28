# U5 — TUI: change a pick, the remove dialog and the detected projects

- **Read first:** `cli/internal/tui/tools.go`, `detected.go`, `form.go`,
  `tui.go`, `packs.go`; `cli/internal/core/detect.go` and `projects.go`
  (`Projects`, `Links`, `Warnings`).

## Ruling

> D1: The user ruled: "Ask and change". Apply asks for each missing or wrong
> pick, as the CLI does, and e on the tool that owns the { from } choices
> changes a pick at any time.

> D2: The user ruled: "One row each". The tab gets a category Projects with
> one row for each project. space accepts one project, a accepts all, and the
> links of an accepted project follow.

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

> D12: In List.Picks, one entry for each owner and key; a new answer replaces
> the old one, and an answer that equals the pick that a layer sets without
> the change list removes the entry. A layer is the values file or one below
> it. A pick that the merge takes only because it has one candidate is not
> set, so an answer that names it stays on the list and is written. So an
> unchanged field writes nothing. When no pick and no answer of the tool then
> differs from the file, the tool also leaves m.edits, so it is no change. The
> same is true when a pick leaves the list with its tool. A pick that e
> changed counts as one change of its tool in changes(), together with its
> answers (m.edits). A pick that Apply asked or cleared is no change of its
> own, and it lives for that Apply only: when Apply ends with no write (a
> Cancel, a no, or a failure that keeps the list), it leaves List.Picks, an
> entry of e that it replaced comes back, and the next Apply asks or clears
> again. After a no, the review shows the plan from before the questions of
> the picks; after a Cancel or a failure, the main screen shows, as today.
> When the plan after the answers fails, its error dialog shows over the
> review with the plan from before the questions of the picks. When the plan
> after the answers finds a file that is not committed, the review shows that
> plan with its Not committed lines, so the user sees why Apply stops; the
> asked picks leave List.Picks as after a no. When an item leaves or enters
> the list, each pick goes whose owner is not selected, or that names a tool
> that is not selected. A pick that e cleared names no tool, so it stays while
> its owner is selected. The review shows a pick of the list under Answers as
> <key> = <tool>, or <key> has no pick.

> D13: A new function of internal/core, PicksOf(sd Side, l List, o Options),
> gives each pick of the selection after the list, also a pick that is set,
> the picks that the overrides file sets, and for each pick if a layer sets it
> or the merge took its one candidate. It uses the merge of writePicks, and
> runs no removal script, no migrate script and no dry run of the sync. The
> rules which picks to ask, which to clear and the text of the line of a
> missing pick move from internal/cli to exported functions of internal/core,
> and the CLI uses them, with the same behaviour as today except D14.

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

> D20: All six open gaps of 2026-12-27-tui-screen-tests and all three of
> 2026-12-27-project-packs. G1 of tui-screen-tests closes with no change:
> TestScreenHelper is harmless and examines rulings of that plan. Its G3
> closes with D4 to D9, G4 with U5, G7 with D16, G8 with U7 and G9 with D19.
> Of project-packs, G1 closes with D15, G2 with U2 and G3 with U7. The parked
> record 2026-12-09-tui-defaults-screen closes with D1.

> D22: teams, the default. U3, U4 and U5 run one after the other, because each
> one edits Go files of the unit before it, and a file that is half written
> stops each test of the package.

> D23: Each new or changed screen of U4 and U5 has a golden file, written with
> UPDATE_GOLDEN=1 go test ./internal/tui in cli/, and the unit reads each
> changed file before it returns. A golden changes only when a ruling of this
> plan changes its screen. The names of tools in a test are not real tools.
> The key texts, colors and widths follow the screens that exist.

## Edits

1. **`form.go`, `editForm`** — the picks of a tool with `e` (D11, D12), with the
   pick field of U4. The key line shows `e values` as today.
2. **`tools.go`, `cascadeModal`** — after the lists of the dialog, the line of
   D5 for each tool of `Effect.Unneeded`. A removal with no dialog opens none
   for this line: the review shows it under `Warnings`, from the plan, for each
   removal.
3. **`tools.go`, `parentOf`** — with D9, each dependency that leaves has a line,
   except one with `selectable = false`. So the comment is now correct. Make
   sure of it with a test of a dependency that has no table, and change the
   comment only if it is not true.
4. **`packs.go`, `packMark`, `packOpen`** — the mark, the count and `space` of a
   pack with a member that is selected only as a dependency (D4), with a test.
   **`tools.go`** — a test that `space` on a row `selected as a dependency` puts
   `AddTool` on the list and shows `will add` (D7).
5. **`detected.go`** — the category `Projects` (D2, D17, D18): the proposals
   from `Detection.Projects` and `Links`, joined by name, the marks, `space`,
   `a`, the bottom pane and the warnings. The comments that say `the same as
   detect --add` stay true.
6. **`tui.go`, `tools.go`, `review.go`** — `List.Projects` and `List.Links`,
   computed again in `setItems`, their count in `changes()`, and the section
   `Projects` of the review.
7. **Tests and goldens** — the form of a tool with a pick, the dialog with the
   line of D5, the tab with projects (open, accepted, a tool that is not
   selected, only projects), and the review with a project. A test that no link
   of a tool that is not selected is in the list, also after the tool leaves.

## Verification

- In `cli/`: `mise x -- go test ./internal/tui/` is green with no
  `UPDATE_GOLDEN`.
- `mise x -- go test ./e2e/repo/detect/` is green.
- `mise x -- mise run code:format --all` and `mise x -- mise run code:lint
  --all` are green.

## Guardrails

- Touch no path outside `owns`. Edit no document: report it as DOCS FALSIFIED.
- No Go file of the engine names a tool (`TestEngineNamesNoTool`).
- Delete with `rm`, never `git rm`.
- The window of the projects of a pack lists only the projects of `repo.toml`,
  as today.

## Commit

`feat: the tui changes a pick and adds the detected projects`
