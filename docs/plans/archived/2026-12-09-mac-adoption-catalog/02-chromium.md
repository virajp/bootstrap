# U2 — The Chromium browsers contribute to the chromium feature

- **Read first:** the `tools.toml` of `google-chrome`, `brave-browser`,
  `microsoft-edge`, `opera`, `thebrowsercompany-dia` and `comet` in
  `macos/tools/`, top to bottom, before editing.
- **Lazy-load:** `docs/design/tools.md` (the contribution templates and
  `.packages`, written by the engine folder), `macos/tools/firefox/tools.toml`
  (a browser that gives no chromium entry).

## Ruling

> D2: [contributes.mise.features.chromium.<tool>] executable = "<path>" for
> a Chromium browser. A tool that declares the contribution supports the
> feature. firefox and zen give no chromium entry.

> D3: Each Chromium tool drops its own [mise.env] CHROME_EXECUTABLE. The
> mise tool exports it from the chromium pick in its shell files.

> D4: The executable contribution is a template: the folder is the appdir of
> the cask package of the tool (.packages, after the
> [overrides.mise.bootstrap.packages] of macos.toml), else ${HOME}/Applications.
> The app name follows the channel value, as today.

## Edits

For each of the six tools:

1. Remove the `[mise.env]` table with `CHROME_EXECUTABLE` (and the table
   header when it has no other key).
2. Add `[contributes.mise.features.chromium.<tool>]` with `executable =` a
   template. Keep the app name logic of today (the `dict` of the channel).
   The folder: the `appdir` of the cask package when `.packages` gives a
   table with `appdir` for the rendered cask key, else `${HOME}/Applications`.
   The cask key is the rendered key of the tool's `[mise.bootstrap.packages]`
   (for example `brew-cask:google-chrome@beta` for the channel `beta`):
   build it in the template with the same expression as the package key.
   A sketch for google-chrome:
   `executable = "<% $key := printf \"brew-cask:google-chrome%s\" (…channel
   suffix…) %><% $p := index .packages $key %><% $dir :=
   \"${HOME}/Applications\" %><% if (test.IsKind \"map\" $p) %><% with index $p
   \"appdir\" %><% $dir = . %><% end %><% end %><% $dir
   %>/<app>.app/Contents/MacOS/<app>"`.
3. Update the comment of the tool: it contributes its executable to the
   `chromium` feature of the `mise` tool.

## Verification

- `grep -rn CHROME_EXECUTABLE macos/tools/` finds no line outside
  `macos/tools/mise/` (U1) after the wave.
- Each of the six files has one `[contributes.mise.features.chromium.<tool>]`
  table whose key is the tool's own name.

## Guardrails

- Touch only the six tool folders. Do not edit `firefox` or `zen`.
- Do not change the package keys or the channel choices.
- Delete with `rm`, never `git rm`.

## Commit

`feat: let the Chromium browsers contribute their executable`
