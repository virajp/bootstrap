#!/bin/bash
# The CI entry of the repository.
export BOOTSTRAP_VERBOSE=1
echo "$BOOTSTRAP_CACHE"
mise run code:lint:60-bootstrap
