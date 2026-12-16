#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."
mkdir -p allure-results

CGO_ENABLED=0 go run gotest.tools/gotestsum@v1.13.0 \
  --format testname \
  --junitfile allure-results/junit-go.xml \
  -- -count=1 ./internal/...
