DECISION 2026-12-06 ★4 | repo:bootstrap, the Python task and library files,
repo/packs.toml, repo/tools/python | no task header of repo/tools/ names
python, so each task runs on the Python of the mise config of the repository;
python is a required member of the base pack; the Mac tasks keep python="3" |
alt rejected: python="3" (a second Python next to a pin); a pin written by the
sync into each header; a mise config of python for all environments (needs a
new engine feature); python="3" kept in the exception tasks

# The tasks run on the Python of the repository

This decision replaces D1 of
[`2026-12-06-task-python-floor.md`](2026-12-06-task-python-floor.md) (the tools
line `python="3"`). The floor of 3.11, the check of the `python` tool and the
tests on each minor stay.

## The problem

A reviewer of a consumer found that `python="3"` uses the newest installed
Python 3, not the pin of the repository. A developer with 3.15 installed and a
pin of 3.14 ran the tasks on 3.15.

## The facts (tested 2026-12-06)

- A tool of the `# MISE tools` line replaces the tool of the mise config for
  that task. A task without `python` there gets the Python of the config:
  with a config pin of 3.12, the task ran on 3.12, also through
  `uv run --script`.
- Without `python` in the config, uv finds a Python outside the repository:
  on this Mac the global Python of mise (3.15).
- The sync writes the config only as `conf.d/<tool>/mise.<env>.toml`, which mise
  loads only when `MISE_ENV` includes `<env>`. A config for all environments
  needs a new engine feature.
- `python.uv_venv_auto = "create|source"` of the `python` tool does nothing
  without a `uv.lock`, so a repository with no Python code gets no `.venv`.

## The rulings

1. Remove `python` from the `# MISE tools` line of each task and library file
   of `repo/tools/` and of the own tasks of this repository, also of the
   exception tasks (`setup:configs`, `setup:precommit`, `code:precommit`,
   `git:merge:<branch>`, `setup:dprint`).
2. Make `python` a required member of the `base` pack. Keep its `envs`.
3. Without `MISE_ENV`, a task runs on the global Python of mise. The Mac `base`
   pack has `python` and `uv` as required tools, so each Mac with the Mac sync
   has one. The user accepted this, so the exception tasks need no
   `python="3"`. A machine without the Mac sync uses the Python that uv finds.
4. Do not change the Mac tasks: they have no repository config.
5. `TestTaskHeadersNamePython` refuses a task header of `repo/tools/` with
   `python`.
