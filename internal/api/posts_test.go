package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jmr85/nextjs-go-blog/internal/store"
)

const testToken = "test-secret"

func newTestServer(t *testing.T) *Server {
	t.Helper()
	st, err := store.OpenWithOptions(filepath.Join(t.TempDir(), "test.db"), store.Options{Seed: false})
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return New(st, testToken, "http://example.test")
}

func createTestPost(t *testing.T, srv *Server, body string) *store.Post {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/posts", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+testToken)
	rec := httptest.NewRecorder()
	CreatePost(srv, rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", rec.Code, rec.Body.String())
	}
	var response postResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode create: %v", err)
	}
	return response.Post
}

func TestCreatePostRequiresToken(t *testing.T) {
	srv := newTestServer(t)
	req := httptest.NewRequest(http.MethodPost, "/api/posts", strings.NewReader(`{"title":"x"}`))
	rec := httptest.NewRecorder()
	CreatePost(srv, rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
	if rec.Header().Get("WWW-Authenticate") == "" {
		t.Fatal("expected WWW-Authenticate header")
	}
}

func TestPostLifecycle(t *testing.T) {
	srv := newTestServer(t)

	created := createTestPost(t, srv, `{
		"title":"Hello Go",
		"slug":"hello-go",
		"excerpt":"A short excerpt",
		"body":"The body",
		"tags":["Go","Next.js"],
		"published":true
	}`)
	if created.Slug != "hello-go" {
		t.Fatalf("unexpected slug: %s", created.Slug)
	}
	if len(created.Tags) != 2 || created.Tags[0] != "go" {
		t.Fatalf("unexpected tags: %+v", created.Tags)
	}

	listReq := httptest.NewRequest(http.MethodGet, "/api/posts?limit=10", nil)
	listRec := httptest.NewRecorder()
	ListPosts(srv, listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("list status=%d", listRec.Code)
	}
	var list postsResponse
	if err := json.Unmarshal(listRec.Body.Bytes(), &list); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	if list.Total != 1 || len(list.Posts) != 1 {
		t.Fatalf("unexpected list: %+v", list)
	}

	// Draft listing needs the token.
	adminReq := httptest.NewRequest(http.MethodGet, "/api/posts?all=1", nil)
	adminRec := httptest.NewRecorder()
	ListPosts(srv, adminRec, adminReq)
	if adminRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for all=1 without token, got %d", adminRec.Code)
	}

	getReq := httptest.NewRequest(http.MethodGet, "/api/posts/hello-go", nil)
	getReq.SetPathValue("slug", "hello-go")
	getRec := httptest.NewRecorder()
	GetPost(srv, getRec, getReq)
	if getRec.Code != http.StatusOK {
		t.Fatalf("get status=%d", getRec.Code)
	}

	patchReq := httptest.NewRequest(http.MethodPatch, "/api/posts/hello-go", strings.NewReader(`{"title":"Hello Go Updated"}`))
	patchReq.SetPathValue("slug", "hello-go")
	patchReq.Header.Set("Authorization", "Bearer "+testToken)
	patchRec := httptest.NewRecorder()
	UpdatePost(srv, patchRec, patchReq)
	if patchRec.Code != http.StatusOK {
		t.Fatalf("patch status=%d body=%s", patchRec.Code, patchRec.Body.String())
	}
	var patched postResponse
	if err := json.Unmarshal(patchRec.Body.Bytes(), &patched); err != nil {
		t.Fatalf("decode patch: %v", err)
	}
	if patched.Post.Title != "Hello Go Updated" {
		t.Fatalf("unexpected title: %s", patched.Post.Title)
	}

	deleteReq := httptest.NewRequest(http.MethodDelete, "/api/posts/hello-go", nil)
	deleteReq.SetPathValue("slug", "hello-go")
	deleteReq.Header.Set("Authorization", "Bearer "+testToken)
	deleteRec := httptest.NewRecorder()
	DeletePost(srv, deleteRec, deleteReq)
	if deleteRec.Code != http.StatusNoContent {
		t.Fatalf("delete status=%d", deleteRec.Code)
	}

	notFoundReq := httptest.NewRequest(http.MethodGet, "/api/posts/hello-go", nil)
	notFoundReq.SetPathValue("slug", "hello-go")
	notFoundRec := httptest.NewRecorder()
	GetPost(srv, notFoundRec, notFoundReq)
	if notFoundRec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", notFoundRec.Code)
	}
}

func TestDuplicateSlugConflict(t *testing.T) {
	srv := newTestServer(t)
	createTestPost(t, srv, `{"title":"One","slug":"same","body":"body","published":true}`)

	req := httptest.NewRequest(http.MethodPost, "/api/posts", strings.NewReader(`{"title":"Two","slug":"same","body":"body"}`))
	req.Header.Set("Authorization", "Bearer "+testToken)
	rec := httptest.NewRecorder()
	CreatePost(srv, rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestValidation(t *testing.T) {
	srv := newTestServer(t)
	req := httptest.NewRequest(http.MethodPost, "/api/posts", strings.NewReader(`{"title":"","body":""}`))
	req.Header.Set("Authorization", "Bearer "+testToken)
	rec := httptest.NewRecorder()
	CreatePost(srv, rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestTagsHealthAndRSS(t *testing.T) {
	srv := newTestServer(t)
	createTestPost(t, srv, `{"title":"One","slug":"one","body":"body","tags":["go"],"published":true}`)

	tagsRec := httptest.NewRecorder()
	ListTags(srv, tagsRec, httptest.NewRequest(http.MethodGet, "/api/tags", nil))
	if tagsRec.Code != http.StatusOK {
		t.Fatalf("tags status=%d", tagsRec.Code)
	}
	var tags tagsResponse
	if err := json.Unmarshal(tagsRec.Body.Bytes(), &tags); err != nil {
		t.Fatalf("decode tags: %v", err)
	}
	if len(tags.Tags) != 1 || tags.Tags[0].Name != "go" {
		t.Fatalf("unexpected tags: %+v", tags.Tags)
	}

	healthRec := httptest.NewRecorder()
	Health(srv, healthRec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if healthRec.Code != http.StatusOK {
		t.Fatalf("health status=%d", healthRec.Code)
	}
	var health healthResponse
	if err := json.Unmarshal(healthRec.Body.Bytes(), &health); err != nil {
		t.Fatalf("decode health: %v", err)
	}
	if health.Runtime != "go" || health.Database != "ok" {
		t.Fatalf("unexpected health: %+v", health)
	}

	rssRec := httptest.NewRecorder()
	RSS(srv, rssRec, httptest.NewRequest(http.MethodGet, "/rss.xml", nil))
	if rssRec.Code != http.StatusOK {
		t.Fatalf("rss status=%d", rssRec.Code)
	}
	if !strings.HasPrefix(rssRec.Header().Get("Content-Type"), "application/rss+xml") {
		t.Fatalf("unexpected rss content type: %s", rssRec.Header().Get("Content-Type"))
	}
	if !strings.Contains(rssRec.Body.String(), "<rss") {
		t.Fatalf("unexpected rss body: %s", rssRec.Body.String())
	}
}

func TestSlugify(t *testing.T) {
	cases := map[string]string{
		"Migración de API a Go": "migracion-de-api-a-go",
		"  Hello, World!  ":     "hello-world",
		"Next.js 16.5":          "next-js-16-5",
	}
	for input, want := range cases {
		if got := slugify(input); got != want {
			t.Errorf("slugify(%q)=%q, want %q", input, got, want)
		}
	}
}
