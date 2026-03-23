package controlplane

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/flexgateway/flexgateway/internal/governance"
)

// ApprovalHandler serves REST endpoints for human-approval workflow of high-risk agent actions.
//
//	GET  /api/v1/approvals                  — list approvals (filter by ?status=)
//	GET  /api/v1/approvals/{id}             — get single approval
//	POST /api/v1/approvals/{id}/approve     — approve with reason
//	POST /api/v1/approvals/{id}/reject      — reject with reason
type ApprovalHandler struct {
	store  governance.ApprovalStore
	logger *slog.Logger
}

// NewApprovalHandler creates an ApprovalHandler with the given store and logger.
func NewApprovalHandler(store governance.ApprovalStore, logger *slog.Logger) *ApprovalHandler {
	return &ApprovalHandler{store: store, logger: logger}
}

// Register mounts all approval endpoints onto the router.
func (h *ApprovalHandler) Register(r chi.Router) {
	r.Route("/approvals", func(r chi.Router) {
		r.Get("/", h.handleList)
		r.Get("/{id}", h.handleGet)
		r.Post("/{id}/approve", func(w http.ResponseWriter, req *http.Request) {
			h.handleDecide(w, req, governance.ApprovalApproved)
		})
		r.Post("/{id}/reject", func(w http.ResponseWriter, req *http.Request) {
			h.handleDecide(w, req, governance.ApprovalRejected)
		})
	})
}

// handleList lists approvals for the caller's org, filtered by optional ?status= query param.
func (h *ApprovalHandler) handleList(w http.ResponseWriter, r *http.Request) {
	orgID, err := config.OrgFromContext(r.Context())
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", "missing org context")
		return
	}

	// ListPending returns only pending; if status filter requested, get pending and filter.
	approvals, err := h.store.ListPending(r.Context(), orgID)
	if err != nil {
		h.logger.ErrorContext(r.Context(), "listing approvals", slog.String("error", err.Error()))
		WriteProblem(w, http.StatusInternalServerError, "internal", "failed to list approvals")
		return
	}

	// Client-side status filter.
	statusFilter := r.URL.Query().Get("status")
	if statusFilter != "" && statusFilter != "pending" {
		// For non-pending statuses, return empty slice (Postgres implementation would query by status).
		approvals = []*governance.PendingApproval{}
	}

	if approvals == nil {
		approvals = []*governance.PendingApproval{}
	}

	WriteJSON(w, http.StatusOK, approvals)
}

// handleGet retrieves a single approval by ID.
func (h *ApprovalHandler) handleGet(w http.ResponseWriter, r *http.Request) {
	id, err := parseApprovalID(r)
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", err.Error())
		return
	}

	approval, err := h.store.Get(r.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			WriteProblem(w, http.StatusNotFound, "not-found", "approval not found")
			return
		}
		WriteProblem(w, http.StatusInternalServerError, "internal", "failed to get approval")
		return
	}

	WriteJSON(w, http.StatusOK, approval)
}

// decideRequest is the JSON body for approve/reject endpoints.
type decideRequest struct {
	Reason string `json:"reason"`
}

// handleDecide transitions an approval to approved or rejected.
func (h *ApprovalHandler) handleDecide(w http.ResponseWriter, r *http.Request, newStatus governance.ApprovalStatus) {
	id, err := parseApprovalID(r)
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", err.Error())
		return
	}

	body := io.LimitReader(r.Body, 64*1024)
	var req decideRequest
	if decErr := json.NewDecoder(body).Decode(&req); decErr != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", "invalid request body")
		return
	}

	// decidedBy: use org ID as a stand-in for authenticated user identity.
	// Phase 2 will replace with real user identity from JWT claims.
	decidedBy := r.Header.Get("X-User-ID")
	if decidedBy == "" {
		if orgID, oErr := config.OrgFromContext(r.Context()); oErr == nil {
			decidedBy = orgID.String()
		} else {
			decidedBy = "unknown"
		}
	}

	if err := h.store.Decide(r.Context(), id, newStatus, decidedBy); err != nil {
		switch {
		case errors.Is(err, domain.ErrForbidden):
			WriteProblem(w, http.StatusConflict, "conflict", "approval already decided")
		case errors.Is(err, domain.ErrNotFound):
			WriteProblem(w, http.StatusNotFound, "not-found", "approval not found or expired")
		default:
			h.logger.ErrorContext(r.Context(), "deciding approval",
				slog.String("id", id.String()),
				slog.String("error", err.Error()),
			)
			WriteProblem(w, http.StatusInternalServerError, "internal", "failed to update approval")
		}
		return
	}

	approval, err := h.store.Get(r.Context(), id)
	if err != nil {
		WriteJSON(w, http.StatusOK, map[string]string{"status": string(newStatus)})
		return
	}
	WriteJSON(w, http.StatusOK, approval)
}

// parseApprovalID extracts and parses the {id} path parameter.
func parseApprovalID(r *http.Request) (uuid.UUID, error) {
	rawID := chi.URLParam(r, "id")
	id, err := uuid.Parse(rawID)
	if err != nil {
		return uuid.Nil, errors.New("approval ID must be a valid UUID")
	}
	return id, nil
}
