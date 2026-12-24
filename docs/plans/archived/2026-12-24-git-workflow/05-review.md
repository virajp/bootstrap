# U5 — Review: the tasks that remove and push

## Ruling

> D27: One review unit after U4, because the plan ships code that deletes
> worktrees and branches and that pushes.

## Scope

The units U1, U2, U3 and U4: the branch delta since the branch base. Give
special
attention to these points:

- a path that removes a worktree, a branch or a submodule commit with no proof,
  or
  after a check that could not run;
- a name of a branch, a member or a path that starts with `-` or has a line
  break;
- the time between the last check and the removal;
- text on stdout that is not the JSON;
- a push that is not the push of D19 or D20 (`index.md`), and each use of
  `--force`;
- a sentence of the skill that does not agree with a task.
