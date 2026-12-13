# U6 — Review: the catalog parts, the engine and the test

## Scope

D10: one review unit after the last code unit, because the plan lands
runnable code, the Go engine and a bash check script.

The units U1 to U5: the git check script, the worktree template and the key
`core_branch_candidates` (U1); the removal of `compat`, the move of `Moved`,
the branch rules and the core branches of the engine (U2); the inventory
script and the kinds (U3); the optional pack `base` (U4); the test (U5). The
branch delta since the branch base. Watch for: a bash check script that
trusts its JSON input, a path of a version file that leaves the project
folder, an inventory script that the engine runs for an unselected tool
(D2), and a literal of a tool or a branch that escapes the test.
