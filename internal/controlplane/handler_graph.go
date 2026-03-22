package controlplane

import (
	"context"
	"net/http"
	"strconv"

	"github.com/flexgateway/flexgateway/internal/ontology"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// GraphQueryService defines the interface consumed by graph handlers.
// Defined in consumer package per interfaces-in-consumer rule.
type GraphQueryService interface {
	DependencyGraph(ctx context.Context, nodeID uuid.UUID, maxDepth int) (*ontology.GraphResponse, error)
	ImpactAnalysis(ctx context.Context, nodeID uuid.UUID) ([]ontology.ImpactItem, error)
	DetectDrift(ctx context.Context) ([]ontology.DriftItem, error)
	DiscoverShadowAPIs(ctx context.Context) ([]ontology.ShadowAPI, error)
}

// GraphHandler provides HTTP handlers for ontology graph queries.
type GraphHandler struct {
	svc GraphQueryService
}

// RegisterGraphRoutes mounts graph query endpoints on the given router.
func RegisterGraphRoutes(r chi.Router, svc GraphQueryService) {
	h := &GraphHandler{svc: svc}
	r.Route("/api/v1/graph", func(r chi.Router) {
		r.Get("/dependencies/{nodeId}", h.handleDependencies)
		r.Get("/impact/{nodeId}", h.handleImpact)
		r.Get("/drift", h.handleDrift)
		r.Get("/shadow-apis", h.handleShadowAPIs)
	})
}

const (
	defaultDepth = 3
	maxDepth     = 5
)

func (h *GraphHandler) handleDependencies(w http.ResponseWriter, r *http.Request) {
	nodeIDStr := chi.URLParam(r, "nodeId")
	nodeID, err := uuid.Parse(nodeIDStr)
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "invalid-node-id", "nodeId must be a valid UUID")
		return
	}

	depth := defaultDepth
	if d := r.URL.Query().Get("depth"); d != "" {
		parsed, err := strconv.Atoi(d)
		if err != nil || parsed < 1 || parsed > maxDepth {
			WriteProblem(w, http.StatusBadRequest, "invalid-depth", "depth must be an integer between 1 and 5")
			return
		}
		depth = parsed
	}

	result, err := h.svc.DependencyGraph(r.Context(), nodeID, depth)
	if err != nil {
		pe := ProblemFromError(err)
		WriteProblem(w, pe.Status, pe.Type, pe.Detail)
		return
	}

	WriteJSON(w, http.StatusOK, result)
}

func (h *GraphHandler) handleImpact(w http.ResponseWriter, r *http.Request) {
	nodeIDStr := chi.URLParam(r, "nodeId")
	nodeID, err := uuid.Parse(nodeIDStr)
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "invalid-node-id", "nodeId must be a valid UUID")
		return
	}

	items, err := h.svc.ImpactAnalysis(r.Context(), nodeID)
	if err != nil {
		pe := ProblemFromError(err)
		WriteProblem(w, pe.Status, pe.Type, pe.Detail)
		return
	}

	WriteJSON(w, http.StatusOK, map[string]any{
		"items": items,
	})
}

func (h *GraphHandler) handleDrift(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.DetectDrift(r.Context())
	if err != nil {
		pe := ProblemFromError(err)
		WriteProblem(w, pe.Status, pe.Type, pe.Detail)
		return
	}

	WriteJSON(w, http.StatusOK, map[string]any{
		"items": items,
	})
}

func (h *GraphHandler) handleShadowAPIs(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.DiscoverShadowAPIs(r.Context())
	if err != nil {
		pe := ProblemFromError(err)
		WriteProblem(w, pe.Status, pe.Type, pe.Detail)
		return
	}

	WriteJSON(w, http.StatusOK, map[string]any{
		"items": items,
	})
}
