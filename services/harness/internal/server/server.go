// Package server wires the harness HTTP routes and middleware.
package server

import (
	"log/slog"
	"net/http"

	"github.com/zoenetic/harness/internal/chat"
	"github.com/zoenetic/harness/internal/capture"
	"github.com/zoenetic/harness/internal/config"
	"github.com/zoenetic/harness/internal/storage"
)

// New returns an HTTP handler exposing the harness endpoints.
func New(cfg *config.Config, store *storage.Store, cap *capture.Writer, logger *slog.Logger) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	mux.Handle("POST /v1/chat", chat.New(cfg, store, cap, logger))

	return withCORS(withLogging(mux, logger))
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Access-Control-Allow-Origin", "*")
		h.Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		h.Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func withLogging(next http.Handler, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		logger.Debug("http", "method", r.Method, "path", r.URL.Path, "remote", r.RemoteAddr)
		next.ServeHTTP(w, r)
	})
}
