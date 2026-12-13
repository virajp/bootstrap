# U3 — The inventory script and the kinds of the Mac packages

- **Read first:** `cli/internal/core/packages.go`,
  `cli/internal/core/detect.go`,
  `cli/internal/source/inventory.go`, `cli/internal/scripts/scripts.go`,
  `cli/internal/tui/review.go` (`uninstallNotes`, `toolLines`),
  `cli/internal/tui/tools.go` (`kindName` and its use),
  `e2e/mac/commands_test.go`
  (`fakePackages` and the detect cases), `e2e/mac/pick_test.go` (`noPackages`).
- **Lazy-load:** `cli/internal/tui/detected.go`, `cli/internal/cli/select.go`,
  `cli/internal/core/plan.go` (`AddPackage`), `cli/internal/macos/scripts.go`,
  `docs/design/cli.md` ("The package scan of `mac detect`", "The scripts of a
  tool"), `macos/fixtures/repo/tools/` (`pkgtool`, `chantool`, `appcmd`).

## Ruling

> D2 (more): An offered key adds the tool of the script that reported it
> as installed. The values field of the input of an unselected tool is
> what a detect script of an unselected tool gets today (core/state.go
> Input): its table of the values file, else {}.

> D3 (more): The TUI prints the uninstall lines from the highest rank
> down, then in the order of the tools of the side, then of the file
> (today the desktop line comes before the terminal line).

> D2: "Yes, use an inventory script for each backend tool". A new script
> name inventory, Mac side only (the repo side refuses it with 'is for Mac
> tools only'). On mac detect the engine runs scripts/inventory of each tool
> of the catalog that has one, also an unselected tool. Stdin is the usual
> JSON input plus a key packages: the rendered package keys of
> [mise.bootstrap.packages] of all the tools of the side. Stdout is one JSON
> object {"installed": [...], "present": [...], "notes": [...]}: installed
> are the keys that the user installed (the engine offers them), present are
> the other keys on the machine (they can match a tool, the engine does not
> offer them), notes are lines for the user. A script that exits non-zero or
> prints bad JSON stops detect with code 2, as a detect script does. mise ls
> --global --installed --json stays in the engine (mise is a frame tool).
> When the engine offers a package key, it also adds the tool whose
> inventory script reported it; this replaces appStoreTool. The engine names
> no prefix and no command. The packages list holds the keys as toolKeys
> renders them today (with [defaults], then with each other [choices]
> value). A key that two scripts report is offered once; installed wins
> over present, and the auto-added tool is the first script's tool in the
> order of the tools of the side.

> D3: "Yes, use the kinds table with one line per kind". A new top-level
> table [kinds."<prefix>"], Mac side only (the repo side refuses it with 'is
> for Mac tools only'), with the keys kind (string, the label), rank
> (integer) and note (string, optional). An entry matches each key of
> [mise.bootstrap.packages] that starts with <prefix>. The reserved name
> "[mise.tools]" matches each key of [mise.tools]. When the keys of a tool
> match two kinds, the kind with the highest rank wins; a tie takes the
> first entry in the order of the tools of the side, then of the file. A
> tool with no matching key is 'config only' (engine text). Two tools that
> declare one prefix are an error of the catalog. The TUI prints one line
> for each kind of the removed tools: '<tools> — <kind>: <note>', with no
> line for a kind with no note and no line for config only. A kind matches
> the keys as toolKeys renders them with [defaults] (a key that starts with
> <% then matches by its rendered form). The user: "Yes, group by label and
> note". The TUI groups the removed tools by the pair of kind label and
> note: one line for each pair that has a note. Two entries can share a
> label with different notes (homebrew brew: and mise [mise.tools] are both
> terminal app); a removed tool whose kind has no note gets no line.

> D9: the message of the init stage in internal/macos/macos.go ('installs
> Homebrew, the shells and mise') names no tool, for example 'installs the
> tools of the init stage'.

> D12: Between the release and the catalog landing, mac detect offers no
> Homebrew or App Store package and the TUI shows every Mac tool as config
> only.

## Edits

1. **`cli/internal/source/inventory.go`** — add `inventory` to the script
   names. Refuse it on the repo side (`is for Mac tools only`).
2. **`cli/internal/source/manifest.go`, `cli/internal/source/check.go`** —
   read and check `[kinds."<prefix>"]` on the Mac side: `kind` a non-empty
   string, `rank` an integer, `note` an optional string, no other key; the
   name `"[mise.tools]"` is reserved; a prefix that two tools declare is an
   error; the repo side refuses `kinds` with `is for Mac tools only`. Expose
   the kinds of the side to `core`. Add `cli/internal/source/inventory_test.go`
   cases if no test file covers the new rules.
3. **`cli/internal/scripts/`** — add the reader of the inventory output
   (`{installed, present, notes}`, each a list of strings; a missing list is
   empty; any other shape is code 2), beside `Derived`, `Checked` and
   `Feature`, and the `packages` key of the input.
4. **`cli/internal/core/packages.go`** — delete `prefixFormula`, `prefixCask`,
   `prefixApp`, `appStoreCommand`, the `brew` and `mas` calls, `parseLines`,
   `parseAppStore`, `match` (the tap rule moves into the scripts of the
   catalog folder), `IsApp`, `appStoreTool`. `installedPackages` runs the
   inventory scripts and keeps the `mise ls` call; the scan matches the keys
   as `scanMac` does, with the `installed` and `present` lists in place of
   `out` and `deps`, and the notes of the scripts in place of the brew and
   mas notes. `KindOf` reads the kinds of the side and returns the label,
   its note and whether the tool is config only (the type is yours to
   choose; it names no kind).
5. **`cli/internal/core/detect.go`, `cli/internal/cli/select.go`,
   `cli/internal/tui/`** — follow the new types. The auto-add of the
   backend tool (D2) replaces the `mas` auto-add. `tui/tools.go` shows the
   label of `KindOf`, else `config only`. `tui/review.go` `uninstallNotes`
   prints one line for each kind with a note, `<tools> — <kind>: <note>`,
   the tools joined as `andList` joins them, and names no task.
6. **`cli/internal/macos/macos.go`** — the init stage message names no tool
   (D9).
7. **`macos/fixtures/`** — give the fixture catalog two backend tools with
   `scripts/inventory` and `[kinds]` (for example a formula backend and an
   app backend, with fixture names that are not tool names of
   `macos/tools/`), so the e2e cases keep their meaning: an installed key,
   a present key, a note, a channel choice and the auto-add of the backend
   tool.
8. **`e2e/mac/`** — replace `fakePackages` and `noPackages` (fake `brew` and
   `mas`) with the fixture scripts of item 7, or fake commands that those
   scripts call. Keep each detect case (`caseMacDetect`, `...Yes`,
   `...Nobrew` as the case of a backend with a note, `...NotSelectable`,
   `...Flags`) and its intent. Add a case of an inventory script that exits
   1 (code 2) and one that prints bad JSON (code 2). Update
   `packages_test.go`, `choices_test.go` and `grammar_test.go`.

## Verification

- In `cli/`: `mise x -- go test ./internal/source/ ./internal/scripts/
  ./internal/core/ ./internal/cli/ ./internal/tui/ ./internal/macos/` is
  green, save `TestTOMLMatchesYq` (U8 regenerates the golden, which also
  hashes `macos/fixtures/`) and `TestEngineNamesNoTool` (U5).
- `mise x -- go test ./e2e/mac/ ./e2e/macostools/` is green. If a case of
  `e2e/macostools` fails because the real catalog has no inventory script
  yet, return a QUESTION; do not edit `e2e/macostools/`.
- `grep -rn 'brew\|"mas\|upgrade:brew\|Homebrew' cli/internal --include=*.go
  | grep -v _test.go` shows no string literal outside `cli/internal/oldform/`
  (a comment, for example at `macos/macos.go` near `:469`, is not a hit;
  leave it).

## Guardrails

- Do not touch `macos/tools/`: the catalog folder adds the real scripts and
  kinds after the release.
- Do not touch `cli/internal/selection/`, `cli/internal/core/state.go` or
  `cli/internal/tui/packs.go`: U4 owns them.
- Delete with `rm`, never `git rm`.
- A fixture script runs with `bash` and reads its JSON input on stdin.

## Commit

`feat: the Mac package scan runs the inventory scripts of the catalog`
