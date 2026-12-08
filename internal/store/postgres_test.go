package store

import (
	"context"
	"errors"
	"os"
	"testing"
)

// TestPostgresIntegration runs only when TEST_DATABASE_URL is set, for example:
//
//	TEST_DATABASE_URL=postgres://postgres:postgres@127.0.0.1:5433/blog?sslmode=disable \
//	  CGO_ENABLED=0 go test -count=1 ./internal/store -run TestPostgresIntegration
func TestPostgresIntegration(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}

	pg, err := OpenPostgresWithOptions(dsn, Options{Seed: false})
	if err != nil {
		t.Fatalf("open postgres: %v", err)
	}
	t.Cleanup(func() { _ = pg.Close() })

	ctx := context.Background()
	if _, err := pg.db.ExecContext(ctx, "TRUNCATE posts, tags, post_tags RESTART IDENTITY CASCADE"); err != nil {
		t.Fatalf("truncate: %v", err)
	}

	created, err := pg.CreatePost(ctx, PostInput{
		Title:     "Hello Postgres",
		Slug:      "hello-postgres",
		Excerpt:   "A short excerpt",
		Body:      "The body",
		Tags:      []string{"go", "postgres"},
		Published: true,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.Slug != "hello-postgres" || len(created.Tags) != 2 {
		t.Fatalf("unexpected created post: %+v", created)
	}

	if _, err := pg.CreatePost(ctx, PostInput{
		Title: "Duplicate", Slug: "hello-postgres", Body: "x", Published: true,
	}); !errors.Is(err, ErrConflict) {
		t.Fatalf("expected conflict, got %v", err)
	}

	title := "Hello Postgres Updated"
	tags := []string{"go"}
	updated, err := pg.UpdatePost(ctx, "hello-postgres", PostPatch{Title: &title, Tags: &tags})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if updated.Title != title || len(updated.Tags) != 1 || updated.Tags[0] != "go" {
		t.Fatalf("unexpected updated post: %+v", updated)
	}

	posts, total, err := pg.ListPosts(ctx, ListParams{
		Query: "Updated",
		Tag:   "go",
		Limit: 10,
	})
	if err != nil {
		t.Fatalf("list filtered: %v", err)
	}
	if total != 1 || len(posts) != 1 {
		t.Fatalf("expected 1 filtered post, got total=%d len=%d", total, len(posts))
	}

	tagCounts, err := pg.ListTags(ctx)
	if err != nil {
		t.Fatalf("tags: %v", err)
	}
	if len(tagCounts) != 1 || tagCounts[0].Name != "go" || tagCounts[0].Count != 1 {
		t.Fatalf("unexpected tags: %+v", tagCounts)
	}

	if err := pg.DeletePost(ctx, "hello-postgres"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := pg.GetPost(ctx, "hello-postgres"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected not found, got %v", err)
	}
}

func TestPostgresDraftsHidden(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}

	pg, err := OpenPostgresWithOptions(dsn, Options{Seed: false})
	if err != nil {
		t.Fatalf("open postgres: %v", err)
	}
	t.Cleanup(func() { _ = pg.Close() })

	ctx := context.Background()
	if _, err := pg.db.ExecContext(ctx, "TRUNCATE posts, tags, post_tags RESTART IDENTITY CASCADE"); err != nil {
		t.Fatalf("truncate: %v", err)
	}

	if _, err := pg.CreatePost(ctx, PostInput{
		Title: "Draft", Slug: "draft-postgres", Body: "secret", Published: false,
	}); err != nil {
		t.Fatalf("create draft: %v", err)
	}

	_, total, err := pg.ListPosts(ctx, ListParams{Limit: 10})
	if err != nil {
		t.Fatalf("public list: %v", err)
	}
	if total != 0 {
		t.Fatalf("expected draft to be hidden, got %d", total)
	}

	posts, total, err := pg.ListPosts(ctx, ListParams{Limit: 10, IncludeDrafts: true})
	if err != nil {
		t.Fatalf("admin list: %v", err)
	}
	if total != 1 || len(posts) != 1 || posts[0].Published {
		t.Fatalf("expected visible draft, got total=%d posts=%+v", total, posts)
	}
}
