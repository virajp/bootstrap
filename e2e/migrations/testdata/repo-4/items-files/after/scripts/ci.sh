#!/bin/bash
mise x 'github:virajp/bootstrap[version_prefix="cli-v"]' -- bootstrap sync
mise run code:merge:main
