# U5 — Docs

- **Read first:** each passage of the list "The docs" in `index.md`, and each
  file that a `DOCS FALSIFIED:` line names.

## Ruling

> D1: The key packs of [projects.<name>] in repo.toml, a list of pack names.
> It is optional. A missing key and an empty list are the same: no recorded
> pack. This reverses the rule "The values file keeps no record of a pack" for
> the repo side only. The rule stays for the Mac, which has no projects.

> D2: The user ruled: "Only with --project", and then: "Let's make `project`
> mandatory, even if the repo is itself a project". So bootstrap add pack
> <pack...> --project <name> records each named pack on each named project,
> and the flag can repeat. On the repo side, add pack without the flag is code
> 2 and writes nothing: add pack needs --project <name>, with the hint to name
> the project of the pack, or the project of the root (folder = ".") for a
> pack of the whole repository. This is also so for a repository with one
> project, for a dry run and for --json. A repository with no project adds one
> first: bootstrap config set repo.projects.<name>.folder <folder>. No info
> line exists. mac add pack does not change. migrate adds the pack base by
> itself, with no flag and no record.

> D3: Yes. An existing repository records its packs with the same command, so
> no migration step is necessary. A pack that the list has already is not
> added again. The reason "<pack> is already selected" shows only when the
> pack adds no tool, no value and no record.

> D4: Only the names that the user gives, in the order of the command, at the
> end of the list. A nested pack is not recorded. --exclude does not change
> the record.

> D5: The user ruled: "Stop with an error". bootstrap check, the sync, and
> each command that plans a sync stop with code 2, before a write. bootstrap
> check with no clone examines no recorded name, and gives only its warning of
> today. A name is a pack when repo/packs.toml of the clone has it, or
> .config/bootstrap/packs.toml has a [pack.<name>] table, also one that is not
> valid. The message is: [projects.<project>].packs in <file> names <pack>,
> which is not a pack of bootstrap or of this repository - remove it, or add
> the own pack. When packs.toml does not parse and a recorded name is not in
> the catalog, the message is the parse error of packs.toml. The run reads
> packs.toml for this rule only when a recorded name is not in the catalog. So
> a sync with own packs that are broken, and with no such name, continues as
> today. When a later bootstrap renames or removes a pack, the same change
> must have a migration step that corrects the lists. The new names of D16
> need no step, because no released engine records a pack before this plan.

> D6: No. It stops with code 2 and names the projects. When the catalog has a
> pack with the same name, the unset is permitted, because the name stays a
> pack. Without a clone, the command does not know the catalog, so it reads
> the catalog only when a project records the name. When it cannot read the
> catalog then, it stops with the error and the code of the clone, and writes
> nothing.

> D7: With bootstrap config set repo.projects.<name>.packs '<JSON list>' or
> bootstrap config unset repo.projects.<name>.packs. These two commands
> examine the form of the list and not the names, so they need no clone and
> they work when D5 stops the sync. A name that is two times in a list by hand
> is valid and has no effect. There is no remove pack. config unset
> repo.projects.<name> also removes the record of that project, with no stop:
> the record is a part of the project. The guard for a project that a tool
> lists stays as today. The removal of a record removes no tool, and remove
> tool changes no record.

> D8: Each is code 2 and writes nothing: a name with no [projects.<name>]
> table in repo.toml, an empty value, --project with add tool, remove or
> replace, and --project on the Mac side. So a prompt of docs/sync/ makes the
> project tables before it records a pack, with bootstrap config set
> repo.projects.<name>.folder <folder> for each project. It reads the projects
> from bootstrap detect --json and asks the user for the others. It does not
> use detect --add --yes for this, because that command also selects tools. In
> docs/sync/index.md this is in step 5: after bootstrap migrate, and before
> add pack. detect --add stays in step 8 and gives the tools their projects.

> D9: No. It does not write [tools.<tool>].projects: detect --add does that.

> D10: The user ruled: "Show a project list". On the repo side, the select of
> a pack on the Packs screen opens a window with each project of repo.toml, by
> name with its folder. The user marks one or more. Enter takes the marked
> projects, does nothing with none marked, and puts the pack into the change
> list with them. Esc closes the window with no change. With exactly one
> project, no window opens: the pack gets that project, and the change shows
> its name. With no project, a window shows the command that adds one,
> bootstrap config set repo.projects.<name>.folder <folder>, and the pack is
> not added. The review screen shows the note of the record. The text "Same
> as:" on the repo side shows the command with --project <name> for each
> marked project of a pack in the change list. No other mark gets the text.
> The undo of a pack that is only in the change list removes its record too. A
> deselect of a pack in the file removes its tools as today, and changes no
> record, as remove tool does (D7). A pack whose members are all selected
> already gets its record only with the CLI, because its select key is a
> deselect. The Mac TUI does not change.

> D11: No new field and no new contract version. data.plan.changes has the
> change of repo.toml with its note, and the part repo of describe --json
> already shows the project tables.

> D15: On the project of the root. The user ruled that the repository itself
> is a project. A pack of the whole repository, for example ci-github-actions
> or workspace-pnpm, goes on the [projects.<name>] table with folder = ".".
> When a repository has no such table, the prompt adds it with bootstrap
> config set repo.projects.<name>.folder . and then records the pack. <name>
> is the name that bootstrap detect --json proposes for the root. When it
> proposes no root project, <name> is the last part of the path of origin
> without .git, else the folder name of the main checkout, in lower case, with
> each other character than a to z and 0 to 9 changed to a hyphen, and with no
> double, first or last hyphen. When a project with another folder has that
> name, or no character stays, the prompt asks the user for the name. A
> repository that has a root project keeps its name. A root table that no tool
> lists in its projects changes no task.

> D16: The user approved each name. 25 packs get a new name, 36 packs keep
> theirs, and 7 packs are new: the tables of 08-pack-names.md. The label title
> of each pack is the shown name. The old names go, with no alias, so add pack
> with an old name is code 3 as each unknown pack. No migration step is
> necessary: no repository records a pack before this plan, and no repository
> of the user has an own pack that nests one (examined on 2026-12-27). base
> and the Mac packs do not change.

> D17: The user ruled: <tool>[-<type>] (<tech>). The shown name is the label
> title. The command name is the shown name with " (" changed to "-" and ")"
> removed, because a pack name cannot have a space: go-cli (bubbletea) is
> go-cli-bubbletea. The first part is the language, the tool or the purpose.
> <type> is the kind of program: cli, library, service, worker, webapp, app,
> agent or site. <tech> is the framework, the product or the target that makes
> the pack different. A pack with no such thing has no parentheses, for
> example rust-cli. Each part is lower case with hyphens. The convention is
> for the repo side, not for base, the Mac packs and the own packs of a
> repository. CLAUDE.md states it, and a test refuses a catalog pack that does
> not follow it.

> D18: The user ruled: "Flutter is always written in dart so name it flutter
> (mobile), so that there's scope to add more packs like flutter (desktop) and
> flutter (site)". So flutter-mobile has the member flutter, and its platforms
> are mobile, tablet and auto, with the os of each as today. desktop and its
> os go from the labels, because a later pack flutter (desktop) has them. An
> old pin dart-flutter of a project with the platform desktop gets
> flutter-mobile, and the prompt tells the user that no pack has the desktop
> now. The tool flutter is the same, so the project loses no file and no task.
> This plan does not add flutter (desktop) or flutter (site). The planned
> names of the section "The Flutter packs" of docs/design/packs.md change to
> these two.

> D19: The members and the labels of the table "The new packs" of
> 08-pack-names.md. Each uses only tools and choices that the catalog has.
> They add no skill, no tool, no value and no engine change: a skill holds the
> rules of the user, and the user gave none for these stacks.

> D20: From the caller, always: the user ruled that --project is mandatory. A
> tools instruction of docs/sync/vwf.md that adds a pack has the line project:
> <name>[, <name>] directly after its reason: line, and each pack of that
> instruction goes on each named project. An instruction with a tool and no
> pack has no such line. In an init block, a pack is in the list packs of its
> [projects.<name>] table, the form of repo.toml, and the agent runs add pack
> with --project <name> for it, after the table exists. The checks before each
> instruction stop with a message to the caller, and change nothing, for a
> pack with no project: line, for a project: line that names no
> [projects.<name>] table of the repository, for a project: line with no pack,
> and for a [packs.*] table in an init block. A pack of the whole repository
> names the root project (D15). The agent does not guess a project. For a
> tools instruction the caller commits, and not the agent, so one message can
> cause only one add pack command: the checks also stop for a message that has
> a pack and also a tool to add, a tool to remove, a plugins instruction, or a
> pack with another project: line. The message tells the caller to send the
> instructions one at a time and to commit between them. Instructions with
> only packs and with the same projects go in one command.

> D21: No. The rule stays, and it examines only the files that the plan
> writes. add pack now also writes repo.toml when it adds a record, so it
> stops with code 2 when repo.toml then has a change that is not committed.
> The second of two add pack commands stops today for the same reason, because
> the first one writes tools.toml. So the prompts of docs/sync/ write all the
> project tables first, commit them, and commit the result of each add pack
> before the next one. Packs with the same projects go in one command. This is
> for the prompts that a user runs and for an init instruction; a tools
> instruction has D20. The prompts commit only when the user agreed to
> commits; else they ask the user to commit and wait.

> D22: From the pins of .config/vwf.yaml, before item 4 of step 5 of
> docs/sync/stackgen.md removes them: a pin of projects.<name>
> (stack.template, stack.services, stack.deploy, cicd and stylesheet) gives
> the project <name>, and a pin of repo.stack gives the root project (D15). In
> a product with more than one repository, the pins are in the base
> repository, and projects.<name>.repo names the member that holds the
> project. A member of the type folder is a folder of the base repository, so
> its projects are projects of the base run. The base run adds no pack that
> only projects of a submodule or a sibling pin: it reports the pack, and the
> run in that member adds it. The run in a member reads the pins from
> .config/vwf.yaml of its base repository (the folder of repo.home), and uses
> only the pins of its own projects. So the members come before the base,
> which removes the pins. A pin and a project agree by their folder, not by
> their name. The name in repo.toml wins, then the name that detect --json
> proposes, then the name of the pin. When the folder of a pin is not known,
> the agent asks the user. The table of the bundles gives the pack of each
> pin. For a pack that no pin names, and when there is no such file, the agent
> asks the user for the project.

> D23: The window is accepted. The engines before this plan refuse --project
> and the key packs with code 2, and write nothing. docs/sync/index.md,
> docs/sync/vwf.md and docs/sync/stackgen.md have one line before the first
> use: add pack --project needs bootstrap 8.0.0 or newer (bootstrap
> --version), and with an older one the agent stops and tells the user to
> update it. 8.0.0 is the next version, because the last one is 7.1.1 and the
> release level is MAJOR. The line stays true after the release. The release
> is a step of the user, not of this plan.

## Edits

1. **`docs/design/bootstrap-config.md`** — the key `packs` of
   `[projects.<name>]`: its table row, its rules and its example.
2. **`docs/design/cli.md`** — the flag `--project` and that it is mandatory, the
   record,
   the guard of `config unset`, and the lists of code 2.
3. **`docs/design/packs.md`** — the record of a pack, when a sync reads the own
   packs, and the rule that a renamed or removed pack needs a migration step.
4. **`docs/sync/vwf.md`** — "Add", "Remove" and "The stack of a project": vwf
   lands a stack with `add pack <name> --project <project>`, reads the list with
   `config get repo.projects.<project>.packs`, and the labels with
   `catalog --json` and `describe --json`. A row for the removal of a record.
   "Instructions", the init block, "Before each instruction", "Init" and "Add":
   the `project:` line and the list `packs` of D20, with an example of each.
5. **`docs/sync/stackgen.md`** (step 5), **`docs/sync/index.md`** and
   **`docs/sync/packs/`** — use `--project` for each project of a pack.
6. **`README.md`** and **`CLAUDE.md`** — the command, the sentence about the
   record, and the new test cases. Do not edit the bootstrap section of
   `CLAUDE.md`.
7. **`docs/memory/decisions/2026-12-27-project-packs.md`** — the reversal of D1,
   with D2, D5 and their reasons.
8. **`docs/memory/gaps/2026-12-23-claude-plugins-retire-stackgen-parked.md`** —
   the Dependency item: the value exists, and vwf needs the first engine release
   that has it. Also correct each other passage that D2, D16 or D20 makes
   untrue: the command of "Land", the pack for `bun`, the packs with a new name,
   the place of the table of the old pin names, and the form of an instruction
   with a pack. The work of claude-plugins that the record names does not
   change.
9. **The names of the packs** — `08-pack-names.md` has the tables.
   - `CLAUDE.md`, "Change a shared file" — a new section "The name of a pack"
     directly before it: the convention of D17, with the examples
     `go-cli (bubbletea)`, `rust-cli` and `static-site (zola)`, the rule for the
     command name, and the name of the test (`TestPackNames`). Say that a new or
     renamed pack follows it, and that the user approves each new name. Also add
     the test to the list of the cases, and correct `typescript-effect` there.
   - `docs/design/packs.md` — "The stack packs": 68 packs, the convention, and
     the sentence about the names of the bundles. "The Flutter packs": only the
     later packs `flutter (desktop)` and `flutter (site)`.
   - `docs/sync/packs/stack-packs.md` — each row, the seven new rows, and each
     old name in the text. Tell when to propose each new pack: a `go.mod`, a
     `Cargo.toml` or a `pyproject.toml` with a program, a Zola `config.toml`, an
     apko config, and `.gitlab-ci.yml`.
   - `docs/sync/stackgen.md` — the column "Pack" of the table of the 62 bundles.
     The column "Bundle" keeps the old names.
   - `docs/sync/vwf.md` — the text about the old pins: a bundle has the pack
     that
     the table of `docs/sync/stackgen.md` gives. Remove the small table of the
     six names. Correct the other old names, also in the example.
   - `docs/sync/index.md`, `docs/sync/tools/` and `README.md` — each old name.
     The names of skills and of choices do not change.
10. **`docs/memory/decisions/2026-12-27-pack-names.md`** — D16, D17 and D18 with
    their reasons.
11. Run `vwf:docs-sync` over the delta of the run, and correct each passage that
    it names.

## Verification

- This search, which also finds a passage on two lines, names only files with a
  passage of the Mac side:

  ```bash
  git ls-files README.md docs/design docs/sync repo/packs.toml cli | xargs perl -0777 -ne 'print "$ARGV\n" if /keeps[\s\/#]+no[\s\/#]+record|no[\s\/#]+record[\s\/#]+of[\s\/#]+(a|the)[\s\/#]+pack/i'
  ```

- A search of `README.md`, `CLAUDE.md`, `docs/design` and `docs/sync` for each
  name of the column "Today" of `08-pack-names.md` finds only skills, choices,
  tools, files, the label `artifact`, and the bundles of stackgen.
- `mise x -- mise run code:lint --all` and
  `mise x -- mise run code:format --all` are green.

## Guardrails

- The passages of the Mac stay: `docs/design/mac.md` and `docs/setup/`.

## Commit

`docs: the packs of a project`
