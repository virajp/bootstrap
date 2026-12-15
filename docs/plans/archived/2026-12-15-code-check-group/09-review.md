# U9 — Review: the group and the gates

## Scope

> D16: Stated: one review unit U9 over U1 to U8, because the plan lands task
> scripts that each consumer runs. Execution teams; model opus.

This review covers U1 to U8: the branch delta since the branch base. Pay
attention to these points:

- Each subprocess call takes an argument list, never a shell string, also for a
  folder or file name with a space or a leading `-`.
- A gate never passes silently when its tool is declared and missing.
- The local `tsc` of `node_modules` comes from the repository only.
- The marker file of D5 is in a private temporary folder, and it is removed on
  each exit.
- A fake command in a test that can pass for the wrong reason.
