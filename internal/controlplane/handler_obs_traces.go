package controlplane

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/flexgateway/flexgateway/internal/obs"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// TraceQuerier abstracts the trace store for handler testing.
// Defined in consumer package per interfaces-in-consumer rule.
type TraceQuerier interface {
	GetTrace(ctx context.Context, traceID string) (*obs.Trace, error)
	ListTraces(ctx context.Context, f obs.TraceFilter) ([]obs.Trace, string, error)
	GetRequestContext(ctx context.Context, requestID string) (*obs.RequestContext, error)
}

// ObsTracesHandler handles HTTP requests for traces and request context.
type ObsTracesHandler struct {
	store TraceQuerier
}

// NewObsTracesHandler creates an ObsTracesHandler.
func NewObsTracesHandler(store TraceQuerier) *ObsTracesHandler {
	return &ObsTracesHandler{store: store}
}

// RegisterObsTracesRoutes mounts trace endpoints on the router.
func RegisterObsTracesRoutes(r chi.Router, store TraceQuerier) {
	h := NewObsTracesHandler(store)
	r.Route("/api/v1/obs", func(r chi.Router) {
		r.Get("/traces", h.listTraces)
		r.Get("/traces/{trace_id}", h.getTrace)
		r.Get("/requests/{request_id}/context", h.getRequestContext)
	})
}

var validTraceStatuses = map[string]bool{
	"":      true,
	"ok":    true,
	"error": true,
	"unset": true,
}

// listTraces handles GET /api/v1/obs/traces
func (h *ObsTracesHandler) listTraces(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	status := q.Get("status")
	if !validTraceStatuses[status] {
		WriteProblem(w, http.StatusBadRequest, "invalid-param",
			"status must be one of: ok, error, unset, or empty for all")
		return
	}

	limit := 50
	if lStr := q.Get("limit"); lStr != "" {
		if l, err := strconv.Atoi(lStr); err == nil && l > 0 && l <= 200 {
			limit = l
		}
	}

	filter := obs.TraceFilter{
		Status: status,
		Limit:  limit,
		Cursor: q.Get("cursor"),
	}

	if orgID := orgIDFromRequest(r); orgID != uuid.Nil {
		filter.OrgID = orgID
	}

	traces, nextCursor, err := h.store.ListTraces(r.Context(), filter)
	if err != nil {
		WriteProblem(w, http.StatusInternalServerError, "internal", "failed to list traces")
		return
	}

	if traces == nil {
		traces = []obs.Trace{}
	}

	WriteJSON(w, http.StatusOK, map[string]any{
		"data":        traces,
		"has_more":    nextCursor != "",
		"next_cursor": nextCursor,
	})
}

// getTrace handles GET /api/v1/obs/traces/{trace_id}
func (h *ObsTracesHandler) getTrace(w http.ResponseWriter, r *http.Request) {
	traceID := chi.URLParam(r, "trace_id")

	trace, err := h.store.GetTrace(r.Context(), traceID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			WriteProblem(w, http.StatusNotFound, "not-found",
				"trace with ID "+traceID+" does not exist")
			return
		}
		WriteProblem(w, http.StatusInternalServerError, "internal", "failed to get trace")
		return
	}

	WriteJSON(w, http.StatusOK, trace)
}

// getRequestContext handles GET /api/v1/obs/requests/{request_id}/context
func (h *ObsTracesHandler) getRequestContext(w http.ResponseWriter, r *http.Request) {
	requestID := chi.URLParam(r, "request_id")

	rctx, err := h.store.GetRequestContext(r.Context(), requestID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			WriteProblem(w, http.StatusNotFound, "not-found",
				"request context for ID "+requestID+" does not exist")
			return
		}
		WriteProblem(w, http.StatusInternalServerError, "internal", "failed to get request context")
		return
	}

	WriteJSON(w, http.StatusOK, rctx)
}
