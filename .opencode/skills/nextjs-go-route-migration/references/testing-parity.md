# Testing and Parity

A migration is not done when the Go handler "works". It is done when the HTTP contract still matches.

## Layer 1: business logic and handler tests

Keep handlers in `internal/api` so `go test ./internal/...` can reach them. Do not try to test files inside `app/**/[slug]` directly; Go's tooling rejects bracket import paths.

```go
func TestGetPost(t *testing.T) {
	srv := newTestServer(t)
	req := httptest.NewRequest(http.MethodGet, "/api/posts/hello", nil)
	req.SetPathValue("slug", "hello")
	rec := httptest.NewRecorder()

	GetPost(srv, rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}
```

`SetPathValue` is available in Go 1.22+. It replaces Next's `ParamValues` for unit tests.

Test at least:

- success for each method
- validation errors (400/422)
- auth errors (401)
- not found (404)
- conflict (409)
- pagination and filters
- drafts hidden from public listing
- cookies/headers if applicable
- HEAD/OPTIONS via integration, not unit tests

## Layer 1b: Postgres integration

If the production backend is Postgres, test it against a disposable database. Guard the test with `TEST_DATABASE_URL` so normal `go test ./internal/...` stays fast:

```go
dsn := os.Getenv("TEST_DATABASE_URL")
if dsn == "" {
	t.Skip("TEST_DATABASE_URL not set")
}
```

Run a container:

```bash
podman run --rm -d --name blog-pg \
  -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=blog \
  -p 5433:5432 docker.io/library/postgres:16-alpine

TEST_DATABASE_URL="postgres://postgres:postgres@127.0.0.1:5433/blog?sslmode=disable" \
  CGO_ENABLED=0 go test -count=1 ./internal/store -run TestPostgres
```

Test the same CRUD, filters, drafts, conflicts, and tag counts as SQLite. The tests should truncate tables; never point `TEST_DATABASE_URL` at production.

## Layer 2: production integration

Run the real Next.js server and hit the compiled Go route:

```bash
pnpm build
node scripts/smoke.mjs
```

To run the same smoke test against a disposable Postgres database:

```bash
SMOKE_DATABASE_URL="postgres://…/smoke_db?sslmode=require" pnpm test:smoke
```

A good smoke test covers:

- health
- list and detail
- 404
- invalid pagination/validation
- unauthorized write
- create with token
- admin listing with token
- patch
- tags
- RSS/streaming content type
- `OPTIONS` and `HEAD`
- delete
- 404 after delete

The server must work with Go removed from `PATH`:

```bash
env PATH="/usr/bin:/bin" node node_modules/next/dist/bin/next start
```

That proves the production build is self-contained.

## Layer 3: parity fixtures

Before deleting `route.ts`, capture responses for a request matrix. Store them as JSON fixtures:

```json
[
  {
    "name": "list",
    "method": "GET",
    "path": "/api/posts?limit=2",
    "status": 200
  },
  {
    "name": "create",
    "method": "POST",
    "path": "/api/posts",
    "headers": { "Authorization": "Bearer test" },
    "body": { "title": "Hello", "body": "World" },
    "status": 201,
    "ignore": ["id", "createdAt", "updatedAt"]
  }
]
```

Compare:

- status code
- content type
- normalized JSON (sorted keys, ignored volatile fields)
- cookies / `Set-Cookie` (if applicable)
- redirect location and status
- error code/message shape

Do not byte-compare JSON. `json.Encoder` adds a newline; key order may differ.

## Layer 4: load

If performance is the reason for migrating, measure it honestly:

- Warm up the server.
- Run 3+ times and report the median.
- Keep the payload and concurrency identical between TS and Go.
- Measure `req/s`, p50/p99 latency, and CPU/RSS if possible.
- State the machine, Go/Node versions, Next version, and whether the Go-based `next start` server is available.

A local microbenchmark is not a production capacity plan. Vercel's published numbers (81% less CPU, 4.3x throughput with the Go server) are useful context, not a guarantee for your app.

## Parity checklist

- [ ] Success status codes match.
- [ ] Error status codes and envelope match.
- [ ] Content types match.
- [ ] JSON field names and types match.
- [ ] Cookies and attributes match.
- [ ] Redirects match.
- [ ] Dynamic params match, including encoded slashes.
- [ ] Repeated query params match.
- [ ] Draft/permission behavior matches.
- [ ] `HEAD` and `OPTIONS` are tested.
- [ ] Request size limits are intentional.
- [ ] `next start` works without Go.
- [ ] No `route.ts` remains at the same URL.

## Useful commands

```bash
CGO_ENABLED=0 go test -count=1 ./internal/...
CGO_ENABLED=0 go vet ./internal/...
pnpm build
pnpm test:smoke
```
