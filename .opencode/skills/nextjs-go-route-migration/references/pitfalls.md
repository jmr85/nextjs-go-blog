# Pitfalls and Fixes

These are the failures that show up in real migrations.

## 1. `go mod tidy` fails on `[slug]`

**Symptom:**

```text
malformed import path ".../app/api/posts/[slug]": invalid char '['
```

**Cause:** Go cannot treat a bracket directory as an import path. `go mod tidy`, `go list ./...`, `go test ./...`, and `go vet ./...` all walk it.

**Fix:**

- Keep all third-party imports under `internal/`.
- Test `./internal/...`, not `./...`.
- Tidy a temp copy without `app/` (see `scripts/go-tidy.sh`).
- Use `go get package@version` to add dependencies.
- `go mod tidy -e` exits 0 and can tidy already-present requirements, but prints the warnings.

## 2. SQLite driver fails to build

**Symptom:** `mattn/go-sqlite3` fails with CGO errors during `next build`.

**Cause:** Next compiles Go with `CGO_ENABLED=0`.

**Fix:** Use `modernc.org/sqlite` (pure Go). Pin a version compatible with your Go toolchain.

## 3. Builds do not download modules

**Symptom:** CI fails with missing modules or `go.sum` entries.

**Cause:** Next only compiles; it does not run `go mod tidy` or download dependencies.

**Fix:**

```bash
go mod download
pnpm build
```

Commit `go.mod` and `go.sum`.

## 4. `route.ts` and `route.go` conflict

**Symptom:** Build error or unexpected route resolution.

**Cause:** A Go handler cannot share its URL with another Route Handler or page.

**Fix:** Delete/rename the TypeScript handler, or put the new implementation at a different URL and use `proxy.ts` to migrate traffic.

## 5. "But my route was static"

**Symptom:** `revalidate`, `dynamic`, or `generateStaticParams` has no effect.

**Cause:** Go routes always execute dynamically.

**Fix:** Accept dynamic execution, or keep the route in TypeScript. `output: 'export'` cannot include Go routes.

## 6. In-memory state diverges in dev

**Symptom:** One route sees a cache/state that another route does not.

**Cause:** `next dev` compiles/runs routes separately; production uses one process.

**Fix:** Do not rely on package-level mutable state. Use the database or an external store. Initialize shared resources once with `sync.Once`/a mutex and handle errors per request.

## 7. Global registrations collide in production

**Symptom:** `panic: http: multiple registrations for ...`, duplicate flag, duplicate metric.

**Cause:** All Go routes share one process and run package initialization.

**Fix:** Do not register on `http.DefaultServeMux`, define global flags, or register global metrics from a route package. Register once in an `internal/` package, or keep it per handler.

## 8. `ParamValues` is missing in tests

**Symptom:** `undefined: ParamValues` or a test that cannot compile outside Next.

**Cause:** Next generates the helper only in its build.

**Fix:** Prefer `r.PathValue("slug")` and put logic in `internal/`. For catch-all encoded-slash edge cases, integration-test through Next instead of unit-testing the generated helper.

## 9. Headers disappear

**Symptom:** A header is missing in the response.

**Cause:** It was set after `WriteHeader` or after the body write.

**Fix:** Set headers first. Remember `json.Encoder.Encode` writes the body and commits the status.

## 10. Error format changed

**Symptom:** The UI breaks on errors.

**Cause:** `http.Error` returns `text/plain`, while `NextResponse.json` returned JSON.

**Fix:** Use one JSON error envelope and a shared helper. Map domain errors (not found, conflict, validation) to stable codes.

## 11. HEAD / OPTIONS differences

**Symptom:** A client gets a different status/header than before.

**Cause:** Next implements `HEAD` as a `GET` fallback and `OPTIONS` with an `Allow` header automatically.

**Fix:** Document/test the behavior. Define `HEAD`/`OPTIONS` explicitly if you need custom semantics.

## 12. `MaxDuration` does not compile

**Symptom:** Build error in `route.go`.

**Cause:** `MaxDuration` is parsed statically; it must be a positive integer literal.

**Fix:**

```go
const MaxDuration = 30
```

Do not use `time.Duration`, arithmetic, function calls, or environment reads.

## 13. Environment variables are missing

**Symptom:** `os.Getenv` returns empty despite `next.config` env.

**Cause:** `next.config` inlining does not apply to Go.

**Fix:** Set real process environment variables in the runtime/platform.

## 14. Runtime file reads are missing in production

**Symptom:** A schema/seed/template file is not found after build.

**Cause:** Next does not trace runtime file reads from Go.

**Fix:** Use `go:embed`, or configure an absolute path on a persistent volume.

## 15. Auth.js cannot be called from Go

**Symptom:** You try to import/call `auth()` in Go.

**Cause:** It is a JavaScript API.

**Fix:** Validate a JWT/API key in Go, inject a trusted header from `proxy.ts`, or call an internal auth service. Strip client-supplied trusted headers.

## 16. WebSockets do not work

**Symptom:** Upgrade fails.

**Cause:** WebSocket upgrades and HTTP trailers are unsupported.

**Fix:** Keep the WebSocket in Node/TS, or use SSE/polling.

## 17. A panic kills the connection

**Symptom:** The client sees a connection reset instead of a 500.

**Cause:** A handler panic aborts the HTTP connection.

**Fix:** Wrap handlers with recovery. Only write a 500 if `WriteHeader` has not been called.

## 18. The `x-matched-path` header is a security boundary

**Symptom:** Adapter deployments route to the wrong Go output.

**Cause:** All Go outputs share one executable and the platform selects one via `x-matched-path`.

**Fix:** The platform must set it and remove any client-supplied value. With `next start`, Next handles this.

## 19. `--experimental-new-server` fails

**Symptom:**

```text
This build of Next.js is missing the Switchyard binary...
```

**Cause:** The npm package may not ship the Go server binary.

**Fix:** Use a build that includes it, build it from Next.js source with `NEXT_BUILD_SWITCHYARD=1`, or benchmark the normal `next start` path and cite the announced numbers separately.

## 20. JSON byte comparison fails

**Symptom:** Parity tests show a diff at the end of the body.

**Cause:** `json.Encoder` appends a newline; key order/whitespace may differ.

**Fix:** Parse and normalize JSON. Compare fields, not bytes.

## 21. Multiple `Set-Cookie` headers

**Symptom:** Only one cookie arrives.

**Cause:** `Header().Set` overwrites.

**Fix:** Use `Header().Add` for multiple `Set-Cookie` values.

## 22. SQLite `:memory:` is empty in another route

**Symptom:** A route sees no data.

**Cause:** Each SQLite `:memory:` connection/process is a separate database.

**Fix:** Use a file path with WAL.

## 23. Tags come back in a random order

**Symptom:** `GROUP_CONCAT` order changes.

**Cause:** SQLite does not guarantee `GROUP_CONCAT` order.

**Fix:** Sort tags in Go after splitting, or use an aggregate with an explicit `ORDER BY` (SQLite version-dependent).

## 24. `time.Time` scanning is surprising

**Symptom:** `unsupported Scan, storing driver.Value type string into type *time.Time`.

**Cause:** SQLite stores timestamps as text.

**Fix:** Scan into `string` and parse RFC3339, or use a driver-specific time type consistently.

## 25. CORS preflight is incomplete

**Symptom:** Browser preflight fails even though `OPTIONS` returns 204.

**Cause:** The automatic `OPTIONS` only sets `Allow`; it does not add CORS headers.

**Fix:** Define `OPTIONS` explicitly and set `Access-Control-Allow-*`, or configure CORS in `proxy.ts`/`next.config` headers.

## 26. `basePath` / rewrites change the URL

**Symptom:** The handler sees a different path than expected.

**Cause:** Go receives the final destination after routing, rewrites, `basePath`, and `proxy.ts`.

**Fix:** Use `r.URL`/`r.RequestURI`/`r.PathValue` for the final destination, not the original client URL.

## 27. Standalone output cannot find the database

**Symptom:** SQLite opens a different/empty DB after deploy.

**Cause:** Relative paths resolve from the process working directory.

**Fix:** Set an absolute `BLOG_DB_PATH` pointing at a persistent volume.

## 28. Build and runtime architectures differ

**Symptom:** Exec format error or missing binary.

**Cause:** The Go executable targets the build host.

**Fix:** Build and run on the same OS/architecture, or build in the same container image.

## 29. SQLite fails or loses writes on Vercel

**Symptom:** `store_unavailable`, `read-only file system`, or posts disappear after a cold start.

**Cause:** Vercel Functions have a read-only filesystem except `/tmp`; `/tmp` is per-instance and ephemeral.

**Fix:** Use a hosted Postgres (`pgx`) and set `DATABASE_URL`/`POSTGRES_URL`. Do not use SQLite on Vercel.

## 30. Vercel build fails on Go modules

**Symptom:** `missing go.sum entry`, `cannot find module`, or a Go build error on Vercel but not locally.

**Cause:** Next.js compiles Go but does not download modules.

**Fix:** Set the build command to `go mod download && pnpm build`, commit `go.sum`, and keep `go.mod` at the repo root.

## 31. Vercel project name contains a dot

**Symptom:** The Next build succeeds, then the Go image push fails with `NAME_INVALID` or an invalid project slug.

**Cause:** A reported Vercel bug with dots in project slugs for Go images.

**Fix:** Rename the Vercel project to a slug without dots, e.g. `nextjs-go-blog`.

## 32. Postgres prepared statement errors with a pooler

**Symptom:** `prepared statement ... does not exist` or errors with PgBouncer/Neon pooled connections.

**Cause:** Session-wide prepared statements are not supported by transaction pooling.

**Fix:** Use `pgx.ParseConfig`, set `DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol`, and open with `stdlib.OpenDB`.

## 33. Postgres seed runs twice

**Symptom:** Duplicate seed rows or a unique-constraint error during cold starts.

**Cause:** Multiple instances see an empty table and seed concurrently.

**Fix:** Take a transaction-scoped advisory lock (`pg_advisory_xact_lock`) before checking the count, and seed inside that transaction.

## 34. Postgres query fails on `?` placeholders

**Symptom:** `syntax error at or near "$1"` or a query that works in SQLite fails in Postgres.

**Cause:** SQLite uses `?`; Postgres uses `$1`, `$2`, …

**Fix:** Port placeholders, `GROUP_CONCAT` → `STRING_AGG`, `LIKE` → `ILIKE`, `LastInsertId` → `RETURNING id`, and `INTEGER` booleans → `BOOLEAN`.

## 35. Vercel home page returns a login page

**Symptom:** The deployment is protected and server components fetching `/api/...` receive Vercel Authentication.

**Cause:** Deployment Protection intercepts the self-fetch.

**Fix:** Disable protection for the public production domain, or move the fetch to the client for protected previews.

## 36. `go.mod` requires a newer Go than expected

**Symptom:** A contributor with Go 1.24 cannot build; `go.mod` says `go 1.25.0`.

**Cause:** A dependency (or a transitive test dependency) raised the Go floor.

**Fix:** Either install the version in `go.mod` (Vercel reads it) or pin older dependency versions. Document the real minimum, not just Next.js's minimum.
