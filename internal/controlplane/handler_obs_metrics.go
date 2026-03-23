package controlplane

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/flexgateway/flexgateway/internal/obs"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// ObsMetricsQuerier abstracts the metrics store for handler testing.
type ObsMetricsQuerier interface {
	QueryTimeSeries(ctx context.Context, q obs.TimeSeriesQuery) ([]obs.MetricSeries, error)
	QuerySummary(ctx context.Context, orgID uuid.UUID, window string) (*obs.SummaryMetrics, error)
}

// ObsMetricsHandler handles GET /api/v1/obs/metrics and related endpoints.
type ObsMetricsHandler struct {
	store  ObsMetricsQuerier
	broker *obs.StreamBroker
}

// NewObsMetricsHandler creates an ObsMetricsHandler.
func NewObsMetricsHandler(store ObsMetricsQuerier, broker *obs.StreamBroker) *ObsMetricsHandler {
	return &ObsMetricsHandler{store: store, broker: broker}
}

// RegisterObsMetricsRoutes mounts observability metrics endpoints on the router.
func RegisterObsMetricsRoutes(r chi.Router, store ObsMetricsQuerier, broker *obs.StreamBroker) {
	h := NewObsMetricsHandler(store, broker)
	r.Route("/api/v1/obs/metrics", func(r chi.Router) {
		r.Get("/", h.queryTimeSeries)
		r.Get("/summary", h.querySummary)
		r.Get("/stream", h.stream)
	})
}

var validObsGroupBy = map[string]bool{
	"route":       true,
	"consumer":    true,
	"method":      true,
	"status_code": true,
}

var validObsWindows = map[string]bool{
	"5m":  true,
	"1h":  true,
	"24h": true,
	"7d":  true,
}

// queryTimeSeries handles GET /api/v1/obs/metrics?group_by=route&window=5m
func (h *ObsMetricsHandler) queryTimeSeries(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	groupByStr := q.Get("group_by")
	if !validObsGroupBy[groupByStr] {
		WriteProblem(w, http.StatusBadRequest, "invalid-param",
			fmt.Sprintf("group_by must be one of: route, consumer, method, status_code; got %q", groupByStr))
		return
	}

	window := q.Get("window")
	if window == "" {
		window = "5m"
	}
	if !validObsWindows[window] {
		WriteProblem(w, http.StatusBadRequest, "invalid-param",
			fmt.Sprintf("window must be one of: 5m, 1h, 24h, 7d; got %q", window))
		return
	}

	orgID := orgIDFromRequest(r)

	tsq := obs.TimeSeriesQuery{
		OrgID:   orgID,
		GroupBy: obs.GroupBy(groupByStr),
		Window:  window,
	}

	if routeIDStr := q.Get("route_id"); routeIDStr != "" {
		rid, err := uuid.Parse(routeIDStr)
		if err != nil {
			WriteProblem(w, http.StatusBadRequest, "invalid-param", "route_id must be a valid UUID")
			return
		}
		tsq.RouteID = &rid
	}

	series, err := h.store.QueryTimeSeries(r.Context(), tsq)
	if err != nil {
		WriteProblem(w, http.StatusInternalServerError, "internal", "failed to query metrics")
		return
	}

	if series == nil {
		series = []obs.MetricSeries{}
	}
	WriteJSON(w, http.StatusOK, map[string]any{"data": series})
}

// querySummary handles GET /api/v1/obs/metrics/summary?window=5m
func (h *ObsMetricsHandler) querySummary(w http.ResponseWriter, r *http.Request) {
	window := r.URL.Query().Get("window")
	if window == "" {
		window = "5m"
	}
	if !validObsWindows[window] {
		WriteProblem(w, http.StatusBadRequest, "invalid-param",
			fmt.Sprintf("window must be one of: 5m, 1h, 24h, 7d; got %q", window))
		return
	}

	orgID := orgIDFromRequest(r)
	summary, err := h.store.QuerySummary(r.Context(), orgID, window)
	if err != nil {
		WriteProblem(w, http.StatusInternalServerError, "internal", "failed to query summary")
		return
	}

	WriteJSON(w, http.StatusOK, summary)
}

// stream handles GET /api/v1/obs/metrics/stream (SSE)
func (h *ObsMetricsHandler) stream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		WriteProblem(w, http.StatusInternalServerError, "internal", "streaming not supported")
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no")
	w.Header().Set("Connection", "keep-alive")
	w.WriteHeader(http.StatusOK)
	flusher.Flush()

	// Send initial summary payload immediately
	orgID := orgIDFromRequest(r)
	if summary, err := h.store.QuerySummary(r.Context(), orgID, "5m"); err == nil {
		b, _ := json.Marshal(summary)
		_, _ = fmt.Fprintf(w, "data: %s\n\n", b)
		flusher.Flush()
	}

	id, ch := h.broker.Subscribe()
	defer h.broker.Unsubscribe(id)

	ctx := r.Context()
	for {
		select {
		case <-ctx.Done():
			return
		case payload, ok := <-ch:
			if !ok {
				return
			}
			if _, err := fmt.Fprintf(w, "data: %s\n\n", payload); err != nil {
				return
			}
			flusher.Flush()
		case <-time.After(30 * time.Second):
			// Keep-alive comment
			if _, err := fmt.Fprintf(w, ": keep-alive\n\n"); err != nil {
				return
			}
			flusher.Flush()
		}
	}
}

// orgIDFromRequest extracts the org ID from the request context.
// In the real implementation, this comes from auth middleware.
// For now we use a nil UUID so handlers work without auth in tests.
func orgIDFromRequest(_ *http.Request) uuid.UUID {
	return uuid.Nil
}
