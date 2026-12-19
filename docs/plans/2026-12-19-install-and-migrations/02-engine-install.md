# U2 — Engine: the [install] model

- **Read first:** every owned file that you edit, top to bottom, before
  editing. Read `docs/design/mise.md` ("The `[mise.*]` sections", "Keys of a
  mise tool", "Environments of a mise tool", "The overrides"),
  `docs/design/tools.md` ("The mise keys", "The `[kinds]` table") and
  `docs/design/cli.md` ("The package scan of mac detect", "The scripts of a
  tool"). The facts of `index.md` ("The engine: the install reads") list each
  place that reads the old tables.
- **Lazy-load:** the golden files below `cli/internal/misegen/testdata/` and
  `cli/internal/selection/testdata/`, `macos/fixtures/`, `e2e/mac/`.

## Ruling

D1: "One universal [install."<key>"] table, with via = "mise" | "formula" |
"cask" | "mas", on the repo side and the Mac side. It replaces [mise.tools.*],
[mise.bootstrap.packages] and [mise.bootstrap.brew.taps]. The key is the
native name [...]. Each other property passes through: version, envs,
requires_found and each native mise option for via = mise; appdir for a cask;
name for mas. A key or a value can be a template, as today."

D2: "Catalog tools keep their [install] entries, so the engine knows the tool
of each entry. A removed tool drops its entries from the rendered Brewfile and
mise config [...]."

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

D4: "[overrides.install."<key>"] and [overrides.install_env.<env>."<key>"]
change the properties of an entry of a selected tool. via is fixed: an
override that sets via, or names a key that no selected tool has, stops with
code 2. Own entries are edited directly. An own entry of macos.toml wins over a
tool entry with the same key [...]."

D5: "[install_env.<env>."<key>"] holds an entry for one environment only, and
replaces [mise_env.<env>.tools]. The Mac side does not use it: the engine
refuses it there with code 2."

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

D23: "No tool of repo/tools declares formula, cask or mas, so the repo side
can use only via = "mise"; D6 refuses each other value there."

D25: "A generic before script kind (scripts/before). The first setup runs the
before script of each init-stage tool after it writes the manifest and before
[runner] bootstrap, one at a time in the order of the after scripts, with the
input of an after script and the output streamed to the terminal. A non-zero
exit ends the first setup with code 1. --no-bootstrap skips them, and a dry
run and a normal mac sync never run one. A repo tool with scripts/before stops
the catalog check with "is for Mac tools only". [...] In the init render,
.install holds the entries of the init-stage tools and their depends, and the
own entries of macos.toml."

D27 (the engine part): "bootstrap mac migrate runs the package scan of mac
detect (the inventory scripts of the tools) [...]: each installed key of a
catalog tool offers the tool, and each other installed key, and each key of a
declined tool, goes into the own [install] of macos.toml". U8 calls the scan
from mac migrate; this unit makes the scan write `[install]` entries.

D30: "A top-level integer version in tools.toml. No key means version 1 [...].
The catalog check refuses a version below 1, a non-integer, and a tool whose
highest migrations/<N>.py is not its version."

D33: "One key has one entry on each side. Two selected tools with the same
[install] key (or the same [install_env.<env>] key) stop the catalog check
with code 2, naming both tools; this replaces MiseOwner of today [...] and adds
the Mac side."

D43: "An inventory script prints {"installed": [{"key", "via"}], "present":
[...], "notes": [...]} in place of prefixed keys; the engine matches an entry
by key and via against the [install] entries of the catalog."

D45: "On the repo side, an own [install] or [install_env.<env>] key that a
selected tool also ships stops the sync and bootstrap check with code 2, with
the fix \"use [overrides.install.\"<key>\"]\" (or
[overrides.install_env.<env>.\"<key>\"]). An own key that no selected tool ships
stays in the own table (D3). The Mac side keeps its rule: an own entry of
macos.toml wins (D4)."

D47: "An entry is identified by its key and its via together: node with via
formula and node with via mise are two entries, and both stay. D33 counts a
collision only for the same key with the same via, on one side. D4: an own Mac
entry wins only over a tool entry with the same key and the same via. D45: an
own repo entry is refused only when a selected tool ships the same key with the
same via. An override names a key and changes only the entry of a selected tool
with that key; it never changes an own entry. The package scan of D27 matches by
key and via (D43)."

D48: "The values file holds a list of answered item ids: [migrations] keep =
[...] in repo.toml on the repo side and in macos.toml on the Mac side. When the
user keeps a file as it is, the AI writes the item id into that list with
bootstrap toml, as the prompt template says. _migrate.item() prints nothing for
an id in the list, so the step can finish. The schema of each side accepts the
key (a list of strings). An id in the list never asks again."

## Edits

The catalog keeps the old tables until U3 (wave 2). This unit changes the
engine and its own fixtures and tests to the new tables only; the engine of
this unit stops with code 2 on an old table of a tool (`[mise.tools]`,
`[mise_env.*.tools]`, `[mise.bootstrap.packages]`, `[mise.bootstrap.brew]`,
`[kinds]`), with a message that names `[install]`, `[install_env]` or
`[installers]`. Values files of an old format are U8's.

1. **`cli/internal/source/**`** — Parse `[install."<key>"]` (a table with a
   string `via`, else a string value is refused: each entry is a table),
   `[install_env.<env>."<key>"]` (repo side only) and
   `[installers.<via>]` (`kind`, `rank`, `note`; Mac side; `mise` is refused
   as a name, because it is the frame value). Keep the file order of the
   `via = "mise"` keys (the mise depends of `miseOrder`). Replace
   `MiseOwner` with the collision check of D33 on both sides. The
   catalog check of D6: a tool with an entry of a literal via that no tool
   in the closure of its depends, or a required member of `base`, declares
   is refused. A templated via or key is examined after the render, in sync
   and check (D6). The `requires_found`, `envs`
   and `depends` rules of today apply to the
   `via = "mise"` entries. The top-level key `version` (D30). The Mac key
   list of `macosRules` names `install` and `installers`, and refuses
   `install_env`. Add `migrations` to the folders that the folder rules of
   a tool accept (a tool folder may hold `migrations/<N>.py` and
   `migrations/remove.py`), and refuse `scripts/before` on the repo side.
   `PinsMise` and the LSP `source` rule read the `via = "mise"` entries.
2. **`cli/internal/source/notools_test.go`** — The kinds check reads the
   `[installers]` names of `macos/tools/*` in place of the `[kinds]` prefixes.
   No engine literal may name a via value other than `mise`.
3. **`cli/internal/values/**`, `cli/internal/schema/**`,
   `cli/internal/repo/**`** — The values keys: own `[install]` and
   `[install_env]` in `tools.toml` (repo) and own `[install]` in
   `macos.toml`; `[overrides.install]` and `[overrides.install_env]` with the
   lift of a string value to a table that `liftMerge` does today for a
   version; `via` in an override is refused (code 2). `[overrides.mise.tools]`,
   `[overrides.mise_env.<env>.tools]` and `[overrides.mise.bootstrap.packages]`
   are refused with a message that names the new path. The schema of
   `repo.toml` and of `macos.toml` accepts `[migrations] keep`, a list of
   strings (D48). `[overrides.mise.env]`,
   `[overrides.mise.settings]` and the other `[overrides.mise.*]` sections of
   today stay. Replace `values.Packages` with a function that builds
   `.install`: `via` → rendered key → properties after the overrides, the own
   entries included (on the Mac side an own entry wins; on the repo side
   an own key that a selected tool ships is refused with code 2, D45).
4. **`cli/internal/misegen/**`** — Render the `via = "mise"` entries into
   `[tools]` as today: the entries of a tool into its folder, the own
   entries of `tools.toml` into the folder that `own_install_folder` of
   `[runner]` names (D3; no key: an own entry is refused with code 2), and
   the own Mac entries into the own config of `own_folder`, without `via`,
   `envs`, `requires_found` and each other bootstrap key. `[install_env]` is
   rendered as `[mise_env.<env>.tools]` is today. No entry of another via
   reaches a mise file. `[mise.bootstrap.packages]` and
   `[mise.bootstrap.brew.taps]` no longer pass through the `bootstrap`
   devonly section. Replace `packageShape` and `se_lift` paths with the new
   override paths. The template context: `.install` in place of
   `.packages`, in the tools.toml render and the contribution render.
5. **`cli/internal/core/**`, `cli/internal/tui/**`,
   `cli/internal/cli/{select,lsp,values,catalog}.go`** —
   - `core/packages.go`: a package is an `[install]` entry with its via; its
     kind, rank and note come from `[installers.<via>]` (`mise` has the kind
     "mise tool", the frame value); `KindOf` matches by via, not by prefix.
     `detect --add` writes `[install."<key>"] via = "<via>"` (with
     `version = "latest"` for `via = "mise"`) into the own table of the
     values file.
   - The inventory protocol of D43 (`installedPackages`, `scripts.Listing`).
     `mise ls --global --installed --json` gives the `via = "mise"` entries.
   - The TUI rows and notes read the installer of the via.
   - `cli/lsp.go` (`foundFor`) reads `requires_found` of the `via = "mise"`
     entries and of `[install_env]`.
6. **`cli/internal/scripts/**`, `cli/internal/macos/**`** — The `before`
   script kind of D25: the name `before` in the script list of a Mac tool;
   the first setup runs them as D25 says. The input of an inventory script
   has `install` (the keys and vias of the catalog) in place of `packages`.
7. **`cli/internal/selection/**`, `cli/internal/tmpl/**`,
   `cli/internal/projects/**`** — Only the changes that the edits above need
   (goldens, the template functions that name `.packages`).
8. **Texts that cite `docs/sync/migrate.md`** — `cli/internal/macos/
   macos.go:117` and `cli/internal/repo/rules.go:306` name an M item of
   `docs/sync/migrate.md`, which U10 deletes (D21). The message of
   `rules.go` says "run bootstrap migrate" in its place. The message of
   `LostValues` (`macos.go:117`) says "move your macos.toml to <the fixed
   place>, then run bootstrap mac migrate": `mac migrate` stops with it
   (code 2), because the step 3 of the Mac never sees a lost file.
9. **Fixtures and tests** — `macos/fixtures/**` (fmlaback, pkgtool, appcmd,
   chantool, override-env, the inventory of fmlaback) to the new tables; the
   golden files of `misegen` and `selection`; `e2e/mac/**` (the cases that
   name the old tables: commands, mac, contribrender, overridetable). Add
   tests: a collision of two tools on each side (same key, same via) and no
   collision for the same key with two vias (D47); an override with `via`; an
   own Mac entry that wins; an own repo entry with the key of a selected
   tool (code 2 and the fix); an entry with an undeclared via; a via of a tool
   that is not selected; `[install_env]` on the Mac side; a repo tool with
   `scripts/before`; the order of the mise depends; a `version` key of 0 and
   of `"2"`; the first setup runs a before script and stops with code 1 when
   it fails; `.install.cask` in a contribution template.

## Verification

- `mise x -- mise run code:format --all` exits 0 (the unit gate).
- `cd cli && mise x -- go test ./...` exits 0 (the catalog tests that read
  `repo/` and `macos/` with old tables are expected to fail only in the
  packages that read the real catalog; name each such failing test in a
  `DECIDED:` line, because U3 converts the catalog in wave 2).
- `mise x -- go test ./e2e/mac/` exits 0.
- `rg -n 'bootstrap\.packages|brew\.taps|MiseToolsKind|\[kinds' cli/internal
  --glob '!*_test.go' --glob '!**/testdata/**' --glob
  '!cli/internal/oldform/**'`
  finds nothing, except the refusal messages of item 3 and of the intro.

## Guardrails

- Do not touch `cli/internal/migrate/**`, `fail/**`, `contract/**`,
  `tomledit/**`, `cli/internal/cli/{cli,init,toml,plandata}.go`: U1 owns them
  in this wave.
- Do not touch `cli/internal/oldform/**` or the migrate parts of
  `core/plan.go` (809-1005, 1117-1252): U8 replaces them.
- Do not touch `repo/tools/**`, `macos/tools/**`, the examples or the
  e2e packages of U3.
- The engine names no tool and no via value other than `mise`
  (`TestEngineNamesNoTool`, `TestEngineNamesNoGitValue`).
- Delete with `rm`, never `git rm`.

## Commit

`feat: read the [install] table and the [installers] of the catalog`
