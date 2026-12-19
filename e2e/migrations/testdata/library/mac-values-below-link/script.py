#!/usr/bin/env -S uv run --script
# A test script of the library: values() refuses a link below the values folder.

import os
import sys

sys.dont_write_bytecode = True
sys.path.insert(0, os.path.join(os.environ["BOOTSTRAP_CLONE"], "repo", "migrations"))
import _migrate  # noqa: E402

_migrate.write_text(_migrate.values("sub/a.txt"), "x\n")
_migrate.finish()
