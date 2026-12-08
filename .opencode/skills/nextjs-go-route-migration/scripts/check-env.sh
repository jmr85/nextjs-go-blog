#!/usr/bin/env bash
set -uo pipefail

failures=0
download_err="$(mktemp)"
build_err="$(mktemp)"
trap 'rm -f "$download_err" "$build_err"' EXIT

ok() { printf 'OK:   %s\n' "$*"; }
warn() { printf 'WARN: %s\n' "$*"; }
fail() { printf 'FAIL: %s\n' "$*"; failures=$((failures + 1)); }

echo "Next.js Go route environment check"
echo ""

if command -v go >/dev/null 2>&1; then
  go_version="$(go env GOVERSION 2>/dev/null || go version | awk '{print $3}')"
  go_major="$(printf '%s' "$go_version" | sed 's/^go//' | cut -d. -f1)"
  go_minor="$(printf '%s' "$go_version" | sed 's/^go//' | cut -d. -f2)"
  if [ "${go_major:-0}" -lt 1 ] || { [ "${go_major:-0}" -eq 1 ] && [ "${go_minor:-0}" -lt 24 ]; }; then
    fail "Go $go_version found; Next.js needs Go 1.24+"
  else
    ok "Go $go_version"
  fi
else
  fail "go not found on PATH; next dev/build cannot compile route.go"
fi

if command -v node >/dev/null 2>&1; then
  node_version="$(node -v | sed 's/^v//')"
  node_major="$(printf '%s' "$node_version" | cut -d. -f1)"
  node_minor="$(printf '%s' "$node_version" | cut -d. -f2)"
  if [ "${node_major:-0}" -lt 20 ] || { [ "${node_major:-0}" -eq 20 ] && [ "${node_minor:-0}" -lt 9 ]; }; then
    fail "Node $node_version found; Next.js 16 needs Node 20.9+"
  else
    ok "Node $node_version"
  fi
else
  fail "node not found on PATH"
fi

if [ -d node_modules/next ]; then
  next_version="$(node -p "require('./node_modules/next/package.json').version" 2>/dev/null || true)"
  ok "Next ${next_version:-unknown}"
else
  warn "node_modules/next not found; install dependencies first"
fi

if compgen -G "next.config.*" >/dev/null; then
  if grep -q "goRoutes" next.config.* 2>/dev/null; then
    ok "experimental.goRoutes is configured"
  else
    fail "experimental.goRoutes not found in next.config.*"
  fi
else
  warn "next.config.* not found"
fi

if [ -f go.mod ]; then
  ok "go.mod found: $(head -n 1 go.mod)"
  go_mod_version="$(awk '/^go /{print $2; exit}' go.mod)"
  if [ -n "$go_mod_version" ] && command -v go >/dev/null 2>&1; then
    gm_major="$(printf '%s' "$go_mod_version" | cut -d. -f1)"
    gm_minor="$(printf '%s' "$go_mod_version" | cut -d. -f2)"
    if [ "${go_major:-0}" -lt "${gm_major:-0}" ] || { [ "${go_major:-0}" -eq "${gm_major:-0}" ] && [ "${go_minor:-0}" -lt "${gm_minor:-0}" ]; }; then
      fail "go.mod requires Go $go_mod_version but local Go is $go_version"
    else
      ok "go.mod requires Go $go_mod_version"
    fi
  fi
  if [ "${SKIP_DOWNLOAD:-0}" != "1" ]; then
    if go mod download 2>"$download_err"; then
      ok "go mod download"
    else
      fail "go mod download failed (see $download_err)"
    fi
  else
    warn "skipping go mod download (SKIP_DOWNLOAD=1)"
  fi
else
  warn "no go.mod; shared Go packages require one"
fi

if [ -d internal ]; then
  if CGO_ENABLED=0 go build ./internal/... 2>"$build_err"; then
    ok "CGO_ENABLED=0 go build ./internal/..."
  else
    fail "CGO_ENABLED=0 go build ./internal/... failed (see $build_err)"
  fi
else
  warn "no internal/ package; all third-party imports should live there"
fi

if [ -n "${DATABASE_URL:-}" ] || [ -n "${POSTGRES_URL:-}" ]; then
  ok "Postgres backend configured"
else
  warn "no DATABASE_URL/POSTGRES_URL; SQLite will be used (fine locally, not on Vercel)"
fi

if [ -f vercel.json ]; then
  if grep -q "go mod download" vercel.json 2>/dev/null; then
    ok "vercel.json downloads Go modules before the build"
  else
    warn "vercel.json exists but does not run 'go mod download'"
  fi
else
  warn "no vercel.json; add one if deploying to Vercel"
fi

if [ -d app ] && find app -type d -name '*\[*' 2>/dev/null | grep -q .; then
  warn "bracket route directories found; use 'go test ./internal/...', never './...'"
fi

if command -v go >/dev/null 2>&1 && [ -d app ] && find app -type f -name 'route.go' 2>/dev/null | grep -q .; then
  ok "route.go files found under app/"
else
  warn "no route.go files found under app/"
fi

echo ""
if [ "$failures" -gt 0 ]; then
  printf '%s check(s) failed.\n' "$failures"
  exit 1
fi
echo "All checks passed."
