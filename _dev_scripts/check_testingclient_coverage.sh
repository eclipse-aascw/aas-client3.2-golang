#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
#
# SPDX-License-Identifier: MIT

# Check that the tests of every package of the testing client run it: fail if
# a package has no coverage from its own tests, apart from the packages below.
#
# Run it from anywhere in the repository:
#
#	bash _dev_scripts/check_testingclient_coverage.sh

set -euo pipefail

cd "$(dirname "$0")/.."

# The packages which only the tests of other packages run.
excluded=(
  # The command of go generate; the test of the generator checks its output.
  testingclient/concurrent/internal/generator/generate
  # Run by the generated tests of the concurrent packages, and by the tests of history.
  testingclient/concurrent/internal/tracking
  # Follows the asynchronous requests which the bulk operations of other
  # packages start; tested with them in testingclient/sequential (sequential_test.go).
  testingclient/sequential/asyncbulk
  # Run by the tests of every sequential package.
  testingclient/sequential/internal/effect
  # The fake servers of the tests of the sequential packages.
  testingclient/sequential/internal/effecttest
  # Plain forwarders to the testing client, without effect checks.
  testingclient/sequential/description
  testingclient/sequential/serialization
)

output=$(go test -cover ./testingclient/...)
untested=$(grep -F 'coverage: 0.0% of statements' <<<"$output" |
  awk '{ print ($1 == "ok" ? $2 : $1) }' |
  sed 's#^github.com/eclipse-aascw/aas-client3.2-golang/##' |
  grep -vxF -f <(printf '%s\n' "${excluded[@]}") || true)
if [[ -n "$untested" ]]; then
  echo "These packages have no coverage from their own tests:"
  printf '%s\n' "$untested"
  exit 1
fi
