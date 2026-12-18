# U3 — Catalog: the package keys of each Mac tool

- **Read first:** every owned file that you edit, top to bottom, before editing.
- **Lazy-load:** `docs/design/tools.md` ("The header of a source file"),
  `macos/tools/google-chrome/tools.toml` as the model of a browser that reads
  `.packages`.

## Ruling

D3: "In a generic top-level [packages] table of tools.toml, Mac side only,
with the keys and values of today's [mise.bootstrap.packages]."

D8: "A tap is a key "brew-tap:<user>/<repo>" of [packages]; a table value can
give url. [...] The [mise.bootstrap.brew.taps] tables of claude-status, orca
and sill become brew-tap: keys with their url."

D1: "mise installs no brew:, brew-cask: or mas: package after this change."

## Edits

1. **Each owned `tools.toml`** — Rename the table `[mise.bootstrap.packages]`
   to `[packages]`, with each key, value and comment as it is. Move the table
   to the top level, where the other top-level tables of the file are (after
   `[defaults]`/`[choices]`/`[contributes.*]` when the file has them, before
   the `[mise.*]` tables). Byte-copy each key and value: a template key (the
   `<% %>` keys of `bitwarden`, `firefox`, `zen` and the browsers) does not
   change. When `[mise.bootstrap]` or `[mise]` is then empty, remove it.
2. **`claude-status`, `orca`, `sill`** — Remove `[mise.bootstrap.brew.taps]`
   and add the tap to `[packages]`:
   - `"brew-tap:virajp/tap" = { url =
     "https://github.com/virajp/homebrew-tap.git" }`
   - `"brew-tap:stablyai/orca" = { url =
     "https://github.com/stablyai/homebrew-orca.git" }`
   - `"brew-tap:saffsanity/sill" = { url =
     "https://github.com/saffsanity/homebrew-sill.git" }`
3. **The six browser tools** (`google-chrome`, `microsoft-edge`,
   `brave-browser`, `opera`, `thebrowsercompany-dia`, `comet`) — Their
   `executable` contribution reads `index .packages "<key>"`. After U1,
   `.packages` comes from `[packages]`, so the template does not change. Change
   only a comment that names `[mise.bootstrap.packages]` or
   `[overrides.mise.bootstrap.packages]` to `[packages]` or
   `[overrides.packages]`.
4. **Each owned `tools.toml`** — Change each other comment that names
   `[mise.bootstrap.packages]`, `mise bootstrap` as the installer of a package,
   or `[overrides.mise.bootstrap.packages]`, to the new names: Homebrew
   installs the package through the Brewfile of the `homebrew` tool.
   Also the header comment "The [mise.*] tables become
   ~/.config/mise/conf.d/<tool>/mise.toml" of a tool that has no other
   `[mise.*]` table after the move: remove the sentence or say that the tool
   gives only packages. The audit found `diff-so-fancy` (1-2), `fnox` (3-4),
   `fonts` (1-2), `gh` (2) and `starship` (3-4); examine each other owned
   file with `rg -n 'The \[mise\.\*\] tables'`.
5. **`macos/tools/tailscale/tasks/upgrade-tailscale.py`** — Line 90 runs
   `mise bootstrap packages upgrade brew:tailscale --yes`. Change it to
   `brew upgrade --formula tailscale` (the task finds `brew` with
   `shutil.which`, as each Mac task does). Change the description at line 8
   ("mise-poured formula") and the comment at line 13 ("The formula is
   mise's ([bootstrap.packages])") to say that Homebrew
   installs the formula through the Brewfile.

## Verification

- `mise x -- mise run code:format --all` exits 0 (the unit gate).
- `rg -n
  'mise\.bootstrap\.packages|mise\.bootstrap\.brew|\[bootstrap\.packages\]|mise
  bootstrap packages' macos/tools --glob '!homebrew/**' --glob '!mise/**' --glob
  '!mas/**'`
  finds nothing.
- `rg -c '^"brew:|^"brew-cask:|^"mas:|^"brew-tap:|^"<%'
  macos/tools/*/tools.toml`
  gives the same count of package lines for each file as before the edit, plus
  one `brew-tap:` line in each of `claude-status`, `orca` and `sill`.
- `mise x -- dprint check` on the owned files exits 0.
- Each owned `tools.toml` parses: `mise x -- yq -p toml '.' <file> > /dev/null`
  exits 0 for each file.

## Guardrails

- Do not touch `macos/tools/homebrew/**`, `macos/tools/mise/**`,
  `macos/tools/mas/**`, `macos/examples/**` or `e2e/macostools/**`: U4 owns
  them.
- Do not change a key, a value or a template expression: only its table.
- `e2e/macostools` can fail until U4 changes its cases; do not edit it.
- Delete with `rm`, never `git rm`.

## Commit

`feat: move the package keys of the Mac tools to [packages]`
