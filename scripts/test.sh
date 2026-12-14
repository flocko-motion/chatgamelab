#!/bin/bash

# The whole test suite: schemaf's tests, then what they leave out.
#
#   1. ./schemaf.sh test: the freshness check of the generated files first (it
#      fails within seconds when they are stale), then the frontend (packages,
#      the playback-engine's bundle), go test ./go/... with schemaf's own
#      tests, and the frontend type check.
#   2. The engine: a module of its own, which ./go/... leaves out; among its
#      tests the headless playback-engine against the bundle built in 1.
#   3. The integration tests in testing/: each suite starts its own instance
#      of the platform through schemaf's test harness.
#
# A container runtime is all it needs besides Go and Node.
#
# Usage:
#   scripts/test.sh                    # Clean summary (default)
#   scripts/test.sh --verbose          # Full verbose output
#   scripts/test.sh -v                 # Full verbose output (short)

set -euo pipefail
cd "$(dirname "$0")/.."

GOTESTSUM="go run gotest.tools/gotestsum@latest"

VERBOSE=false
for arg in "$@"; do
    case "$arg" in
        --verbose|-v) VERBOSE=true ;;
    esac
done

# Pick format: CI gets collapsible groups, terminal gets compact output
if [[ -n "${CI:-}" ]]; then
    FORMAT="github-actions"
elif $VERBOSE; then
    FORMAT="standard-verbose"
else
    # Show dots for progress, then detailed failure summary at the end
    FORMAT="dots-v2"
fi

echo "🧪 schemaf tests (freshness, go/..., frontend types)..."
if $VERBOSE; then ./schemaf.sh test -v; else ./schemaf.sh test; fi

echo ""
echo "🧪 Engine tests..."
(cd go/engine && $GOTESTSUM --format "$FORMAT" --format-hide-empty-pkg -- ./...)

echo ""
echo "🧪 Integration tests..."
(cd testing && $GOTESTSUM --format "$FORMAT" --format-hide-empty-pkg -- -v ./...)
