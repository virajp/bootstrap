# U8 — Docs

- **Read first:** "The TUI", "`config`", "The migration scripts" and the command
  table of `docs/design/cli.md`.

## Ruling

> D1: The user ruled: "On Apply". Each edit joins the change list; the review
> shows it, and Apply writes and syncs.

> D2: The user ruled: "A new tab". A tab Config for the repo, release and pack
> files (repo.toml, releases.toml, packs.toml), on the repo side; e on a tool
> shows all its keys.

> D3: The user ruled: "Both sides". The Mac gets no tab Config, because the
> Mac side has no such files and no config command.

> D4: The user ruled: "Adopted only". The TUI runs the pending steps and asks
> the open questions of an adopted side; a first adoption stays with bootstrap
> migrate.

> D5: The user ruled: "Keep, or by hand". k keeps an item. For another answer
> the user edits the file, and r plans again. The review shows the question,
> the file and the instruction of each item. Apply is on when no item is open.
> This reverses D3 (Show and stop) of the plan 2026-12-28-tui-parity.

> D6: The user ruled: "A key c". c runs the check and opens a screen with each
> stage and its findings. On the Mac, the screen shows the lines of the dry
> run. The check examines the files on disk, not the change list. c also works
> in read-only mode.

> D7: The user ruled: "On the member row". When an add of the pack is on the
> change list, space on a member in the right pane of the tab Packs leaves it
> out (status left out), and space again takes it back. On the row of a nested
> pack it leaves out all members below it. Same as: shows --exclude. This
> reverses the read-only right pane of the tab Packs (2026-11-13).

> D8: The user ruled: "Add and remove". p on a pack opens the window of the
> projects with a mark on each present record. A new mark adds a record. A
> cleared mark removes a record, and no tool leaves with it. Repo side only.

> D9: The user ruled: "Pick the tools". n asks the name, then a window lists
> the tools and the packs with marks. The values of a member are fields.

> D10: It opens Review · sync with the files of the dry run. enter runs the
> sync with no y/N question. It is the sync of bootstrap sync: it asks each
> open question of a selected tool and each missing pick first, and the values
> files (core.ValuesSkip) do not count as not committed. When a question or a
> pick got an answer, the consent Write the answers? [y/N] shows. When a
> question or a pick is open, the values files count as not committed from the
> start: the review shows them under Not committed, Apply is off before the
> first form, and no answer is lost. With no file to write, the review says No
> file to write. The sync still runs. and enter still runs it. These answers
> and picks live for that Apply only: after a Cancel, a no or a failure they
> are dropped, the list is empty again, and the next r asks again. An empty
> list means that the count of the changes is 0. When items cancel each other,
> r also plans List{AskAll: true} with no item, and a success clears the list.
> An Apply of an empty list does not pass NoPickFlag, in the plan and in the
> sync, so a pick that is still missing or wrong stops it with the message and
> the code of bootstrap sync. An Apply of a list with a change passes the
> flag, as today.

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

> D16: In the form of e, the dim line under the label says [overrides] of
> <tools.toml> sets this key, so an edit has no effect, and on the Mac
> <macos.overrides.toml> sets this key, so an edit has no effect. The edit is
> still permitted and writes the values file, as config set does.

> D17: First the edits of repo.toml, releases.toml and packs.toml, then the
> projects of a detection, then the removed records, then the items (tools and
> packs), then the edits of the values of a tool, then the links, the answers
> and the picks. So a new project or a new own pack takes part in an item of
> the same list, and an edit of a new tool finds its table. When an edit of a
> tool key and an answer name the same key, the answer wins; the TUI never
> makes both.

> D18: core.StepsPending decides, after the test of the files: a values folder
> with no repo.toml or no tools.toml stops with code 2 as today, also when a
> step waits. The dialog A migration waits shows bootstrap migrate has a
> change to make. The TUI needs it first. and Show the migration? [y/N]
> (bootstrap mac migrate on the Mac). y plans List{Init: true, AskAll: true}
> and opens Review · migration; each other key quits with code 0. In that
> review, enter asks the open questions and then the missing or wrong picks,
> as each other Apply, then Write the migration? [y/N], then applies. esc and
> q quit with code 0. After a success the TUI reads the values and shows the
> main screen, with no check of not committed files at that time. After a
> failure, the result shows, and a key ends the TUI with the code of
> ApplyResult. On the Mac no sync runs: the result says ✓ migrated and then
> Press r to sync. The package scan does not run. A change that is not
> committed (core.DirtyRepo with core.ValuesSkip) stops with code 2 before the
> dialog, with one line <path> has changes that are not committed for each
> path, as stopDirty prints, and the hint commit or discard the changes, then
> run bootstrap tui again (bootstrap mac tui on the Mac). These cases stop
> with code 2 as today, with no dialog: a repository with only the old values
> file .config/bootstrap.toml, and a Mac with no manifest, where a migrate
> runs the first setup. On the Mac, the check of not committed files examines
> the folder of the key backup, which the TUI reads from macos.toml with a
> plain TOML read at any format; with no such key there is no check.
> ApplyResult.Feature and the code 4 (fail.Terminal) are a success, as for
> each other Apply. A Cancel in one of these forms goes back to the migration
> review and drops the answers. When the first plan fails, its error shows in
> a dialog, and a key ends the TUI with the code of the error; when a later
> plan fails, the dialog closes to the old review.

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

> D23: The section is Decision · <n> open. Each item has the mark [ ] or [x],
> the question, then the file and the instruction in dim lines. ↑↓ move
> through the items, k changes the mark. When k marks the last open item, the
> TUI plans again with the ids; r plans again at any time. Before each plan
> that r starts, the TUI reads the values again with core.Open, because the
> user can edit them by hand; an error shows in a dialog, and the old review
> stays. When the new plan stops again, its new items show as open and the
> kept items stay with [x]. When it does not stop, the section is Decision · 0
> open with the kept items, and Apply is on. A kept item is no change of the
> change list. The marks live while the review is open: esc or an Apply that
> ends drops them. The same rules are for a removal and for a migration. r
> plans again in each review, so also after a commit of a file that shows
> under Not committed. In Review · migration, r plans again with no core.Open,
> because core.Open refuses the old format; Plan reads the files itself. When
> a plan stops again and each of its items is kept already, the catalog is
> older than BOOTSTRAP_KEEP: Apply stays off, and the section says This
> catalog does not know k. Change the file by hand, then press r.

> D36: The user ruled: "TUI is simply another way of interacting with
> bootstrap. The business logic doesn't change due to that." Each rule on what
> is valid, what a change writes and what stops lives in core or below it, and
> the CLI and the TUI use the same function and message. The TUI decides only
> how it shows a thing and which key does it. A key that the TUI refuses
> because of its own screen (for example Change it on the tab Detected) must
> have another way in the TUI to the same result.

## Edits

1. **`docs/design/cli.md`** — "The TUI": the tab Config, the keys, the sync, the
   check, the decision, the migration at the start, the members to leave out and
   the records; the command table (`tui` stops with code 2 only for a first
   adoption, a missing values file and a change that is not committed);
   "The migration scripts": `BOOTSTRAP_KEEP`; the order of the change list; the
   place of the config rules in "The files of `cli/`".
2. **`README.md`, `docs/design/packs.md`, `docs/design/bootstrap-config.md`,
   `docs/design/mac.md`** — each passage that sends a person to the CLI for a
   job
   that the TUI does now, or that says that the TUI cannot do it.
3. **`docs/setup/index.md`, `docs/sync/index.md`, `docs/sync/tools/mise.md`,
   `docs/sync/tools/claude-tool.md`** — the same. A prompt for an AI agent keeps
   its CLI commands.
4. **`CLAUDE.md`**, outside the bootstrap section — the changed test cases of
   `e2e/migrations` and the TUI.
5. **`docs/memory/decisions/2026-12-29-tui-does-each-job.md`** — the three
   reversals of `index.md`, the reasons and the rejected alternatives.
6. Run `vwf:docs-sync` over the delta of the run, with each `DOCS FALSIFIED:`
   line. Return a QUESTION for a passage outside `owns`.

## Verification

- `grep -rn "BOOTSTRAP_KEEP" docs/design/cli.md` finds the variable.
- `mise x -- mise run code:format --all` and `mise x -- mise run code:lint
  --all`
  are green.

## Guardrails

- Do not edit a plan folder, an older decision record, or the bootstrap section
  of `CLAUDE.md`.
- Write STE100 text, wrapped at 80 columns.

## Commit

`docs: the tui does each job of the cli`
