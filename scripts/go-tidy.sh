#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

# Go cannot walk directories containing brackets, such as app/api/posts/[slug].
# All third-party imports live under internal/, so we can tidy a clean copy of
# the module without the app/ tree and copy the result back.
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

cp go.mod "$tmp/"
[ -f go.sum ] && cp go.sum "$tmp/"
cp -R internal "$tmp/"

# Next re-adds its local SDK requirement when it is actually imported.
if grep -q "next/go" "$tmp/go.mod"; then
  sed -i.bak '/next\/go/d' "$tmp/go.mod"
  rm -f "$tmp/go.mod.bak"
fi

(cd "$tmp" && go mod tidy)

cp "$tmp/go.mod" go.mod
[ -f "$tmp/go.sum" ] && cp "$tmp/go.sum" go.sum

echo "go.mod/go.sum tidied from a copy without bracket directories."
