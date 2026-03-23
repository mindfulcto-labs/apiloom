package controlplane

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/flexgateway/flexgateway/internal/guardrail"
)

// GuardrailHandler provides HTTP handlers for guardrail management.
type GuardrailHandler struct {
	store guardrail.Store
}

// RegisterGuardrailRoutes mounts guardrail CRUD endpoints on the router.
func RegisterGuardrailRoutes(r chi.Router, store guardrail.Store) {
	h := &GuardrailHandler{store: store}
	r.Get("/guardrails", h.listGuardrails)
	r.Post("/guardrails", h.createGuardrail)
	r.Delete("/guardrails/{id}", h.deleteGuardrail)
}

// listGuardrails handles GET /guardrails
// Returns all enabled guardrails for the org.
func (h *GuardrailHandler) listGuardrails(w http.ResponseWriter, r *http.Request) {
	orgID, err := config.OrgFromContext(r.Context())
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "missing-org", err.Error())
		return
	}

	guardrails, err := h.store.ListEnabled(r.Context(), orgID)
	if err != nil {
		WriteProblem(w, http.StatusInternalServerError, "internal", "failed to list guardrails")
		return
	}

	if guardrails == nil {
		guardrails = []guardrail.Guardrail{}
	}

	WriteJSON(w, http.StatusOK, map[string]any{"data": guardrails})
}

// createGuardrail handles POST /guardrails
// Creates a new guardrail rule for the org.
func (h *GuardrailHandler) createGuardrail(w http.ResponseWriter, r *http.Request) {
	orgID, err := config.OrgFromContext(r.Context())
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "missing-org", err.Error())
		return
	}

	var req struct {
		Name      string           `json:"name"`
		RuleType  guardrail.RuleType `json:"rule_type"`
		RuleValue string           `json:"rule_value"`
	}
	if err := decodeBody(r, &req); err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", "invalid request body")
		return
	}

	// Validate rule_type.
	switch req.RuleType {
	case guardrail.RuleRequiredBlock, guardrail.RuleForbiddenBlock,
		guardrail.RuleRequiredTag, guardrail.RuleMaxTimeoutMS:
		// valid
	default:
		WriteProblem(w, http.StatusBadRequest, "validation",
			"rule_type must be one of: required_block, forbidden_block, required_tag, max_timeout_ms")
		return
	}

	if req.Name == "" || req.RuleValue == "" {
		WriteProblem(w, http.StatusBadRequest, "validation", "name and rule_value are required")
		return
	}

	g := &guardrail.Guardrail{
		ID:        uuid.New(),
		OrgID:     orgID,
		Name:      req.Name,
		RuleType:  req.RuleType,
		RuleValue: req.RuleValue,
		IsEnabled: true,
	}

	if err := h.store.Create(r.Context(), g); err != nil {
		WriteProblem(w, http.StatusInternalServerError, "internal", "failed to create guardrail")
		return
	}

	WriteJSON(w, http.StatusCreated, g)
}

// deleteGuardrail handles DELETE /guardrails/{id}
// Removes a guardrail. Returns 403 if attempting to delete a system guardrail.
func (h *GuardrailHandler) deleteGuardrail(w http.ResponseWriter, r *http.Request) {
	orgID, err := config.OrgFromContext(r.Context())
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "missing-org", err.Error())
		return
	}

	id, err := parseUUIDParam(r, "id")
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", "invalid guardrail ID")
		return
	}

	if err := h.store.Delete(r.Context(), orgID, id); err != nil {
		switch {
		case errors.Is(err, domain.ErrNotFound):
			WriteProblem(w, http.StatusNotFound, "not-found", "guardrail not found")
		case errors.Is(err, domain.ErrForbidden):
			WriteProblem(w, http.StatusForbidden, "forbidden", "cannot delete system guardrail")
		default:
			WriteProblem(w, http.StatusInternalServerError, "internal", "failed to delete guardrail")
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
