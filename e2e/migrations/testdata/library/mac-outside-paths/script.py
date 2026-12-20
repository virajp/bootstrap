#!/usr/bin/env -S uv run --script
# PATHS .config/app
# A test script of the library: a Mac path outside the values folder and the # PATHS lines is refused.

import os
import sys

sys.dont_write_bytecode = True
sys.path.insert(0, os.path.join(os.environ["BOOTSTRAP_CLONE"], "repo", "migrations"))
import _migrate  # noqa: E402

_migrate.write_text(".zshrc", "new\n")
_migrate.finish()
