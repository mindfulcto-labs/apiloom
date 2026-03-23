package controlplane

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/flexgateway/flexgateway/internal/gateway/a2a"
)

// A2APolicyHandler serves REST endpoints for A2A trust policy management.
//
//	POST   /api/v1/a2a/policies                          — create policy
//	GET    /api/v1/a2a/policies?caller_id=&target_id=    — get specific policy
//	DELETE /api/v1/a2a/policies/{caller_id}/{target_id}  — delete policy
type A2APolicyHandler struct {
	store  a2a.TrustPolicyStore
	logger *slog.Logger
}

// NewA2APolicyHandler creates an A2APolicyHandler.
func NewA2APolicyHandler(store a2a.TrustPolicyStore, logger *slog.Logger) *A2APolicyHandler {
	return &A2APolicyHandler{store: store, logger: logger}
}

// Register mounts all A2A policy endpoints onto the router.
func (h *A2APolicyHandler) Register(r chi.Router) {
	r.Route("/a2a/policies", func(r chi.Router) {
		r.Post("/", h.handleCreate)
		r.Get("/", h.handleGet)
		r.Delete("/{caller_id}/{target_id}", h.handleDelete)
	})
}

// createPolicyRequest is the JSON body for creating a trust policy.
type createPolicyRequest struct {
	CallerID            string   `json:"caller_id"`
	TargetID            string   `json:"target_id"`
	MinTrustLevel       string   `json:"min_trust_level"`
	AllowedCapabilities []string `json:"allowed_capabilities,omitempty"`
}

// handleCreate creates a new A2A trust policy.
func (h *A2APolicyHandler) handleCreate(w http.ResponseWriter, r *http.Request) {
	body := io.LimitReader(r.Body, 64*1024)
	var req createPolicyRequest
	if err := json.NewDecoder(body).Decode(&req); err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", "invalid request body")
		return
	}

	callerID, err := uuid.Parse(req.CallerID)
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", "caller_id must be a valid UUID")
		return
	}

	targetID, err := uuid.Parse(req.TargetID)
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", "target_id must be a valid UUID")
		return
	}

	trustLevel := domain.TrustLevel(req.MinTrustLevel)
	if !domain.ValidTrustLevels()[trustLevel] {
		WriteProblem(w, http.StatusBadRequest, "validation",
			"min_trust_level must be one of: untrusted, basic, elevated, admin")
		return
	}

	policy := &a2a.AgentPairPolicy{
		CallerID:            callerID,
		TargetID:            targetID,
		MinCallerTrustLevel: trustLevel,
		AllowedCapabilities: req.AllowedCapabilities,
	}

	if err := h.store.UpsertPolicy(r.Context(), policy); err != nil {
		h.logger.ErrorContext(r.Context(), "creating A2A policy", slog.String("error", err.Error()))
		WriteProblem(w, http.StatusInternalServerError, "internal", "failed to create trust policy")
		return
	}

	WriteJSON(w, http.StatusCreated, policy)
}

// handleGet retrieves a trust policy by caller_id and target_id query params.
func (h *A2APolicyHandler) handleGet(w http.ResponseWriter, r *http.Request) {
	callerID, err := uuid.Parse(r.URL.Query().Get("caller_id"))
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", "caller_id must be a valid UUID")
		return
	}

	targetID, err := uuid.Parse(r.URL.Query().Get("target_id"))
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", "target_id must be a valid UUID")
		return
	}

	policy, err := h.store.GetPolicy(r.Context(), callerID, targetID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			WriteProblem(w, http.StatusNotFound, "not-found", "trust policy not found")
			return
		}
		WriteProblem(w, http.StatusInternalServerError, "internal", "failed to get trust policy")
		return
	}

	WriteJSON(w, http.StatusOK, policy)
}

// handleDelete removes a trust policy by caller_id and target_id path params.
func (h *A2APolicyHandler) handleDelete(w http.ResponseWriter, r *http.Request) {
	callerID, err := uuid.Parse(chi.URLParam(r, "caller_id"))
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", "caller_id must be a valid UUID")
		return
	}

	targetID, err := uuid.Parse(chi.URLParam(r, "target_id"))
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", "target_id must be a valid UUID")
		return
	}

	if err := h.store.DeletePolicy(r.Context(), callerID, targetID); err != nil {
		h.logger.ErrorContext(r.Context(), "deleting A2A policy", slog.String("error", err.Error()))
		WriteProblem(w, http.StatusInternalServerError, "internal", "failed to delete trust policy")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
