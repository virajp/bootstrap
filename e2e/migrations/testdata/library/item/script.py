#!/usr/bin/env -S uv run --script
# A test script of the library: an item line has the keys in order, with no space, and the text as it is.

import os
import sys

sys.dont_write_bytecode = True
sys.path.insert(0, os.path.join(os.environ["BOOTSTRAP_CLONE"], "repo", "migrations"))
import _migrate  # noqa: E402

_migrate.item("L08-item", "a.toml", "Which value of x?", key="t.x", instruction="Write the answer with bootstrap toml set.")
_migrate.item("L09-plain", "b.txt", "Ünïcode question?")
_migrate.finish()
