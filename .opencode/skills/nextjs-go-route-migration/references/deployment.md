# Deployment and Operations

## Build and run

```bash
pnpm build
pnpm start
```

What happens:

- `next build` compiles all Go routes into one executable under `.next/server`.
- `next start` runs that executable. It does not need the Go toolchain.
- `output: 'standalone'` copies the executable with its permissions into `.next/standalone`.

Use `output: 'standalone'` when you want to relocate the build:

```ts
const nextConfig: NextConfig = {
  experimental: { goRoutes: true },
  output: "standalone",
};
```

Copy the complete `.next` output when moving a build on the same OS/architecture. Preserve executable permissions under `.next/server`.

## Platform constraints

- The Go build targets the **build host's** OS and architecture.
- CGO is disabled.
- Dependencies must already be in the module cache. Run `go mod download` before `next build` in CI.
- Cross-compilation is not supported.
- Build and deploy on the same platform, or use the same container image for both stages.
- Adapters need a `runtime: 'go'` output type. The native adapter contract is still experimental.
- Adapter platforms must set `x-matched-path` and strip any client-supplied value; otherwise a client could select another compiled Go output.

## Environment variables

Go handlers read the process environment. `next.config` env inlining does not apply.

| Variable | Purpose |
| --- | --- |
| `BLOG_DB_PATH` | SQLite file path. Use an absolute path in production. |
| `BLOG_WRITE_TOKEN` | Bearer token for writes. Empty disables the guard. |
| `BLOG_SITE_URL` | Public URL for RSS and absolute metadata. |

Do not put secrets in `NEXT_PUBLIC_*`; they are exposed to the browser.

## SQLite persistence

SQLite needs a persistent, writable filesystem:

- Use a volume or bind mount.
- Back up the `.db` file and its WAL/SHM siblings, or use SQLite's backup API.
- Do not use `:memory:` if more than one process needs the data.
- In `next dev`, each Go route may run in its own process; a file DB keeps them consistent.
- On serverless with ephemeral storage, SQLite writes disappear. Use a volume/VPS, or swap the store for Postgres/Turso.

A simple health check:

```bash
curl -fsS https://example.com/api/health
```

Return `503` when the database ping fails.

## Observability

- Use `log/slog` for structured logs.
- Log method, path, status, duration, and a request ID if you have one.
- Do not log tokens, cookies, or request bodies with secrets.
- Add panic recovery that writes a 500 only if no headers were sent.
- Export metrics from a shared package initialized once, not per route.

A panic in a handler aborts the HTTP connection by default. Recovery is your responsibility.

## Security

- Strip client-supplied `x-matched-path` at the platform boundary.
- Strip any trusted auth headers (e.g. `x-user-id`) before injecting your own.
- Use constant-time comparison for tokens.
- Set `HttpOnly`, `Secure`, and `SameSite` on cookies.
- Add CSRF protection if cookie auth protects writes.
- Limit request bodies with `http.MaxBytesReader`.
- Validate slugs, tags, and pagination server-side.
- Do not return raw SQL/driver errors.

## Rollback

`route.ts` and `route.go` cannot share a URL, so plan the rollback before deleting the TypeScript handler:

1. Keep the TypeScript implementation on a branch or tag.
2. Or keep it at a versioned URL (`/api/v1/...`) until the Go route is stable.
3. Or use `proxy.ts` to canary a subset of traffic to the Go route.
4. Revert the route file and rebuild if needed.

A feature flag inside `proxy.ts` can rewrite to a new path while both implementations exist.

## Benchmark caveat

The Next.js 16.5 blog announces a Go-based `next start` server with:

```bash
next start --experimental-new-server
```

Some npm builds do not ship the Switchyard binary. In that case the command fails with a message about `switchyard-linux-amd64`. You would need a build that includes it, or build it from the Next.js source with `NEXT_BUILD_SWITCHYARD=1`.

Do not promise the 4.3x throughput / -59% p99 numbers unless you can run that server. The normal `next start` path still routes through Node, but the Go handler itself runs compiled.

## Deployment checklist

- [ ] `pnpm build` passes with Go on `PATH`.
- [ ] `next start` works with Go removed from `PATH`.
- [ ] `go mod download` runs in CI before the build.
- [ ] `go.sum` is committed.
- [ ] `BLOG_DB_PATH` points to a persistent volume.
- [ ] `BLOG_WRITE_TOKEN` is set in production.
- [ ] `/api/health` returns 200.
- [ ] Logs do not contain tokens or secrets.
- [ ] Panic recovery is installed.
- [ ] Adapter supports `runtime: 'go'` (if applicable).
- [ ] Rollback path is documented.
