#!/usr/bin/env -S uv run --script
# PATHS proj
# A test script of the library: a Mac path with a .git part is refused, also below a # PATHS line.

import os
import sys

sys.dont_write_bytecode = True
sys.path.insert(0, os.path.join(os.environ["BOOTSTRAP_CLONE"], "repo", "migrations"))
import _migrate  # noqa: E402

_migrate.write_text("proj/.git/config", "x\n")
_migrate.finish()
