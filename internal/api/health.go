package api

import (
	"net/http"
	"runtime"

	"github.com/juani/nextjs-go-blog/internal/httpx"
)

type healthResponse struct {
	Status    string `json:"status"`
	Runtime   string `json:"runtime"`
	GoVersion string `json:"goVersion"`
	Database  string `json:"database"`
}

// Health handles GET /api/health.
func Health(s *Server, w http.ResponseWriter, r *http.Request) {
	status := http.StatusOK
	database := "ok"
	overall := "ok"

	if err := s.Store.Ping(r.Context()); err != nil {
		status = http.StatusServiceUnavailable
		database = "error"
		overall = "degraded"
	}

	httpx.JSON(w, status, healthResponse{
		Status:    overall,
		Runtime:   "go",
		GoVersion: runtime.Version(),
		Database:  database,
	})
}
