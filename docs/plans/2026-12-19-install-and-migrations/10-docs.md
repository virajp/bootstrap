# U10 — Docs

- **Read first:** each doc of the list "Docs that describe today's behaviour"
  in `index.md`, at the lines it names, before editing. Read
  `docs/sync/index.md` and `docs/setup/index.md` in full before you change
  them.
- **Lazy-load:** the unit files of U1 to U8 and the branch delta
  (`git diff <branch base>..HEAD`), for the exact names that the units wrote.

## Ruling

D21: "It is deleted. The scripts and the prompt templates are the only source
of migration knowledge. Each doc that names it says: run bootstrap migrate,
and if it exits 6, paste the prompt. The rule of CLAUDE.md that a removed file
needs a migrate.md item becomes: a structural change needs a migration step (a
format step for the structure of bootstrap, a tool step for one tool)."

D40: "(1) docs/design/cli.md:56-57 says that each tool installs only through
mise; Homebrew now installs the formula, cask and mas entries. (2)
docs/memory/decisions/2026-12-15-zz-repo-pins.md kept own [tools] in zz-repo
and rejected a move by bootstrap migrate; now [tools] is refused in zz-repo
and format step 4 moves it. (3) oldform and docs/sync/migrate.md held the
migration knowledge; scripts in the clone hold it now. (4) B32 Q4 to Q7 are
settled by D14 to D17. U10 writes
docs/memory/decisions/2026-12-19-install-table.md and
docs/memory/decisions/2026-12-19-migration-scripts.md."

Each other ruling D1 to D45 as `index.json` records it. D44 (the first
version row of a new tool) and D45 (an own repo key of a selected tool) go
into `docs/design/cli.md` and `docs/design/mise.md`.

D46: "The Brewfile is the one source of Homebrew trust. brew bundle cleanup
--force of upgrade:brew resets the global trust store to the trust that the
Brewfile declares, and removes each trust added by hand with brew trust. The tap
lines of D22 keep trusted: true. A formula or cask entry can carry the property
trusted = true, and the Brewfile template writes it as , trusted: true on its
brew or cask line. A user trusts an app of their own with trusted = true on its
own [install] entry of macos.toml."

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

D49: "The inventory script of homebrew reads all leaves (brew leaves, without
--installed-on-request), so an orphan dependency such as json-c also goes into
the own [install] of macos.toml, and the first cleanup removes nothing that the
user has now (D27). The user deletes an own entry by hand, and the next cleanup
then removes that formula."

D35 (the docs part): "The docs say: when a sync stops on an unknown catalog key,
run mise upgrade github:virajp/bootstrap."

## Edits

1. Run `/vwf:docs-sync` over the branch delta, and apply its findings, each
   `DOCS FALSIFIED:` line that U1 to U8 returned, and the list of `index.md`.
2. **`docs/sync/migrate.md`** — `rm` it. Each link to it (in `docs/`,
   `CLAUDE.md`, `README.md`) becomes the D21 text.
3. **`docs/design/`** — `cli.md`: the install model (56-57), `migrate`, the
   D29 stop in place of "migrate before sync", the hidden `bootstrap toml`
   (one line: a command for the migration scripts, not for users), the exit
   code 6 and the JSON fields `data.prompt` and `data.items`, the script
   kinds (`before`, the migration and removal scripts), the package scan.
   `mise.md`: `[install]`, `[install_env]`, the overrides, zz-repo without
   `[tools]`. `tools.md`: `[install]`, `[installers]` in place of `[kinds]`,
   `.install.<via>` in place of `.packages`, the top-level `version`, the
   `migrations/` folder. `bootstrap-config.md`: format 4 and 3, the new
   override keys, "Old forms" as the format steps. `mac.md`: format 3, the
   Brewfile, the before script. `repo.md`, `packs.md`, `index.md`: their
   hits. A new section in `cli.md`, "The migration scripts": the two levels,
   the protocol (exit 0, exit 6 with items), the scratch copy and the Mac
   `# PATHS`, the order, the version record, the safety tests S1 to S8, and
   how a contributor adds a format step or a tool step.
4. **`docs/sync/`** — `index.md` (the rules, the exit codes, the overrides
   examples with `[overrides.install]`, "A repository that already has its
   values": run `bootstrap migrate`, and on exit 6 follow the prompt;
   when a sync stops on an unknown catalog key, run
   `mise upgrade github:virajp/bootstrap`, D35);
   `vwf.md` (the migrate text and code 6); each `tools/<tool>.md` that names
   the old tables; `tools/homebrew` is a Mac tool (no file here).
5. **`docs/setup/`** — `index.md`: the Homebrew requirement; "Update to a
   newer bootstrap_commit" becomes short: run `bootstrap mac migrate`, and on
   exit 6 paste the prompt; the M46, M55 and M72 passages go. `tools.md`: each
   tool section with its `[install]` entries; the homebrew section (the
   Brewfile, `upgrade:brew`, the cleanup and its reset of the trust store
   (D46), `trusted = true`, `--no-cleanup`, the before and
   check scripts, the taps); the mas section.
6. **`CLAUDE.md`** — the rule "A removed file needs a row [...] and a
   `migrate.md` item" and the "new mise tool needs a `migrate.md` item" rule
   become the D21 rule; the layout list (`repo/migrations/`,
   `macos/migrations/`, the `migrations/` folder of a tool, no `oldform`);
   the Tests section (`e2e/migrations`, `test:60-python` list); the
   zz-repo text; the `.packages` text. Do not change the synced bootstrap
   section at the top.
7. **`README.md:141`** — its hit.
8. **`docs/memory/decisions/2026-12-19-install-table.md`** and
   **`2026-12-19-migration-scripts.md`** (new, in the form of the other
   decision docs) — D40, with the rulings and their rejected alternatives.

## Verification

- `mise x -- mise run code:format --all` exits 0 (the unit gate).
- `test ! -e docs/sync/migrate.md`.
- `rg -n 'migrate\.md|mise\.bootstrap\.packages|\[kinds|oldform' CLAUDE.md
  README.md docs/design docs/setup docs/sync` finds nothing.

## Guardrails

- Edit no code, no script and no test.
- Do not edit the decision docs of earlier dates, `docs/memory/handoff/` or
  `docs/scratchpad/`.
- Delete with `rm`, never `git rm`.

## Commit

`docs: describe the [install] table and the migration scripts`
