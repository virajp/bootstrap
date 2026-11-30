# U3 — Review: the declared keys and the engine without fixed lists

## Scope

U1 and U2, the catalog declarations and the engine change: the branch delta
since the branch base. D11: the folder changes runnable Go code of the engine
and the catalog that it reads, so this review runs `/code-review` and
`/security-review` and the two reviewers. Pay attention to: the 14 ports of
today are each declared once (K1); each group of `own_tasks` in the task
files of `repo/tools/mise/tasks/` has a `dispatches` entry; no Go file of
`cli/internal/` keeps a task name, a group or a hint text outside tests;
`check` with no `BOOTSTRAP_CLONE` (D10).
