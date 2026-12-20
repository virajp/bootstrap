#!/usr/bin/env -S uv run --script
# A test script of the library: retire refuses each other path.

import os
import sys

sys.dont_write_bytecode = True
sys.path.insert(0, os.path.join(os.environ["BOOTSTRAP_CLONE"], "repo", "migrations"))
import _migrate  # noqa: E402

_migrate.retire(".config/other.toml")
_migrate.finish()
