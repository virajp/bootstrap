# U12 — Review: the helpers, the engine and the tasks

## Scope

D15: one review unit over U1 to U11: the branch delta since the branch base.
Runnable code that each
consumer runs: `/code-review` and `/security-review` and the two reviewers.
Pay attention to: the run folders of D2 and D3 in each task (the root
fallback, no double run of a workspace member); `--upgrade` never takes a
new major (D4); a report never stops a task (D5); the scan of D7 runs after
each install step; each subprocess call takes an argument list, never a
shell string, also for a folder name with a space; the engine names no tool,
env or path (`TestEngineNamesNoTool`, D12 1); a reader output that is not of
the contract stops detect with code 2; a fake command in a test that could
pass for the wrong reason.
