# U1 — The inventory scripts and kinds of homebrew, mas and mise

- **Read first:** `macos/tools/homebrew/tools.toml`,
  `macos/tools/mas/tools.toml`,
  `macos/tools/mise/tools.toml`; `docs/design/cli.md` ("The package scan of
  `mac detect`" and "The scripts of a tool", as the engine folder left them:
  the input and output of `inventory`, the `[kinds]` table);
  `macos/fixtures/repo/tools/` (the fixture backends of the engine folder, a
  model of a script).
- **Lazy-load:** `macos/tools/1password/scripts/default-ssh-agent` (a Mac
  script in this catalog); `e2e/macostools/macostools_test.go`,
  `e2e/macostools/sshkey_test.go` (how a case runs a catalog script with fake
  commands and a scratch `HOME`).

## Ruling

> D1: "Yes, use an inventory script for each backend tool". [...] homebrew
> ships scripts/inventory: brew leaves --installed-on-request (formulas,
> installed) and brew list --cask (casks, installed) give the installed
> list, brew list --formula gives present (all formulas, the dependencies
> included, as the deps list of today); the script compares short names on
> both sides: the short name of a catalog key brew:<tap>/<name> or
> brew-cask:<tap>/<name> of the stdin packages list is <name>, and the short
> name of a brew output line is the part after its last / (a tapped formula
> can print <tap>/<name>). For each brew output name, the script prints
> every catalog key of its prefix with the same short name, else
> brew:<line> or brew-cask:<line>, with the full output line (a tapped
> line keeps its <tap>/), as parseLines does today. The scripts read the
> JSON input and write the JSON output with jq, found as the bitwarden
> script finds it (macos/tools/bitwarden/scripts/default-ssh-agent): the
> jq on PATH, else mise x jq@latest. A key can be in both installed and
> present; the engine reads such a key as installed. mas ships
> scripts/inventory: the leading number of each mas list line gives
> mas:<id> in installed. A mas list line with no leading number (a
> warning, 'No installed apps found') is skipped, as parseAppStore does
> today. The user accepted: the mas script trims the leading white space
> of a line before it reads the number (as strings.Fields does today); a
> non-zero exit of mas list is an error, except when stdout is empty and
> the message says 'No installed apps found', which gives an empty list. A
> missing command (brew, mas) is not an error: the
> script prints empty lists and one note, the text of today: 'brew is not
> installed, so Homebrew packages are not scanned' and 'mas is not
> installed, so App Store apps are not scanned'. A command that fails is an
> error: exit 1 with its stderr.

> D2: "Yes, use the kinds table with one line per kind". homebrew:
> [kinds."brew:"] kind = "terminal app", rank = 1, note = "stays installed
> until the next upgrade:brew, which prunes it."; [kinds."brew-cask:"] kind =
> "desktop app", rank = 2, note = "stays installed. Uninstall it
> yourself.". mas: [kinds."mas:"] kind = "desktop app", rank = 2, note =
> "stays installed. Uninstall it yourself.". mise (macos/tools/mise):
> [kinds."[mise.tools]"] kind = "terminal app", rank = 1, no note.
> The user: "Yes, group by label and note": the TUI groups by the pair of
> label and note, so this entry and the brew: entry can share the label
> terminal app.

> D5: This folder runs only after the release by hand of
> docs/plans/2026-12-13-engine-agnostic-engine (keep K1), because the
> released engine before it refuses [kinds] on the Mac side and the script
> name inventory.

## Edits

1. **`macos/tools/homebrew/scripts/inventory`** — new, mode 755, a bash
   script with the header of a script of this catalog. It reads the JSON
   input on stdin and writes its output with `jq` (D1). It runs the brew
   commands of D1 in `$HOME` and prints one JSON object
   `{"installed": [...], "present": [...], "notes": [...]}`.
2. **`macos/tools/mas/scripts/inventory`** — new, mode 755, the same form for
   `mas list`.
3. **`macos/tools/homebrew/tools.toml`, `macos/tools/mas/tools.toml`,
   `macos/tools/mise/tools.toml`** — the `[kinds]` entries of D2.
4. **`e2e/macostools/inventory_test.go`** — new: run each inventory script
   with fake `brew` and `mas` on PATH and a scratch `HOME`: installed and
   present keys, a tapped catalog key that matches its short brew name, a
   tapped brew output line, two catalog keys with one short name (both
   printed), a `mas list` line with no leading number (skipped), an indented
   `mas list`
   line, an empty `mas list` with 'No installed apps found', no
   `brew` (one note, exit 0), a failing `brew` (exit 1), and `mas list`
   lines with names after the id.

## Verification

- `mise x -- go test ./e2e/macostools/ ./e2e/mac/` is green.
- `mise x -- shellcheck macos/tools/homebrew/scripts/inventory
  macos/tools/mas/scripts/inventory` reports nothing of severity warning or
  higher.
- With the installed released engine (keep K1 upgraded it) and `BOOTSTRAP_CLONE`
  set to the
  worktree: `mise x -- bootstrap mac detect` exits 0, or 1 with only offers
  (it only reads; the engine refuses a bad `[kinds]` table or script with
  code 2).
- Do not regenerate `cli/internal/source/testdata/toml-yq.golden`: U4 owns
  it. A failure of `TestTOMLMatchesYq` alone, on the lines of the three
  `tools.toml` files, is expected.

## Guardrails

- Do not touch `cli/`: the engine is released.
- Do not change a package key of a Mac tool.
- Delete with `rm`, never `git rm`.

## Commit

`feat: the homebrew and mas tools ship their inventory scripts and kinds`
