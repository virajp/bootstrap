# U3 — Review: the new keys and their readers

## Scope

U1 and U2, the engine change and its tests: the branch delta since the branch
base. D11: the folder lands runnable Go code of the engine in
`cli/internal/`, so this review runs `/code-review` and `/security-review`
and the two reviewers. Pay attention to: each fallback gives today's output
byte for byte when no tool declares a key (D8); the path checks of
`dispatches` and `tasks_root` (D15), so a declared value never resolves
outside the task root or the repository; `part_pattern` compiled once and
never from a consumer file; `contract` with no cached clone.
