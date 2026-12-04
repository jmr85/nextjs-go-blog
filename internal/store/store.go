package store

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schemaSQL string

// Store owns the SQLite connection. With SetMaxOpenConns(1) a single process
// serializes writes; WAL + busy_timeout keep multiple next dev processes sane.
type Store struct {
	db *sql.DB
}

// Open opens (and optionally seeds) a SQLite database.
func Open(path string) (*Store, error) {
	return OpenWithOptions(path, Options{Seed: true})
}

// OpenWithOptions opens a SQLite database with explicit options.
func OpenWithOptions(path string, opts Options) (*Store, error) {
	if strings.TrimSpace(path) == "" {
		path = "blog.db"
	}
	if dir := filepath.Dir(path); dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("create database directory: %w", err)
		}
	}

	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)

	for _, pragma := range []string{
		"PRAGMA journal_mode=WAL;",
		"PRAGMA busy_timeout=5000;",
		"PRAGMA foreign_keys=ON;",
		"PRAGMA synchronous=NORMAL;",
	} {
		if _, err := db.Exec(pragma); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("configure sqlite: %w", err)
		}
	}

	if _, err := db.Exec(schemaSQL); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("apply schema: %w", err)
	}

	store := &Store{db: db}
	if opts.Seed {
		if err := store.seed(context.Background()); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("seed database: %w", err)
		}
	}
	return store, nil
}

// Close closes the underlying database.
func (s *Store) Close() error {
	return s.db.Close()
}

// Ping verifies the database is reachable.
func (s *Store) Ping(ctx context.Context) error {
	return s.db.PingContext(ctx)
}

const postSelect = `
	SELECT p.id, p.slug, p.title, p.excerpt, p.body, p.published,
	       p.created_at, p.updated_at,
	       COALESCE(GROUP_CONCAT(t.name, '||'), '') AS tag_list
	FROM posts p
	LEFT JOIN post_tags pt ON pt.post_id = p.id
	LEFT JOIN tags t ON t.id = pt.tag_id
`

type rowScanner interface {
	Scan(dest ...any) error
}

func scanPost(row rowScanner) (*Post, error) {
	var (
		post      Post
		published int
		created   string
		updated   string
		tagList   string
	)
	if err := row.Scan(
		&post.ID,
		&post.Slug,
		&post.Title,
		&post.Excerpt,
		&post.Body,
		&published,
		&created,
		&updated,
		&tagList,
	); err != nil {
		return nil, err
	}

	var err error
	if post.CreatedAt, err = parseTime(created); err != nil {
		return nil, err
	}
	if post.UpdatedAt, err = parseTime(updated); err != nil {
		return nil, err
	}
	post.Published = published != 0
	post.Tags = splitTags(tagList)
	return &post, nil
}

func parseTime(value string) (time.Time, error) {
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return time.Time{}, fmt.Errorf("parse timestamp %q: %w", value, err)
	}
	return parsed.UTC(), nil
}

func splitTags(value string) []string {
	if strings.TrimSpace(value) == "" {
		return []string{}
	}
	parts := strings.Split(value, "||")
	tags := make([]string, 0, len(parts))
	for _, part := range parts {
		if tag := strings.TrimSpace(part); tag != "" {
			tags = append(tags, tag)
		}
	}
	sort.Strings(tags)
	return tags
}

// GetPost returns a post by slug.
func (s *Store) GetPost(ctx context.Context, slug string) (*Post, error) {
	row := s.db.QueryRowContext(ctx, postSelect+" WHERE p.slug = ? GROUP BY p.id", slug)
	post, err := scanPost(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get post: %w", err)
	}
	return post, nil
}

// ListPosts returns a page of posts plus the total matching count.
func (s *Store) ListPosts(ctx context.Context, params ListParams) ([]Post, int, error) {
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

	if !params.IncludeDrafts {
		where = append(where, "p.published = 1")
	}
	if query := strings.TrimSpace(params.Query); query != "" {
		where = append(where, `(p.title LIKE ? ESCAPE '\' OR p.excerpt LIKE ? ESCAPE '\' OR p.body LIKE ? ESCAPE '\')`)
		like := "%" + escapeLike(query) + "%"
		args = append(args, like, like, like)
	}
	if tag := strings.TrimSpace(params.Tag); tag != "" {
		where = append(where, `EXISTS (
			SELECT 1 FROM post_tags pt2
			JOIN tags t2 ON t2.id = pt2.tag_id
			WHERE pt2.post_id = p.id AND t2.name = ?
		)`)
		args = append(args, strings.ToLower(tag))
	}

	whereSQL := ""
	if len(where) > 0 {
		whereSQL = " WHERE " + strings.Join(where, " AND ")
	}

	var total int
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM posts p"+whereSQL, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count posts: %w", err)
	}

	query := postSelect + whereSQL + `
		GROUP BY p.id
		ORDER BY p.created_at DESC
		LIMIT ? OFFSET ?`
	listArgs := append(append([]any{}, args...), params.Limit, params.Offset)

	rows, err := s.db.QueryContext(ctx, query, listArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("list posts: %w", err)
	}
	defer rows.Close()

	posts := make([]Post, 0, params.Limit)
	for rows.Next() {
		post, err := scanPost(rows)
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
func (s *Store) CreatePost(ctx context.Context, input PostInput) (*Post, error) {
	now := time.Now().UTC().Truncate(time.Second)

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin create post: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := insertPostTx(ctx, tx, input, now, now); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit create post: %w", err)
	}
	return s.GetPost(ctx, input.Slug)
}

// UpdatePost applies a partial update and returns the fresh post.
func (s *Store) UpdatePost(ctx context.Context, slug string, patch PostPatch) (*Post, error) {
	now := time.Now().UTC().Truncate(time.Second)

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin update post: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var postID int64
	if err := tx.QueryRowContext(ctx, "SELECT id FROM posts WHERE slug = ?", slug).Scan(&postID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("find post to update: %w", err)
	}

	sets := []string{"updated_at = ?"}
	args := []any{now.Format(time.RFC3339)}

	if patch.Title != nil {
		sets = append(sets, "title = ?")
		args = append(args, *patch.Title)
	}
	if patch.Slug != nil {
		sets = append(sets, "slug = ?")
		args = append(args, *patch.Slug)
	}
	if patch.Excerpt != nil {
		sets = append(sets, "excerpt = ?")
		args = append(args, *patch.Excerpt)
	}
	if patch.Body != nil {
		sets = append(sets, "body = ?")
		args = append(args, *patch.Body)
	}
	if patch.Published != nil {
		sets = append(sets, "published = ?")
		args = append(args, boolToInt(*patch.Published))
	}

	args = append(args, slug)
	if _, err := tx.ExecContext(ctx,
		"UPDATE posts SET "+strings.Join(sets, ", ")+" WHERE slug = ?",
		args...,
	); err != nil {
		if isUniqueViolation(err) {
			return nil, ErrConflict
		}
		return nil, fmt.Errorf("update post: %w", err)
	}

	if patch.Tags != nil {
		if _, err := tx.ExecContext(ctx, "DELETE FROM post_tags WHERE post_id = ?", postID); err != nil {
			return nil, fmt.Errorf("clear post tags: %w", err)
		}
		if err := syncTagsTx(ctx, tx, postID, *patch.Tags); err != nil {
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
	return s.GetPost(ctx, nextSlug)
}

// DeletePost removes a post by slug. Related post_tags rows cascade.
func (s *Store) DeletePost(ctx context.Context, slug string) error {
	result, err := s.db.ExecContext(ctx, "DELETE FROM posts WHERE slug = ?", slug)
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
func (s *Store) ListTags(ctx context.Context) ([]TagCount, error) {
	rows, err := s.db.QueryContext(ctx, `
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

func insertPostTx(ctx context.Context, tx *sql.Tx, input PostInput, createdAt, updatedAt time.Time) (int64, error) {
	result, err := tx.ExecContext(ctx, `
		INSERT INTO posts (slug, title, excerpt, body, published, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`,
		input.Slug,
		input.Title,
		input.Excerpt,
		input.Body,
		boolToInt(input.Published),
		createdAt.UTC().Format(time.RFC3339),
		updatedAt.UTC().Format(time.RFC3339),
	)
	if err != nil {
		if isUniqueViolation(err) {
			return 0, ErrConflict
		}
		return 0, fmt.Errorf("insert post: %w", err)
	}

	postID, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("post id: %w", err)
	}
	if err := syncTagsTx(ctx, tx, postID, input.Tags); err != nil {
		return 0, err
	}
	return postID, nil
}

func syncTagsTx(ctx context.Context, tx *sql.Tx, postID int64, tags []string) error {
	for _, tag := range tags {
		tag = strings.ToLower(strings.TrimSpace(tag))
		if tag == "" {
			continue
		}
		if _, err := tx.ExecContext(ctx,
			"INSERT INTO tags (name) VALUES (?) ON CONFLICT(name) DO NOTHING",
			tag,
		); err != nil {
			return fmt.Errorf("upsert tag: %w", err)
		}

		var tagID int64
		if err := tx.QueryRowContext(ctx, "SELECT id FROM tags WHERE name = ?", tag).Scan(&tagID); err != nil {
			return fmt.Errorf("read tag id: %w", err)
		}
		if _, err := tx.ExecContext(ctx,
			"INSERT OR IGNORE INTO post_tags (post_id, tag_id) VALUES (?, ?)",
			postID, tagID,
		); err != nil {
			return fmt.Errorf("link tag: %w", err)
		}
	}
	return nil
}

func (s *Store) seed(ctx context.Context) error {
	var count int
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM posts").Scan(&count); err != nil {
		return fmt.Errorf("count existing posts: %w", err)
	}
	if count > 0 {
		return nil
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin seed: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	for _, seed := range seedPosts {
		createdAt, err := parseTime(seed.CreatedAt)
		if err != nil {
			return err
		}
		updatedAt, err := parseTime(seed.UpdatedAt)
		if err != nil {
			return err
		}
		if _, err := insertPostTx(ctx, tx, PostInput{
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

func boolToInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func escapeLike(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, `%`, `\%`)
	value = strings.ReplaceAll(value, `_`, `\_`)
	return value
}

func isUniqueViolation(err error) bool {
	return err != nil && strings.Contains(strings.ToLower(err.Error()), "unique constraint")
}
