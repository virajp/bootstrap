# U1 — The pick rule of [choices]

- **Read first:** `cli/internal/source/check.go` (`Choices`,
  `ChoicesMessages`, `ChoiceList`, about :606-680),
  `cli/internal/values/merge.go` (`Merge`, `choiceProblems`, about :280-485),
  `cli/internal/cli/select.go` (`detect`, about :130-265) and
  `cli/internal/cli/git.go` (`interactive`, `readLine`, `consent`, about
  :36-80), top to bottom, before editing.
- **Lazy-load:** `cli/internal/core/detect.go`, `cli/internal/core/packages.go`
  (the render of a template package key once for each choice, about
  :230-281), `cli/internal/cli/values.go` (`configSet`, `writeValues`),
  `cli/internal/schema/`, `cli/internal/values/choices_test.go`,
  `e2e/mac/mac_test.go`, `e2e/mac/sync_test.go` and `e2e/mac/helpers_test.go`
  (the case helpers),
  `docs/design/tools.md` (the `[choices]` rules, about :630-665),
  `docs/memory/decisions/2026-11-28-engine-names-no-domain-knowledge.md`.

## Ruling

> D1: A [choices] entry can be a table { from = "<path>" } instead of a list.
> <path> is a dotted path into the merged values of the same tool; the keys
> of the table at that path are the candidates (the names of the contributing
> tools). The value of the choice key is the pick. 0 candidates: the value is
> "". 1 candidate: with no value or "", the engine sets the value to that
> candidate. 2 or more candidates and no pick: code 2, a message that names
> the candidates and the line to add. A pick that is not a candidate: code 2.
> A pick that is set stays. User, 2026-12-09: 'yes, option 2'.

> D2: The mise tool of macos/tools/ owns [tools.mise.defaults.features] (for
> example chromium = "google-chrome", ssh-agent = "1password"). A [choices]
> key can be a dotted path, written as a quoted TOML key, for example
> "defaults.features.ssh-agent" = { from = "features.ssh-agent" }. A key with
> no dot works as today. The list form also accepts a dotted key.

> D3: bootstrap mac detect --add on a terminal asks one question for each
> choice with 2 or more candidates and no pick, lists the candidates, and
> writes the answer to the values file with the writer of bootstrap mac
> config set. With --yes, or with no terminal, it picks none and prints one
> line for each such choice: the candidates and the command bootstrap mac
> config set tools.<tool>.<key> <candidate>. The TUI asks nothing in this
> plan.

> D4: values.Result gets a field Picks []Pick, with Pick { Owner, Key, From,
> Tool string }: Owner is the tool of the [choices] entry, Key the dotted
> choice key, From the from path, Tool the pick ("" for none). source gets
> func ChoicesFrom(raw *Obj) map[string]string (choice key to from path).

> D11: No Go file of cli/ names a tool, a feature (ssh-agent, chromium) or a
> folder such as /Applications. TestEngineNamesNoTool must stay green with no
> new allow-list entry.

> D15 (round 1 of the rulings review): (a) A pick that is set and is not a
> candidate is code 2, also with 0 candidates; the rule "0 candidates gives
> \"\"" applies only to a missing or empty value. (b) values.Input gets
> NoPickCheck bool: with it, Merge applies the pick rule but reports no pick
> problem, and Result.Picks gets a field Candidates []string; mac detect
> --add merges with NoPickCheck to find the picks to ask. (c) mac detect
> --add asks for each missing pick also when no tool is offered. (d) The pick
> questions come first, their answers join the change list, the [y/N]
> consent covers them, and a declined consent writes nothing. (e) The last
> segment of the key of a { from } choice must match [a-z0-9][a-z0-9-]*, and
> two { from } choices of the selected tools must not end in the same last
> segment: each is a code 2 check of the catalog. (i) The dotted list choice
> keys also reach the package scan of mac detect (core/packages.go toolKeys),
> by the full key path.

> D16 (round 2): (a) A pick answer of mac detect --add travels in core.List (a
> new field Picks, the dotted key and the answer for each tool) and
> core.Plan, and finish writes it after the consent with the other changes;
> it never writes before the consent. (b) The dry-run sync inside core.Plan
> merges with NoPickCheck, so a missing pick never stops a plan; the next real
> sync gives the code 2 of D1. (c) The candidates of a { from } choice are
> only the keys at the from path that are names of selected tools; other keys
> are ignored. (f) The e2e helpers expect, prepend and appendTo are in
> e2e/mac/sync_test.go and useConfig in e2e/mac/helpers_test.go.

> D17: add tool and add pack (app.change of cli/internal/cli/select.go) ask
> as mac detect --add does: on a terminal, one question for each pick with 2
> or more candidates and no value in the new selection; with --yes, --json or
> no terminal, the line with the config set command. The questions come
> before the consent and their answers travel in core.List (D16 a). The code
> is shared by detect --add and change. User, 2026-12-10: '1, add tool and
> add pack also ask'.

> D18 (round 3): (a) The sync that core.Apply runs after it writes also
> merges with NoPickCheck: an add or a detect --add with --yes, or with an
> empty answer, keeps the new tools, prints the config set line, and only the
> next sync stops with code 2. (b) NoPickCheck travels to the front-end as a
> hidden flag of the sync, as macos.FirstSetupFlag does: a const NoPickFlag =
> "--no-pick-check" in cli/internal/macos/macos.go and the same flag in the
> arg parser of cli/internal/repo/repo.go; the SyncArgs callers in
> core/plan.go and core/apply.go append it. (d) In
> "defaults.features.<feature>" the first segment is a value key of the owner
> tool literally named defaults: the manifest declares it as
> [defaults.defaults.features] and a user writes [tools.mise.defaults.features];
> it is not the [defaults] table. (f) The pick questions and lines run in
> app.change for each verb (add, remove, replace, of tool and pack).

> D19 (round 4): (b) Each message of a list choice stays as it is today
> (check.go:652 included); a malformed { from } entry gets a new message of its
> own. (c) U1 carries NoPickCheck into values.Input on both sides:
> cli/internal/repo/context.go and toolValues of cli/internal/macos/macos.go.
> (d) bootstrap [mac] config get and show merge with NoPickCheck
> (cli/internal/cli/values.go:366). (e) mac migrate (finish with Init) uses
> the same pick code as app.change. (f) A set pick that is not a candidate of
> the new selection counts as missing: on a terminal the change asks again
> and writes the new answer; else it removes the old pick from the values
> with the change and prints the config set line. (g) With --json, the
> no-pick line is an envelope warning, not only an infof. (j) The units build
> fixtures in code only; no unit adds a folder below macos/fixtures/.

## Edits

1. **`cli/internal/source/check.go`** — `ChoicesMessages`: an entry is valid
   when it is a non-empty list of distinct strings (as today) or a table with
   exactly one key `from`, a non-empty string of dot-separated segments, each
   segment not empty. A list entry that is not valid keeps the message
   of today (`check.go:652`); a table that is not a valid `{ from }` gets a
   new message, `[choices] <key>: a table must have only the key from, a
   dotted path` (D19 b). A choice key is a
   dotted path: each segment must not be empty. `Choices` keeps returning
   only the list entries, by the full dotted key. Add
   `func ChoicesFrom(raw *Obj) map[string]string`, the `from` entries, by the
   full dotted key.
2. **`cli/internal/values/merge.go`** — `choiceProblems` looks the value up
   by the dotted key (a missing path is "no value", not examined), not by a
   top-level `Has`. After the list check of each tool, apply the pick rule of
   D1 to each `ChoicesFrom` entry of the tool, in key order:
   - The candidates are the keys of the table at the `from` path of the
     merged values of the same tool that are names of selected tools,
     sorted; other keys are ignored (D16 c). A missing path or a value that
     is not a table gives 0 candidates.
   - 0 candidates and the value is missing or `""`: set it to `""`. A set
     value with 0 candidates is a wrong pick (below, D15 a).
   - 1 candidate and the value is missing or `""`: set it to the candidate.
   - 2 or more candidates and the value is missing or `""`: code 2,
     `[tools.<tool>] of <values file> has no pick for <key> - the candidates
     are <ChoiceList> - add <key> = "<first candidate>" to [tools.<tool>]`
     (write the TOML form that fits a dotted key; examine it in a test).
   - A value that is not `""` and not a candidate: code 2, `[tools.<tool>]
     of <values file> sets <key> to <value>, which is not one of the tools
     that give <from> - the candidates are <ChoiceList>`.
   - A value that is not a string: code 2, the same message.
     Create the missing tables of the key path when the rule sets a value.
     Fill `Result.Picks` with one `Pick` for each `from` entry of each selected
     tool, sorted by owner, then key (D4), with `Candidates` (D15 b).
     `Input.NoPickCheck` keeps the pick rule but drops its problems (D15 b).
     `ChoicesMessages` (item 1) also refuses a `{ from }` key whose last
     segment does not match `[a-z0-9][a-z0-9-]*`; `Merge` refuses two `{ from
     }` choices of the selected tools with the same last segment, code 2, a
     message that names both (D15 e).
3. **`cli/internal/schema/`** — only if the schema of the values refuses a
   value at a dotted path below `[defaults]` of a tool, or a key that only a
   `{ from }` choice names: make it accept them. Change nothing else there.
4. **`cli/internal/cli/select.go`** and **`cli/internal/core/detect.go`** —
   `bootstrap mac detect --add`: after the tools to add are known, find each
   pick of D1 with 2 or more candidates and no value (merge the values of
   the new selection, or read `Result.Picks` and the candidates). On a
   terminal (`a.interactive()`) and with no `--yes`, ask one question for
   each, for example `? Which tool is the default for <key> of <tool>?
   (<c1>, <c2>)`, read a line with `a.readLine()`, and ask again for an answer
   that is not a candidate. Carry each answer in `core.List` (a new field
   `Picks`) through `core.Plan` (`cli/internal/core/plan.go`, with the
   answers check of `cli/internal/core/answers.go`) to `finish`
   (`cli/internal/cli/init.go`), which writes it with the other changes after
   the consent (D16 a). The dry-run sync of `core.Plan` merges with
   `NoPickCheck` (D16 b). An empty answer
   picks none. Merge with `NoPickCheck` to find the picks and their
   candidates (D15 b). Ask also when no tool is offered: the `No tool to add`
   path goes on to the questions with `--add` (D15 c). The questions come
   before the consent; their answers join the change list, and a declined
   consent writes nothing (D15 d). With `--yes`, `--json` or no terminal, print
   one info line
   for each such pick: `<key> of <tool> has no pick - run bootstrap mac
   config set tools.<tool>.<key> <candidate> (the candidates are …)`. The
   repo side has no `{ from }` choice today; the code is generic and works
   on both sides.
   The same questions and lines in `app.change` (`add tool`, `add pack`,
   about :54), with the code shared with `detect` (D17).
   Add the hidden flag `NoPickFlag = "--no-pick-check"` beside
   `FirstSetupFlag` (`cli/internal/macos/macos.go:71`, parsed about :248) and
   in the arg parser of `cli/internal/repo/repo.go` (about :220); with it, the
   front-end merges with `NoPickCheck`. `core.Plan` (`plan.go`) and
   `core.Apply` (`apply.go:104`) append it to their `SyncArgs` (D18 a, b).
   The pick code also runs for `mac migrate` (`finish` with `Init`,
   `init.go:29`) (D19 e). A set pick that is not a candidate of the new
   selection counts as missing; without a terminal the change removes it from
   the values and prints the line (D19 f). With `--json`, the line is a
   warning of the envelope (D19 g). `config get` and `config show`
   (`cli/internal/cli/values.go:366`) merge with `NoPickCheck` (D19 d).
5. **`cli/internal/core/packages.go`** — `toolKeys` (about :251-268) reads
   a list choice by its full dotted key path when it renders a template
   package key once for each choice (D15 i).
6. **Tests.** `cli/internal/source/choicesfrom_test.go` (new):
   `ChoicesMessages` and `ChoicesFrom` with a valid `from`, an empty `from`,
   another key, a dotted key with an empty segment. Extend
   `cli/internal/values/choices_test.go` for a dotted list key, and write
   `cli/internal/values/pick_test.go` (new): 0, 1 and 2 candidates, a set
   pick, a wrong pick, a pick that is not a string, a missing `from` path,
   and `Result.Picks`. `cli/internal/cli/detectpick_test.go` (new): the
   question on a terminal (use the test seams of `ask_test.go`), the line
   with `--yes`. `e2e/mac/pick_test.go` (new, a new `Test` function, not a
   case in `mac_test.go`): a scratch catalog where a fixture tool declares
   `"defaults.features.f" = { from = "features.f" }` and two fixture tools
   contribute `[contributes.<owner>.features.f.<tool>]`; `bootstrap mac sync
   --dry-run` with no pick exits 2 with the message, with a pick exits 0,
   with one contributor exits 0 and the rendered file shows the pick. Build
   the fixture tools in the case with the helpers of `helpers_test.go`
   (`expect`, `prepend` and `appendTo` of `e2e/mac/sync_test.go`,
   `useConfig` of `e2e/mac/helpers_test.go`); a new helper goes in
   `pick_test.go`.

## Verification

- In `cli/`: `mise x -- go test ./internal/source/ ./internal/values/
  ./internal/cli/ ./internal/core/` is green, `TestEngineNamesNoTool`
  included.
- `mise x -- go test ./e2e/mac/ -run TestPick` is green.
- `mise x -- go vet ./...` in `cli/` and at the root is green.
- `grep -rn '"ssh-agent"\|"chromium"\|/Applications' cli/internal` finds no
  new line.

## Guardrails

- Do not touch `cli/internal/source/inventory.go`, `cli/internal/scripts/`
  or `cli/internal/misegen/`: other units own them. In
  `cli/internal/macos/macos.go` and `cli/internal/repo/repo.go`, add only the
  flag of D18 (b); in `cli/internal/core/apply.go`, only its append. Also carry
  `NoPickCheck` into `values.Input` in `cli/internal/repo/context.go` and in
  `toolValues` of `macos.go` (D19 c).
- Do not edit `e2e/mac/mac_test.go`, `e2e/mac/sync_test.go`,
  `e2e/mac/helpers_test.go` or `macos/fixtures/` (S1); build fixtures in code
  (D19 j).
- Keep each message of today the same for a list choice: the e2e cases pin
  them.
- Delete with `rm`, never `git rm`.

## Commit

`feat: pick one contributing tool with [choices] { from }`
