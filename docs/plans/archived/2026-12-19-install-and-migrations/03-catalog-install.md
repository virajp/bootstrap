# U3 — Catalog: [install] in each tool, and the Homebrew Brewfile

- **Read first:** every owned file that you edit, top to bottom, before
  editing. Read the "Task scripts" and "Task output" sections of `CLAUDE.md`
  before you change a task, and `docs/design/tools.md` ("Scripts") before you
  write a script. Read the `[install]` parse of U2 in `cli/internal/source/`
  for the exact keys.
- **Lazy-load:** `macos/tools/1password/scripts/default-ssh-agent` (a model
  of a Mac script), `e2e/macostools/inventory_test.go` (a model of a script
  test), `e2e/repo/config/zzrepo_test.go`.

## Ruling

D1: "One universal [install."<key>"] table, with via = "mise" | "formula" |
"cask" | "mas" [...]. The key is the native name (a mise tool key such as
npm:typescript, a formula, a cask such as google-chrome@beta, or an App Store
id). Each other property passes through [...]. A key or a value can be a
template, as today."

D3: "Own entries go in the own [install] of macos.toml on the Mac side, and in
the own [install] and [install_env.<env>] of .config/bootstrap/tools.toml on the
repo side. conf.d/zz-repo/mise.<env>.toml keeps only [env] and [settings]: the
check script of the mise tool refuses each [tools] key there, with the fix "move
it to [install] of tools.toml", and the repo format step 4 moves the own [tools]
entries there. The engine renders the own repo entries as it renders the entries
of a tool, into a generated folder that the key own_install_folder of [runner]
of the mise tool names ("zz-install"; it sorts before zz-repo, so the seeds of
zz-repo still load last). An own [install] entry with no envs goes into the
mise.toml of that folder, which mise loads in each environment; an own entry
with envs goes into the mise.<env>.toml of each of its environments;
[install_env.<env>] goes into mise.<env>.toml. The manifest rows of the files of
that folder name the mise tool, which owns the key own_install_folder. On the
Mac side the own entries go into the own config of zz-macos, as the [mise.*]
tables of macos.toml do today. The user: "yes, move own tools into install of
tools.toml"."

D5: "[install_env.<env>."<key>"] holds an entry for one environment only, and
replaces [mise_env.<env>.tools]."

D6: "via = "mise" is a frame value: the engine renders those entries into
[tools] of conf.d/<tool>/mise.<env>.toml (repo) or of the Mac mise.toml.
formula, cask and mas are declared by their tools in [installers.<via>] with
kind, rank and note, which replaces [kinds]: homebrew declares formula and cask,
and mas declares mas. The engine refuses an entry whose via no selected tool
declares. The catalog check refuses a tool with an entry of a via that no tool
in the closure of its depends (the tool itself and the required members of the
pack base included) declares, so a selection always holds the declaring tool;
homebrew is a required member of base on the Mac side. The catalog check
examines only a literal via and a literal key; the engine examines a templated
via or key after the render, in each sync and check, and stops with code 2 on an
undeclared via or a collision (D33). The engine gives the templates
.install.<via> (a map from the rendered key to the properties after the
overrides, with the own entries). The homebrew Brewfile template reads
.install.formula, .install.cask and .install.mas. bootstrap mac detect and the
TUI read [installers.*]. The engine names no via value other than mise. The
user: "yes, use installers tables with mise as frame value"."

D22: "A formula or cask key with two slashes names its tap: virajp/tap from
virajp/tap/claude-status. The Brewfile template writes one tap
"<user>/<repo>", trusted: true line for each such tap, once, sorted, and the
key trusts the tap [...]. An optional tap_url property of the entry gives a URL
that is not the default; the line is then tap "<user>/<repo>", "<url>",
trusted: true. [mise.bootstrap.brew.taps] goes away. brew bundle cleanup --tap
removes a tap that no entry names."

D24: "The homebrew tool renders one Brewfile (~~/.config/brewfile) from
.install.formula, .install.cask and .install.mas: first cask_args appdir:
"~~/Applications", adopt: true; then the tap lines (D22); one brew "<key>" line
for each formula; one cask "<key>" line for each cask, with , args: { appdir:
"<appdir>" } when the entry has appdir; one mas "<name>", id: <key> line for
each mas entry (name, else the key); then the vscode lines of today, only when
.install.cask has visual-studio-code. Each group is sorted by key. A version
property has no effect on a Homebrew entry. upgrade:brew runs brew update
--force, the upgrade:tailscale step of today, brew bundle install --upgrade
--file <HOME>/.config/brewfile, then brew bundle cleanup --force --formula
--cask --tap --file <HOME>/.config/brewfile. No --mas and no --vscode in the
cleanup [...]. The hand-run task brew:casks goes away. mise installs no
formula, cask or mas entry."

D25: "The homebrew tool ships scripts/before, which runs brew bundle install
--file ~/.config/brewfile."

D26: "The homebrew tool ships scripts/check, which the Mac sync already runs.
It stops the sync when ${BOOTSTRAP_BREW:-/opt/homebrew/bin/brew} is not an
executable file, and its message names the official installer: /bin/bash -c
"$(curl -fsSL
https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)".
BOOTSTRAP_BREW is a test hook of the before and check scripts only."

D28: "updateall passes --no-cleanup to upgrade:brew when updateall:configs
exits 1. upgrade:brew declares # USAGE flag "--no-cleanup"; with it, it still
runs brew update and brew bundle install --upgrade, prints one print_warn line
that it skipped the cleanup because the sync reported errors, and runs no
cleanup."

D29 (the task part): "sync (also --dry-run, and setup:configs and
updateall:configs through it) stops with code 2 and writes nothing when a
format step or a tool step is pending". The entry tasks already stop on a code
2 of the sync; examine that each one does, and change none that does.

D35: "An engine of today reads the catalog before it runs a check script, and
stops with code 2 on a catalog key that it does not know [...]. This is accepted
for the window between the landing and the release of the engine [...]. No
engine probe is added to a check script."

D43: "The homebrew inventory prints formula and cask entries (brew leaves, and
brew list --cask --full-name), and the mas inventory prints mas entries."

D46: "The Brewfile is the one source of Homebrew trust. brew bundle cleanup
--force of upgrade:brew resets the global trust store to the trust that the
Brewfile declares, and removes each trust added by hand with brew trust. The tap
lines of D22 keep trusted: true. A formula or cask entry can carry the property
trusted = true, and the Brewfile template writes it as , trusted: true on its
brew or cask line. A user trusts an app of their own with trusted = true on its
own [install] entry of macos.toml."

D49: "The inventory script of homebrew reads all leaves (brew leaves, without
--installed-on-request), so an orphan dependency such as json-c also goes into
the own [install] of macos.toml, and the first cleanup removes nothing that the
user has now (D27). The user deletes an own entry by hand, and the next cleanup
then removes that formula."

## Edits

1. **Each `repo/tools/*/tools.toml`** (31 files with `[mise.tools]`, 6 with
   `[mise_env.dev.tools]`) — Each `[mise.tools."<key>"]` becomes
   `[install."<key>"]` with `via = "mise"` first and the other keys in the
   same order; each `[mise_env.<env>.tools."<key>"]` becomes
   `[install_env.<env>."<key>"]` with `via = "mise"`. Keep the file order of
   the entries (it makes the mise depends). `[mise_env.<env>.settings]`,
   `[mise.env]`, `[mise.settings]`, `[mise.shell_alias]` and `[mise.tasks]`
   stay. Comments move with their entries. Byte-copy each value; retype
   nothing.
2. **Each `macos/tools/*/tools.toml`** (99 with `[mise.bootstrap.packages]`,
   11 with `[mise.tools]`) — `"brew:<name>" = "latest"` becomes
   `[install."<name>"] via = "formula"`; `"brew-cask:<name>"` becomes
   `via = "cask"`; `"mas:<id>"` becomes `[install."<id>"] via = "mas"` with
   `name` = the app name of the comment or skill line of the tool when one
   is there. The version `"latest"` is dropped for these three vias (D24: no
   effect). A table value keeps its other keys (1password:
   `appdir = "/Applications"`). A template key stays a template: bitwarden
   becomes one entry whose key and via both come from `.config.build`; the
   six channel keys keep `@<channel>` in the key. `[mise.tools."<key>"]`
   becomes `[install."<key>"] via = "mise"`. The three taps: drop
   `[mise.bootstrap.brew.taps]`; the formula or cask key with two slashes
   names the tap (D22); add `tap_url` only when the URL is not
   `https://github.com/<user>/homebrew-<repo>.git` (none of the three today).
   Each `[mise.bootstrap.*]` table that is not a package table stays
   (`files`, `macos.defaults`, `user.login_shell`).
3. **The six browser templates** (`google-chrome:21`, `microsoft-edge:21`,
   `brave-browser:21`, `opera:22`, `comet:15`, `thebrowsercompany-dia:15`) —
   read `index .install.cask "<name>[@channel]"` and its `appdir`.
4. **`macos/tools/homebrew/`** —
   - `tools.toml`: `[installers.formula]` (`kind = "Homebrew formula"`,
     `rank = 1`, `note = "the next upgrade:brew uninstalls it."`) and
     `[installers.cask]` (`kind = "Homebrew cask"`, `rank = 2`, the same note)
     in place of `[kinds]`. Remove the `[tasks."brew/casks.py"]` entry. The
     top comment, `description`, `summary` and the skill line: each tool lists
     its packages in `[install]`; Homebrew installs each `formula` and `cask`
     entry from the Brewfile; `upgrade:brew` uninstalls each formula, cask and
     tap that the Brewfile does not list. `[mise.bootstrap.files."/etc/shells"]`
     stays.
   - `files/.config/brewfile`: the template of D24, D22 and D46 (`, trusted:
     true` on each `brew` or `cask` line whose entry has `trusted = true`, and
     no other trust on those lines). Quote each string
     with `data.ToJSON`, as the vscode lines do today.
   - `scripts/before` (new, mode 755, bash in the form of the other Mac
     scripts): `"${BOOTSTRAP_BREW:-/opt/homebrew/bin/brew}" bundle install
     --file "$HOME/.config/brewfile"`, and exit with its code.
   - `scripts/check` (new, mode 755): D26. Read `docs/design/cli.md` ("The
     scripts", the `check` row) for the codes and the output form.
   - `scripts/inventory`: D43 and D49. `brew leaves` (all leaves, no
     `--installed-on-request`) and `brew list --cask --full-name`; print entries
     with `key` and `via`, not prefixed keys.
   - `tasks/upgrade-brew.py`: the steps of D24, each a `print_subheader`
     under the one header; a failed step stops the task with its code (no
     cleanup after a failed install); `--no-cleanup` of D28. Remove the
     `mise bootstrap packages` calls, `MISE_IGNORED_CONFIG_PATHS` and the
     commented-out lines.
   - `tasks/brew-casks.py`: `rm` it.
5. **`macos/tools/mas/`** — `[installers.mas]` (`kind = "App Store app"`,
   `rank = 2`, the note of today) in place of `[kinds."mas:"]`;
   `[install."mas"] via = "formula"`; the skill line: `upgrade:brew` installs
   each `mas` entry and never uninstalls one; `scripts/inventory`: D43.
6. **`macos/tools/mise/`** — `[kinds."[mise.tools]"]` goes away (mise is the
   frame installer). `[mise.bootstrap.packages]` becomes
   `[install."ca-certificates"] via = "formula"`. `files/.config/mise/
   config.toml`: remove `[bootstrap.brew] adopt = true` and
   `MISE_BREW_CASK_OPT_APPDIR` with their comments. `tasks/updateall.py`: the
   comments and help texts that say that mise installs the packages; D28
   (`--no-cleanup` when `updateall:configs` exits 1). `tasks/
   updateall-configs.py`: the `--no-bootstrap` help, "skip the before scripts
   and the mise bootstrap of a first setup". `files/.claude/skills/mac-setup/
   references/conventions.md:12-13` and each other passage of the
   `mac-setup` skill that names the old tables.
7. **`macos/tools/tailscale/tasks/upgrade-tailscale.py:13`** — the comment
   that names the old table.
8. **`repo/tools/mise/scripts/check`** — D3 (no engine probe, D35):
   - Each key of `[tools]` in `conf.d/zz-repo/mise.<env>.toml` is refused
     (exit 2) with one line that names the file, the key and the fix "move it
     to [install] of .config/bootstrap/tools.toml" (or
     `[install_env.<env>]` for a file of one environment). The rules for
     `[env]` and `[settings]` stay. The catalog read (:121-160) reads
     `[install]` and `[install_env]`. Each message drops the "(M76 of
     docs/sync/migrate.md)" part: it says "bootstrap migrate moves it".
   - `repo/tools/python/scripts/check:6-58`: the passages that read
     `[mise.tools]`.
9. **Texts that cite `docs/sync/migrate.md`** — `repo/tools/fnox/scripts/
   check:43,47,52,62`, `repo/tools/fnox/tasks/setup-secrets-fnox.py:95`
   and `repo/tools/python/scripts/check:68,82` name an M item of
   `docs/sync/migrate.md`, which U10 deletes (D21). Each such message says
   "run bootstrap migrate" in its place. Search `repo/tools` and
   `macos/tools` for each other `migrate.md` hit and change it the same way.
10. **The other passages about the old install tables** — Search
    `repo/tools` and `macos/tools` for `mise.tools`, `mise_env`,
    `bootstrap.packages` and `brew.taps`, and change each passage that
    describes an old install table. A passage about the `[env]` of
    `zz-repo/mise.<env>.toml` stays (for example `repo/tools/swift/tasks/
    xcode.py:17` and `repo/tools/mise/files/.config/mise.toml.tmpl:20`).
    In `[runner]` of `repo/tools/mise/tools.toml`, add
    `own_install_folder = "zz-install"` with one comment line (D3).
11. **Examples** — `repo/examples/monorepo/tools.toml:32,35`,
    `repo-submodules/backend/tools.toml:30`, `repo-submodules/iac/
    tools.toml:26`: `[overrides.install."<key>"]` and
    `[overrides.install_env.ci."<key>"]`. Do not change the `format` lines:
    the engine of this wave still reads format 3 (repo) and 2 (Mac), and U8
    raises the examples to the new formats when it wires the scripts.
12. **e2e** — `e2e/macostools/**`: the tool cases with the new tables; the
    Brewfile assertions of the example (`cask_args`, the tap line of
    `virajp/tap`, one `brew`, one `cask` and one `mas` line, no `via` word and
    no old prefix in the file; a `cask` line with `, trusted: true` for an
    entry with `trusted = true`); a case for `scripts/check` and one for
    `scripts/before` with `BOOTSTRAP_BREW` at a missing path and at a fake
    `brew` that logs its arguments; the inventory cases with the D43 output (a
    leaf that was installed as a
    dependency is listed, D49);
    `testInit` with fake `brew` and `mas` on PATH, as the inventory cases
    do, so no case reads the apps of the Mac that runs it.
    `e2e/repo/config/zzrepo_test.go`: each `[tools]` case expects the new
    refusal and its fix (`[install]` of `tools.toml`).
    `e2e/repo/config/config_test.go`, `e2e/repo/files/keys_test.go`,
    `stale_test.go`, `e2e/repo/sync/sync_test.go`, `e2e/repo/commands/
    json_test.go`: the new tables and override paths.

## Verification

- `mise x -- mise run code:format --all` exits 0 (the unit gate).
- `cd cli && mise x -- go test ./...` exits 0.
- `mise x -- go test ./e2e/macostools/ ./e2e/repo/config/ ./e2e/repo/files/
  ./e2e/repo/sync/ ./e2e/repo/commands/ ./e2e/mac/` exits 0.
- `rg -n
  'mise\.tools|mise_env\.[a-z]+\.tools|bootstrap\.packages|brew\.taps|\[kinds'
  repo/tools macos/tools repo/examples macos/examples`
  finds nothing.
- `test ! -e macos/tools/homebrew/tasks/brew-casks.py && test -x
  macos/tools/homebrew/scripts/before && test -x
  macos/tools/homebrew/scripts/check`.
- `mise x -- mise run code:lint:06-shellcheck
  macos/tools/homebrew/scripts/before macos/tools/homebrew/scripts/check
  repo/tools/mise/scripts/check` exits 0.

## Guardrails

- Do not add a `version` key or a `migrations/` folder: U7 does it in wave 3.
- Do not touch `cli/**`, `macos/fixtures/**` or `e2e/mac/**` (U2). When a
  case needs an engine change, return a QUESTION.
- `BOOTSTRAP_BREW` is a test hook of the two homebrew scripts only.
- Each task follows "Task output" of `CLAUDE.md`.
- Delete with `rm`, never `git rm`.

## Commit

`feat: move each tool to [install] and install the Mac packages from the
Brewfile`
