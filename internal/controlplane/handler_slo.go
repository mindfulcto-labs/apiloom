package controlplane

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/flexgateway/flexgateway/internal/anomaly"
	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// SLOQuerier abstracts SLO store and evaluation for handler testing.
// Defined in consumer package per interfaces-in-consumer rule.
type SLOQuerier interface {
	SaveSLO(ctx context.Context, slo *anomaly.SLODefinition) error
	GetSLO(ctx context.Context, id uuid.UUID) (*anomaly.SLODefinition, error)
	ListSLOs(ctx context.Context, orgID uuid.UUID) ([]anomaly.SLODefinition, error)
	DeleteSLO(ctx context.Context, id uuid.UUID) error
}

// SLOEvaluator abstracts SLO status evaluation.
type SLOEvaluator interface {
	Evaluate(ctx context.Context, slo anomaly.SLODefinition) (*anomaly.SLOStatus, error)
}

// SLOHandler provides HTTP handlers for SLO CRUD and status.
type SLOHandler struct {
	store     SLOQuerier
	evaluator SLOEvaluator
}

// NewSLOHandler creates an SLOHandler with the given dependencies.
func NewSLOHandler(store SLOQuerier, evaluator SLOEvaluator) *SLOHandler {
	return &SLOHandler{store: store, evaluator: evaluator}
}

// RegisterSLORoutes mounts SLO endpoints on the given router.
func RegisterSLORoutes(r chi.Router, store SLOQuerier, evaluator SLOEvaluator) {
	h := NewSLOHandler(store, evaluator)
	r.Route("/api/v1/slos", func(r chi.Router) {
		r.Post("/", h.create)
		r.Get("/", h.list)
		r.Get("/{id}", h.getByID)
	})
}

// createSLORequest is the request body for POST /api/v1/slos.
type createSLORequest struct {
	Name         string  `json:"name"`
	TargetMetric string  `json:"target_metric"`
	TargetValue  float64 `json:"target_value"`
	Window       string  `json:"window"`
	NodeID       string  `json:"node_id"`
	NodeType     string  `json:"node_type"`
}

// create handles POST /api/v1/slos.
func (h *SLOHandler) create(w http.ResponseWriter, r *http.Request) {
	var req createSLORequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid request body",
		})
		return
	}

	if req.Name == "" || req.TargetMetric == "" || req.Window == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "name, target_metric, and window are required",
		})
		return
	}

	slo := &anomaly.SLODefinition{
		ID:           uuid.New(),
		OrgID:        uuid.Nil, // TODO: extract from auth context
		Name:         req.Name,
		TargetMetric: req.TargetMetric,
		TargetValue:  req.TargetValue,
		Window:       req.Window,
		NodeID:       req.NodeID,
		NodeType:     req.NodeType,
		CreatedAt:    time.Now().UTC(),
	}

	if err := h.store.SaveSLO(r.Context(), slo); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "failed to save SLO definition",
		})
		return
	}

	writeJSON(w, http.StatusCreated, slo)
}

// list handles GET /api/v1/slos with current status for each.
func (h *SLOHandler) list(w http.ResponseWriter, r *http.Request) {
	slos, err := h.store.ListSLOs(r.Context(), uuid.Nil) // TODO: extract org from auth context
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "failed to list SLOs",
		})
		return
	}

	if slos == nil {
		slos = []anomaly.SLODefinition{}
	}

	// Evaluate each SLO to include current status.
	type sloWithStatus struct {
		anomaly.SLODefinition
		Status *anomaly.SLOStatus `json:"status,omitempty"`
	}

	results := make([]sloWithStatus, 0, len(slos))
	for _, slo := range slos {
		item := sloWithStatus{SLODefinition: slo}
		if h.evaluator != nil {
			status, evalErr := h.evaluator.Evaluate(r.Context(), slo)
			if evalErr == nil {
				item.Status = status
			}
		}
		results = append(results, item)
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"data": results,
	})
}

// getByID handles GET /api/v1/slos/:id with detailed status.
func (h *SLOHandler) getByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid SLO ID: must be a valid UUID",
		})
		return
	}

	slo, err := h.store.GetSLO(r.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{
				"error": "SLO not found",
			})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "failed to get SLO",
		})
		return
	}

	result := struct {
		*anomaly.SLODefinition
		Status *anomaly.SLOStatus `json:"status,omitempty"`
	}{SLODefinition: slo}

	if h.evaluator != nil {
		status, evalErr := h.evaluator.Evaluate(r.Context(), *slo)
		if evalErr == nil {
			result.Status = status
		}
	}

	writeJSON(w, http.StatusOK, result)
}
