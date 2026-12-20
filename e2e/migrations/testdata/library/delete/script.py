#!/usr/bin/env -S uv run --script
# A test script of the library: a delete needs the header or a manifest row of each file, else it prints an item.

import os
import sys

sys.dont_write_bytecode = True
sys.path.insert(0, os.path.join(os.environ["BOOTSTRAP_CLONE"], "repo", "migrations"))
import _migrate  # noqa: E402

_migrate.delete("own.txt", "L01-own", "own.txt has no header of bootstrap: delete it?")
_migrate.delete("synced.txt", "L02-synced", "q")
_migrate.delete("listed.json", "L03-listed", "q")
_migrate.delete("tasks", "L04-tasks", "q")
_migrate.delete("mixed", "L05-mixed", "mixed/ holds a file with no header: delete it?")
_migrate.delete("missing.txt", "L06-missing", "q")
_migrate.finish()
