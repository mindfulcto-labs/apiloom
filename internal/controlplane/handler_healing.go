package controlplane

import (
	"context"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/flexgateway/flexgateway/internal/healing"
)

// HealingPipeline is the minimal pipeline interface used by the handler.
type HealingPipeline interface {
	Approve(ctx context.Context, eventID uuid.UUID, approverID uuid.UUID) error
}

// HealingHandler provides HTTP handlers for the self-healing pipeline.
type HealingHandler struct {
	store    healing.Store
	pipeline HealingPipeline
}

// RegisterHealingRoutes mounts healing pipeline endpoints on the router.
func RegisterHealingRoutes(r chi.Router, store healing.Store, pipeline HealingPipeline) {
	h := &HealingHandler{store: store, pipeline: pipeline}
	r.Get("/healing/events", h.listEvents)
	r.Post("/healing/events/{id}/approve", h.approveEvent)
}

// listEvents handles GET /healing/events
// Returns all pending healing events for the org.
func (h *HealingHandler) listEvents(w http.ResponseWriter, r *http.Request) {
	orgID, err := config.OrgFromContext(r.Context())
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "missing-org", err.Error())
		return
	}

	events, err := h.store.ListPending(r.Context(), orgID)
	if err != nil {
		WriteProblem(w, http.StatusInternalServerError, "internal", "failed to list healing events")
		return
	}

	if events == nil {
		events = []healing.Event{}
	}

	WriteJSON(w, http.StatusOK, map[string]any{
		"data":     events,
		"has_more": false,
	})
}

// approveEvent handles POST /healing/events/{id}/approve
// Transitions an escalated event to approved and triggers execution.
func (h *HealingHandler) approveEvent(w http.ResponseWriter, r *http.Request) {
	eventID, err := parseUUIDParam(r, "id")
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", "invalid event ID")
		return
	}

	var req struct {
		ApprovedBy uuid.UUID `json:"approved_by"`
	}
	if err := decodeBody(r, &req); err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", "invalid request body")
		return
	}

	if err := h.pipeline.Approve(r.Context(), eventID, req.ApprovedBy); err != nil {
		switch {
		case errors.Is(err, domain.ErrNotFound):
			WriteProblem(w, http.StatusNotFound, "not-found", "healing event not found")
		case errors.Is(err, domain.ErrForbidden):
			WriteProblem(w, http.StatusConflict, "invalid-state", "healing event is not in an approvable state")
		default:
			WriteProblem(w, http.StatusInternalServerError, "internal", "failed to approve healing event")
		}
		return
	}

	// Return the updated event.
	event, err := h.store.Get(r.Context(), eventID)
	if err != nil {
		// Approval succeeded but fetch failed — still return 200 with partial data.
		WriteJSON(w, http.StatusOK, map[string]any{"id": eventID, "state": healing.StateApproved})
		return
	}

	WriteJSON(w, http.StatusOK, event)
}
