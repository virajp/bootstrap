#!/bin/bash
# The CI entry of the repository.
export SYNC_ENGINE_VERBOSE=1
echo "$SYNC_ENGINE_CACHE"
mise run code:lint:60-repo-sync
