# U2 — Core: the keep answers, the check, the sync, the migration and the records

- **Read first:** `cli/internal/core/plan.go`, `apply.go`, `migrate.go`,
  `git.go`,
  `cli/internal/migrate/run.go`, `cli/internal/cli/init.go`, `sync` and `check`
  of
  `cli/internal/cli/cli.go`, `cli/internal/repo/repo.go` (`Check`),
  `repo/migrations/_migrate.py`, `e2e/migrations/cases_test.go`.

## Ruling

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

> D8: The user ruled: "Add and remove". p on a pack opens the window of the
> projects with a mark on each present record. A new mark adds a record. A
> cleared mark removes a record, and no tool leaves with it. Repo side only.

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

> D22: core.List gets Keep []string, the item ids. migrate.Options gets Keep,
> and the runner sets the variable BOOTSTRAP_KEEP to a JSON list of strings
> for each script (empty list: the variable is not set, and a value of the
> caller is dropped). The function `_keep()` of repo/migrations/_migrate.py
> returns the ids of [migrations] keep and of BOOTSTRAP_KEEP. When the plan
> does not stop, Plan also adds each id of Keep that is not there to
> [migrations] keep of repo.toml (macos.toml on the Mac), with the note keep
> <id>. The file is then the same as after the answer in the prompt of the
> CLI. An old engine never sets the variable, so the catalog works with it.
> The CLI gets no new flag.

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

> D24: core.Check(sd, noBootstrap) gives CheckResult{Code, Stages
> []repo.Stage, Loose []repo.Finding, Lines []string, Warnings []string}. Repo
> side: Stages and Loose come from repo.Check, with both writers discarded.
> Mac side: Lines are stdout and stderr of macos.Run with the arguments of mac
> check, in the order of the output, and Stages is nil. Warnings are the lines
> of warnNotSelectable, which moves to core; the CLI uses that function and
> else stays as it is. The function sets and restores the environment that the
> check needs. The screen: the title Check · passed, Check · <n> errors or
> Check · exit code <n> on the Mac, and with warnings · <n> warnings; the line
> The check examines the files on disk, not the <n changes> of the list. when
> the list is not empty; the warnings; one line for each stage with ✓, ✗ or –
> and skipped; its findings under it, as <path>: <message>; the loose
> findings; on the Mac the lines. c runs it again, ↑↓ scroll, esc goes back.
> While it runs, a dialog Checking ... shows with the spinner and takes no key
> except ctrl+c, as Planning ... does, because Plan and the check change the
> environment of the process and must not run at the same time. In a search of
> the tab Tools, c is text. The counts of errors and warnings include the
> findings of the stages, the loose findings and Warnings. noBootstrap is the
> flag --no-bootstrap of mac tui, as in mac check; on the repo side it has no
> effect. A finding with no path shows its message alone.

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

> D36: The user ruled: "TUI is simply another way of interacting with
> bootstrap. The business logic doesn't change due to that." Each rule on what
> is valid, what a change writes and what stops lives in core or below it, and
> the CLI and the TUI use the same function and message. The TUI decides only
> how it shows a thing and which key does it. A key that the TUI refuses
> because of its own screen (for example Change it on the tab Detected) must
> have another way in the TUI to the same result.

## Edits

1. **`repo/migrations/_migrate.py`** — `_keep()` joins the ids of the variable
   `BOOTSTRAP_KEEP`. A value that is not a JSON list of strings raises
   `Refused`.
2. **`cli/internal/migrate/run.go`** — `Options.Keep`, and the variable in
   `runner.env` (also in the list of dropped names).
3. **`cli/internal/core`** — `List.Keep` through `runOptions` to the steps and
   the removal scripts, and the write of `[migrations] keep` when the plan does
   not stop; the write comes after the steps, in the migrated file.
4. **`cli/internal/core`** — `List.AskAll`: Plan asks each open question of a
   selected tool (`AskOnly` nil). `List.Unrecord []Record{Pack, Project string}`
   in the order of D17; a record that is not there is no problem. `StateOf` and
   `CheckList` of U1 apply `Unrecord` too (D21, D31). The plan and the sync of
   an
   empty list with `AskAll` pass no `NoPickFlag` (D10).
5. **`cli/internal/core`** — `PlanResult.DirtyFor(...)` or an equal function
   that
   gives the dirty rule of the CLI for each kind of plan, so that `cli/init.go`,
   the sync of the CLI and the TUI use one function: `KeepOnlySkip` where
   `cli/init.go` uses it, and `ValuesSkip` for a plan with no change of its own
   (`Changes` and `Removal` empty) of a sync.
6. **`cli/internal/core/check.go`** (new) — `CheckResult`, `Check` and the lines
   of `warnNotSelectable`, moved from `cli/cli.go`.
7. **Tests**: `core` for each edit; a case in `e2e/migrations/testdata/library/`
   for `BOOTSTRAP_KEEP`: an id in the variable, an id in the file, both, and a
   bad value. A `core` test runs a removal script that stops, then the same list
   with `Keep`: no stop, and `keep` is in `repo.toml`.

## Verification

- `cd cli && mise x -- go vet ./... && mise x -- go test ./...` is green.
- `mise x -- go test ./e2e/migrations/ ./e2e/repo/migrate/ ./e2e/repo/detect/
  ./e2e/mac/` is green.
- `mise x -- mise run code:format --all` is green.

## Guardrails

- The output and the codes of `bootstrap check`, `sync`, `migrate`, `remove
  tool`
  and their `mac` forms do not change.
- `_migrate.py` uses the standard library of Python 3.11 only.
- Do not touch `cli/internal/tui`.

## Commit

`feat: keep answers, check result and record removal in the core`
