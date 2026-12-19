#!/usr/bin/env -S uv run --script
# A test script of the library: move moves a file into a new folder.

import os
import sys

sys.dont_write_bytecode = True
sys.path.insert(0, os.path.join(os.environ["BOOTSTRAP_CLONE"], "repo", "migrations"))
import _migrate  # noqa: E402

if os.path.exists(_migrate.path("a.txt")):
  _migrate.move("a.txt", "dir/b.txt")
_migrate.finish()
