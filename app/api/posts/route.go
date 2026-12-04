package route

import (
	"net/http"

	"github.com/juani/nextjs-go-blog/internal/api"
)

// MaxDuration is parsed statically by Next.js.
const MaxDuration = 30

// GET /api/posts
func GET(w http.ResponseWriter, r *http.Request) {
	api.Handle(api.ListPosts)(w, r)
}

// POST /api/posts
func POST(w http.ResponseWriter, r *http.Request) {
	api.Handle(api.CreatePost)(w, r)
}
