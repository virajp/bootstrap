# U6 — TUI: the tab Config and the own packs

- **Read first:** `cli/internal/tui/` as U5 left it,
  `cli/internal/core/config.go`,
  `cli/internal/schema/schema.go`, `cli/internal/source/packs.go`,
  `cli/internal/selection/own.go`.

## Ruling

> D1: The user ruled: "On Apply". Each edit joins the change list; the review
> shows it, and Apply writes and syncs.

> D2: The user ruled: "A new tab". A tab Config for the repo, release and pack
> files (repo.toml, releases.toml, packs.toml), on the repo side; e on a tool
> shows all its keys.

> D9: The user ruled: "Pick the tools". n asks the name, then a window lists
> the tools and the packs with marks. The values of a member are fields.

> D11: Repo side: Tools, Packs, Config, Detected. Mac side: Tools, Packs,
> Detected. So the user gets to Config with no detection run. In a list of the
> tabs, a tab has an identity that does not depend on its place.

> D12: e edits the row, n adds a row to the group, d removes the row (on a
> removed row, d takes it back), m picks the members of an own pack. d and
> Accept refuse what config set and config unset refuse, with the same message
> and hint. space does nothing. / is not a key of this tab. On a row with no
> value in the file and no edit, d does nothing, and the bottom pane says
> <key> is not set.

> D13: One line of text for each field, with a type: text; choice (an enum of
> the schema, [choices] of the catalog, or true and false), where ctrl+n and
> ctrl+p move through the choices and Accept refuses another text; number;
> list, with a comma between the items; else JSON. A list shows as JSON when
> it is empty ([]), or when it has an item that is not a string, that is
> empty, that has a comma, that starts or ends with a space, or that starts
> with [; a text that starts with [ is read as JSON. A string shows as a JSON
> string when it is empty (""), when it has a control character, when it
> starts with ", or when it starts or ends with a space; in a text field, a
> text that starts with " is read as a JSON string. So an empty text always
> means that the key is not set. The form shows the type or the choices, and
> the default when there is one, in the dim line under the label. A field that
> is not a question starts with the value of the file after the change list,
> or empty when the file has none. An empty field removes an optional key, and
> Accept refuses it for a required key. An unchanged field writes nothing. A
> question keeps the behaviour of today, also for an empty answer. The form
> scrolls when it is higher than the dialog, so that the active field always
> shows. A list with choices offers them for the last item of the text: ctrl+n
> and ctrl+p replace the text after the last comma with the next or the
> previous choice that the list does not have, and Accept refuses an item that
> is not a choice.

> D14: The level field offers only NONE, PATCH, MINOR and MAJOR at or above
> the level of the file, and Accept refuses another text, as for each choice.
> A ConfigEdit with a lower level and no unset before it is no problem in
> core: as config set, it writes nothing and gives the text <key> stays <old>:
> it is higher than <new> as its note. The dim line of the field says that d
> removes the level first. After d, e on the removed row offers each level;
> the change list then holds the unset and the set, in this order.

> D15: format, bootstrap_commit and migrations of repo.toml, format of
> releases.toml, and format and migrations of the values file. The Projects
> form shows packs in the details only, because p on the tab Packs changes it.
> The record of installed Claude plugins ([tools.claude.plugins].installed)
> shows as each other key of a tool: the engine names no tool, and a new
> catalog key that hides it stops the released engine, which refuses an
> unknown key of tools.toml.

> D17: First the edits of repo.toml, releases.toml and packs.toml, then the
> projects of a detection, then the removed records, then the items (tools and
> packs), then the edits of the values of a tool, then the links, the answers
> and the picks. So a new project or a new own pack takes part in an item of
> the same list, and an edit of a new tool finds its table. When an edit of a
> tool key and an answer name the same key, the answer wins; the TUI never
> makes both.

> D20: core.List gets Config []ConfigEdit. ConfigEdit{File ConfigFile; Path
> []string; Value any; Unset bool}: File is RepoValues, ReleaseLevels,
> OwnPacks or ToolValues; Path is the document path in that file, for example
> ["projects","web","folder"], ["pack","acme"] or ["tools","go","env"]; Value
> is a decoded value (string, bool, int64, float64, []any, map[string]any). On
> the Mac only ToolValues is permitted, and it edits macos.toml. Plan applies
> the edits of one file in list order. After the last step of D17 it examines
> one time the end state of each file that an edit of List.Config names, and
> in packs.toml only the packs that an edit names, with the rules of
> writeValues, setPack and unsetPack, and with the in-use rules (a project
> that a tool links, a pack that a project records or that an own pack names).
> So a project or a pack can go when the same list also removes its last use.
> So two edits that are only valid together are permitted. A problem is code 2
> with the message of config set or config unset, and the plan writes nothing.
> The edit of an own pack writes the whole pack, as config set does. An unset
> of a key that is not there is no problem. Plan and StateOf read the values
> between two steps with a form of values.ReadFolder that skips
> schema.CheckProjects; each other caller keeps it. On the Mac, the end state
> of macos.toml is examined with values.ReadMacos, and only the edited keys
> with schema.ToolKey, because mac sync accepts another unknown key. An old
> problem in a file or a pack that no edit names stops nothing that it does
> not stop today. A ConfigEdit also runs the rules of its single command, with
> the message of that command: a required key cannot be unset, a tool must be
> selected (in the state after the items of the list), and the key must be a
> key of the schema or of the tool. These rules come before the rules of the
> end state.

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

> D28: Repository: one row for each of repo_name, product_name, repo_url,
> core_branches, default_branch, commits.style, commits.scopes, environments,
> worktree.files, topology and topology_reason, also when it is not set, and
> one row home with the fields folder, type and url; n is refused with Edit a
> row with e. Branches: one row for each name of core_branches and of
> [branches.*], with the fields landing, merge_from and merge_never; n is
> refused with Add the branch to core_branches of Repository. Members: one row
> for each [members.<name>], with the fields folder, type, url, label and
> worktree_install; n has the field name first. Projects: one row for each
> [projects.<name>], with the field folder; n has name first. Release tasks:
> one row <project>.<kind> for each [release.*.*], with the fields type, tag,
> version, branch, from, preflight, workflow, task and args; n has project and
> kind first. Release levels: one row for each key of releases.toml except
> format; n has name first, with the project names that have no level as
> candidates; another text is permitted, as in config set. Own packs: one row
> for each pack of packs.toml, with its members as a tree below it. The groups
> and rows come from the schema (schema.Repo, schema.Releases); the TUI names
> no key that the schema does not have, and a test compares both. A row shows
> [+] new, [~] changed, [-] removed, else no mark, then its value or a
> summary. The bottom pane shows each field, the file, the status and Same
> as:. It has one bootstrap config line for each edit. A row that is a table
> and that is new, or that has two or more edits, has one line with the whole
> table as JSON (bootstrap config set repo.members.<name> <JSON>), because
> config examines the file after each command. The left pane shows each group
> with its number of rows. A name that is used already is refused in n. In
> Branches, d removes the table [branches.<name>] only; the row stays while
> core_branches has the name. On a row with no table, d is refused with Remove
> the branch from core_branches of Repository. The name of a row with the mark
> [-] is used also. The tab Detected refuses the accept of a project whose
> name or folder a row of Projects has through a config edit: the bottom pane
> says <name> is on the tab Config already, and a skips it. A project that the
> user accepted on the tab Detected shows as a row in Projects with [+] and
> the summary from Detected; e and d on it are refused with Change it on the
> tab Detected, and it counts one time, as a detected project. A project of
> repo.toml of which the user accepted only new links stays a normal row: e
> works, and d is refused with Take the links back on the tab Detected first.
> When releases.toml does not parse or breaks its schema, the group Release
> levels shows one row with the error, and n, e and d are refused with it. d
> on a project of the file also takes its removed records and its place in
> each AddPack item from the list; when d takes the removal back, they do not
> come back.

> D29: One edited row is one change. An edit that gives the value of the file
> again leaves the list, and a row with no edit left is no change. d on a new
> row takes it from the list. d on a row of the file marks it [-], and d again
> or e takes the removal back (e only after Accept). The review has a section
> Config after Projects: + , ~ or - and the row name, then one line <key>:
> <old> → <new> for each edit. The edits of a tool key show under Tools with
> the tool. After a successful Apply the list is empty. For a tool key, the
> value of the file means the value after the items of the list and without
> the edit: when a pack of the list gives the key a value and the user sets
> the field to another one, also to the value of the file, the edit stays, and
> it wins. The form of e on a row with [-] starts with the values of the file,
> and an Accept with no change takes the removal back.

> D30: n asks the name (the rules of setPack), then opens the window of the
> members. The window lists each selectable tool of the catalog by name, then
> pack:<name> for each catalog pack and each other own pack; space marks. A
> pack with no member is permitted, as in config set. m opens it on a pack row
> or one of its member rows; a new mark gives an empty member, and a cleared
> mark drops the member with its values. e on the pack row opens a form with
> description (text) and labels (JSON, a table of strings). e on a member row
> of a tool opens the form of the keys of D27 without env, files and projects,
> for the values of the member; the start text is the value of the member, an
> empty field removes it, and a question is an optional field here. e on the
> row of a nested pack is refused with A nested pack has no values. d on a
> pack row removes the pack; d on a member row removes the member, also the
> last one. A new own pack shows on the tab Packs at once, and space can
> select it in the same list. A pack that a project records or that another
> own pack names is not removed: the message of config unset shows. When
> packs.toml does not parse, the group shows one row with the error, and n, e,
> m and d are refused with it. A pack that is not valid has a row with the
> mark ! and its error in the bottom pane; only d is permitted on it, as
> config unset permits. The window also lists each member that the pack has
> already, also one that is not selectable, with its mark, so an Accept never
> drops a member that the user did not clear. In the form of a member, a key
> that is a { from } choice is a text field with no choices, and the rules of
> an own pack examine its value.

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

1. **`tui.go`, `tools.go`, `packs.go`, `detected.go`** — the tabs of a side come
   from one list, and a tab has an identity that does not depend on its place.
2. **`config.go`** (new) — the groups and the rows of D28, the keys of D12, the
   forms, the marks, the bottom pane and the refresh.
3. **`config_packs.go`** (new) — the own packs of D30 and the window of the
   members.
4. **`packs.go`** — own packs and projects from the state of D31; the dialog
   with
   no project already names the tab Config (U4).
5. **`review.go`** — the section `Config`, and the changes in the count.
6. **`keys.go`, `readonly.go`** — `n`, `d`, `m` and the key line (D32).
7. **Tests** — golden files: each group, a form of `n`, a refused `d`, the
   window
   of the members, the member rows, a form of a member, the section in the
   review, the read-only tab. Unit tests: a new project that a pack records in
   the
   same list, a new own pack that is selected in the same list, an own pack that
   the list selects and `d` refuses, a level that is removed and set lower, an
   edit back to the value of the file, the test that compares the rows with
   `schema.Repo` and `schema.Releases`, a Mac with three tabs. An accepted
   project of a detection and a project of `n` with one name: `n` refuses it.

## Verification

- `cd cli && mise x -- go vet ./... && mise x -- go test ./...` is green.
- `mise x -- mise run code:format --all` is green.
- Each golden file that this unit changes and does not add differs only in the
  tab line or the key line.

## Guardrails

- A key name comes from the schema. A branch name never appears in the code.
- The left pane of the tab Config does not scroll at 25 rows.

## Commit

`feat: the tab config and the own packs in the tui`
