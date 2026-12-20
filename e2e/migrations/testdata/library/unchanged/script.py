#!/usr/bin/env -S uv run --script
# A test script of the library: a write with the same content writes nothing (the file time stays); a new content is written.

import os
import sys

sys.dont_write_bytecode = True
sys.path.insert(0, os.path.join(os.environ["BOOTSTRAP_CLONE"], "repo", "migrations"))
import _migrate  # noqa: E402

_migrate.write_text("same.txt", "same\n")
_migrate.replace_text("same.txt", "absent", "x")
_migrate.toml_set("same.toml", "x", 1)
_migrate.toml_table("same.toml", "t")
_migrate.toml_delete("same.toml", "none")
_migrate.write_text("new/b.txt", "b\n")
_migrate.replace_text("edit.txt", "old", "new")
_migrate.toml_set("edit.toml", ["install", "a/b"], {"via": "formula"})
_migrate.toml_delete("edit.toml", "gone")
_migrate.finish()
