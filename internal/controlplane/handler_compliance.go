package controlplane

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/guardrail"
)

// ComplianceViolationHandler provides HTTP handlers for compliance violation queries.
type ComplianceViolationHandler struct {
	store guardrail.Store
}

// RegisterComplianceRoutes mounts compliance violation endpoints on the router.
func RegisterComplianceRoutes(r chi.Router, store guardrail.Store) {
	h := &ComplianceViolationHandler{store: store}
	r.Get("/compliance/violations", h.listViolations)
}

// listViolations handles GET /compliance/violations
// Returns compliance violations for the org.
// Query param: ?active_only=true (default) or ?active_only=false
func (h *ComplianceViolationHandler) listViolations(w http.ResponseWriter, r *http.Request) {
	orgID, err := config.OrgFromContext(r.Context())
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "missing-org", err.Error())
		return
	}

	activeOnly := true
	if r.URL.Query().Get("active_only") == "false" {
		activeOnly = false
	}

	violations, err := h.store.ListViolations(r.Context(), orgID, activeOnly)
	if err != nil {
		WriteProblem(w, http.StatusInternalServerError, "internal", "failed to list compliance violations")
		return
	}

	if violations == nil {
		violations = []guardrail.ViolationRecord{}
	}

	WriteJSON(w, http.StatusOK, map[string]any{"data": violations})
}
