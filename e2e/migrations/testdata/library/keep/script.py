#!/usr/bin/env -S uv run --script
# A test script of the library: an item whose id is in [migrations] keep prints nothing.

import os
import sys

sys.dont_write_bytecode = True
sys.path.insert(0, os.path.join(os.environ["BOOTSTRAP_CLONE"], "repo", "migrations"))
import _migrate  # noqa: E402

_migrate.item("L07-kept", "a.txt", "Keep a.txt?")
_migrate.finish()
