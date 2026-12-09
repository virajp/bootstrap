# U1 — The mise tool owns the feature picks and CHROME_EXECUTABLE

- **Read first:** `macos/tools/mise/tools.toml`, top to bottom, before
  editing.
- **Lazy-load:** `macos/tools/google-chrome/tools.toml` (the
  `CHROME_EXECUTABLE` of today), `docs/design/tools.md` (the `[choices]` `{
  from }` rule and the contribution templates, written by the engine
  folder), `cli/internal/misegen/generate.go` (`read`: a rendered value must
  keep the key paths of the file).

## Ruling

> D1: The mise tool of macos/tools/ owns them: [defaults.defaults.features]
> with chromium = "" and ssh-agent = "", and [choices]
> "defaults.features.chromium" = { from = "features.chromium" } and
> "defaults.features.ssh-agent" = { from = "features.ssh-agent" }. A user
> pick is [tools.mise.defaults.features] in macos.toml.

> D2: [contributes.mise.features.chromium.<tool>] executable = "<path>" for
> a Chromium browser; [contributes.mise.features.ssh-agent.<tool>] socket =
> "<path, ~ allowed>" and sign_program = "<path>" for an SSH agent.

> D3: Only the mise tool, from the chromium pick: its shell files
> (files/.config/bash/01b-mise.bash.tmpl, files/.config/zsh/01b-mise.zsh.tmpl,
> files/.config/fish/conf.d/06-mise.fish.tmpl) export CHROME_EXECUTABLE = the
> executable of the picked tool, only when a pick exists; with no pick the
> variable is not set. Not [mise.env]: a tools.toml must be valid TOML before
> the render. User, 2026-12-10: '1, the shell files export it'.

> D21: updateall (macos/tools/mise/tasks/updateall.py) runs the later steps
> when updateall:configs exits 1, then exits 1 at the end with one error line:
> the sync reported errors, see its output. Each other code that is not 0
> keeps the behaviour of today (exit 4 the restart, exit 2 and 3 a stop).
> User, 2026-12-10: '1, updateall continues after exit 1'.

## Edits

1. **`macos/tools/mise/tools.toml`** —
   - Add `[defaults.defaults.features]` with `chromium = ""` and `ssh-agent =
     ""`, each with a short comment: the pick of the feature, a tool that
     contributes to `features.<feature>`.
   - Add `[choices]` with the two quoted dotted keys of D1.
   - Update the comment at the top of the file: the tool owns the feature
     picks and `CHROME_EXECUTABLE`.
2. **`files/.config/bash/01b-mise.bash.tmpl`**,
   **`files/.config/zsh/01b-mise.zsh.tmpl`**
   and **`files/.config/fish/conf.d/06-mise.fish.tmpl`** — after the mise
   activation, when `.config.defaults.features.chromium` is not empty:
   `export CHROME_EXECUTABLE="<executable>"` (fish: `set -gx
   CHROME_EXECUTABLE "<executable>"`), where `<executable>` is `index
   .config.features.chromium <pick> "executable"` with a leading `~` or
   `${HOME}` written as `$HOME`. With no pick, write no line. A missing
   `features` table renders no line, not an error.
3. **`tasks/updateall.py`** — the step `Rendering the Mac tools ...` (about
   :96-104): with `configs_rc == 1`, print
   `helpers.print_error("updateall:configs reported errors (exit 1): see its
   output above")`,
   remember it, and go on; at the end of the task, after the last step and
   before the end header, `sys.exit(1)` when it was remembered. Exit 4 and
   each other code keep the code of today (D21).

## Verification

- `mise x -- go test ./e2e/macostools/` is green at the end of wave 2 (U8
  owns the example and the tests); in this unit, render the tool with a
  scratch `bootstrap mac sync --dry-run` if U8 has not landed.
- `grep -n 'features' macos/tools/mise/tools.toml` shows the defaults and
  the choices; `grep -rn CHROME_EXECUTABLE macos/tools/mise/` shows the three
  shell files and no `[mise.env]` line.

## Guardrails

- Touch only `macos/tools/mise/`. The browsers and the managers contribute
  in their own units (U2, U5, U6).
- Do not add `[tools.mise.defaults.categories]` or a `scripts/default`: the
  categories are parked.
- Keep each `Synced from bootstrap` header.
- `updateall.py` is a Mac task: keep its preamble and the Mac library
  (CLAUDE.md, "Task scripts").
- Delete with `rm`, never `git rm`.

## Commit

`feat: let the mise tool own the feature picks and CHROME_EXECUTABLE`
