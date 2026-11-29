#!/usr/bin/env bash
# The check's sqlint step: the postgres module's tool, sqlint, holds its statements and migrations
# to postgres/sqlint.toml, with GOWORK=off, so it resolves the engine through the module's own
# requirements; it writes nothing.
# See docs/development.md
set -eu
cd "$(dirname "$0")/../../postgres"
export GOWORK=off
echo "check: sqlint"
go tool sqlint .
