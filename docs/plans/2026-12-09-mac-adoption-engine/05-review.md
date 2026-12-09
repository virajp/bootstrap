# U5 — Review: the picks, the overrides, the feature scripts and the rendered contributions

## Scope

U1, U2, U3 and U4: the branch delta since the branch base. D12: the folder
lands runnable Go code of the engine, so this review runs `/code-review` and
`/security-review` and the two reviewers. Pay attention to: the pick rule for
0, 1 and 2 or more candidates and a wrong pick (D1); a dotted choice key that
creates its tables (D2); the question of `mac detect --add` and its line with
`--yes` (D3); the string-to-table override only at `bootstrap.packages.<key>`
and `tools.<name>` (D5); a feature script that never stops the sync, the
exit codes 1 and 4, and `bootstrap_commit` (D7, D8, D9); a script runs only
for the picked tool and never on a dry run (D6); the render of a contribution
with the values of its own tool and `.packages` (D10); no tool, feature or
folder name in the engine (D11); a script path or a template string from the
catalog that reaches a shell.
