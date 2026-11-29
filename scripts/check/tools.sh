#!/usr/bin/env bash
# The check's tools step: for each tool of $TOOLS, its own check under its mise.toml, then the
# third-party notices a release would pack for this machine, written to nowhere, stopping at the
# first that fails. It writes only the tools' build output.
# See docs/tool-builds.md
set -eu
root=$(cd "$(dirname "$0")/../.." && pwd)
case "$(uname -m)" in
  x86_64) rid=linux-x64 ;;
  aarch64) rid=linux-arm64 ;;
  *) echo "check: no runtime identifier for $(uname -m)"; exit 1 ;;
esac
for tool in $TOOLS; do
  echo "check: tools/$tool"
  mise -C "$root/tools/$tool" run check
  "$root/tools/notices.sh" "$tool" "$rid" >/dev/null
done
