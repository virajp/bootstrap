#!/usr/bin/env -S uv run --script
# PATHS build
# A test script of the library: an ignored path that a # PATHS line names is usable.

import os
import sys

sys.dont_write_bytecode = True
sys.path.insert(0, os.path.join(os.environ["BOOTSTRAP_CLONE"], "repo", "migrations"))
import _migrate  # noqa: E402

_migrate.write_text("build/out.txt", "new\n")
_migrate.finish()
