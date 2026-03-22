package controlplane

import (
	"context"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/insights"
)

// InsightStoreInterface abstracts the InsightStore for handler testing.
type InsightStoreInterface interface {
	List(ctx context.Context, orgID uuid.UUID, filter insights.InsightFilter) ([]insights.Insight, string, error)
	Dismiss(ctx context.Context, id uuid.UUID) error
	Summary(ctx context.Context, orgID uuid.UUID) (map[string]int, error)
}

// InsightHandler handles HTTP requests for insight operations.
type InsightHandler struct {
	store InsightStoreInterface
}

// NewInsightHandler creates an InsightHandler with the given store.
func NewInsightHandler(store InsightStoreInterface) *InsightHandler {
	return &InsightHandler{store: store}
}

// RegisterInsightRoutes mounts insight endpoints onto the router.
func RegisterInsightRoutes(r chi.Router, h *InsightHandler) {
	r.Route("/insights", func(r chi.Router) {
		r.Get("/", h.list)
		r.Get("/summary", h.summary)
		r.Post("/{id}/dismiss", h.dismiss)
	})
}

// list returns paginated insights for the organization.
func (h *InsightHandler) list(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgID, err := config.OrgFromContext(ctx)
	if err != nil {
		http.Error(w, `{"error":"organization context required"}`, http.StatusBadRequest)
		return
	}

	filter := insights.InsightFilter{
		Type:     r.URL.Query().Get("type"),
		Severity: r.URL.Query().Get("severity"),
		Status:   r.URL.Query().Get("status"),
		Cursor:   r.URL.Query().Get("cursor"),
	}

	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		limit, parseErr := strconv.Atoi(limitStr)
		if parseErr == nil && limit > 0 {
			filter.Limit = limit
		}
	}
	if filter.Limit <= 0 {
		filter.Limit = 20
	}

	insightList, nextCursor, err := h.store.List(ctx, orgID, filter)
	if err != nil {
		http.Error(w, `{"error":"failed to list insights"}`, http.StatusInternalServerError)
		return
	}

	resp := insightListResponse{
		Data:       insightList,
		NextCursor: nextCursor,
		HasMore:    nextCursor != "",
	}

	writeJSON(w, http.StatusOK, resp)
}

// summary returns insight counts by severity for dashboard badges.
func (h *InsightHandler) summary(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgID, err := config.OrgFromContext(ctx)
	if err != nil {
		http.Error(w, `{"error":"organization context required"}`, http.StatusBadRequest)
		return
	}

	counts, err := h.store.Summary(ctx, orgID)
	if err != nil {
		http.Error(w, `{"error":"failed to get insight summary"}`, http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, insights.FormatSummary(counts))
}

// dismiss marks an insight as dismissed.
func (h *InsightHandler) dismiss(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	_, err := config.OrgFromContext(ctx)
	if err != nil {
		http.Error(w, `{"error":"organization context required"}`, http.StatusBadRequest)
		return
	}

	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, `{"error":"invalid insight ID"}`, http.StatusBadRequest)
		return
	}

	if err := h.store.Dismiss(ctx, id); err != nil {
		http.Error(w, `{"error":"failed to dismiss insight"}`, http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "dismissed"})
}

// insightListResponse is the paginated response for listing insights.
type insightListResponse struct {
	Data       []insights.Insight `json:"data"`
	NextCursor string             `json:"next_cursor,omitempty"`
	HasMore    bool               `json:"has_more"`
}
