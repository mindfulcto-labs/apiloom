package controlplane

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/flexgateway/flexgateway/internal/ontology"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// validGroupBy is the set of allowed group_by values for cost attribution.
var validGroupBy = map[string]bool{
	"consumer": true,
	"model":    true,
	"service":  true,
}

// AttributionQuerier abstracts the attribution engine for handler testing.
// Defined in consumer (handler) package per interfaces-in-consumer rule.
type AttributionQuerier interface {
	LatencyAttribution(ctx context.Context, routeID uuid.UUID, tr ontology.TimeRange) ([]ontology.HopLatency, error)
	CostAttribution(ctx context.Context, orgID uuid.UUID, tr ontology.TimeRange, groupBy string) ([]ontology.CostItem, error)
}

// AttributionHandler provides HTTP handlers for attribution queries.
type AttributionHandler struct {
	engine AttributionQuerier
}

// RegisterAttributionRoutes mounts attribution endpoints on the given router.
func RegisterAttributionRoutes(r chi.Router, engine AttributionQuerier) {
	h := &AttributionHandler{engine: engine}
	r.Route("/api/v1/attribution", func(r chi.Router) {
		r.Get("/latency/{routeId}", h.handleLatency)
		r.Get("/cost", h.handleCost)
	})
}

// handleLatency handles GET /api/v1/attribution/latency/:routeId
func (h *AttributionHandler) handleLatency(w http.ResponseWriter, r *http.Request) {
	routeIDStr := chi.URLParam(r, "routeId")
	routeID, err := uuid.Parse(routeIDStr)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid route ID: must be a valid UUID",
		})
		return
	}

	tr := parseTimeRange(r)

	hops, err := h.engine.LatencyAttribution(r.Context(), routeID, tr)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{
				"error": "route not found",
			})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "latency attribution failed",
		})
		return
	}

	writeJSON(w, http.StatusOK, hops)
}

// handleCost handles GET /api/v1/attribution/cost
func (h *AttributionHandler) handleCost(w http.ResponseWriter, r *http.Request) {
	groupBy := r.URL.Query().Get("group_by")
	if groupBy == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "group_by query parameter is required (consumer, model, or service)",
		})
		return
	}
	if !validGroupBy[groupBy] {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid group_by value: must be one of consumer, model, service",
		})
		return
	}

	orgID, err := config.OrgFromContext(r.Context())
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "organization context required",
		})
		return
	}

	tr := parseTimeRange(r)

	items, err := h.engine.CostAttribution(r.Context(), orgID, tr, groupBy)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "cost attribution failed",
		})
		return
	}

	writeJSON(w, http.StatusOK, items)
}

// parseTimeRange extracts from/to query params as RFC3339 timestamps.
// Returns a zero TimeRange if not provided (engine will default to 24h).
func parseTimeRange(r *http.Request) ontology.TimeRange {
	var tr ontology.TimeRange

	if fromStr := r.URL.Query().Get("from"); fromStr != "" {
		if t, err := time.Parse(time.RFC3339, fromStr); err == nil {
			tr.From = t
		}
	}
	if toStr := r.URL.Query().Get("to"); toStr != "" {
		if t, err := time.Parse(time.RFC3339, toStr); err == nil {
			tr.To = t
		}
	}

	return tr
}

// writeJSON writes a JSON response with the given status code.
func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v) //nolint:errcheck
}
