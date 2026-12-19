#!/usr/bin/env -S uv run --script
# A test script of the library: the case file git makes refs, a branch ahead of another and a branch upstream.

import os
import sys

sys.dont_write_bytecode = True
sys.path.insert(0, os.path.join(os.environ["BOOTSTRAP_CLONE"], "repo", "migrations"))
import _migrate  # noqa: E402

lines = [
  "head " + _migrate.git("rev-parse", "--abbrev-ref", "HEAD").strip(),
  "remotes " + " ".join(_migrate.git("branch", "--list", "-r", "--format=%(refname:short)").split()),
  "main ahead of develop " + str(len(_migrate.git("log", "--format=%s", "develop..main").splitlines())),
  "develop ahead of main " + str(len(_migrate.git("log", "--format=%s", "main..develop").splitlines())),
  "origin/main " + _migrate.git("log", "-1", "--format=%s", "origin/main").strip(),
  "remote " + _migrate.git("config", "--get", "branch.develop.remote").strip(),
  "merge " + _migrate.git("config", "--get", "branch.develop.merge").strip(),
]
_migrate.write_text("git.txt", "\n".join(lines) + "\n")
_migrate.finish()
