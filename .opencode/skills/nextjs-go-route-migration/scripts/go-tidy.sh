#!/usr/bin/env bash
set -euo pipefail

# go mod tidy cannot walk route directories with brackets such as [slug].
# If all third-party imports live under a library directory, tidy a clean copy
# of the module without app/ and copy the result back.

root="${1:-.}"
lib_dir="${LIB_DIR:-internal}"
cd "$root"

if [ ! -f go.mod ]; then
  echo "go.mod not found in $root" >&2
  exit 1
fi
if [ ! -d "$lib_dir" ]; then
  echo "library directory not found: $lib_dir" >&2
  exit 1
fi

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

cp go.mod "$tmp/"
[ -f go.sum ] && cp go.sum "$tmp/"
cp -R "$lib_dir" "$tmp/"

# Next re-adds this when the SDK is imported; its relative replace path does
# not exist in the temp directory.
if grep -q "next/go" "$tmp/go.mod"; then
  sed -i.bak '/next\/go/d' "$tmp/go.mod"
  rm -f "$tmp/go.mod.bak"
fi

(cd "$tmp" && go mod tidy)

cp "$tmp/go.mod" go.mod
if [ -f "$tmp/go.sum" ]; then
  cp "$tmp/go.sum" go.sum
fi

echo "Tidied go.mod/go.sum from a copy without app/ route directories."
