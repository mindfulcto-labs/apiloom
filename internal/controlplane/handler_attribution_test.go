package controlplane

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/flexgateway/flexgateway/internal/ontology"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// Mock attribution engine
// ---------------------------------------------------------------------------

type mockAttributionEngine struct {
	latencyResult []ontology.HopLatency
	latencyErr    error
	costResult    []ontology.CostItem
	costErr       error
}

func (m *mockAttributionEngine) LatencyAttribution(_ context.Context, _ uuid.UUID, _ ontology.TimeRange) ([]ontology.HopLatency, error) {
	return m.latencyResult, m.latencyErr
}

func (m *mockAttributionEngine) CostAttribution(_ context.Context, _ uuid.UUID, _ ontology.TimeRange, _ string) ([]ontology.CostItem, error) {
	return m.costResult, m.costErr
}

// ---------------------------------------------------------------------------
// Test helpers
// ---------------------------------------------------------------------------

func newAttributionTestRouter(engine AttributionQuerier) *chi.Mux {
	r := chi.NewRouter()
	r.Use(OrgContextMiddleware)
	RegisterAttributionRoutes(r, engine)
	return r
}

func orgHeader(orgID uuid.UUID) http.Header {
	h := http.Header{}
	h.Set("X-Organization-ID", orgID.String())
	return h
}

// ---------------------------------------------------------------------------
// Latency attribution endpoint tests
// ---------------------------------------------------------------------------

func TestAttributionHandler_LatencySuccess(t *testing.T) {
	t.Parallel()

	routeID := uuid.New()
	orgID := uuid.New()

	engine := &mockAttributionEngine{
		latencyResult: []ontology.HopLatency{
			{NodeID: uuid.New(), NodeType: "route", Label: "entry", P50Ms: 10, P99Ms: 15, PercentOfTotal: 40},
			{NodeID: uuid.New(), NodeType: "service", Label: "svc-a", P50Ms: 15, P99Ms: 25, PercentOfTotal: 60},
		},
	}

	r := newAttributionTestRouter(engine)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/attribution/latency/"+routeID.String(), nil)
	req.Header = orgHeader(orgID)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var result []ontology.HopLatency
	require.NoError(t, json.NewDecoder(w.Body).Decode(&result))
	require.Len(t, result, 2)
	assert.Equal(t, "entry", result[0].Label)
	assert.InDelta(t, 10.0, result[0].P50Ms, 0.01)
}

func TestAttributionHandler_LatencyWithTimeRange(t *testing.T) {
	t.Parallel()

	routeID := uuid.New()
	orgID := uuid.New()

	engine := &mockAttributionEngine{
		latencyResult: []ontology.HopLatency{
			{NodeID: uuid.New(), NodeType: "route", Label: "entry", P50Ms: 10, P99Ms: 15, PercentOfTotal: 100},
		},
	}

	r := newAttributionTestRouter(engine)
	from := time.Now().Add(-2 * time.Hour).Format(time.RFC3339)
	to := time.Now().Format(time.RFC3339)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/attribution/latency/"+routeID.String()+"?from="+from+"&to="+to, nil)
	req.Header = orgHeader(orgID)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestAttributionHandler_LatencyUnknownRoute(t *testing.T) {
	t.Parallel()

	orgID := uuid.New()

	engine := &mockAttributionEngine{
		latencyErr: domain.ErrNotFound,
	}

	r := newAttributionTestRouter(engine)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/attribution/latency/"+uuid.New().String(), nil)
	req.Header = orgHeader(orgID)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestAttributionHandler_LatencyInvalidRouteID(t *testing.T) {
	t.Parallel()

	orgID := uuid.New()
	engine := &mockAttributionEngine{}

	r := newAttributionTestRouter(engine)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/attribution/latency/not-a-uuid", nil)
	req.Header = orgHeader(orgID)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// ---------------------------------------------------------------------------
// Cost attribution endpoint tests
// ---------------------------------------------------------------------------

func TestAttributionHandler_CostByConsumer(t *testing.T) {
	t.Parallel()

	orgID := uuid.New()

	engine := &mockAttributionEngine{
		costResult: []ontology.CostItem{
			{GroupKey: "consumer", GroupValue: "consumer-a", TotalCostDollars: 12.50, TokenCount: 50000, RequestCount: 100},
			{GroupKey: "consumer", GroupValue: "consumer-b", TotalCostDollars: 5.25, TokenCount: 20000, RequestCount: 50},
		},
	}

	r := newAttributionTestRouter(engine)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/attribution/cost?group_by=consumer", nil)
	req.Header = orgHeader(orgID)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var result []ontology.CostItem
	require.NoError(t, json.NewDecoder(w.Body).Decode(&result))
	require.Len(t, result, 2)
	assert.Equal(t, "consumer-a", result[0].GroupValue)
}

func TestAttributionHandler_CostByModel(t *testing.T) {
	t.Parallel()

	orgID := uuid.New()

	engine := &mockAttributionEngine{
		costResult: []ontology.CostItem{
			{GroupKey: "model", GroupValue: "gpt-4", TotalCostDollars: 30.0, TokenCount: 100000, RequestCount: 200},
		},
	}

	r := newAttributionTestRouter(engine)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/attribution/cost?group_by=model", nil)
	req.Header = orgHeader(orgID)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var result []ontology.CostItem
	require.NoError(t, json.NewDecoder(w.Body).Decode(&result))
	require.Len(t, result, 1)
	assert.Equal(t, "gpt-4", result[0].GroupValue)
}

func TestAttributionHandler_CostInvalidGroupBy(t *testing.T) {
	t.Parallel()

	orgID := uuid.New()
	engine := &mockAttributionEngine{}

	r := newAttributionTestRouter(engine)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/attribution/cost?group_by=invalid", nil)
	req.Header = orgHeader(orgID)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestAttributionHandler_CostMissingGroupBy(t *testing.T) {
	t.Parallel()

	orgID := uuid.New()
	engine := &mockAttributionEngine{}

	r := newAttributionTestRouter(engine)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/attribution/cost", nil)
	req.Header = orgHeader(orgID)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// Ensure config import is used (OrgContextMiddleware uses it).
var _ = config.ContextWithOrg
