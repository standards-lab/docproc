#!/usr/bin/env bash
# The check's lints step, at the repository root: shellcheck over every committed shell script and
# file task, actionlint over the workflows, the release workflow's tag-routing test, then
# lint-context and lint-references. Every lint runs even when one fails, and the step fails if any
# does; a lint missing from PATH fails it too.
# See architecture/standards/go-elemental/principles/release-and-ci.md
set -u
cd "$(dirname "$0")/../.." || exit
fail=0
run_lint() {
  if ! command -v "$1" >/dev/null; then
    echo "FAIL: $1 is not on PATH; run mise install" >&2
    fail=1
  elif ! "$@"; then
    fail=1
  fi
}
mapfile -t scripts < <(git ls-files '*.sh' mise-tasks .agent/mise-tasks 'tools/*/mise-tasks/*')
run_lint shellcheck "${scripts[@]}"
run_lint actionlint
scripts/release-tag-test.sh || fail=1
run_lint lint-context
run_lint lint-references
exit "$fail"
