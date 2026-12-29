#!/usr/bin/env -S uv run --script
# A test script of the library: an item whose id is in BOOTSTRAP_KEEP or in [migrations] keep prints nothing.

import os
import sys

sys.dont_write_bytecode = True
sys.path.insert(0, os.path.join(os.environ["BOOTSTRAP_CLONE"], "repo", "migrations"))
import _migrate  # noqa: E402

_migrate.item("L07-kept", "a.txt", "Keep a.txt?")
_migrate.item("L07-file", "a.txt", "Keep a.txt too?")
_migrate.item("L07-open", "a.txt", "Is a.txt open?")
_migrate.finish()
