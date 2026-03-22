package controlplane

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

// RegisterNotificationStubRoutes adds placeholder endpoints for notifications
// and announcements. These return empty arrays so the portal doesn't spam 404s.
// Replace with real implementations when notification backend is built.
func RegisterNotificationStubRoutes(r chi.Router) {
	r.Route("/notifications", func(r chi.Router) {
		r.Get("/", func(w http.ResponseWriter, r *http.Request) {
			WriteJSON(w, http.StatusOK, map[string]any{
				"data":     []any{},
				"has_more": false,
			})
		})
		r.Get("/unread-count", func(w http.ResponseWriter, r *http.Request) {
			WriteJSON(w, http.StatusOK, map[string]int{"count": 0})
		})
	})

	r.Route("/announcements", func(r chi.Router) {
		r.Get("/active", func(w http.ResponseWriter, r *http.Request) {
			WriteJSON(w, http.StatusOK, []any{})
		})
		r.Post("/{id}/dismiss", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		})
	})

	r.Route("/insights", func(r chi.Router) {
		r.Get("/", func(w http.ResponseWriter, r *http.Request) {
			WriteJSON(w, http.StatusOK, map[string]any{
				"data":     []any{},
				"has_more": false,
			})
		})
		r.Get("/summary", func(w http.ResponseWriter, r *http.Request) {
			WriteJSON(w, http.StatusOK, map[string]any{
				"total": 0, "critical": 0, "warning": 0, "info": 0,
			})
		})
		r.Post("/{id}/dismiss", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		})
	})

	// Traffic metrics stub
	r.Route("/traffic", func(r chi.Router) {
		r.Get("/metrics", func(w http.ResponseWriter, r *http.Request) {
			WriteJSON(w, http.StatusOK, map[string]any{
				"rps": 0, "p50_ms": 0, "p99_ms": 0,
				"error_rate": 0, "active_connections": 0,
				"data_points": []any{},
			})
		})
		r.Get("/top-routes", func(w http.ResponseWriter, r *http.Request) {
			WriteJSON(w, http.StatusOK, []any{})
		})
	})

	// Audit stub (if not already registered)
	r.Get("/audit", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]any{
			"data":     []any{},
			"has_more": false,
		})
	})
}
