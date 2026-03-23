package controlplane

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/flexgateway/flexgateway/internal/remediation"
)

// RegistryQuerier abstracts the remediation registry for handler testing.
// Defined in consumer package (controlplane) per interfaces-in-consumer rule.
type RegistryQuerier interface {
	List(filter remediation.ActionFilter) []remediation.Action
}

// RemediationHandler serves the remediation action catalog.
type RemediationHandler struct {
	registry RegistryQuerier
}

// NewRemediationHandler creates a RemediationHandler backed by the given registry.
func NewRemediationHandler(registry RegistryQuerier) *RemediationHandler {
	return &RemediationHandler{registry: registry}
}

// RegisterRemediationRoutes mounts remediation endpoints on the given router.
func RegisterRemediationRoutes(r chi.Router, registry RegistryQuerier) {
	h := NewRemediationHandler(registry)
	r.Get("/remediation/actions", h.list)
}

// list handles GET /api/v1/remediation/actions.
// Supports ?risk_level and ?target_type query parameters.
// Always returns 200; empty filter returns all actions.
func (h *RemediationHandler) list(w http.ResponseWriter, r *http.Request) {
	filter := remediation.ActionFilter{
		RiskLevel:  r.URL.Query().Get("risk_level"),
		TargetType: r.URL.Query().Get("target_type"),
	}

	actions := h.registry.List(filter)
	if actions == nil {
		actions = []remediation.Action{}
	}

	WriteJSON(w, http.StatusOK, map[string]any{
		"data":     actions,
		"has_more": false,
	})
}
