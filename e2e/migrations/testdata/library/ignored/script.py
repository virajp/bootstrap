#!/usr/bin/env -S uv run --script
# A test script of the library: an ignored path that no # PATHS line names is refused.

import os
import sys

sys.dont_write_bytecode = True
sys.path.insert(0, os.path.join(os.environ["BOOTSTRAP_CLONE"], "repo", "migrations"))
import _migrate  # noqa: E402

_migrate.write_text("build/out.txt", "x\n")
_migrate.finish()
