package controlplane

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/flexgateway/flexgateway/internal/anomaly"
	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// AnomalyQuerier abstracts the anomaly store for handler testing.
// Defined in consumer package per interfaces-in-consumer rule.
type AnomalyQuerier interface {
	Get(ctx context.Context, id uuid.UUID) (*anomaly.Anomaly, error)
	List(ctx context.Context, filter anomaly.Filter) ([]anomaly.Anomaly, error)
}

// AnomalyHandler provides HTTP handlers for anomaly queries.
type AnomalyHandler struct {
	store AnomalyQuerier
}

// NewAnomalyHandler creates an AnomalyHandler with the given store.
func NewAnomalyHandler(store AnomalyQuerier) *AnomalyHandler {
	return &AnomalyHandler{store: store}
}

// RegisterAnomalyRoutes mounts anomaly endpoints on the given router.
func RegisterAnomalyRoutes(r chi.Router, store AnomalyQuerier) {
	h := NewAnomalyHandler(store)
	r.Route("/api/v1/anomalies", func(r chi.Router) {
		r.Get("/", h.list)
		r.Get("/{id}", h.getByID)
	})
}

// list handles GET /api/v1/anomalies with optional filters.
func (h *AnomalyHandler) list(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	filter := anomaly.Filter{
		Status: q.Get("status"),
	}

	if sev := q.Get("severity"); sev != "" {
		s := anomaly.Severity(sev)
		filter.Severity = &s
	}
	if typ := q.Get("type"); typ != "" {
		t := anomaly.Kind(typ)
		filter.Type = &t
	}
	if fromStr := q.Get("from"); fromStr != "" {
		if t, err := time.Parse(time.RFC3339, fromStr); err == nil {
			filter.From = &t
		}
	}
	if toStr := q.Get("to"); toStr != "" {
		if t, err := time.Parse(time.RFC3339, toStr); err == nil {
			filter.To = &t
		}
	}

	filter.Cursor = q.Get("cursor")
	lp := ParseListParams(q)
	filter.Limit = lp.EffectiveLimit()

	anomalies, err := h.store.List(r.Context(), filter)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "failed to list anomalies",
		})
		return
	}

	if anomalies == nil {
		anomalies = []anomaly.Anomaly{}
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"data": anomalies,
	})
}

// getByID handles GET /api/v1/anomalies/:id.
func (h *AnomalyHandler) getByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid anomaly ID: must be a valid UUID",
		})
		return
	}

	a, err := h.store.Get(r.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{
				"error": "anomaly not found",
			})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "failed to get anomaly",
		})
		return
	}

	writeJSON(w, http.StatusOK, a)
}
