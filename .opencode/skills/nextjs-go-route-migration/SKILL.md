---
name: nextjs-go-route-migration
description: Migrate Next.js App Router route.ts handlers to experimental Go route.go handlers. Use when adding Go Route Handlers, converting TypeScript API routes to Go, enabling experimental.goRoutes, choosing JSON/SQLite/Postgres storage for Go routes, writing parity tests, or debugging Go route build/runtime issues such as CGO-disabled SQLite, bracket route directories, ParamValues, Vercel deployment, or Postgres pooling.
license: MIT
metadata:
  author: jmr85
  version: "1.0.0"
  category: framework
  tags: nextjs, go, route-handlers, migration, sqlite, turbopack
---

# Next.js Go Route Migration

You are migrating a Next.js App Router API from TypeScript (`route.ts`) to experimental Go Route Handlers (`route.go`) without changing the HTTP contract. Treat this as a contract-preserving port, not a rewrite.

## When to use this skill

Use it when the user wants to:

- Add a `route.go` handler to a Next.js 16.5+ app.
- Convert an existing `route.ts` handler to Go.
- Enable `experimental.goRoutes` and Turbopack.
- Choose JSON vs SQLite for a Go route.
- Write Go handler tests, parity tests, or a smoke test.
- Debug Go route build/runtime problems: CGO, `[slug]` directories, `ParamValues`, `MaxDuration`, `next start`, standalone output, or deployment.

Do **not** use it for:

- Edge-runtime routes.
- WebSockets or HTTP trailers.
- ISR, `generateStaticParams`, or `output: 'export'`.
- React rendering, Server Actions, or `page.tsx`/`layout.tsx` in Go.
- A full Next.js rewrite. This is a route-level migration.

## Required inputs

Before editing, establish:

1. The exact routes, methods, status codes, headers, cookies, and body shapes.
2. Auth mechanism and where it is enforced.
3. Data access layer (Prisma, Drizzle, raw SQL, external service).
4. Runtime requirements (Edge? streaming? WebSockets? static?).
5. Deployment target and whether it supports `runtime: 'go'`.
6. Go version on `PATH` (1.24+ is the Next.js minimum) and whether a Go module exists.

If any of these are unknown, inspect the code and the route handlers before proposing a migration.

## Golden rules

1. **Freeze the contract first.** Capture fixtures from the TypeScript route before deleting it.
2. **Keep `route.go` thin.** It should parse/forward and delegate to `internal/api`.
3. **All third-party Go imports go under `internal/`.** This keeps dependency resolution out of `[slug]` directories.
4. **Never run `go test ./...` or `go vet ./...` at the module root** if any route directory contains brackets. Use `./internal/...`.
5. **`route.ts` and `route.go` cannot share a URL.** Remove the TypeScript handler only after parity is green.
6. **Go routes are always dynamic.** Do not promise ISR, static export, or `generateStaticParams`.
7. **Assume one shared Go process in production.** Do not put request state in global variables.
8. **CGO is disabled.** Use pure-Go dependencies; for SQLite use `modernc.org/sqlite`, not `mattn/go-sqlite3`. For Vercel/serverless use Postgres (`pgx`), not SQLite.
9. **Builds do not download Go modules.** Run `go mod download` in CI and commit `go.sum`.
10. **Test `next start` without Go in `PATH`.** That is the production contract.

## Workflow

### 1. Audit

Run the audit script on the app:

```bash
node scripts/audit-routes.mjs app
```

Record methods, params, query usage, body parsing, cookies, redirects, streaming, auth, ORM imports, and unsupported runtime config. Use `references/when-not-to-migrate.md` if the route is a poor candidate.

### 2. Freeze the HTTP contract

Capture responses for a request matrix:

- success, validation error, unauthorized, not found, conflict
- repeated query params, encoded slashes in catch-all params
- cookies, redirects, HEAD, OPTIONS
- streaming or non-JSON content

Normalize JSON and ignore volatile fields (`id`, `createdAt`, `updatedAt`). Store fixtures next to the migration, not inside `app/`.

### 3. Enable the experiment

```ts
// next.config.ts
import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  experimental: { goRoutes: true },
};

export default nextConfig;
```

Require Turbopack and Go 1.24+. If the project has no Go module but needs shared packages, create one:

```bash
go mod init example.com/app
```

### 4. Lay out the code

```text
app/api/items/route.go          # thin wrapper
app/api/items/[slug]/route.go   # thin wrapper
internal/api/                   # handlers, validation, auth, errors
internal/store/                 # data access, schema, seed, tests
internal/httpx/                 # JSON/error helpers
```

`route.go` imports only `net/http` and your module. Everything else lives in `internal/`.

### 5. Implement the adapter

Use `r.PathValue("slug")`, `r.URL.Query()`, `http.MaxBytesReader`, `json.NewDecoder`, `r.Cookie`, `http.SetCookie`, `http.Redirect`, and `http.Flusher`. See `references/request-response-mapping.md` for the full table and examples.

Always set headers before `WriteHeader`. Use one error envelope across handlers. Add a panic-recovery wrapper that can only write a 500 if headers have not been sent.

### 6. Rebuild the data layer

If the route uses Prisma/Drizzle, reimplement the queries in Go or keep the route in TypeScript. For local/self-hosted SQLite, use `modernc.org/sqlite` with WAL and a busy timeout. For Vercel or any serverless platform, use Postgres (`pgx`) behind a `Repository` interface: the filesystem is read-only except ephemeral `/tmp`, so SQLite cannot persist. See `references/data-layer.md`.

### 7. Handle auth

Go cannot call Auth.js/NextAuth. Choose one:

- Validate a JWT/API key in Go.
- Inject a trusted header from `proxy.ts` and strip client-supplied values.
- Call an internal auth service.
- Use a bearer token for write endpoints.

If you use cookie auth for writes, add CSRF protection.

### 8. Test in layers

- Unit/handler tests in `internal/` with `httptest` and `SetPathValue`.
- Integration against the real Next.js server.
- Parity against the frozen fixtures.
- Load test if performance is the reason for migrating.

Run:

```bash
CGO_ENABLED=0 go test ./internal/...
pnpm build
node scripts/smoke.mjs
```

### 9. Remove the TypeScript route

Delete/rename `route.ts`, update imports and tests, verify there is no `page.tsx` at the same segment, then rebuild.

### 10. Validate production

- `next start` works with Go removed from `PATH`.
- `.next/server` contains the Go executable.
- `output: 'standalone'` copies it with permissions.
- The database path points to a persistent writable volume.
- Adapter/platform supports `runtime: 'go'`.
- Rollback path exists (git branch, feature flag, or versioned URL).

## Mapping table

| Next.js `route.ts` | Go `route.go` |
| --- | --- |
| `export async function GET(request: Request)` | `func GET(w http.ResponseWriter, r *http.Request)` |
| `const { id } = await params` | `r.PathValue("id")` |
| catch-all segments | `ParamValues(r, "slug")` (generated by Next) |
| `request.nextUrl.searchParams.get("q")` | `r.URL.Query().Get("q")` |
| `await request.json()` | `json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))` |
| `await request.formData()` | `r.ParseMultipartForm(...)` / `r.ParseForm()` |
| `request.headers.get("x")` | `r.Header.Get("x")` |
| `cookies()` | `r.Cookie()` / `http.SetCookie()` |
| `NextResponse.json(data, { status })` | headers + `WriteHeader` + `json.Encoder` |
| `NextResponse.redirect(url)` | `http.Redirect(w, r, url, status)` |
| `new Response(stream)` | `http.Flusher` + `r.Context().Done()` |
| `export const maxDuration = 30` | `const MaxDuration = 30` |
| `export const runtime = 'edge'` | unsupported |
| `export const revalidate = 60` | not applicable |
| `generateStaticParams` | not applicable |
| `after()` | no completion guarantee |
| Auth.js `auth()` | JWT/API key validation or trusted proxy header |
| Prisma/Drizzle | reimplement in Go |

## Validation gates

Do not call the migration complete until all of these pass:

```bash
pnpm lint
pnpm typecheck
CGO_ENABLED=0 go test ./internal/...
CGO_ENABLED=0 go vet ./internal/...
pnpm build
node scripts/smoke.mjs
```

If the production backend is Postgres, also run the guarded integration test against a disposable database:

```bash
TEST_DATABASE_URL="postgres://…/test_db?sslmode=disable" \
  CGO_ENABLED=0 go test -count=1 ./internal/store -run TestPostgres
```

Plus:

- `next start` without Go in `PATH`.
- Parity fixtures match (status, JSON shape, content type, cookies).
- `OPTIONS`/`HEAD` behavior is documented.
- No `route.ts` remains at the same URL.
- No new global mutable state in production.

## Reference map

- `references/route-go-api.md` — Next.js API details, requirements, process model, deployment.
- `references/request-response-mapping.md` — complete request/response table and examples.
- `references/data-layer.md` — SQLite pure-Go, JSON store, migrations, concurrency, tidy workaround.
- `references/testing-parity.md` — fixtures, `httptest`, integration, load testing.
- `references/deployment.md` — standalone, adapters, env, OS/arch, rollback.
- `references/pitfalls.md` — the failures that actually bite.
- `references/when-not-to-migrate.md` — decision matrix and scoring.

## Templates and scripts

- `templates/route.go.tmpl` — thin route wrapper.
- `templates/handler.go.tmpl` — handler with params, JSON, validation, errors.
- `templates/store.go.tmpl` — SQLite pure-Go open, pragmas, query.
- `templates/postgres_store.go.tmpl` — Postgres/pgx open, pooled config, query.
- `templates/schema_postgres.sql` — Postgres schema.
- `templates/handler_test.go.tmpl` — `httptest` + `SetPathValue`.
- `templates/next.config.ts.tmpl` — `goRoutes` config.
- `templates/schema.sql` — minimal posts/tags schema.
- `scripts/audit-routes.mjs` — inventory `route.ts` files and flag risks.
- `scripts/parity.mjs` — compare old/new endpoints against a manifest.
- `scripts/check-env.sh` — validate Go/Next/Turbopack prerequisites.
- `scripts/go-tidy.sh` — tidy a copy without bracket directories.
