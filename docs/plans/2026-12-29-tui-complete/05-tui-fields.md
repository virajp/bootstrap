# U5 — TUI: the typed fields and all keys of a tool

- **Read first:** `cli/internal/tui/form.go`, `tools.go`, `modal.go`,
  `review.go`,
  the tests of the forms, `cli/internal/core/config.go`, and
  `cli/internal/schema/schema.go` (`ToolKey`).

## Ruling

> D1: The user ruled: "On Apply". Each edit joins the change list; the review
> shows it, and Apply writes and syncs.

> D2: The user ruled: "A new tab". A tab Config for the repo, release and pack
> files (repo.toml, releases.toml, packs.toml), on the repo side; e on a tool
> shows all its keys.

> D3: The user ruled: "Both sides". The Mac gets no tab Config, because the
> Mac side has no such files and no config command.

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

> D16: In the form of e, the dim line under the label says [overrides] of
> <tools.toml> sets this key, so an edit has no effect, and on the Mac
> <macos.overrides.toml> sets this key, so an edit has no effect. The edit is
> still permitted and writes the values file, as config set does.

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

> D27: The questions, then the picks as today, then under a heading line Other
> keys: env, files and projects on the repo side, files on the Mac side, and
> each leaf of [defaults] of the tool by its dotted name. A default that is an
> empty table is one JSON field. A key of the file in the table of the tool
> that no default has, and that the schema permits, is a field too. A key that
> is a question or a pick shows one time. projects has the project names after
> the change list as its choices for each item. e works on each selected tool,
> so the dialog No pick to change goes away; it still refuses a tool that is
> not selected and read-only mode. A tool that is selected only as a
> dependency gets its table with an edit, as with an answer today. On the repo
> side, Same as: shows one bootstrap config set or unset line for each edited
> key; on the Mac no such line shows, because no command does it. The edits of
> one tool, its answers and its picks count as one change. A key that is a {
> from } choice shows only as a pick, so it does not show at all when the form
> of today hides it. A field for projects edits the list after the accepted
> links: a link of a detection that the form removes also leaves List.Links,
> and Plan adds the links to the edited list, not to the list of the file.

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

> D36: The user ruled: "TUI is simply another way of interacting with
> bootstrap. The business logic doesn't change due to that." Each rule on what
> is valid, what a change writes and what stops lives in core or below it, and
> the CLI and the TUI use the same function and message. The TUI decides only
> how it shows a thing and which key does it. A key that the TUI refuses
> because of its own screen (for example Change it on the tab Detected) must
> have another way in the TUI to the same result.

## Edits

1. **`field.go`** (new) — the types of D13: the text of a value, the value of a
   text, the choices and the errors, with no knowledge of a file.
2. **`form.go`** — a field with a type, the dim line under the label, the error
   of
   `core.CheckList` and the scroll. The forms of the questions and of the picks
   keep their behaviour.
3. **`tools.go`** — `e` with all keys (D27), which makes `ConfigEdit` entries
   with
   the file `ToolValues`; an entry equal to the file leaves the list. When a
   tool
   leaves the selection, its edits leave the list.
4. **`review.go`** — the edits of a tool under `Tools` (D29).
5. **Tests** — a table test of each type in both directions, with each special
   case of D13; golden files: the form on each side, its second screen after a
   scroll, an error of Accept, an overridden key, the review; unit tests: an
   unchanged form, an empty optional field, a tool that leaves the list, `e` on
   a
   dependency.

## Verification

- `cd cli && mise x -- go vet ./... && mise x -- go test ./...` is green.
- `mise x -- mise run code:format --all` is green.

## Guardrails

- The engine names no tool and no tool key: `env`, `files` and `projects` are
  the
  keys of `schema.ToolKey`.
- A question of Apply keeps its form of today.

## Commit

`feat: typed fields and all keys of a tool in the tui`
