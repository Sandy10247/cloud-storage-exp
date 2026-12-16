// Package server wires the HTTP routes and process server.
package server

import (
	"log/slog"
	"net/http"
	"time"

	"cloud-storage-exp/internal/config"
	"cloud-storage-exp/internal/handler"
	"cloud-storage-exp/internal/storage"
)

// New returns an HTTP server bound to cfg.Addr.
func New(cfg config.Config, store *storage.Disk, log *slog.Logger) *http.Server {
	return &http.Server{
		Addr:              cfg.Addr,
		Handler:           Routes(cfg, store, log),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       2 * time.Minute,
		IdleTimeout:       time.Minute,
		MaxHeaderBytes:    1 << 20, // 1 MiB
	}
}

// Routes registers the public API.
func Routes(cfg config.Config, store *storage.Disk, log *slog.Logger) http.Handler {
	if log == nil {
		log = slog.Default()
	}
	h := &handler.Handler{
		Store:     store,
		Build:     cfg.Version,
		MaxUpload: cfg.MaxUpload,
		Log:       log,
	}

	mux := http.NewServeMux()
	mux.Handle("POST /upload-file", h.LimitBody(http.HandlerFunc(h.Upload)))
	mux.Handle("GET /download-file", h.LimitBody(http.HandlerFunc(h.Download)))
	mux.HandleFunc("GET /health", h.Health)
	mux.HandleFunc("GET /Heath", h.Health)
	mux.HandleFunc("GET /version", h.Version)
	return logRequests(log, mux)
}

func logRequests(log *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(sw, r)
		log.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", sw.status,
			"duration", time.Since(start).String(),
		)
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
	wrote  bool
}

func (w *statusWriter) WriteHeader(status int) {
	if w.wrote {
		return
	}
	w.status = status
	w.wrote = true
	w.ResponseWriter.WriteHeader(status)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	if !w.wrote {
		w.status = http.StatusOK
		w.wrote = true
	}
	return w.ResponseWriter.Write(b)
}

func (w *statusWriter) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (w *statusWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}
