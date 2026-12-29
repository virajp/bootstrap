# U1 — Core: the config edits on the change list

- **Read first:** `cli/internal/cli/values.go`, `cli/internal/cli/ownpacks.go`,
  `cli/internal/core/plan.go`, `effect.go`, `state.go`, `changes.go`,
  `cli/internal/schema/schema.go`, `cli/internal/tomledit`, `e2e/repo/config/`,
  and "`config`" of `docs/design/cli.md`.

## Ruling

> D1: The user ruled: "On Apply". Each edit joins the change list; the review
> shows it, and Apply writes and syncs.

> D14: The level field offers only NONE, PATCH, MINOR and MAJOR at or above
> the level of the file, and Accept refuses another text, as for each choice.
> A ConfigEdit with a lower level and no unset before it is no problem in
> core: as config set, it writes nothing and gives the text <key> stays <old>:
> it is higher than <new> as its note. The dim line of the field says that d
> removes the level first. After d, e on the removed row offers each level;
> the change list then holds the unset and the set, in this order.

> D17: First the edits of repo.toml, releases.toml and packs.toml, then the
> projects of a detection, then the removed records, then the items (tools and
> packs), then the edits of the values of a tool, then the links, the answers
> and the picks. So a new project or a new own pack takes part in an item of
> the same list, and an edit of a new tool finds its table. When an edit of a
> tool key and an answer name the same key, the answer wins; the TUI never
> makes both.

> D19: The rules move from cli/internal/cli to cli/internal/core, and the CLI
> and the TUI both use them. bootstrap config get, set, unset and show keep
> each message, exit code, JSON answer and written byte.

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

> D31: After each change of List.Config, List.Projects or List.Unrecord, the
> TUI computes its state again with core.StateOf(st, list), which gives a
> State from a temporary copy of the values with the edits of repo.toml,
> releases.toml and packs.toml, the accepted projects (List.Projects) and the
> removed records. The effects of the items come from that state. An item of
> the list that this state refuses (a removed own pack that is on the list)
> makes the edit refused, as in D21. The marks and the old values come from
> the state of the file. StateOf runs no in-use rule: CheckList does.

> D36: The user ruled: "TUI is simply another way of interacting with
> bootstrap. The business logic doesn't change due to that." Each rule on what
> is valid, what a change writes and what stops lives in core or below it, and
> the CLI and the TUI use the same function and message. The TUI decides only
> how it shows a thing and which key does it. A key that the TUI refuses
> because of its own screen (for example Change it on the tab Detected) must
> have another way in the TUI to the same result.

## Edits

1. **`cli/internal/core/config.go`** (new) — `ConfigFile`, `ConfigEdit`, and the
   rules of `configSet`, `configUnset`, `setPack`, `unsetPack`, `projectInUse`,
   `packInUse`, `writeValues`, `toolKey`, `valueText` and `rank`, as functions
   that take the texts of the files and give the new texts or a `*Problem` with
   the message, the hint and the code of today.
2. **`cli/internal/cli/values.go`, `ownpacks.go`** — keep the parts of the
   command: `splitKey`, `keyOf`, the reads of `get` and `show`, the info lines,
   and the data of `--json`. They call the functions of edit 1.
3. **`cli/internal/core/plan.go`** — `List.Config`, applied in the order of D17.
   The edits of `repo.toml`, `releases.toml` and `packs.toml` go to `p.Changes`
   (one change for each file, joined with the changes of `addProjects` and
   `recordPack`; a `packs.toml` with no pack left is removed; a new
   `releases.toml` gets the key `format`; a new `packs.toml` gets
   `PacksHeader`),
   and to the temporary values before `newPlanner` reads them. The edits of a
   tool go to `p.Next` after the items. Each edit gives a note: `set <file key>`
   or `unset <file key>`, with the key as `config` writes it. A failed sync puts
   each file back, as for each other change. The links step reads the list after
   the
   edits, not `st.Raw` (D27).
4. **`cli/internal/values/values.go`** — the form of `ReadFolder` of D20.
5. **`cli/internal/core/effect.go`** — `StateOf(st, list)` of D31 and
   `CheckList(sd, list)` of D21.
6. **Tests** in `core`: each file, each rule of edit 1, a project that goes with
   the last tool that links it, a tool key of `macos.toml`, two edits that are
   only
   valid together, a new project with an `AddPack` item that records on it, a
   new
   own pack with an `AddPack` item, an edit of a tool that the same list adds, a
   release level with an unset before it, a lower level with no unset (no write,
   the
   note of D14), an unset of a required key, an edit of a tool that is not
   selected,
   the Mac with a `RepoValues` edit (code 2), a sync that fails (each file goes
   back). In `e2e/repo/config` change a case only when it reads a moved name.

## Verification

- `cd cli && mise x -- go vet ./... && mise x -- go test ./...` is green.
- `mise x -- go test ./e2e/repo/config/ ./e2e/repo/selection/` is green, and
  `git diff --stat e2e/repo/config` shows no changed expectation.
- `mise x -- mise run code:format --all` is green.

## Guardrails

- The behaviour of `bootstrap config` does not change (D19). In `configSet`, a
  lower release level gives the info line and code 0.
- No string literal of the engine names a tool or a value of the `git` tool.
- Do not touch `cli/internal/tui`.

## Commit

`feat: config edits on the change list of the core`
