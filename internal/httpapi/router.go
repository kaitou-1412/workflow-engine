// Package httpapi exposes the service over HTTP.
package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
)

// NewRouter returns the HTTP handler for every route the server exposes.
func NewRouter(db Pinger) http.Handler {
	r := chi.NewRouter()
	r.Use(logRequests)
	r.Get("/healthz", healthHandler(db))
	return r
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Error("write response", "error", err)
	}
}
