#!/usr/bin/env bash
# The check's Go step: in each module of $GO_MODULES, with GOWORK=off, the gates in order (build,
# vet, gofmt, fix, tidy, test, lint), stopping at the first that fails; no gate writes. The base
# module's test gate also runs tooltest's own tests under -cover, once with tooltest instrumented
# and once alone, where nothing is, and in both a stand-in's stderr stays empty. Gate names given
# as arguments run only those gates, in the order given.
# See architecture/standards/go-elemental/principles/release-and-ci.md
set -eu
root=$(cd "$(dirname "$0")/../.." && pwd)
export GOWORK=off
gates=${*:-build vet gofmt fix tidy test lint}
for mod in $GO_MODULES; do
  echo "check: $mod"
  cd "$root/$mod"
  for gate in $gates; do
    case $gate in
      build) go build ./... ;;
      vet) go vet ./... ;;
      gofmt)
        unformatted=$(gofmt -l .)
        if [ -n "$unformatted" ]; then echo "gofmt: unformatted files:"; echo "$unformatted"; exit 1; fi
        ;;
      fix) go fix -diff ./... ;;
      tidy) go mod tidy -diff ;;
      test)
        go test -race ./...
        if [ "$mod" = . ]; then
          go test -cover ./internal/tooltest/...
          go test -cover ./internal/tooltest/test/
        fi
        ;;
      lint) golangci-lint run ./... ;;
      *) echo "FAIL: no Go gate named $gate" >&2; exit 2 ;;
    esac
  done
done
