#!/usr/bin/env bash
# Both PR and manual jobs use this entry point. Pass the seed via the
# environment, never as shell code. Keep replay evidence out of the checkout.
set -euo pipefail
: "${MONKEY_SEARCH_CASES:?set the search size}" "${MONKEY_SEARCH_SEED:?set the seed}"
export MONKEY_SEARCH_DIR="${RUNNER_TEMP:?use a fresh evidence directory}/typed-search"
mkdir "$MONKEY_SEARCH_DIR"
go version > "$MONKEY_SEARCH_DIR/go.txt"
go test -count=1 -v -timeout=25m ./src/jit -run '^TestTypedSearch$' | tee "$MONKEY_SEARCH_DIR/run.log"
grep -q '^--- PASS: TestTypedSearch ' "$MONKEY_SEARCH_DIR/run.log"
