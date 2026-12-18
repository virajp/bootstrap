# U2 — Engine: format 3, the migrate scan and the before script

- **Read first:** every owned file that you edit, top to bottom, before editing.
  Read `docs/design/mac.md:160-200` (`macos.toml` and its old forms) and
  `:304-358` (the first setup and exit 4), and `docs/design/cli.md:980-1035`
  (the package scan) and `:1560-1610` (the script kinds and their input). Do
  not edit them.
- **Lazy-load:** `docs/design/bootstrap-config.md` ("Old forms"),
  `cli/internal/core/packages.go` as U1 left it.

## Ruling

D28 (user): "stop with `run bootstrap mac migrate`". `mac sync` runs a
pending migrate with no consent today (`a.sync`,
`cli/internal/cli/cli.go:859-893`).
For a `macos.toml` with `format` below 3, it does not: it fails with code 2.
D29 (user): "yes, stop those with code 2 too" — also a `macos.toml` with no
`format` key (the `packs` form, `[tools.macos-setup]`).

D5: "The [packages] contract makes macos.toml format = 3, so each mac sync of
a format 2 file stops with code 2 and 'run bootstrap mac migrate', and
updateall stops at updateall:configs before upgrade:brew. bootstrap mac
migrate from 2 to 3 moves [mise.bootstrap.packages] of macos.toml to
[packages] and [overrides.mise.bootstrap.packages] to [overrides.packages],
then runs the package scan of mac detect (the inventory scripts of the
tools). It adds each installed key that no selected tool covers: a key of a
catalog tool selects that tool, any other key goes into the own [packages].
On a terminal it asks for each offer; --yes accepts all. It prints each line
that it added. The repo values folder stays at its own format 3: only the Mac
format constant (oldform.Format) changes from 2 to 3."

D6: "A generic before script kind (scripts/before). The first setup runs the
before script of each init-stage tool after it writes the manifest (step 3)
and before [runner] bootstrap (step 4), with the input of an after script. A
failure ends the run with code 1. --no-bootstrap skips the before scripts too.
A dry run and a normal mac sync never run a before script. The engine names no
tool."

D16: "it writes the migrated file, adds no package, prints one line that
names bootstrap mac detect --add, and exits 1."

User, on the migration: "I understand this is risky but the migration (AI
driven as well as migrate subcommand) must help user to migrate all existing
brew tools to this new model".

## Edits

1. **`cli/internal/oldform/**`** — `Format` (the Mac constant, used at
   `oldform.go:96` and `macos.go:807`) becomes `3`. A `macos.toml` with
   `format = 2` is an old form with the hint of today ("run bootstrap mac
   migrate"). The migrate of a format 2 file, in the same edit as the other
   old forms: move the own `[mise.bootstrap.packages]` table to `[packages]`
   and the `[overrides.mise.bootstrap.packages]` table to
   `[overrides.packages]` (a key in both the old and the new table keeps the
   new value), drop a `[mise.bootstrap]` or `[overrides.mise.bootstrap]` that
   is then empty, and set `format = 3`. Keep the comments of the moved keys
   where the TOML editor of the engine keeps them for other old forms. The
   older forms (no `format`, `packs`) migrate to format 3 in one run. D21:
   "The literal at packs.go:256-258 becomes the format of the side:
   oldform.Format (3) for the Mac file, and the value of today for the repo
   side."
   `schema.Format` of the repo side does not change.
2. **`cli/internal/macos/**`** — After `mac migrate` writes a migrated file
   (any old form, and on a Mac with no manifest too), it runs the package scan
   of `mac detect` (U1's `[packages]` keys, the inventory scripts) and applies
   the plan of `mac detect --add`: an offer of a catalog tool selects that
   tool, an unknown key goes into the own `[packages]`. The scan runs only
   when the file was format 2 or older before this run; a format 3 file gets
   no scan from `mac migrate`. D25: "a failed scan [...] makes mac migrate
   write nothing: it puts back the macos.toml of before the run [...] and
   exits 2. A declined offer of a catalog tool does not drop the key: the
   installed key goes into the own [packages]". A format 3 file gets no scan,
   unless this `mac migrate` creates it: D5, "The
   scan also runs when mac migrate creates a new macos.toml (the first
   adoption of a used Mac)." Add an `e2e/mac` case for it. On a terminal each
   offer is a question, as in
   `mac detect --add`; with `--yes` each offer is accepted; with no terminal
   and no `--yes`, the scan adds nothing, prints one line that names
   `bootstrap mac detect --add`, and `mac migrate` stops with exit 1 after it
   writes the file. It prints one line for each key that it added and for each
   tool that it selected. D20: "the scan runs first and writes its keys into
   macos.toml, so the init render of the first setup sees them. When the scan
   stops with exit 1 [...], mac migrate stops there with exit 1 and runs no
   first setup. Else the first setup runs, and its exit 4 is the exit code."
   A missing `brew` or `mas` is the note of the
   inventory script, as in `mac detect`, and no failure. The dry run of
   `mac migrate` prints the offers and writes nothing.
3. **`cli/internal/scripts/**`, `cli/internal/source/**`** — Add the script
   kind `before`: `ScriptNames` (`source/inventory.go:29`) and the names of
   `scripts.go:35`. D26: a repo tool with `scripts/before` stops with "is for
   Mac tools only", as `scripts/inventory` does (`inventory.go:467-475`). Its
   input is the input of an `after` script.
4. **`cli/internal/macos/**` (first setup)** — D23 ("only init-stage
   tools"): the init render gives the Brewfile the packages of the init-stage
   tools and the own `[packages]`; assert it in an `e2e/mac` case. In
   `firstSetup`
   (`macos.go:477`), after the manifest (step 3) and before `[runner]
   bootstrap` (step 4), run the `before` script of each init-stage tool that
   has one, in the order of the `after` scripts. A failed script ends the run
   with code 1 and its output, with no `[runner] bootstrap`. With
   `--no-bootstrap`, no `before` script runs. D26: they also run when no tool
   declares `[runner] bootstrap` (`macos.go:493-497` returns early today: run
   the `before` scripts before that return). A dry run runs none. `mac sync`
   never runs a `before` script. D19: "the before scripts run one at a time,
   in the order of the after scripts, with stdout and stderr streamed to the
   terminal of the user [...]; the engine parses no output."
5. **`cli/internal/cli/**`** — Help text of `mac migrate`: the scan and
   `--yes`. No new flag.
   5a. **`cli/internal/cli/cli.go`** — D28: in `a.sync` (859), on the Mac side,
   before `core.MigrateNeeded`, a `macos.toml` with no `format` key (D29) or
   with `format` below 3 fails
   with `fail.Usage` (2), the message that `macos.toml` has an old format, and
   the hint `run bootstrap mac migrate, then bootstrap mac sync`. Also with
   `--dry-run`. It writes nothing and runs no migrate. The message names no
   tool and no package. A format 3 file keeps the sync-triggered migrate of
   today, and the repo side does not change.
   5b. **`--no-bootstrap` and the first-setup texts** (audit, 2026-12-18) — D6:
   the flag also skips the `before` scripts. Change the help text at
   `cli/internal/cli/cli.go:119-120` ("skip the mise bootstrap of the first
   setup of a Mac") and the `Usage` const at `cli/internal/macos/macos.go:61`
   to "skip the before scripts and the mise bootstrap of a first setup", and
   the comments at `cli/internal/core/core.go:191`,
   `cli/internal/tui/tui.go:34` and `cli/internal/cli/cli.go:933-935`
   (`syncSpin`). The warning at `macos.go:396` ("so that mise bootstrap
   installs the tools of the init stage") names the first setup, not mise
   bootstrap, and the comment at `macos.go:399-400` ("updateall runs mise
   bootstrap") says that `updateall` installs the packages. No text names a
   tool other than mise (`TestEngineNamesNoTool`).
6. **`cli/internal/core/**`** — Only when the scan of item 2 needs a function
   of `core` to run the `mac detect --add` plan from `mac migrate`; reuse the
   code of `mac detect`, do not copy it.
7. **Tests** — In `cli/internal/oldform` and `cli/internal/macos`: a format 2
   file with an own `[mise.bootstrap.packages]` and an
   `[overrides.mise.bootstrap.packages."<key>"]` leaf migrates to format 3 with
   `[packages]` and `[overrides.packages]`; a format 3 file is not an old
   form; a format 2 file and a file with no `format` key stop `mac sync` and
   `mac sync --dry-run` with code 2 and the hint, and write nothing (D28,
   D29). Change `e2e/mac/sync_test.go:199-205` (`caseSyncNoFormat`) and
   `e2e/mac/commands_test.go:131-137` (`caseSyncOldForm`) to expect code 2,
   the hint and no write. Golden files of these
   tests: regenerate with the update flag of their test.
   7a. **The other unit tests with a Mac `format = 2` file** (audit,
   2026-12-18) — When `oldform.Format` becomes 3, a Mac fixture with
   `format = 2` is an old form. Change each Mac fixture that stands for a
   current file to `format = 3`: `cli/internal/core/core_test.go` (about 20
   lines, for example 201, 228, 305, 358; the assertion at 603
   `strings.Contains(next, "format = 2")` and the comment at 585),
   `core/effect_test.go:21`, `core/applyfeature_test.go:18`,
   `core/migrate_test.go:53`, `core/packages_test.go:114,133,179`,
   `cli/grammar_test.go:261`, `misegen/runnerkeys_test.go:150`,
   `misegen/contribctx_test.go:31,62`, and each other Mac fixture that
   `cd cli && mise x -- go test ./...` then finds. A repo-side fixture
   (`schema.Format`) does not change. Run
   `rg -ln 'format = 2' cli/internal --glob '*_test.go'` and examine each
   file.
   7b. **`cli/internal/selection/form_test.go:132`** — The repo-side list of the
   script kinds ("scripts/derive, scripts/check, scripts/after,
   scripts/detect, scripts/migrate-<tool>"). D26: `before` is refused on the
   repo side, as `inventory` is, so it stays out of this list and the test
   does not change. Keep it so.
8. **`macos/fixtures/**`, `e2e/mac/**`** — Change each fixture `macos.toml`
   and each case that writes one to `format = 3`. Add cases: `mac migrate
   --yes` of a format 2 file with the fake `fmlalist` inventory adds the
   installed keys (one key of a fixture tool selects that tool, one unknown
   key goes into `[packages]`) and prints them; `mac migrate` with no terminal
   and no `--yes` adds nothing and exits 1; the first setup runs a fixture
   `before` script before the fake `[runner] bootstrap` command (assert the
   order through a log file), a failed `before` script ends with code 1 and
   no bootstrap, and `--no-bootstrap` runs no `before` script.

## Verification

- `mise x -- mise run code:format --all` exits 0 (the unit gate).
- `cd cli && mise x -- go test ./...` exits 0, and `mise x -- go vet ./...`
  exits 0.
- `mise x -- go test ./e2e/mac/` exits 0. Do not run `./e2e/macostools/`: it
  fails until U3 and U4.
- `rg -n '"before"' cli/internal/source/inventory.go
  cli/internal/scripts/scripts.go`
  finds the new kind.
- `cd cli && mise x -- go test ./internal/source/ -run
  'TestEngineNamesNoTool|TestEngineNamesNoGitValue'`
  exits 0.

## Guardrails

- Do not touch `macos/tools/**`, `macos/examples/**` or `e2e/macostools/**`.
- Do not change `schema.Format` or the output of any repo-side old form
  (D21 permits the side-dependent literal in `packs.go`).
- No Go string literal names `brew`, `mas`, `homebrew` or a Brewfile.
- The scan never removes a key and never unselects a tool.
- Delete with `rm`, never `git rm`.

## Commit

`feat: migrate macos.toml to format 3 with a package scan, and run before
scripts in the first setup`
