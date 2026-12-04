package api

import (
	"net/http"

	"github.com/jmr85/nextjs-go-blog/internal/httpx"
	"github.com/jmr85/nextjs-go-blog/internal/store"
)

type tagsResponse struct {
	Tags []store.TagCount `json:"tags"`
}

// ListTags handles GET /api/tags.
func ListTags(s *Server, w http.ResponseWriter, r *http.Request) {
	tags, err := s.Store.ListTags(r.Context())
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, tagsResponse{Tags: tags})
}
