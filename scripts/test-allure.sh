#!/usr/bin/env bash
set -uo pipefail

cd "$(dirname "$0")/.."
rm -rf allure-results allure-report
mkdir -p allure-results

status=0

# E2E first: the Playwright Allure reporter writes its results to allure-results.
pnpm test:e2e || status=1

# JUnit results are added afterwards so the Playwright run cannot overwrite them.
pnpm test:go:junit || status=1
node scripts/smoke-junit.mjs || status=1

pnpm allure:generate || status=1
exit "$status"
