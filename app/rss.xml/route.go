package route

import (
	"net/http"

	"github.com/juani/nextjs-go-blog/internal/api"
)

// GET /rss.xml
func GET(w http.ResponseWriter, r *http.Request) {
	api.Handle(api.RSS)(w, r)
}
