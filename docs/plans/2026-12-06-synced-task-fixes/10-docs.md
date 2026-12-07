# U10 — Docs

- **Read first:** the plan's `index.md` (facts) and the `decisions` of
  `index.json`; then each owned doc at the lines below.
- **Lazy-load:** `docs/sync/migrate.md` M68 and M69 (the item format).

## Ruling

D7: "Option 1, chosen by the user. A new flag # USAGE flag \"--trust\" ...
Without --trust and with no terminal, or after a no: the task creates the
worktree, does not run mise trust and does not run git:worktree:setup, prints
... the two commands mise -C <worktree> trust and mise run --cd
<worktree> git:worktree:setup ... and exits 0. --no-setup keeps its meaning:
with
consent, the trust runs and the setup does not. A new branch and a branch that
exists locally do not change." (full text in `index.json`)

D16: "Yes, M70: (1) git:worktree:create no longer trusts or sets up a branch
that exists only on origin without consent; a script or agent that relied on
it passes --trust, else it runs the two printed commands; (2)
code:sec:10-gitleaks redacts each secret in full; nothing to do. Plus its row
in the index table of migrate.md. The other fixes change no contract and need
no item."

D20 (docs): the task is marked `# MISE interactive=true`, so the question
works with or without the `raw` setting of mise; mention it where the docs
describe the question.

D23: "Chosen by the user: the consent of D7 stays for both steps, and the texts
describe it correctly. Without consent, the task does not run
git:worktree:setup and does not run mise trust, which leaves untrusted only a
config file that exists on that branch alone. The skip line tells the person
to review the branch before a mise command in the worktree (D7 text), because
mise already trusts the shared config paths. The task does not run mise trust
--ignore. The comment of the consent block in git-worktree-create.py, the docs
of U10 and M70 (D16) say this; no text claims that the skip keeps the whole
config untrusted. mise trust takes a config file, not a folder, so each printed
trust command is mise -C <worktree> trust, with the path quoted by
shlex.quote."

D19: "U10 owns them too: its owns gains docs/design/repo.md,
docs/design/mise.md and docs/sync/vwf.md, and its Edits name the passages."

D1 to D6, D8 to D11 as written in `index.json`.

## Edits

Run `/vwf:docs-sync` over the branch delta and apply its findings, every
`DOCS FALSIFIED:` line of U1 to U8, and these passages:

1. **`docs/sync/tools/git.md`** — the `git:worktree:create` row (line 106) and
   its section (about lines 160-180): the `--trust` flag, the question on a
   terminal, the skip without consent and the printed commands (D7), and what
   the
   consent guards, worded per D23.
   `git:pull`: the skip of a bad branch name and the git message after a
   FAILED line, with the tag clash and its two fixes (D5, D6). `git:tag`: the
   refusal of a name with a leading `-`, and the `--push` check against the
   branches of origin after a prune (D2, D3). `code:git-config`, where it
   names the command it runs (D1).
2. **`docs/sync/tools/gitleaks.md`** — where it names the redaction: each
   secret is redacted in full (D4).
3. **`docs/sync/tools/mise.md`** — the `git:worktree:list` row (line 130):
   the commands are quoted for the shell, and each git call has a 30 s
   timeout (D10, D11). The `gate_files.py` text (line 30, "The file sets of
   the gates" at lines 205-266, the glob sentence at line 296): a `]` right
   after `[`, `[!` or `[^` is a literal, and a pattern that does not compile
   stops with exit 2 (D9). `checks.py` (line 31) only if its text is now
   false (D8).
4. **`docs/sync/migrate.md`** — new item `## M70: …` after M69, in the format
   of M68 and M69, with the text of D16, and its row in "Find the items that
   apply". Also correct the M63 sentence on `--redact=50` only if it states a
   current fact (it is history: leave it as it is if it reads as history).
5. **`docs/sync/index.md`** — only if it lists the migrate items or names a
   behaviour above.
6. **`docs/design/repo.md`** (lines 373-387) — the `git:worktree:create`
   signature gets `--trust`, and the text on a branch from origin follows D7
   (D19).
7. **`docs/sync/vwf.md`** (line 95, "then trust and set it up") — a branch
   that exists only on origin is trusted and set up only with consent (D7,
   D19).
8. **`docs/design/mise.md`** (lines 728-733, the glob rule of gate patterns)
   — a `]` right after `[`, `[!` or `[^` is a literal, and a pattern that
   does not compile stops with exit 2 (D9, D19).
9. **`CLAUDE.md`** — section "Tests": add the new cases to the list of
   `e2e/repo/commands` (the git-config cases, the pull failure cases, the
   worktree cases of a branch from origin, the `git:worktree:list` cases) and
   of `e2e/repo/tasks` (the gitleaks redaction, the leading `]` of
   `gate_files`), and of `e2e/repo/pylib` (the untracked case of `checks`).
   Only the own text, never the bootstrap section at the top.

## Verification

- `grep -n 'M70' docs/sync/migrate.md` finds the item and its index row.
- `grep -n -- '--trust' docs/sync/tools/git.md` finds the flag.
- `grep -rn 'redact=50' docs/sync/tools` prints nothing.
- The unit gate: `mise x -- mise run code:format --all`.

## Guardrails

- Do not edit the bootstrap section at the top of `CLAUDE.md` (between its
  markers): the sync writes it.
- Do not edit an archived plan or a decision record.
- Do not edit code, a `tools.toml`, a task or a test.

## Commit

`docs: the fixes of the synced git, gitleaks and mise tasks`
