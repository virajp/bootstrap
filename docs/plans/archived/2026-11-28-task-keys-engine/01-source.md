# U1 — Parse and check the new keys of tools.toml

- **Read first:** `cli/internal/source/manifest.go`,
  `cli/internal/source/inventory.go`, `cli/internal/source/check.go`, top to
  bottom, before editing.
- **Lazy-load:** `cli/internal/source/catalog.go`,
  `cli/internal/source/notools_test.go`, `cli/internal/source/source_test.go`,
  `docs/design/tools.md` (:46-80, :284-306), `cli/internal/core/tasks.go:35-55`
  (`PortMatch`, for the port syntax).

## Ruling

> D2: A key on the task entry that runs the parts: dispatches = ["<group
> folder>", ...], each a folder relative to the task root, for example
> [tasks."code/lint/_default.py"] dispatches = ["code/lint"] and
> [tasks."setup/_default.py"] dispatches = ["setup/deps", "setup/secrets"].
> Two task entries can name the same group. User, 2026-11-28: 'Option A' (key
> on the entry), then 'Option A' (a list, so setup/deps and setup/secrets have
> a dispatcher).

> D3: A top-level ports = [...] list on each tool: the ports of the tasks the
> tool ships. The engine collects the ports of all tools of the catalog of the
> side, not only the selected tools. The mise tool declares p:<id>:deploy,
> which no tool ships. Two tools that declare one port are an error of the
> catalog. User, 2026-11-28: 'Option A'.

> D5: The mise tool of each side declares a top-level tasks_root =
> ".config/mise/tasks". Only one tool of a side declares it; a second one is
> an error of the catalog. The engine drops the_scripts/ rule: library = true
> is the one marker of a library, on any path. User, 2026-11-28: 'Option A'.

> D6: The repo mise tool declares part_pattern = "^[0-9][0-9]-." (the rule of
> own_tasks in repo/tools/mise/tasks/helpers.py: two digits, a dash and at
> least one more character). For each group of dispatches, check warns about a
> file whose name does not match and does not start with _. The warning names
> the pattern and the tool that declares it, for example "has no name that
> matches ^[0-9][0-9]-. (part_pattern of mise), so its dispatcher does not run
> it". The #MISE depends exception goes away in the catalog folder. User,
> 2026-11-28: 'Option A'; the exact pattern and the text: planner, after the
> rulings review. As today, the warning is only for a regular file with an
> exec bit (cli/internal/oldform/tasks.go:250); a file with no exec bit gets
> none. (Round 3.) As today, the warning is only for a regular file with an
> exec bit (cli/internal/oldform/tasks.go:250); a file with no exec bit gets
> none. (Round 3.)

> D7: A [hints] table on the mise tool of each side with one key, next: the
> command after a sync. Repo: the TUI 'Next:' line after a sync, today
> 'MISE_ENV=dev mise run setup'. Mac: the line 'open a new terminal, then run:
> mise run updateall:configs' of cli/internal/macos/macos.go:417, printed
> after a Mac sync that needs a new terminal, while the Mac catalog is open.
> In this engine folder, with no declared next, the engine prints the text of
> today (D8); in the catalog folder, with no key, it prints no command. The
> sync key is dropped: the messages of cli/internal/repo/repo.go:268 and
> cli/internal/macos/macos.go:256 print only when BOOTSTRAP_CLONE is unset or
> not a clone, so no catalog can give them a hint. This folder keeps their
> text; the catalog folder makes them name no task. User, 2026-11-28: 'Option
> A', then 'A'; the Mac next: planner, rulings review round 3.

> D8: Two folders for each plan, with a release by hand between them. This
> engine folder accepts and reads each new key, and keeps the old fixed list
> or text when no tool declares the key, so nothing changes for a consumer.
> The user cuts a release. The catalog folder 2026-11-28-task-keys-catalog
> declares the keys and drops the fixed lists. User, 2026-11-28: 'Option A'.

> D9: The repo side accepts all five keys. The Mac side accepts tasks_root and
> [hints], and refuses ports, part_pattern and dispatches with the message of
> a repo-only key (source/check.go macosRules, 'is for repo tools only'),
> because no Mac group or port exists. On each side, [hints] accepts the key
> next only, and another key is an error. The Mac message for an unknown
> top-level key (cli/internal/source/check.go:365) lists tasks_root and
> [hints] among the Mac keys; U1 changes the tests that pin it
> (cli/internal/selection/form_test.go:143, e2e/mac/mac_test.go:49). (Round 4;
> user, 2026-11-29: 'agree', 'accepted'.)

> D15: A port is segments joined by ':'; a segment is [a-z0-9][a-z0-9-]* or
> <[a-z][a-z-]*>, which core.PortMatch already reads. A group of dispatches is
> a relative folder of segments [a-z0-9][a-z0-9-]* joined by '/', with no
> '..', no leading '/', and no segment that starts with '_'. tasks_root is a
> non-empty relative path that is clean (path.Clean gives it back unchanged,
> so no '.', no './x', no 'a//b', no trailing '/') with no '..' segment.
> part_pattern must compile as a Go regexp. An empty ports list and an empty
> dispatches list are errors (omit the key instead). An empty [hints] table is
> the same as no table. A present key with a valid value counts as declared. A
> bad value is an error of the catalog with the path of the tool. Rulings
> review round 2: planner. A port twice in one ports list, or a group twice in
> one dispatches list, is an error. (Round 3.) An empty next and an empty
> part_pattern are errors. A second owner of part_pattern or of the hint next
> on one side is an error, as for tasks_root (D5). (Round 4; user, 2026-11-29:
> 'agree'.)

## Edits

1. **`cli/internal/source/inventory.go`** — add `dispatches` to
   `tasksKind.keys` (:153-158) and parse it in `entries()` beside
   `replaces`/`each`: a list of strings, each checked by the D15 group rule,
   no group twice in one list; refuse it on the Mac side as `each` is
   refused. Store it on `FileEntry`. Drop the `_scripts/` rule (:273-283):
   `library` must still be a bool, and it no longer depends on the path.
2. **`cli/internal/source/inventory.go`** — the task target: compute each
   `[tasks]` target from the `tasks_root` of the side when a tool declares
   it, else `TasksTarget` (:24, :156). The root must be known before the
   targets of every tool are built: read the top-level keys of all manifests
   of the side first, then build the entries, or resolve the targets in a
   second pass. Keep `TasksTarget` as the fallback constant.
3. **`cli/internal/source/manifest.go`** — add `Ports []string`,
   `TasksRoot string`, `PartPattern string` and `Hints map[string]string` to
   `Manifest`, read in `LoadManifest`/`repoLines` with the D15 checks, as
   `lspLines` emits its `bad` lines.
4. **`cli/internal/source/check.go`** — add to `Index`: the collected ports
   (each with its owner tool; a port that two tools declare is an error that
   names both tools), the `tasks_root` owner and value, the `part_pattern`
   owner and value, the owner and text of the hint `next`, and the groups of
   `dispatches` (group to the task entries that name it). Use the pattern of
   `MiseOwner`/`LSPOwner` and the duplicate check at :109-115. In
   `macosRules`, refuse `ports` and `part_pattern` (and a `dispatches` entry
   key, item 1) with "is for repo tools only"; accept `tasks_root` and
   `[hints]`. On each side, `[hints]` accepts `next` only. A port twice in
   one `ports` list is an error (D15).
5. **Accessors** — give U2 what it reads: the ports of the side, sorted by
   name (D14), and a flag that says whether any tool declared ports; the
   groups of `dispatches`, all and for a given selection of tools; the task
   root; the part pattern (compiled) and its tool; the hint `next`. Name them as
   you see fit and
   report the names in `DECIDED:` lines.
6. **Tests** in `cli/internal/source/` — a case for each new key: a valid
   value, each D15 refusal (an empty `ports` or `dispatches` list, a
   `tasks_root` that is empty, `.`, `./x`, `a//b` or ends in `/`), an empty
   `[hints]` table (no key), a second owner of `tasks_root`, `part_pattern`
   or the hint `next`, one port in two tools, each Mac refusal, a `[hints]`
   key that is not `next`, `library = true` on a path outside
   `_scripts/` (now valid), a `_scripts/` file without `library` (now
   valid, not a library), and a `[tasks]` target under a declared
   `tasks_root`. Put fixtures in the existing fixture form of the package.
   `TestEngineNamesNoTool` stays green.

7. **`cli/internal/selection/form_test.go`** (:90, :92, :126, :143) and
   **`e2e/mac/mac_test.go`** (:49) — change the pinned messages: the two
   `_scripts/` errors go (D5), the tasks-entry key list gains `dispatches`,
   and the Mac key list gains `tasks_root` and `[hints]` (D9).

## Verification

- `mise x -- go test ./internal/source/...` in `cli/` is green, without
  `UPDATE_GOLDEN`. If only `testdata/toml-yq.golden` differs because of a new
  fixture, say so in a `DECIDED:` line: U5 regenerates it.
- `mise x -- go vet ./...` in `cli/` is green.
- `git diff --stat` touches only `cli/internal/source/`,
  `cli/internal/selection/form_test.go` and `e2e/mac/mac_test.go`.

## Guardrails

- Touch nothing outside the owned paths. U2 owns every reader.
- Do not regenerate the golden file: U5 owns it.
- Keep every fallback: with no declared key, each value equals today's.
- No string literal names a tool (`TestEngineNamesNoTool`).
- Delete with `rm`, never `git rm`.

## Commit

`feat: tools.toml declares task groups, ports, the task root, the part pattern
and hints`
