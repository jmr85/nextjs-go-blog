package store

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/stdlib"
)

//go:embed schema_postgres.sql
var postgresSchemaSQL string

// Advisory locks serialize first-run schema creation and seeding across
// serverless instances. Both values fit in int64.
const (
	schemaAdvisoryLock int64 = 0x736368656d61 // "schema"
	seedAdvisoryLock   int64 = 0x6e657874     // "next"
)

// Postgres is the production backend used when DATABASE_URL is configured.
type Postgres struct {
	db *sql.DB
}

// OpenPostgres opens Postgres and seeds the demo posts when the table is empty.
func OpenPostgres(dsn string) (*Postgres, error) {
	return OpenPostgresWithOptions(dsn, Options{Seed: true})
}

// OpenPostgresWithOptions opens Postgres with explicit options.
func OpenPostgresWithOptions(dsn string, opts Options) (*Postgres, error) {
	if strings.TrimSpace(dsn) == "" {
		return nil, errors.New("postgres dsn is empty")
	}

	config, err := pgx.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse postgres dsn: %w", err)
	}
	// Works with PgBouncer/Neon pooled connections, which do not support
	// session-wide prepared statements.
	config.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol

	db := stdlib.OpenDB(*config)
	db.SetMaxOpenConns(5)
	db.SetMaxIdleConns(2)
	db.SetConnMaxLifetime(5 * time.Minute)

	openCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := db.PingContext(openCtx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	// CREATE TABLE IF NOT EXISTS can still race under concurrent cold starts;
	// serialize schema creation with a transaction-scoped advisory lock.
	schemaTx, err := db.BeginTx(openCtx, nil)
	if err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("begin postgres schema: %w", err)
	}
	if _, err := schemaTx.ExecContext(openCtx, "SELECT pg_advisory_xact_lock($1)", schemaAdvisoryLock); err != nil {
		_ = schemaTx.Rollback()
		_ = db.Close()
		return nil, fmt.Errorf("acquire schema lock: %w", err)
	}
	if _, err := schemaTx.ExecContext(openCtx, postgresSchemaSQL); err != nil {
		_ = schemaTx.Rollback()
		_ = db.Close()
		return nil, fmt.Errorf("apply postgres schema: %w", err)
	}
	if err := schemaTx.Commit(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("commit postgres schema: %w", err)
	}

	store := &Postgres{db: db}
	if opts.Seed {
		seedCtx, cancelSeed := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancelSeed()
		if err := store.seed(seedCtx); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("seed postgres: %w", err)
		}
	}
	return store, nil
}

// Close closes the underlying database.
func (p *Postgres) Close() error {
	return p.db.Close()
}

// Ping verifies the database is reachable.
func (p *Postgres) Ping(ctx context.Context) error {
	return p.db.PingContext(ctx)
}

const postSelectPG = `
	SELECT p.id, p.slug, p.title, p.excerpt, p.body, p.published,
	       p.created_at, p.updated_at,
	       COALESCE(STRING_AGG(t.name, '||'), '') AS tag_list
	FROM posts p
	LEFT JOIN post_tags pt ON pt.post_id = p.id
	LEFT JOIN tags t ON t.id = pt.tag_id
`

func scanPostPG(row rowScanner) (*Post, error) {
	var (
		post    Post
		created time.Time
		updated time.Time
		tagList string
	)
	if err := row.Scan(
		&post.ID,
		&post.Slug,
		&post.Title,
		&post.Excerpt,
		&post.Body,
		&post.Published,
		&created,
		&updated,
		&tagList,
	); err != nil {
		return nil, err
	}
	post.CreatedAt = created.UTC()
	post.UpdatedAt = updated.UTC()
	post.Tags = splitTags(tagList)
	return &post, nil
}

// GetPost returns a post by slug.
func (p *Postgres) GetPost(ctx context.Context, slug string) (*Post, error) {
	row := p.db.QueryRowContext(ctx, postSelectPG+" WHERE p.slug = $1 GROUP BY p.id", slug)
	post, err := scanPostPG(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get post: %w", err)
	}
	return post, nil
}

// ListPosts returns a page of posts plus the total matching count.
func (p *Postgres) ListPosts(ctx context.Context, params ListParams) ([]Post, int, error) {
	if params.Limit <= 0 {
		params.Limit = 20
	}
	if params.Limit > 100 {
		params.Limit = 100
	}
	if params.Offset < 0 {
		params.Offset = 0
	}

	where := make([]string, 0, 3)
	args := make([]any, 0, 4)
	argN := 1

	if !params.IncludeDrafts {
		where = append(where, "p.published = TRUE")
	}
	if query := strings.TrimSpace(params.Query); query != "" {
		where = append(where, fmt.Sprintf(
			`(p.title ILIKE $%d ESCAPE '\' OR p.excerpt ILIKE $%d ESCAPE '\' OR p.body ILIKE $%d ESCAPE '\')`,
			argN, argN+1, argN+2,
		))
		like := "%" + escapeLike(query) + "%"
		args = append(args, like, like, like)
		argN += 3
	}
	if tag := strings.TrimSpace(params.Tag); tag != "" {
		where = append(where, fmt.Sprintf(`EXISTS (
			SELECT 1 FROM post_tags pt2
			JOIN tags t2 ON t2.id = pt2.tag_id
			WHERE pt2.post_id = p.id AND t2.name = $%d
		)`, argN))
		args = append(args, strings.ToLower(tag))
		argN++
	}

	whereSQL := ""
	if len(where) > 0 {
		whereSQL = " WHERE " + strings.Join(where, " AND ")
	}

	var total int
	if err := p.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM posts p"+whereSQL, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count posts: %w", err)
	}

	query := postSelectPG + whereSQL + fmt.Sprintf(`
		GROUP BY p.id
		ORDER BY p.created_at DESC
		LIMIT $%d OFFSET $%d`, argN, argN+1)
	listArgs := append(append([]any{}, args...), params.Limit, params.Offset)

	rows, err := p.db.QueryContext(ctx, query, listArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("list posts: %w", err)
	}
	defer rows.Close()

	posts := make([]Post, 0, params.Limit)
	for rows.Next() {
		post, err := scanPostPG(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan post: %w", err)
		}
		posts = append(posts, *post)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate posts: %w", err)
	}
	return posts, total, nil
}

// CreatePost inserts a post and its tags atomically.
func (p *Postgres) CreatePost(ctx context.Context, input PostInput) (*Post, error) {
	now := time.Now().UTC().Truncate(time.Second)

	tx, err := p.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin create post: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := insertPostTxPG(ctx, tx, input, now, now); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit create post: %w", err)
	}
	return p.GetPost(ctx, input.Slug)
}

// UpdatePost applies a partial update and returns the fresh post.
func (p *Postgres) UpdatePost(ctx context.Context, slug string, patch PostPatch) (*Post, error) {
	now := time.Now().UTC().Truncate(time.Second)

	tx, err := p.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin update post: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var postID int64
	if err := tx.QueryRowContext(ctx, "SELECT id FROM posts WHERE slug = $1", slug).Scan(&postID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("find post to update: %w", err)
	}

	sets := []string{"updated_at = $1"}
	args := []any{now}
	argN := 2

	if patch.Title != nil {
		sets = append(sets, fmt.Sprintf("title = $%d", argN))
		args = append(args, *patch.Title)
		argN++
	}
	if patch.Slug != nil {
		sets = append(sets, fmt.Sprintf("slug = $%d", argN))
		args = append(args, *patch.Slug)
		argN++
	}
	if patch.Excerpt != nil {
		sets = append(sets, fmt.Sprintf("excerpt = $%d", argN))
		args = append(args, *patch.Excerpt)
		argN++
	}
	if patch.Body != nil {
		sets = append(sets, fmt.Sprintf("body = $%d", argN))
		args = append(args, *patch.Body)
		argN++
	}
	if patch.Published != nil {
		sets = append(sets, fmt.Sprintf("published = $%d", argN))
		args = append(args, *patch.Published)
		argN++
	}

	args = append(args, slug)
	if _, err := tx.ExecContext(ctx,
		"UPDATE posts SET "+strings.Join(sets, ", ")+fmt.Sprintf(" WHERE slug = $%d", argN),
		args...,
	); err != nil {
		if isPGUniqueViolation(err) {
			return nil, ErrConflict
		}
		return nil, fmt.Errorf("update post: %w", err)
	}

	if patch.Tags != nil {
		if _, err := tx.ExecContext(ctx, "DELETE FROM post_tags WHERE post_id = $1", postID); err != nil {
			return nil, fmt.Errorf("clear post tags: %w", err)
		}
		if err := syncTagsTxPG(ctx, tx, postID, *patch.Tags); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit update post: %w", err)
	}

	nextSlug := slug
	if patch.Slug != nil {
		nextSlug = *patch.Slug
	}
	return p.GetPost(ctx, nextSlug)
}

// DeletePost removes a post by slug. Related post_tags rows cascade.
func (p *Postgres) DeletePost(ctx context.Context, slug string) error {
	result, err := p.db.ExecContext(ctx, "DELETE FROM posts WHERE slug = $1", slug)
	if err != nil {
		return fmt.Errorf("delete post: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete post rows: %w", err)
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// ListTags returns tag usage counts.
func (p *Postgres) ListTags(ctx context.Context) ([]TagCount, error) {
	rows, err := p.db.QueryContext(ctx, `
		SELECT t.name, COUNT(pt.post_id) AS uses
		FROM tags t
		JOIN post_tags pt ON pt.tag_id = t.id
		GROUP BY t.id, t.name
		ORDER BY uses DESC, t.name ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("list tags: %w", err)
	}
	defer rows.Close()

	tags := []TagCount{}
	for rows.Next() {
		var tag TagCount
		if err := rows.Scan(&tag.Name, &tag.Count); err != nil {
			return nil, fmt.Errorf("scan tag: %w", err)
		}
		tags = append(tags, tag)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate tags: %w", err)
	}
	return tags, nil
}

func insertPostTxPG(ctx context.Context, tx *sql.Tx, input PostInput, createdAt, updatedAt time.Time) (int64, error) {
	var postID int64
	err := tx.QueryRowContext(ctx, `
		INSERT INTO posts (slug, title, excerpt, body, published, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`,
		input.Slug,
		input.Title,
		input.Excerpt,
		input.Body,
		input.Published,
		createdAt.UTC(),
		updatedAt.UTC(),
	).Scan(&postID)
	if err != nil {
		if isPGUniqueViolation(err) {
			return 0, ErrConflict
		}
		return 0, fmt.Errorf("insert post: %w", err)
	}

	if err := syncTagsTxPG(ctx, tx, postID, input.Tags); err != nil {
		return 0, err
	}
	return postID, nil
}

func syncTagsTxPG(ctx context.Context, tx *sql.Tx, postID int64, tags []string) error {
	for _, tag := range tags {
		tag = strings.ToLower(strings.TrimSpace(tag))
		if tag == "" {
			continue
		}
		if _, err := tx.ExecContext(ctx,
			"INSERT INTO tags (name) VALUES ($1) ON CONFLICT (name) DO NOTHING",
			tag,
		); err != nil {
			return fmt.Errorf("upsert tag: %w", err)
		}

		var tagID int64
		if err := tx.QueryRowContext(ctx, "SELECT id FROM tags WHERE name = $1", tag).Scan(&tagID); err != nil {
			return fmt.Errorf("read tag id: %w", err)
		}
		if _, err := tx.ExecContext(ctx,
			"INSERT INTO post_tags (post_id, tag_id) VALUES ($1, $2) ON CONFLICT DO NOTHING",
			postID, tagID,
		); err != nil {
			return fmt.Errorf("link tag: %w", err)
		}
	}
	return nil
}

func (p *Postgres) seed(ctx context.Context) error {
	tx, err := p.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin seed: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock($1)", seedAdvisoryLock); err != nil {
		return fmt.Errorf("acquire seed lock: %w", err)
	}

	var count int
	if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM posts").Scan(&count); err != nil {
		return fmt.Errorf("count existing posts: %w", err)
	}
	if count > 0 {
		return nil
	}

	for _, seed := range seedPosts {
		createdAt, err := parseTime(seed.CreatedAt)
		if err != nil {
			return err
		}
		updatedAt, err := parseTime(seed.UpdatedAt)
		if err != nil {
			return err
		}
		if _, err := insertPostTxPG(ctx, tx, PostInput{
			Title:     seed.Title,
			Slug:      seed.Slug,
			Excerpt:   seed.Excerpt,
			Body:      seed.Body,
			Tags:      seed.Tags,
			Published: seed.Published,
		}, createdAt, updatedAt); err != nil {
			return err
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit seed: %w", err)
	}
	return nil
}

func isPGUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

var (
	_ Repository = (*Store)(nil)
	_ Repository = (*Postgres)(nil)
)
