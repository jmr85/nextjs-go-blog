package route

import (
	"net/http"

	"github.com/juani/nextjs-go-blog/internal/api"
)

// GET /api/health
func GET(w http.ResponseWriter, r *http.Request) {
	api.Handle(api.Health)(w, r)
}
