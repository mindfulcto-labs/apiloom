package controlplane

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/flexgateway/flexgateway/internal/ontology"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// GraphQueryService defines the interface consumed by graph handlers.
// Defined in consumer package per interfaces-in-consumer rule.
type GraphQueryService interface {
	DependencyGraph(ctx context.Context, nodeID uuid.UUID, maxDepth int) (*ontology.GraphResponse, error)
	DependencyGraphFiltered(ctx context.Context, nodeID uuid.UUID, maxDepth int, types []domain.NodeType, minConfidence float64) (*ontology.GraphResponse, error)
	ImpactAnalysis(ctx context.Context, nodeID uuid.UUID) ([]ontology.ImpactItem, error)
	DetectDrift(ctx context.Context) ([]ontology.DriftItem, error)
	DiscoverShadowAPIs(ctx context.Context) ([]ontology.ShadowAPI, error)
	SearchNodes(ctx context.Context, query string, types []domain.NodeType, minConfidence float64, limit int, cursor string) (*ontology.SearchResponse, error)
	GetNodeDetail(ctx context.Context, nodeID uuid.UUID) (*ontology.NodeDetail, error)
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
		r.Get("/search", h.handleSearch)
		r.Get("/nodes/{nodeId}", h.handleNodeDetail)
	})
}

const (
	defaultDepth = 3
	maxDepthVal  = 5
)

func (h *GraphHandler) handleDependencies(w http.ResponseWriter, r *http.Request) {
	nodeIDStr := chi.URLParam(r, "nodeId")

	// Special case: "org" resolves to the org root node UUID.
	var nodeID uuid.UUID
	if nodeIDStr == "org" {
		orgID, err := config.OrgFromContext(r.Context())
		if err != nil {
			WriteProblem(w, http.StatusBadRequest, "missing-org-context", "X-Organization-ID header is required")
			return
		}
		nodeID = orgID
	} else {
		var err error
		nodeID, err = uuid.Parse(nodeIDStr)
		if err != nil {
			WriteProblem(w, http.StatusBadRequest, "invalid-node-id", "nodeId must be a valid UUID or 'org'")
			return
		}
	}

	depth := defaultDepth
	if d := r.URL.Query().Get("depth"); d != "" {
		parsed, err := strconv.Atoi(d)
		if err != nil || parsed < 1 || parsed > maxDepthVal {
			WriteProblem(w, http.StatusBadRequest, "invalid-depth", "depth must be an integer between 1 and 5")
			return
		}
		depth = parsed
	}

	// Parse optional filter params.
	typeStrs := r.URL.Query().Get("types")
	minConfidenceStr := r.URL.Query().Get("min_confidence")

	var types []domain.NodeType
	if typeStrs != "" {
		for _, ts := range strings.Split(typeStrs, ",") {
			ts = strings.TrimSpace(ts)
			if ts == "" {
				continue
			}
			// Map display name to domain type (case-insensitive).
			nt := displayToNodeType(ts)
			if nt == "" {
				WriteProblem(w, http.StatusBadRequest, "invalid-node-type", "unknown node type: "+ts)
				return
			}
			types = append(types, nt)
		}
	}

	minConfidence := 0.0
	if minConfidenceStr != "" {
		mc, err := strconv.ParseFloat(minConfidenceStr, 64)
		if err != nil || mc < 0.0 || mc > 1.0 {
			WriteProblem(w, http.StatusBadRequest, "invalid-min-confidence", "min_confidence must be a float between 0.0 and 1.0")
			return
		}
		minConfidence = mc
	}

	var result *ontology.GraphResponse
	var err error
	if len(types) > 0 || minConfidence > 0.0 {
		result, err = h.svc.DependencyGraphFiltered(r.Context(), nodeID, depth, types, minConfidence)
	} else {
		result, err = h.svc.DependencyGraph(r.Context(), nodeID, depth)
	}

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

func (h *GraphHandler) handleSearch(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")

	// Parse types filter (comma-separated).
	typeStrs := r.URL.Query().Get("types")
	var types []domain.NodeType
	if typeStrs != "" {
		for _, ts := range strings.Split(typeStrs, ",") {
			ts = strings.TrimSpace(ts)
			if ts == "" {
				continue
			}
			nt := displayToNodeType(ts)
			if nt == "" {
				WriteProblem(w, http.StatusBadRequest, "invalid-node-type", "unknown node type: "+ts)
				return
			}
			types = append(types, nt)
		}
	}

	// Parse min_confidence.
	minConfidence := 0.0
	if mc := r.URL.Query().Get("min_confidence"); mc != "" {
		parsed, err := strconv.ParseFloat(mc, 64)
		if err != nil || parsed < 0.0 || parsed > 1.0 {
			WriteProblem(w, http.StatusBadRequest, "invalid-min-confidence", "min_confidence must be a float between 0.0 and 1.0")
			return
		}
		minConfidence = parsed
	}

	// Parse limit.
	limit := 20
	if l := r.URL.Query().Get("limit"); l != "" {
		parsed, err := strconv.Atoi(l)
		if err != nil || parsed < 1 || parsed > 100 {
			WriteProblem(w, http.StatusBadRequest, "invalid-limit", "limit must be an integer between 1 and 100")
			return
		}
		limit = parsed
	}

	cursor := r.URL.Query().Get("cursor")

	result, err := h.svc.SearchNodes(r.Context(), q, types, minConfidence, limit, cursor)
	if err != nil {
		pe := ProblemFromError(err)
		WriteProblem(w, pe.Status, pe.Type, pe.Detail)
		return
	}

	WriteJSON(w, http.StatusOK, result)
}

func (h *GraphHandler) handleNodeDetail(w http.ResponseWriter, r *http.Request) {
	nodeIDStr := chi.URLParam(r, "nodeId")
	nodeID, err := uuid.Parse(nodeIDStr)
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "invalid-node-id", "nodeId must be a valid UUID")
		return
	}

	detail, err := h.svc.GetNodeDetail(r.Context(), nodeID)
	if err != nil {
		pe := ProblemFromError(err)
		WriteProblem(w, pe.Status, pe.Type, pe.Detail)
		return
	}

	WriteJSON(w, http.StatusOK, detail)
}

// displayToNodeType converts a display name (PascalCase or lowercase) to domain.NodeType.
// Returns empty string for unknown types.
func displayToNodeType(s string) domain.NodeType {
	switch strings.ToLower(s) {
	case "api":
		return domain.NodeTypeAPI
	case "service":
		return domain.NodeTypeService
	case "route":
		return domain.NodeTypeRoute
	case "consumer":
		return domain.NodeTypeConsumer
	case "team":
		return domain.NodeTypeTeam
	case "org":
		return domain.NodeTypeOrg
	case "model":
		return domain.NodeTypeModel
	case "agent":
		return domain.NodeTypeAgent
	case "policy":
		return domain.NodeTypePolicy
	case "plugin":
		return domain.NodeTypePlugin
	case "gateway":
		return domain.NodeTypeGateway
	case "environment":
		return domain.NodeTypeEnvironment
	case "version":
		return domain.NodeTypeVersion
	default:
		return ""
	}
}
