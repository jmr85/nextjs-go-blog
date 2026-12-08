# Deploying to Vercel with Postgres

This app uses:

- **SQLite locally** (zero setup).
- **Postgres in production/Vercel** because Vercel Functions have a read-only filesystem except `/tmp`, and `/tmp` is per-instance and ephemeral. A SQLite file cannot persist writes there.

The Go API chooses the backend automatically:

- If `DATABASE_URL` (or `POSTGRES_URL`, `POSTGRES_PRISMA_URL`, `POSTGRES_URL_NON_POOLING`) is set → Postgres.
- Otherwise → SQLite at `BLOG_DB_PATH`.

## 1. Create a Postgres database

Any hosted Postgres works. Common options:

- **Vercel Postgres / Neon** from the Vercel Marketplace.
- **Neon** directly.
- **Supabase** (use the pooled connection string).

### Neon CLI

This repository includes `neon.ts` and is linked with `.neon` locally:

```bash
neon config plan   # dry run
neon deploy        # apply neon.ts and pull DATABASE_URL into .env.local
```

`neon deploy` writes `DATABASE_URL` and `DATABASE_URL_UNPOOLED` to `.env.local`; the Go API uses the pooled `DATABASE_URL` automatically. Keep `.env.local` and `.neon` out of git. The Neon MCP server and skills are installed in the agent environment; verify them with `neon skills status --global`.

Copy a connection string compatible with `pgx`, for example:

```text
postgres://user:password@host:5432/dbname?sslmode=require
```

For pooled/serverless connections, use the pooled URL. The Go driver is configured with `QueryExecModeSimpleProtocol`, so it works with PgBouncer-style poolers that do not support session-wide prepared statements.

## 2. Import the project in Vercel

- Framework Preset: **Next.js**
- Root Directory: `./`
- Install Command: `pnpm install` (auto-detected from `pnpm-lock.yaml`)
- Build Command: leave it to `vercel.json`:

```json
{
  "$schema": "https://openapi.vercel.sh/vercel.json",
  "framework": "nextjs",
  "buildCommand": "go mod download && pnpm build"
}
```

Why the custom build command: Next.js compiles Go routes but **does not download Go modules**. `go mod download` must run before `next build`. Vercel reads the Go version from `go.mod` (`1.25.0`) and downloads/caches that toolchain.

## 3. Environment variables

Set these in **Project → Settings → Environment Variables** (Production and Preview as needed):

| Variable | Required | Value |
| --- | --- | --- |
| `DATABASE_URL` | yes | Postgres connection string |
| `BLOG_SITE_URL` | yes | `https://your-project.vercel.app` or custom domain |
| `BLOG_WRITE_TOKEN` | recommended | strong random token for writes |
| `BLOG_DB_PATH` | no | **do not set on Vercel** |

If the Vercel/Neon integration exposes `POSTGRES_URL` instead of `DATABASE_URL`, you can either:

- use `POSTGRES_URL` directly (the app reads it), or
- copy its value into `DATABASE_URL`.

Do not commit the connection string. `.env.local` is gitignored.

## 4. Deploy

Dashboard: **Deployments → Redeploy** after adding the env vars.

CLI:

```bash
npx vercel --prod
```

The first request that opens the Go store:

1. Creates the Postgres schema with `CREATE TABLE IF NOT EXISTS`.
2. Seeds the demo posts if the `posts` table is empty.
3. Uses a Postgres advisory lock so multiple cold starts do not seed twice.

## 5. Verify

```bash
curl -fsS https://your-project.vercel.app/api/health
```

Expected:

```json
{"status":"ok","runtime":"go","goVersion":"go1.25.0","database":"ok"}
```

Then:

- `GET /api/posts` returns the seed posts.
- `/admin` can create a post with the bearer token.
- Reload the page: the post persists.
- `/rss.xml` uses `BLOG_SITE_URL`.

## Troubleshooting

### 500 `store_unavailable`

The Go store could not open. Check:

- `DATABASE_URL` is set for the correct environment (Production vs Preview).
- The connection string includes `sslmode=require` if the provider requires TLS.
- The database allows connections from Vercel (IP allowlist/network policy).
- The pooled URL is the right one for serverless.

### `go: command not found` or Go build fails

- The project must use the Next.js framework preset and the Vercel Go runtime.
- Keep `go.mod` at the repository root.
- Keep `go.sum` committed.
- Ensure the build command is `go mod download && pnpm build`.
- Vercel reads the Go version from `go.mod`; if it is unsupported, lower the `go` directive and the dependency versions.

### Project name with a dot

There is a reported Vercel bug: a project slug containing `.` can fail while pushing the Go image to `vcr.vercel.app`. Use a project name without dots, e.g. `nextjs-go-blog`.

### Home page shows a Vercel login or 401

The blog's server components fetch the deployment's own `/api/...` endpoints. **Deployment Protection** can intercept that self-fetch on preview deployments. Options:

- Disable protection for the public production domain.
- Test on a public preview.
- Move the list/detail fetch to client components for protected previews.

### Seed did not run

Seeding only happens when `posts` is empty. If the database already has drafts, the seed is skipped. Truncate the tables in a disposable environment or insert content manually.

### Connection limits

Use the provider's pooled connection string. The Go store uses `pgx` with:

- `SetMaxOpenConns(5)`
- `SetMaxIdleConns(2)`
- `QueryExecModeSimpleProtocol`

### Schema changes

The app currently uses `CREATE TABLE IF NOT EXISTS`. For evolving schemas, add versioned migrations instead of changing the create statements in place.

## Local Postgres test

You can run a disposable Postgres with Podman/Docker:

```bash
podman run --rm -d --name blog-pg \
  -e POSTGRES_PASSWORD=postgres \
  -e POSTGRES_DB=blog \
  -p 5433:5432 \
  docker.io/library/postgres:16-alpine
```

Run the integration tests:

```bash
TEST_DATABASE_URL="postgres://postgres:postgres@127.0.0.1:5433/blog?sslmode=disable" \
  CGO_ENABLED=0 go test -count=1 ./internal/store -run TestPostgres
```

Run the full smoke test against a disposable database:

```bash
SMOKE_DATABASE_URL="postgres://postgres:postgres@127.0.0.1:5433/blog_smoke?sslmode=disable" \
  pnpm test:smoke
```

The integration tests truncate tables. Never point `TEST_DATABASE_URL` at production data.

## Limitations

- Vercel's Go runtime is **Beta** and Next.js `route.go` is **experimental**.
- The Go-based `next start` server (`--experimental-new-server`) is a self-hosting feature; it is not part of the Vercel deployment path.
- Choose a function region close to the database to reduce latency.
- Vercel Functions do not share process memory; all durable state must live in Postgres.
