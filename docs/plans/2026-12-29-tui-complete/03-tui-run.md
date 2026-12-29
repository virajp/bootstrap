# U3 — TUI: the sync, the check screen, the decision and the migration at the start

- **Read first:** `cli/internal/tui/tui.go`, `review.go`, `keys.go`,
  `readonly.go`, `modal.go`, `form.go`, `screens_test.go`,
  `screens_review_test.go`, `cli/internal/cli/init.go`, and "The TUI" of
  `docs/design/cli.md`.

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

> D32: Read-only mode refuses space, e, a, n, d, m, p, k and r, and permits c.
> The key line shows r sync with an empty list and r apply else. It must fit
> 100 columns on each tab: the tab Config leaves out ←→ pane, the tab Packs
> shows p projects on the repo side only, and ? shows each key.

> D33: The output says Syncing ... in place of Applying <n changes> .... The
> end lines of a failure have no sentence on kept changes. After a success the
> TUI reads the values again, as today.

> D36: The user ruled: "TUI is simply another way of interacting with
> bootstrap. The business logic doesn't change due to that." Each rule on what
> is valid, what a change writes and what stops lives in core or below it, and
> the CLI and the TUI use the same function and message. The TUI decides only
> how it shows a thing and which key does it. A key that the TUI refuses
> because of its own screen (for example Change it on the tab Detected) must
> have another way in the TUI to the same result.

## Edits

1. **`cli/internal/cli/init.go`** — `runTUI`: with pending steps
   (`core.StepsPending`), the dirty check and the hint of D18, else
   `tui.Options.Migrate = true`. The other reasons of `core.MigrateNeeded` stop
   as today. The exit code of the TUI after a failed migration is the code of
   `ApplyResult`. In `cli/cli.go`, the text of `tui` in `Usage` no longer says
   that
   a migrate must come first, and the tests of `cli` that compare it change too.
2. **`tui.go`, `review.go`** — the dialog and `Review · migration`, before
   `core.Open` runs. No function reads `m.state` there: the forms of the open
   questions take the manifests and the values from `PlanResult.Sel`.
3. **`review.go`** — `openReview` with an empty list plans
   `List{AskAll: true}`; the title, the texts, the consent and the result of D10
   and D33; the dirty rule of `core`.
4. **`review.go`** — the section `Decision` and the keys `k` and `r` of D23. The
   lines that name a CLI command to run go away.
5. **`check.go`** (new) — the key `c`, the dialog and the screen of D24.
6. **`keys.go`, `readonly.go`** — `c`, `k` and the label of `r`, per D32.
7. **Tests** — a golden file for each: the review of a sync with files and with
   none, a sync with a question, the result of a sync that passed and that
   failed, the check on each side (passed, failed, with changes on the list), a
   stopped removal (open, one kept, plan again), the dialog of the migration,
   its
   review on each side, its result on each side. Unit tests: `r` reads the
   values
   again; keys during `Checking ...`; `c` in a search and in read-only mode; the
   quit codes of D18.

## Verification

- `cd cli && mise x -- go vet ./... && mise x -- go test ./...` is green.
- `cd cli && mise x -- go test ./internal/tui -run TestScreen -count=1` is green
  with no `UPDATE_GOLDEN`, and each changed golden file has only changes that a
  ruling names.
- `mise x -- mise run code:format --all` is green.

## Guardrails

- Two functions of `core` that change the environment never run at the same
  time.
- Each key line fits 100 columns.

## Commit

`feat: sync, check, decisions and migration in the tui`
