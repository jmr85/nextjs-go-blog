package api

import (
	"log/slog"
	"net/http"
	"runtime/debug"
	"sync"
	"time"

	"github.com/jmr85/nextjs-go-blog/internal/config"
	"github.com/jmr85/nextjs-go-blog/internal/httpx"
	"github.com/jmr85/nextjs-go-blog/internal/store"
)

// Server bundles the dependencies shared by all Go route handlers.
type Server struct {
	Store      store.Repository
	WriteToken string
	SiteURL    string
}

// New builds a Server. Tests use this directly; route.go uses Default.
func New(st store.Repository, writeToken, siteURL string) *Server {
	return &Server{
		Store:      st,
		WriteToken: writeToken,
		SiteURL:    siteURL,
	}
}

// HandlerFunc is the shape of a testable handler.
type HandlerFunc func(*Server, http.ResponseWriter, *http.Request)

var (
	defaultMu     sync.Mutex
	defaultServer *Server
)

// Default lazily opens the SQLite store. A failure is not cached forever, so a
// transient filesystem/lock problem can recover on a later request.
func Default() (*Server, error) {
	defaultMu.Lock()
	defer defaultMu.Unlock()

	if defaultServer != nil {
		return defaultServer, nil
	}

	var (
		st      store.Repository
		err     error
		backend string
	)
	if dsn := config.DatabaseURL(); dsn != "" {
		backend = "postgres"
		st, err = store.OpenPostgres(dsn)
	} else {
		backend = "sqlite"
		st, err = store.Open(config.DBPath())
	}
	if err != nil {
		return nil, err
	}

	defaultServer = New(st, config.WriteToken(), config.SiteURL())
	if backend == "sqlite" {
		slog.Info("go route store ready", "backend", backend, "path", config.DBPath())
	} else {
		slog.Info("go route store ready", "backend", backend)
	}
	return defaultServer, nil
}

// Handle adapts a HandlerFunc into an http.HandlerFunc with panic recovery and
// request logging.
func Handle(fn HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}

		defer func() {
			if recovered := recover(); recovered != nil {
				slog.Error("go route panic",
					"method", r.Method,
					"path", r.URL.Path,
					"panic", recovered,
					"stack", string(debug.Stack()),
				)
				if !sw.wroteHeader {
					httpx.Error(sw, http.StatusInternalServerError, "internal_error", "Internal server error")
				}
			}
			slog.Info("go route",
				"method", r.Method,
				"path", r.URL.Path,
				"status", sw.status,
				"duration_ms", time.Since(start).Milliseconds(),
			)
		}()

		srv, err := Default()
		if err != nil {
			slog.Error("go route store unavailable", "err", err)
			httpx.Error(sw, http.StatusInternalServerError, "store_unavailable", "Database unavailable")
			return
		}

		fn(srv, sw, r)
	}
}

type statusWriter struct {
	http.ResponseWriter
	status      int
	wroteHeader bool
}

func (w *statusWriter) WriteHeader(status int) {
	if !w.wroteHeader {
		w.status = status
		w.wroteHeader = true
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *statusWriter) Write(body []byte) (int, error) {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(body)
}

func (w *statusWriter) Flush() {
	if flusher, ok := w.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

func (w *statusWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}
