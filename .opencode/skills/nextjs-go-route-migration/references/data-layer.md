# Data Layer for Go Route Handlers

Next.js compiles Go routes with `CGO_ENABLED=0`. That single fact decides most of the data-layer design.

## SQLite: use a pure-Go driver

- `github.com/mattn/go-sqlite3` requires CGO. It will not compile in Next's Go pipeline.
- `modernc.org/sqlite` is pure Go and works with `CGO_ENABLED=0`.
- Pin a version compatible with your Go toolchain. `v1.40.0` requires Go 1.24; newer versions may require Go 1.25/1.26.

```go
import (
	"database/sql"

	_ "modernc.org/sqlite"
)

func Open(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	for _, pragma := range []string{
		"PRAGMA journal_mode=WAL;",
		"PRAGMA busy_timeout=5000;",
		"PRAGMA foreign_keys=ON;",
		"PRAGMA synchronous=NORMAL;",
	} {
		if _, err := db.Exec(pragma); err != nil {
			db.Close()
			return nil, err
		}
	}
	return db, nil
}
```

Why these pragmas:

- `WAL`: concurrent readers, one writer, better behavior with multiple `next dev` route processes.
- `busy_timeout`: waits instead of failing immediately on a lock.
- `foreign_keys`: SQLite disables FK enforcement by default.
- `synchronous=NORMAL`: a good durability/performance tradeoff with WAL for a small app.

`SetMaxOpenConns(1)` is the simplest way to avoid write contention in one process. For higher concurrency, use a larger pool plus a busy timeout and test it.

## Schema and migrations

Embed schema files so Next can trace them:

```go
//go:embed schema.sql
var schemaSQL string
```

```sql
CREATE TABLE IF NOT EXISTS posts (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    slug        TEXT NOT NULL UNIQUE,
    title       TEXT NOT NULL,
    excerpt     TEXT NOT NULL DEFAULT '',
    body        TEXT NOT NULL,
    published   INTEGER NOT NULL DEFAULT 0,
    created_at  TEXT NOT NULL,
    updated_at  TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS tags (
    id   INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS post_tags (
    post_id INTEGER NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
    tag_id  INTEGER NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
    PRIMARY KEY (post_id, tag_id)
);
```

For versioned migrations:

```go
var migrations = []string{
	`CREATE TABLE ...`,
	`ALTER TABLE ...`,
}

func migrate(db *sql.DB) error {
	var version int
	if err := db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	for i := version; i < len(migrations); i++ {
		if _, err := db.Exec(migrations[i]); err != nil {
			return err
		}
		if _, err := db.Exec(fmt.Sprintf("PRAGMA user_version = %d", i+1)); err != nil {
			return err
		}
	}
	return nil
}
```

Do not read SQL files at runtime; Next does not trace those reads. Use `go:embed`.

## Seeding

Seed only when the table is empty:

```go
var count int
if err := db.QueryRow("SELECT COUNT(*) FROM posts").Scan(&count); err != nil {
	return err
}
if count > 0 {
	return nil
}
```

Use a transaction. A failed seed should roll back completely.

You can keep seed content in Go (easier for raw markdown strings) or in an embedded JSON file. If you use JSON, `//go:embed seed.json` and `json.Unmarshal`.

## Upserting tags

```sql
INSERT INTO tags (name) VALUES (?) ON CONFLICT(name) DO NOTHING;
SELECT id FROM tags WHERE name = ?;
INSERT OR IGNORE INTO post_tags (post_id, tag_id) VALUES (?, ?);
```

Do this inside the same transaction as the post insert/update.

## Unique constraints

Detect a duplicate slug from the driver error. `modernc.org/sqlite` returns an error containing `UNIQUE constraint failed`. Map it to a domain error:

```go
var ErrConflict = errors.New("post already exists")

if strings.Contains(strings.ToLower(err.Error()), "unique constraint") {
	return ErrConflict
}
```

Do not leak the raw SQL error to the client.

## Process model and concurrency

- `next dev`: each Go route can run in its own process. In-memory caches are not shared.
- `next build`: all Go routes compile into one executable.
- `next start`: one process serves every Go route. Global state is shared.

Implications:

- Do not use `:memory:` SQLite if multiple processes need the same data.
- Use a file path with WAL, or an external database.
- Do not cache mutable data in package-level variables unless you can tolerate per-process divergence in dev.
- Remember that package `init()` runs at server startup in production; a failure affects all Go routes.

## JSON file alternative

A JSON file is fine for a read-mostly demo:

- Load into memory with a `sync.RWMutex`.
- Write atomically: write a temp file, `fsync` if needed, then rename.
- In `next dev`, multiple route processes can still overwrite each other. Use a file lock or move to SQLite if writes matter.
- Do not read the JSON at runtime unless it is embedded or the path is configured; Next does not trace runtime reads.

SQLite is the better default once you need concurrent writes, queries, or durability.

## Postgres for serverless/Vercel

Vercel Functions have a **read-only filesystem except `/tmp`**, and `/tmp` is per-instance and ephemeral. SQLite cannot persist writes there. Use Postgres when deploying to Vercel or any serverless platform.

Keep the handlers on an interface so the local SQLite path stays fast:

```go
type Repository interface {
	GetPost(ctx context.Context, slug string) (*Post, error)
	ListPosts(ctx context.Context, params ListParams) ([]Post, int, error)
	CreatePost(ctx context.Context, input PostInput) (*Post, error)
	UpdatePost(ctx context.Context, slug string, patch PostPatch) (*Post, error)
	DeletePost(ctx context.Context, slug string) error
	ListTags(ctx context.Context) ([]TagCount, error)
}
```

Choose the backend at startup:

- `DATABASE_URL` (or `POSTGRES_URL`) set → Postgres.
- Otherwise → SQLite.

### pgx

`github.com/jackc/pgx/v5` is pure Go and works with `CGO_ENABLED=0`.

```go
config, err := pgx.ParseConfig(dsn)
if err != nil {
	return err
}
// PgBouncer/Neon pooled connections do not support session-wide prepared statements.
config.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol

db := stdlib.OpenDB(*config)
db.SetMaxOpenConns(5)
db.SetMaxIdleConns(2)
db.SetConnMaxLifetime(5 * time.Minute)
```

Read the connection string from `DATABASE_URL`, then `POSTGRES_URL`, `POSTGRES_PRISMA_URL`, or `POSTGRES_URL_NON_POOLING`. Vercel Postgres/Neon integrations expose `POSTGRES_URL`.

### Dialect differences

| SQLite | Postgres |
| --- | --- |
| `?` placeholders | `$1`, `$2`, … |
| `INTEGER PRIMARY KEY AUTOINCREMENT` | `BIGSERIAL PRIMARY KEY` / identity |
| `TEXT` timestamps parsed in Go | `TIMESTAMPTZ` scanned into `time.Time` |
| `INTEGER` 0/1 booleans | `BOOLEAN` |
| `GROUP_CONCAT(t.name, '||')` | `STRING_AGG(t.name, '||')` |
| `LIKE` | `ILIKE` for case-insensitive search |
| `LastInsertId()` | `INSERT … RETURNING id` |
| `PRAGMA` statements | not needed |
| `INSERT … ON CONFLICT` | same, plus `ON CONFLICT DO NOTHING` |

`GROUP BY p.id` with the other `p.*` columns is valid in Postgres because `id` is the primary key.

### Schema and seed

Use `CREATE TABLE IF NOT EXISTS` on startup. For first-run seeding across cold starts, take a transaction-scoped advisory lock:

```go
tx, err := db.BeginTx(ctx, nil)
if err != nil {
	return err
}
defer tx.Rollback()

if _, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock($1)", seedLockID); err != nil {
	return err
}
var count int
if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM posts").Scan(&count); err != nil {
	return err
}
if count == 0 {
	// insert seed posts
}
return tx.Commit()
```

For evolving schemas, use versioned migrations instead of editing the create statements in place.

### Testing Postgres

Add an integration test guarded by an env var:

```go
dsn := os.Getenv("TEST_DATABASE_URL")
if dsn == "" {
	t.Skip("TEST_DATABASE_URL not set")
}
```

Run it against a disposable database:

```bash
podman run --rm -d --name blog-pg \
  -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=blog \
  -p 5433:5432 docker.io/library/postgres:16-alpine

TEST_DATABASE_URL="postgres://postgres:postgres@127.0.0.1:5433/blog?sslmode=disable" \
  CGO_ENABLED=0 go test -count=1 ./internal/store -run TestPostgres
```

The tests truncate tables. Never point `TEST_DATABASE_URL` at production data.

For the full HTTP smoke test:

```bash
SMOKE_DATABASE_URL="postgres://…/smoke_db?sslmode=require" pnpm test:smoke
```

### Vercel checklist

- Set `DATABASE_URL` (or `POSTGRES_URL`) in the project environment.
- Set `BLOG_SITE_URL` and `BLOG_WRITE_TOKEN`.
- Build command: `go mod download && pnpm build`.
- Do not set `BLOG_DB_PATH` on Vercel.
- Use a project name without dots.
- Choose a function region close to the database.
- Disable Deployment Protection for the public domain if server components self-fetch the API.

See `docs/vercel.md` in the reference implementation for the full guide.

## The `[slug]` tidy problem

`go mod tidy`, `go list ./...`, `go test ./...`, and `go vet ./...` fail when the module contains a directory like `app/api/posts/[slug]`:

```text
malformed import path ".../app/api/posts/[slug]": invalid char '['
```

Structural fix:

1. Put every third-party import under `internal/`.
2. Keep `route.go` wrappers dependent only on `net/http` and your own module.
3. Test `./internal/...`.
4. Tidy a clean copy: copy `go.mod`, `go.sum`, and `internal/` into a temp directory, run `go mod tidy`, copy the files back. See `scripts/go-tidy.sh`.
5. To add a dependency quickly, `go get package@version` works without walking the bracket directories.

`go mod tidy -e` exits 0 and can still tidy already-present requirements, but it prints the malformed-path warnings. Treat it as a fallback, not the primary workflow.

## Testing data access

Use a temp file database, not `:memory:`, if you want realistic multi-connection behavior:

```go
func newTestStore(t *testing.T) *Store {
	t.Helper()
	st, err := OpenWithOptions(filepath.Join(t.TempDir(), "test.db"), Options{Seed: false})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	return st
}
```

Test:

- create + duplicate conflict
- get + not found
- list filters, pagination, drafts
- update (including slug changes and tag replacement)
- delete + cascade
- tag counts
