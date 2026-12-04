package store

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
)

func newTestStore(t *testing.T, seed bool) *Store {
	t.Helper()
	st, err := OpenWithOptions(filepath.Join(t.TempDir(), "test.db"), Options{Seed: seed})
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

func TestSeedAndList(t *testing.T) {
	st := newTestStore(t, true)
	posts, total, err := st.ListPosts(context.Background(), ListParams{Limit: 10})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if total == 0 || len(posts) == 0 {
		t.Fatal("expected seeded posts")
	}
	if len(posts[0].Tags) == 0 {
		t.Fatal("expected seeded post to have tags")
	}
}

func TestCRUD(t *testing.T) {
	st := newTestStore(t, false)
	ctx := context.Background()

	created, err := st.CreatePost(ctx, PostInput{
		Title:     "Hello Go",
		Slug:      "hello-go",
		Excerpt:   "A short excerpt",
		Body:      "The body",
		Tags:      []string{"go", "nextjs"},
		Published: true,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.Slug != "hello-go" || len(created.Tags) != 2 {
		t.Fatalf("unexpected created post: %+v", created)
	}

	if _, err := st.CreatePost(ctx, PostInput{
		Title: "Duplicate", Slug: "hello-go", Body: "x", Published: true,
	}); !errors.Is(err, ErrConflict) {
		t.Fatalf("expected conflict, got %v", err)
	}

	title := "Hello Go Updated"
	tags := []string{"go"}
	updated, err := st.UpdatePost(ctx, "hello-go", PostPatch{Title: &title, Tags: &tags})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if updated.Title != title || len(updated.Tags) != 1 || updated.Tags[0] != "go" {
		t.Fatalf("unexpected updated post: %+v", updated)
	}

	posts, total, err := st.ListPosts(ctx, ListParams{Query: "Updated", Tag: "go", Limit: 10})
	if err != nil {
		t.Fatalf("list filtered: %v", err)
	}
	if total != 1 || len(posts) != 1 {
		t.Fatalf("expected 1 filtered post, got total=%d len=%d", total, len(posts))
	}

	tagCounts, err := st.ListTags(ctx)
	if err != nil {
		t.Fatalf("tags: %v", err)
	}
	if len(tagCounts) != 1 || tagCounts[0].Name != "go" || tagCounts[0].Count != 1 {
		t.Fatalf("unexpected tags: %+v", tagCounts)
	}

	if err := st.DeletePost(ctx, "hello-go"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := st.GetPost(ctx, "hello-go"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected not found, got %v", err)
	}
	if err := st.DeletePost(ctx, "hello-go"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected not found on second delete, got %v", err)
	}
}

func TestDraftsHiddenByDefault(t *testing.T) {
	st := newTestStore(t, false)
	ctx := context.Background()

	if _, err := st.CreatePost(ctx, PostInput{
		Title: "Draft", Slug: "draft", Body: "secret", Published: false,
	}); err != nil {
		t.Fatalf("create draft: %v", err)
	}

	_, total, err := st.ListPosts(ctx, ListParams{Limit: 10})
	if err != nil {
		t.Fatalf("public list: %v", err)
	}
	if total != 0 {
		t.Fatalf("expected draft to be hidden, got %d", total)
	}

	posts, total, err := st.ListPosts(ctx, ListParams{Limit: 10, IncludeDrafts: true})
	if err != nil {
		t.Fatalf("admin list: %v", err)
	}
	if total != 1 || len(posts) != 1 || posts[0].Published {
		t.Fatalf("expected visible draft, got total=%d posts=%+v", total, posts)
	}
}

func TestPaginationBounds(t *testing.T) {
	st := newTestStore(t, false)
	ctx := context.Background()

	for i := 0; i < 3; i++ {
		slug := "post-" + string(rune('a'+i))
		if _, err := st.CreatePost(ctx, PostInput{
			Title: "Post", Slug: slug, Body: "body", Published: true,
		}); err != nil {
			t.Fatalf("create %s: %v", slug, err)
		}
	}

	posts, total, err := st.ListPosts(ctx, ListParams{Limit: 2, Offset: 1})
	if err != nil {
		t.Fatalf("list page: %v", err)
	}
	if total != 3 || len(posts) != 2 {
		t.Fatalf("expected total=3 len=2, got total=%d len=%d", total, len(posts))
	}
}
