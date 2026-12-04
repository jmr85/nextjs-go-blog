package api

import (
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/jmr85/nextjs-go-blog/internal/httpx"
	"github.com/jmr85/nextjs-go-blog/internal/store"
)

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

var accentReplacer = strings.NewReplacer(
	"á", "a", "à", "a", "ä", "a", "â", "a", "ã", "a",
	"é", "e", "è", "e", "ë", "e", "ê", "e",
	"í", "i", "ì", "i", "ï", "i", "î", "i",
	"ó", "o", "ò", "o", "ö", "o", "ô", "o", "õ", "o",
	"ú", "u", "ù", "u", "ü", "u", "û", "u",
	"ñ", "n", "ç", "c",
)

type postsResponse struct {
	Posts  []store.Post `json:"posts"`
	Total  int          `json:"total"`
	Limit  int          `json:"limit"`
	Offset int          `json:"offset"`
}

type postResponse struct {
	Post *store.Post `json:"post"`
}

type createPostRequest struct {
	Title     string   `json:"title"`
	Slug      string   `json:"slug"`
	Excerpt   string   `json:"excerpt"`
	Body      string   `json:"body"`
	Tags      []string `json:"tags"`
	Published *bool    `json:"published"`
}

type updatePostRequest struct {
	Title     *string   `json:"title"`
	Slug      *string   `json:"slug"`
	Excerpt   *string   `json:"excerpt"`
	Body      *string   `json:"body"`
	Tags      *[]string `json:"tags"`
	Published *bool     `json:"published"`
}

// ListPosts handles GET /api/posts.
func ListPosts(s *Server, w http.ResponseWriter, r *http.Request) {
	limit, offset, err := pagination(r)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_pagination", err.Error())
		return
	}

	includeDrafts := r.URL.Query().Get("all") == "1" ||
		r.URL.Query().Get("includeDrafts") == "1"
	if includeDrafts && !s.canReadDrafts(r) {
		w.Header().Set("WWW-Authenticate", `Bearer realm="blog"`)
		httpx.Error(w, http.StatusUnauthorized, "unauthorized", "Missing or invalid bearer token")
		return
	}

	posts, total, err := s.Store.ListPosts(r.Context(), store.ListParams{
		Query:         r.URL.Query().Get("q"),
		Tag:           r.URL.Query().Get("tag"),
		Limit:         limit,
		Offset:        offset,
		IncludeDrafts: includeDrafts,
	})
	if err != nil {
		s.writeStoreError(w, err)
		return
	}

	httpx.JSON(w, http.StatusOK, postsResponse{
		Posts:  posts,
		Total:  total,
		Limit:  limit,
		Offset: offset,
	})
}

// GetPost handles GET /api/posts/{slug}.
func GetPost(s *Server, w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSpace(r.PathValue("slug"))
	if slug == "" {
		httpx.Error(w, http.StatusBadRequest, "invalid_slug", "Slug is required")
		return
	}

	post, err := s.Store.GetPost(r.Context(), slug)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, postResponse{Post: post})
}

// CreatePost handles POST /api/posts.
func CreatePost(s *Server, w http.ResponseWriter, r *http.Request) {
	if !s.requireWrite(w, r) {
		return
	}

	var req createPostRequest
	if err := httpx.DecodeJSON(w, r, &req, 1<<20); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_json", "Invalid JSON body")
		return
	}
	published := true
	if req.Published != nil {
		published = *req.Published
	}

	input, err := normalizeCreate(req.Title, req.Slug, req.Excerpt, req.Body, req.Tags, published)
	if err != nil {
		httpx.Error(w, http.StatusUnprocessableEntity, "validation_error", err.Error())
		return
	}

	post, err := s.Store.CreatePost(r.Context(), input)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, postResponse{Post: post})
}

// UpdatePost handles PATCH /api/posts/{slug}.
func UpdatePost(s *Server, w http.ResponseWriter, r *http.Request) {
	if !s.requireWrite(w, r) {
		return
	}

	slug := strings.TrimSpace(r.PathValue("slug"))
	if slug == "" {
		httpx.Error(w, http.StatusBadRequest, "invalid_slug", "Slug is required")
		return
	}

	var req updatePostRequest
	if err := httpx.DecodeJSON(w, r, &req, 1<<20); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_json", "Invalid JSON body")
		return
	}

	patch, err := normalizePatch(req)
	if err != nil {
		httpx.Error(w, http.StatusUnprocessableEntity, "validation_error", err.Error())
		return
	}
	if isEmptyPatch(patch) {
		httpx.Error(w, http.StatusUnprocessableEntity, "validation_error", "At least one field is required")
		return
	}

	post, err := s.Store.UpdatePost(r.Context(), slug, patch)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, postResponse{Post: post})
}

// DeletePost handles DELETE /api/posts/{slug}.
func DeletePost(s *Server, w http.ResponseWriter, r *http.Request) {
	if !s.requireWrite(w, r) {
		return
	}

	slug := strings.TrimSpace(r.PathValue("slug"))
	if slug == "" {
		httpx.Error(w, http.StatusBadRequest, "invalid_slug", "Slug is required")
		return
	}

	if err := s.Store.DeletePost(r.Context(), slug); err != nil {
		s.writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) requireWrite(w http.ResponseWriter, r *http.Request) bool {
	if s.WriteToken == "" {
		return true
	}
	token := httpx.BearerToken(r)
	if token != "" && httpx.ConstantTimeEqual(token, s.WriteToken) {
		return true
	}
	w.Header().Set("WWW-Authenticate", `Bearer realm="blog"`)
	httpx.Error(w, http.StatusUnauthorized, "unauthorized", "Missing or invalid bearer token")
	return false
}

func (s *Server) canReadDrafts(r *http.Request) bool {
	if s.WriteToken == "" {
		return true
	}
	token := httpx.BearerToken(r)
	return token != "" && httpx.ConstantTimeEqual(token, s.WriteToken)
}

func (s *Server) writeStoreError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrNotFound):
		httpx.Error(w, http.StatusNotFound, "not_found", "Post not found")
	case errors.Is(err, store.ErrConflict):
		httpx.Error(w, http.StatusConflict, "conflict", "A post with that slug already exists")
	default:
		slog.Error("go route store error", "err", err)
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Internal server error")
	}
}

func pagination(r *http.Request) (int, int, error) {
	limit := 20
	if raw := r.URL.Query().Get("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 || parsed > 100 {
			return 0, 0, errors.New("limit must be between 1 and 100")
		}
		limit = parsed
	}

	offset := 0
	if raw := r.URL.Query().Get("offset"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 0 {
			return 0, 0, errors.New("offset must be zero or greater")
		}
		offset = parsed
	}
	return limit, offset, nil
}

func normalizeCreate(title, slug, excerpt, body string, tags []string, published bool) (store.PostInput, error) {
	title = strings.TrimSpace(title)
	excerpt = strings.TrimSpace(excerpt)
	body = strings.TrimSpace(body)

	if title == "" {
		return store.PostInput{}, errors.New("title is required")
	}
	if len(title) > 200 {
		return store.PostInput{}, errors.New("title must be 200 characters or less")
	}
	if body == "" {
		return store.PostInput{}, errors.New("body is required")
	}
	if len(body) > 100_000 {
		return store.PostInput{}, errors.New("body is too large")
	}
	if len(excerpt) > 500 {
		return store.PostInput{}, errors.New("excerpt must be 500 characters or less")
	}

	slug = slugify(slug)
	if slug == "" {
		slug = slugify(title)
	}
	if slug == "" || len(slug) > 80 || !slugPattern.MatchString(slug) {
		return store.PostInput{}, errors.New("slug must contain lowercase letters, numbers and hyphens")
	}

	normalizedTags, err := normalizeTags(tags)
	if err != nil {
		return store.PostInput{}, err
	}

	return store.PostInput{
		Title:     title,
		Slug:      slug,
		Excerpt:   excerpt,
		Body:      body,
		Tags:      normalizedTags,
		Published: published,
	}, nil
}

func normalizePatch(req updatePostRequest) (store.PostPatch, error) {
	var patch store.PostPatch

	if req.Title != nil {
		value := strings.TrimSpace(*req.Title)
		if value == "" {
			return patch, errors.New("title cannot be empty")
		}
		if len(value) > 200 {
			return patch, errors.New("title must be 200 characters or less")
		}
		patch.Title = &value
	}
	if req.Slug != nil {
		value := slugify(*req.Slug)
		if value == "" || len(value) > 80 || !slugPattern.MatchString(value) {
			return patch, errors.New("slug must contain lowercase letters, numbers and hyphens")
		}
		patch.Slug = &value
	}
	if req.Excerpt != nil {
		value := strings.TrimSpace(*req.Excerpt)
		if len(value) > 500 {
			return patch, errors.New("excerpt must be 500 characters or less")
		}
		patch.Excerpt = &value
	}
	if req.Body != nil {
		value := strings.TrimSpace(*req.Body)
		if value == "" {
			return patch, errors.New("body cannot be empty")
		}
		if len(value) > 100_000 {
			return patch, errors.New("body is too large")
		}
		patch.Body = &value
	}
	if req.Tags != nil {
		tags, err := normalizeTags(*req.Tags)
		if err != nil {
			return patch, err
		}
		patch.Tags = &tags
	}
	if req.Published != nil {
		patch.Published = req.Published
	}
	return patch, nil
}

func normalizeTags(tags []string) ([]string, error) {
	if len(tags) > 5 {
		return nil, errors.New("at most 5 tags are allowed")
	}

	seen := make(map[string]struct{}, len(tags))
	result := make([]string, 0, len(tags))
	for _, raw := range tags {
		tag := strings.ToLower(strings.TrimSpace(raw))
		tag = strings.ReplaceAll(tag, " ", "-")
		tag = strings.Trim(tag, "-")
		if tag == "" {
			continue
		}
		if len(tag) > 30 {
			return nil, errors.New("tags must be 30 characters or less")
		}
		if strings.Contains(tag, "||") {
			return nil, errors.New("invalid tag")
		}
		if _, exists := seen[tag]; exists {
			continue
		}
		seen[tag] = struct{}{}
		result = append(result, tag)
	}
	return result, nil
}

func isEmptyPatch(patch store.PostPatch) bool {
	return patch.Title == nil &&
		patch.Slug == nil &&
		patch.Excerpt == nil &&
		patch.Body == nil &&
		patch.Tags == nil &&
		patch.Published == nil
}

func slugify(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	value = accentReplacer.Replace(value)

	var builder strings.Builder
	lastDash := false
	for _, char := range value {
		switch {
		case char >= 'a' && char <= 'z', char >= '0' && char <= '9':
			builder.WriteRune(char)
			lastDash = false
		default:
			if builder.Len() > 0 && !lastDash {
				builder.WriteByte('-')
				lastDash = true
			}
		}
	}
	return strings.Trim(builder.String(), "-")
}
