package store

import (
	"context"
	"errors"
	"time"
)

var (
	// ErrNotFound means the requested post does not exist.
	ErrNotFound = errors.New("post not found")
	// ErrConflict means a unique constraint (usually slug) was violated.
	ErrConflict = errors.New("post already exists")
)

// Post is the API representation of a blog post.
type Post struct {
	ID        int64     `json:"id"`
	Slug      string    `json:"slug"`
	Title     string    `json:"title"`
	Excerpt   string    `json:"excerpt"`
	Body      string    `json:"body"`
	Tags      []string  `json:"tags"`
	Published bool      `json:"published"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// PostInput is a full post write.
type PostInput struct {
	Title     string
	Slug      string
	Excerpt   string
	Body      string
	Tags      []string
	Published bool
}

// PostPatch is a partial update. Nil fields are left untouched.
type PostPatch struct {
	Title     *string
	Slug      *string
	Excerpt   *string
	Body      *string
	Tags      *[]string
	Published *bool
}

// ListParams controls filtering and pagination.
type ListParams struct {
	Query         string
	Tag           string
	Limit         int
	Offset        int
	IncludeDrafts bool
}

// TagCount is a tag plus how many posts use it.
type TagCount struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// Options configures Open.
type Options struct {
	// Seed inserts the bundled demo posts when the database is empty.
	Seed bool
}

// Repository is the storage contract used by the HTTP handlers. SQLite is the
// local default; Postgres is used when DATABASE_URL is configured (Vercel).
type Repository interface {
	Ping(ctx context.Context) error
	Close() error
	GetPost(ctx context.Context, slug string) (*Post, error)
	ListPosts(ctx context.Context, params ListParams) ([]Post, int, error)
	CreatePost(ctx context.Context, input PostInput) (*Post, error)
	UpdatePost(ctx context.Context, slug string, patch PostPatch) (*Post, error)
	DeletePost(ctx context.Context, slug string) error
	ListTags(ctx context.Context) ([]TagCount, error)
}
