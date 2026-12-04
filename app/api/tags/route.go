package route

import (
	"net/http"

	"github.com/jmr85/nextjs-go-blog/internal/api"
)

// GET /api/tags
func GET(w http.ResponseWriter, r *http.Request) {
	api.Handle(api.ListTags)(w, r)
}
