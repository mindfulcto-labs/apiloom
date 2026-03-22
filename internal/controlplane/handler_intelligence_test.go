package controlplane

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/flexgateway/flexgateway/internal/intelligence"
	"github.com/flexgateway/flexgateway/internal/ontology"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- Mocks ---

type mockImpactEngine struct {
	result *intelligence.ImpactAnalysisResult
	err    error
}

func (m *mockImpactEngine) Analyze(_ context.Context, _, _ uuid.UUID) (*intelligence.ImpactAnalysisResult, error) {
	return m.result, m.err
}

type mockRootCauseEngine struct {
	result *intelligence.RootCauseResponse
	err    error
}

func (m *mockRootCauseEngine) Analyze(_ context.Context, _ uuid.UUID) (*intelligence.RootCauseResponse, error) {
	return m.result, m.err
}

type mockCostEngineHandler struct {
	result *intelligence.CostPerRequestResult
	err    error
}

func (m *mockCostEngineHandler) ComputePerRequest(_ context.Context, _ uuid.UUID, _ ontology.TimeRange, _ string) (*intelligence.CostPerRequestResult, error) {
	return m.result, m.err
}

type mockCorrelationEngine struct {
	results []intelligence.CorrelationResult
	err     error
}

func (m *mockCorrelationEngine) Correlate(_ context.Context, _, _ uuid.UUID) ([]intelligence.CorrelationResult, error) {
	return m.results, m.err
}

type mockBaselineQuerier struct {
	list []BaselineResponse
	one  *BaselineResponse
	err  error
}

func (m *mockBaselineQuerier) ListByEntityType(_ context.Context, _ uuid.UUID, _ string) ([]BaselineResponse, error) {
	return m.list, m.err
}

func (m *mockBaselineQuerier) GetOne(_ context.Context, _ uuid.UUID, _ string, _ uuid.UUID, _ string) (*BaselineResponse, error) {
	return m.one, m.err
}

// buildRouter creates a chi router with the intelligence handler registered.
func buildIntelligenceRouter(h *IntelligenceHandler) chi.Router {
	r := chi.NewRouter()
	r.Route("/api/v1", func(r chi.Router) {
		RegisterIntelligenceRoutes(r, h)
	})
	return r
}

// orgContext returns an http.Request with org context set.
func orgContextReq(r *http.Request) *http.Request {
	orgID := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	ctx := config.ContextWithOrg(r.Context(), orgID)
	return r.WithContext(ctx)
}

// --- Impact Tests ---

func TestIntelligenceHandler_Impact(t *testing.T) {
	t.Parallel()

	nodeID := uuid.New()
	successResult := &intelligence.ImpactAnalysisResult{
		AffectedNodes:    nil,
		ConsumerCount:    3,
		RevenueAtRiskUSD: 1500.0,
		MigrationEffort:  "low",
		Recommendations:  []string{"Verify deprecation timeline"},
	}

	tests := []struct {
		name       string
		path       string
		engine     *mockImpactEngine
		withOrg    bool
		wantStatus int
		wantField  string
	}{
		{
			name:       "valid request returns 200",
			path:       "/api/v1/intelligence/impact/" + nodeID.String(),
			engine:     &mockImpactEngine{result: successResult},
			withOrg:    true,
			wantStatus: http.StatusOK,
			wantField:  "consumer_count",
		},
		{
			name:       "invalid UUID returns 400",
			path:       "/api/v1/intelligence/impact/not-a-uuid",
			engine:     &mockImpactEngine{},
			withOrg:    true,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "missing org returns 400",
			path:       "/api/v1/intelligence/impact/" + nodeID.String(),
			engine:     &mockImpactEngine{result: successResult},
			withOrg:    false,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "engine ErrNotFound returns 404",
			path:       "/api/v1/intelligence/impact/" + nodeID.String(),
			engine:     &mockImpactEngine{err: domain.ErrNotFound},
			withOrg:    true,
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "engine unexpected error returns 500",
			path:       "/api/v1/intelligence/impact/" + nodeID.String(),
			engine:     &mockImpactEngine{err: errors.New("internal error")},
			withOrg:    true,
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			h := NewIntelligenceHandler(tt.engine, nil, nil, nil, nil)
			router := buildIntelligenceRouter(h)

			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			if tt.withOrg {
				req = orgContextReq(req)
			}

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.wantStatus, w.Code)
			if tt.wantField != "" {
				var body map[string]any
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
				assert.Contains(t, body, tt.wantField)
			}
		})
	}
}

// --- Root Cause Tests ---

func TestIntelligenceHandler_RootCause(t *testing.T) {
	t.Parallel()

	anomalyID := uuid.New()
	successResult := &intelligence.RootCauseResponse{
		AnomalyID:   anomalyID,
		AnomalyType: "latency_spike",
		Severity:    "high",
		NodeLabel:   "payment-route",
		Explanation: "Root cause: payment-svc",
	}

	tests := []struct {
		name       string
		path       string
		engine     *mockRootCauseEngine
		wantStatus int
		wantField  string
	}{
		{
			name:       "valid request returns 200",
			path:       "/api/v1/intelligence/root-cause/" + anomalyID.String(),
			engine:     &mockRootCauseEngine{result: successResult},
			wantStatus: http.StatusOK,
			wantField:  "anomaly_id",
		},
		{
			name:       "invalid UUID returns 400",
			path:       "/api/v1/intelligence/root-cause/bad-uuid",
			engine:     &mockRootCauseEngine{},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "ErrNotFound returns 404",
			path:       "/api/v1/intelligence/root-cause/" + anomalyID.String(),
			engine:     &mockRootCauseEngine{err: domain.ErrNotFound},
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "unexpected error returns 500",
			path:       "/api/v1/intelligence/root-cause/" + anomalyID.String(),
			engine:     &mockRootCauseEngine{err: errors.New("internal")},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			h := NewIntelligenceHandler(nil, tt.engine, nil, nil, nil)
			router := buildIntelligenceRouter(h)

			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			req = orgContextReq(req)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.wantStatus, w.Code)
			if tt.wantField != "" {
				var body map[string]any
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
				assert.Contains(t, body, tt.wantField)
			}
		})
	}
}

// --- Cost Tests ---

func TestIntelligenceHandler_Cost(t *testing.T) {
	t.Parallel()

	successResult := &intelligence.CostPerRequestResult{
		GroupBy: "model",
		Items: []intelligence.CostPerRequestItem{
			{GroupValue: "gpt-4", AvgCostPerRequestUSD: 0.002, TotalCostUSD: 20.0, RequestCount: 10000},
		},
	}

	tests := []struct {
		name       string
		query      string
		engine     *mockCostEngineHandler
		withOrg    bool
		wantStatus int
	}{
		{
			name:       "valid group_by model returns 200",
			query:      "?group_by=model",
			engine:     &mockCostEngineHandler{result: successResult},
			withOrg:    true,
			wantStatus: http.StatusOK,
		},
		{
			name:       "invalid group_by returns 422",
			query:      "?group_by=invalid",
			engine:     &mockCostEngineHandler{},
			withOrg:    true,
			wantStatus: http.StatusUnprocessableEntity,
		},
		{
			name:       "missing org returns 400",
			query:      "?group_by=model",
			engine:     &mockCostEngineHandler{result: successResult},
			withOrg:    false,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "engine error returns 500",
			query:      "?group_by=model",
			engine:     &mockCostEngineHandler{err: errors.New("failed")},
			withOrg:    true,
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			h := NewIntelligenceHandler(nil, nil, tt.engine, nil, nil)
			router := buildIntelligenceRouter(h)

			req := httptest.NewRequest(http.MethodGet, "/api/v1/intelligence/cost"+tt.query, nil)
			if tt.withOrg {
				req = orgContextReq(req)
			}
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.wantStatus, w.Code)
		})
	}
}

// --- Correlations Tests ---

func TestIntelligenceHandler_Correlations(t *testing.T) {
	t.Parallel()

	anomalyID := uuid.New()

	tests := []struct {
		name       string
		path       string
		engine     *mockCorrelationEngine
		wantStatus int
	}{
		{
			name:       "valid request returns 200",
			path:       "/api/v1/intelligence/correlations/" + anomalyID.String(),
			engine:     &mockCorrelationEngine{results: []intelligence.CorrelationResult{}},
			wantStatus: http.StatusOK,
		},
		{
			name:       "invalid UUID returns 400",
			path:       "/api/v1/intelligence/correlations/bad",
			engine:     &mockCorrelationEngine{},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "ErrNotFound returns 404",
			path:       "/api/v1/intelligence/correlations/" + anomalyID.String(),
			engine:     &mockCorrelationEngine{err: domain.ErrNotFound},
			wantStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			h := NewIntelligenceHandler(nil, nil, nil, tt.engine, nil)
			router := buildIntelligenceRouter(h)

			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			req = orgContextReq(req)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.wantStatus, w.Code)
		})
	}
}

// --- Baselines Tests ---

func TestIntelligenceHandler_Baselines(t *testing.T) {
	t.Parallel()

	p50 := 45.0
	sampleBaseline := BaselineResponse{
		EntityType:  "route",
		EntityID:    uuid.New().String(),
		Metric:      "p95_ms",
		P50:         &p50,
		Mean:        100.0,
		StdDev:      20.0,
		SampleCount: 5000,
		WindowHours: 24,
		ComputedAt:  "2026-01-01T00:00:00Z",
	}

	tests := []struct {
		name       string
		query      string
		querier    *mockBaselineQuerier
		withOrg    bool
		wantStatus int
	}{
		{
			name:       "valid entity_type=route returns 200",
			query:      "?entity_type=route",
			querier:    &mockBaselineQuerier{list: []BaselineResponse{sampleBaseline}},
			withOrg:    true,
			wantStatus: http.StatusOK,
		},
		{
			name:       "invalid entity_type returns 422",
			query:      "?entity_type=gateway",
			querier:    &mockBaselineQuerier{},
			withOrg:    true,
			wantStatus: http.StatusUnprocessableEntity,
		},
		{
			name:       "missing entity_type returns 422",
			query:      "",
			querier:    &mockBaselineQuerier{},
			withOrg:    true,
			wantStatus: http.StatusUnprocessableEntity,
		},
		{
			name:       "invalid entity_id UUID returns 400",
			query:      "?entity_type=route&entity_id=bad",
			querier:    &mockBaselineQuerier{},
			withOrg:    true,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "missing org returns 400",
			query:      "?entity_type=route",
			querier:    &mockBaselineQuerier{list: []BaselineResponse{}},
			withOrg:    false,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "entity_id provided returns single-item array",
			query:      "?entity_type=route&entity_id=" + uuid.New().String(),
			querier:    &mockBaselineQuerier{one: &sampleBaseline},
			withOrg:    true,
			wantStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			h := NewIntelligenceHandler(nil, nil, nil, nil, tt.querier)
			router := buildIntelligenceRouter(h)

			req := httptest.NewRequest(http.MethodGet, "/api/v1/intelligence/baselines"+tt.query, nil)
			if tt.withOrg {
				req = orgContextReq(req)
			}
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.wantStatus, w.Code)
		})
	}
}
