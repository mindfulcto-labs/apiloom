package controlplane

import (
	"context"
	"errors"
	"net/http"

	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/flexgateway/flexgateway/internal/intelligence"
	"github.com/flexgateway/flexgateway/internal/ontology"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// validIntelligenceGroupBy is the set of allowed group_by values for cost.
var validIntelligenceGroupBy = map[string]bool{
	"consumer": true,
	"model":    true,
	"service":  true,
}

// validBaselineEntityTypes is the allowlist for entity_type query parameter.
var validBaselineEntityTypes = map[string]bool{
	"route":    true,
	"consumer": true,
}

// --- Consumer-side interfaces (interfaces-in-consumer rule) ---

// IntelligenceImpactEngine runs enriched impact analysis.
type IntelligenceImpactEngine interface {
	Analyze(ctx context.Context, orgID, nodeID uuid.UUID) (*intelligence.ImpactAnalysisResult, error)
}

// IntelligenceRootCauseEngine runs root cause analysis by anomaly ID.
type IntelligenceRootCauseEngine interface {
	Analyze(ctx context.Context, anomalyID uuid.UUID) (*intelligence.RootCauseResponse, error)
}

// IntelligenceCostEngine computes per-request cost breakdown.
type IntelligenceCostEngine interface {
	ComputePerRequest(ctx context.Context, orgID uuid.UUID, tr ontology.TimeRange, groupBy string) (*intelligence.CostPerRequestResult, error)
}

// IntelligenceCorrelationEngine correlates anomalies with config changes.
type IntelligenceCorrelationEngine interface {
	Correlate(ctx context.Context, orgID, anomalyID uuid.UUID) ([]intelligence.CorrelationResult, error)
}

// BaselineQuerier retrieves pre-computed baselines for handler responses.
type BaselineQuerier interface {
	ListByEntityType(ctx context.Context, orgID uuid.UUID, entityType string) ([]BaselineResponse, error)
	GetOne(ctx context.Context, orgID uuid.UUID, entityType string, entityID uuid.UUID, metric string) (*BaselineResponse, error)
}

// BaselineResponse is the JSON response shape for a single baseline record.
type BaselineResponse struct {
	EntityType  string   `json:"entity_type"`
	EntityID    string   `json:"entity_id"`
	Metric      string   `json:"metric"`
	P50         *float64 `json:"p50"`
	P95         *float64 `json:"p95"`
	P99         *float64 `json:"p99"`
	Mean        float64  `json:"mean"`
	StdDev      float64  `json:"std_dev"`
	SampleCount int      `json:"sample_count"`
	WindowHours int      `json:"window_hours"`
	ComputedAt  string   `json:"computed_at"`
}

// IntelligenceHandler provides HTTP handlers for the intelligence REST API.
type IntelligenceHandler struct {
	impact      IntelligenceImpactEngine
	rootCause   IntelligenceRootCauseEngine
	cost        IntelligenceCostEngine
	correlator  IntelligenceCorrelationEngine
	baselines   BaselineQuerier
}

// NewIntelligenceHandler creates an IntelligenceHandler with the given engines.
// All engines are optional — nil engines will return 503 Service Unavailable.
func NewIntelligenceHandler(
	impact IntelligenceImpactEngine,
	rootCause IntelligenceRootCauseEngine,
	cost IntelligenceCostEngine,
	correlator IntelligenceCorrelationEngine,
	baselines BaselineQuerier,
) *IntelligenceHandler {
	return &IntelligenceHandler{
		impact:     impact,
		rootCause:  rootCause,
		cost:       cost,
		correlator: correlator,
		baselines:  baselines,
	}
}

// RegisterIntelligenceRoutes mounts all intelligence endpoints on the given router.
// All routes are under /intelligence/ prefix (mounted within /api/v1/).
func RegisterIntelligenceRoutes(r chi.Router, h *IntelligenceHandler) {
	r.Get("/intelligence/impact/{nodeId}", h.handleImpact)
	r.Get("/intelligence/root-cause/{anomalyId}", h.handleRootCause)
	r.Get("/intelligence/cost", h.handleCost)
	r.Get("/intelligence/correlations/{anomalyId}", h.handleCorrelations)
	r.Get("/intelligence/baselines", h.handleBaselines)
}

// handleImpact handles GET /api/v1/intelligence/impact/:nodeId
func (h *IntelligenceHandler) handleImpact(w http.ResponseWriter, r *http.Request) {
	nodeIDStr := chi.URLParam(r, "nodeId")
	nodeID, err := uuid.Parse(nodeIDStr)
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "invalid-node-id", "nodeId must be a valid UUID")
		return
	}

	orgID, err := config.OrgFromContext(r.Context())
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "missing-org-context", "X-Organization-ID header is required")
		return
	}

	if h.impact == nil {
		WriteProblem(w, http.StatusServiceUnavailable, "unavailable", "impact analysis engine not configured")
		return
	}

	result, err := h.impact.Analyze(r.Context(), orgID, nodeID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			WriteProblem(w, http.StatusNotFound, "not-found", "node not found")
			return
		}
		WriteProblem(w, http.StatusInternalServerError, "internal", "impact analysis failed")
		return
	}

	WriteJSON(w, http.StatusOK, result)
}

// handleRootCause handles GET /api/v1/intelligence/root-cause/:anomalyId
func (h *IntelligenceHandler) handleRootCause(w http.ResponseWriter, r *http.Request) {
	anomalyIDStr := chi.URLParam(r, "anomalyId")
	anomalyID, err := uuid.Parse(anomalyIDStr)
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "invalid-anomaly-id", "anomalyId must be a valid UUID")
		return
	}

	if h.rootCause == nil {
		WriteProblem(w, http.StatusServiceUnavailable, "unavailable", "root cause engine not configured")
		return
	}

	result, err := h.rootCause.Analyze(r.Context(), anomalyID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			WriteProblem(w, http.StatusNotFound, "not-found", "anomaly not found")
			return
		}
		WriteProblem(w, http.StatusInternalServerError, "internal", "root cause analysis failed")
		return
	}

	WriteJSON(w, http.StatusOK, result)
}

// handleCost handles GET /api/v1/intelligence/cost?group_by=consumer|model|service&from=RFC3339&to=RFC3339
func (h *IntelligenceHandler) handleCost(w http.ResponseWriter, r *http.Request) {
	groupBy := r.URL.Query().Get("group_by")
	if groupBy == "" {
		groupBy = "model" // sensible default
	}
	if !validIntelligenceGroupBy[groupBy] {
		WriteProblem(w, http.StatusUnprocessableEntity, "invalid-group-by", "group_by must be one of: consumer, model, service")
		return
	}

	orgID, err := config.OrgFromContext(r.Context())
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "missing-org-context", "X-Organization-ID header is required")
		return
	}

	if h.cost == nil {
		WriteProblem(w, http.StatusServiceUnavailable, "unavailable", "cost engine not configured")
		return
	}

	tr := parseTimeRange(r)

	result, err := h.cost.ComputePerRequest(r.Context(), orgID, tr, groupBy)
	if err != nil {
		WriteProblem(w, http.StatusInternalServerError, "internal", "cost attribution failed")
		return
	}

	WriteJSON(w, http.StatusOK, result)
}

// handleCorrelations handles GET /api/v1/intelligence/correlations/:anomalyId
func (h *IntelligenceHandler) handleCorrelations(w http.ResponseWriter, r *http.Request) {
	anomalyIDStr := chi.URLParam(r, "anomalyId")
	anomalyID, err := uuid.Parse(anomalyIDStr)
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "invalid-anomaly-id", "anomalyId must be a valid UUID")
		return
	}

	orgID, err := config.OrgFromContext(r.Context())
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "missing-org-context", "X-Organization-ID header is required")
		return
	}

	if h.correlator == nil {
		WriteProblem(w, http.StatusServiceUnavailable, "unavailable", "correlation engine not configured")
		return
	}

	results, err := h.correlator.Correlate(r.Context(), orgID, anomalyID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			WriteProblem(w, http.StatusNotFound, "not-found", "anomaly not found")
			return
		}
		WriteProblem(w, http.StatusInternalServerError, "internal", "correlation analysis failed")
		return
	}

	WriteJSON(w, http.StatusOK, results)
}

// handleBaselines handles GET /api/v1/intelligence/baselines?entity_type=route|consumer&entity_id=UUID&metric=...
func (h *IntelligenceHandler) handleBaselines(w http.ResponseWriter, r *http.Request) {
	orgID, err := config.OrgFromContext(r.Context())
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "missing-org-context", "X-Organization-ID header is required")
		return
	}

	entityType := r.URL.Query().Get("entity_type")
	if entityType == "" {
		WriteProblem(w, http.StatusUnprocessableEntity, "missing-entity-type", "entity_type query parameter is required")
		return
	}
	if !validBaselineEntityTypes[entityType] {
		WriteProblem(w, http.StatusUnprocessableEntity, "invalid-entity-type", "entity_type must be 'route' or 'consumer'")
		return
	}

	entityIDStr := r.URL.Query().Get("entity_id")
	metricStr := r.URL.Query().Get("metric")

	if h.baselines == nil {
		WriteProblem(w, http.StatusServiceUnavailable, "unavailable", "baselines not configured")
		return
	}

	var data []BaselineResponse

	if entityIDStr != "" {
		entityID, parseErr := uuid.Parse(entityIDStr)
		if parseErr != nil {
			WriteProblem(w, http.StatusBadRequest, "invalid-entity-id", "entity_id must be a valid UUID")
			return
		}
		one, getErr := h.baselines.GetOne(r.Context(), orgID, entityType, entityID, metricStr)
		if getErr != nil {
			if errors.Is(getErr, domain.ErrNotFound) {
				WriteJSON(w, http.StatusOK, map[string]any{"data": []BaselineResponse{}, "total": 0})
				return
			}
			WriteProblem(w, http.StatusInternalServerError, "internal", "baseline query failed")
			return
		}
		if one != nil {
			data = []BaselineResponse{*one}
		}
	} else {
		var listErr error
		data, listErr = h.baselines.ListByEntityType(r.Context(), orgID, entityType)
		if listErr != nil {
			WriteProblem(w, http.StatusInternalServerError, "internal", "baseline query failed")
			return
		}

		// Optional in-memory metric filter.
		if metricStr != "" {
			filtered := data[:0]
			for _, b := range data {
				if b.Metric == metricStr {
					filtered = append(filtered, b)
				}
			}
			data = filtered
		}
	}

	if data == nil {
		data = []BaselineResponse{}
	}

	WriteJSON(w, http.StatusOK, map[string]any{
		"data":  data,
		"total": len(data),
	})
}
