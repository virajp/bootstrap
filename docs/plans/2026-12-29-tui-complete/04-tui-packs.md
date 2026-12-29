# U4 — TUI: the members to leave out and the records of a pack

- **Read first:** `cli/internal/tui/packs.go`, `tools.go`, `review.go`,
  `keys.go`,
  `readonly.go`, the tests of the Packs tab, and the pack rules of
  `cli/internal/core/plan.go`.

## Ruling

> D7: The user ruled: "On the member row". When an add of the pack is on the
> change list, space on a member in the right pane of the tab Packs leaves it
> out (status left out), and space again takes it back. On the row of a nested
> pack it leaves out all members below it. Same as: shows --exclude. This
> reverses the read-only right pane of the tab Packs (2026-11-13).

> D8: The user ruled: "Add and remove". p on a pack opens the window of the
> projects with a mark on each present record. A new mark adds a record. A
> cleared mark removes a record, and no tool leaves with it. Repo side only.

> D17: First the edits of repo.toml, releases.toml and packs.toml, then the
> projects of a detection, then the removed records, then the items (tools and
> packs), then the edits of the values of a tool, then the links, the answers
> and the picks. So a new project or a new own pack takes part in an item of
> the same list, and an edit of a new tool finds its table. When an edit of a
> tool key and an answer name the same key, the answer wins; the TUI never
> makes both.

> D21: At Accept the TUI calls core.CheckList(sd, list) with the new edit on
> the list. It does the steps of Plan up to the answers, before the merge of
> the picks, and runs no derive script, no removal script, no migration step
> and no dry run of the sync. It gives the first error, which the form shows
> in a red line above its buttons, and the form stays open. d calls it too and
> shows the error in a dialog. A question with no answer is no error. For each
> edit of a tool key it also applies the rule of [choices] that each sync
> applies (choiceProblems of cli/internal/values/merge.go), with the message
> of that function, because Apply syncs. config set does not sync, so it stays
> as it is. When List.Config is not empty, each key that changes the list on
> another tab (space, a and the Accept of p, after the edits of a tool that
> leaves have left) calls CheckList too. On an error the key does nothing, and
> the bottom pane shows the error; the window of p stays open and shows it in
> a red line. So the list never holds an edit that Apply refuses for a rule of
> the values.

> D25: It needs an AddPack item of this pack on the change list; else the
> bottom pane says Select the pack first. It sets Item.Exclude of that item
> with the member key of the catalog, and pack:<name> for the row of a nested
> pack; a row below a nested pack uses its own key. A required member, and a
> member that another new member needs, stay: the bottom pane shows the
> message of core. A member that is installed already does nothing. When no
> member, no value and no record is left to add, the plan of core gives its
> reason (<pack> is already selected): the key then does nothing, and the
> bottom pane shows that reason. A member that another item of the list adds
> keeps the status will add, but the key is in Exclude. The counter of the
> pack and its mark count a member that is left out as not there, so the mark
> after Apply is [~]. The Mac side has the same rules, because mac add pack
> has --exclude. The right pane becomes a tree: a nested pack has a row
> pack:<name>, and its members are below it, indented. A tool that is a direct
> member and also in a nested pack shows one time, as the direct member; a
> tool in two nested packs shows below the first one. The status of the row of
> a nested pack is left out when its key is in Exclude, else <n>/<all>, and
> the bottom pane shows the description of that pack. A member below a nested
> pack that is left out shows left out, and space on it says Take back
> pack:<name> first. A tool of a nested pack that is left out leaves at each
> place, as core does it: the row of a direct member, or of another nested
> pack, with that tool shows left out too, and space on it says Take back
> pack:<name> first.

> D26: The window lists each project of repo.toml after the config edits and
> the accepted projects. The start marks are the records of the file, without
> the removed ones of the list, and with the projects of the AddPack item of
> the pack. Accept compares: a new mark goes to Projects of the AddPack item,
> which p makes when the list has none; it then also adds each missing member,
> as bootstrap add pack does, and the bottom pane shows them; a cleared mark
> of the file goes to List.Unrecord []Record{Pack, Project}; a cleared mark of
> the item leaves Projects. When the last project of an AddPack item that had
> one goes, the item leaves the list, whether p or space made it. When the
> user takes back an accepted project on the tab Detected, or a project of n
> with d, it also leaves Projects of each item, with the same rule. With no
> change, Accept does nothing. With no project, the dialog of today shows,
> with the text Add a project on the tab Config. p works on each pack, also on
> a complete one and on base, as add pack --project does. Unrecord removes the
> name from projects.<name>.packs; an empty list removes the key packs, and
> the table of the project stays. The review shows - record of <pack> on
> <project>, and Same as: is bootstrap config set
> repo.projects.<project>.packs <list>, or config unset with an empty list.
> One pack with changed records counts as one change; a pack with an AddPack
> item and removed records also counts as one. On a pack whose deselect is on
> the list, p is refused with Take the deselect back with space first. When
> the list has removed records of a pack and no AddPack item of it, space on
> the pack is refused with Change the records with p first. So a deselect and
> removed records of one pack are never on the list together. When space takes
> back an AddPack item, the removed records stay. The same rule applies when a
> new detection no longer gives an accepted project (syncProjects). A config
> edit that names this project then stays on the list, the bottom pane shows
> the error of CheckList, and Apply is refused with that error until the user
> changes the edit. This is the one case in which the list can hold such an
> edit.

> D31: After each change of List.Config, List.Projects or List.Unrecord, the
> TUI computes its state again with core.StateOf(st, list), which gives a
> State from a temporary copy of the values with the edits of repo.toml,
> releases.toml and packs.toml, the accepted projects (List.Projects) and the
> removed records. The effects of the items come from that state. An item of
> the list that this state refuses (a removed own pack that is on the list)
> makes the edit refused, as in D21. The marks and the old values come from
> the state of the file. StateOf runs no in-use rule: CheckList does.

> D32: Read-only mode refuses space, e, a, n, d, m, p, k and r, and permits c.
> The key line shows r sync with an empty list and r apply else. It must fit
> 100 columns on each tab: the tab Config leaves out ←→ pane, the tab Packs
> shows p projects on the repo side only, and ? shows each key.

> D36: The user ruled: "TUI is simply another way of interacting with
> bootstrap. The business logic doesn't change due to that." Each rule on what
> is valid, what a change writes and what stops lives in core or below it, and
> the CLI and the TUI use the same function and message. The TUI decides only
> how it shows a thing and which key does it. A key that the TUI refuses
> because of its own screen (for example Change it on the tab Detected) must
> have another way in the TUI to the same result.

## Edits

1. **`packs.go`** — `space` on a member row of the right pane (D25), the status
   `left out`, the counter and the mark.
2. **`packs.go`** — the key `p` and its window (D26), from the window that
   `space`
   opens today, and the text of the dialog with no project.
3. **`tools.go`** — `cliOf` prints `--exclude <member>` for each one, and
   `packSelects` reads `Exclude`.
4. **`review.go`** — the lines of a left out member (`leaves out <member>` under
   the pack) and of a removed record.
5. **`tui.go`** — the state of D31 for `List.Unrecord`.
6. **`keys.go`, `readonly.go`** — `p`.
7. **Tests** — a golden file for: a left out member, a left out nested pack, a
   refused member, the window with present records, a removed record in the
   review, a record on a complete pack. Unit tests: a member that another item
   adds, the last member, `p` on `base`, `p` with no change, the count of a pack
   with both changes, the Mac with no `p`.

## Verification

- `cd cli && mise x -- go vet ./... && mise x -- go test ./...` is green.
- `mise x -- mise run code:format --all` is green.

## Guardrails

- `base` is the one pack name in the code, through `selection.BasePack`.
- A unit test compares each `Same as:` line of this unit with its exact command.

## Commit

`feat: leave out members and change pack records in the tui`
