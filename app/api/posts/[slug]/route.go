package route

import (
	"net/http"

	"github.com/juani/nextjs-go-blog/internal/api"
)

// GET /api/posts/{slug}
func GET(w http.ResponseWriter, r *http.Request) {
	api.Handle(api.GetPost)(w, r)
}

// PATCH /api/posts/{slug}
func PATCH(w http.ResponseWriter, r *http.Request) {
	api.Handle(api.UpdatePost)(w, r)
}

// DELETE /api/posts/{slug}
func DELETE(w http.ResponseWriter, r *http.Request) {
	api.Handle(api.DeletePost)(w, r)
}
