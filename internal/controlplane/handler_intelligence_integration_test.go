//go:build integration

package controlplane_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/controlplane"
	"github.com/flexgateway/flexgateway/internal/intelligence"
	"github.com/flexgateway/flexgateway/internal/ontology"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestIntelligenceEndpointsSLA validates that all intelligence endpoints respond in < 2 seconds.
// This test uses mock in-memory engines to isolate HTTP + serialization overhead.
func TestIntelligenceEndpointsSLA(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: skipping in short mode")
	}

	nodeID := uuid.New()
	anomalyID := uuid.New()
	orgID := uuid.MustParse("00000000-0000-0000-0000-000000000001")

	p50 := 45.0
	impactEngine := &slaImpactEngine{result: &intelligence.ImpactAnalysisResult{
		ConsumerCount:    5,
		RevenueAtRiskUSD: 5000.0,
		MigrationEffort:  "low",
		Recommendations:  []string{"Verify deprecation timeline"},
	}}
	rootCauseEngine := &slaRootCauseEngine{result: &intelligence.RootCauseResponse{
		AnomalyID:   anomalyID,
		AnomalyType: "latency_spike",
		Severity:    "high",
		NodeLabel:   "payment-route",
		Explanation: "Root cause: payment-svc",
	}}
	costEngine := &slaCostEngine{result: &intelligence.CostPerRequestResult{
		GroupBy: "model",
		Items:   []intelligence.CostPerRequestItem{},
	}}
	correlationEngine := &slaCorrelationEngine{results: []intelligence.CorrelationResult{}}
	baselinesQuerier := &slaBaselineQuerier{
		list: []controlplane.BaselineResponse{
			{
				EntityType:  "route",
				EntityID:    nodeID.String(),
				Metric:      "p95_ms",
				P50:         &p50,
				Mean:        100.0,
				StdDev:      20.0,
				SampleCount: 5000,
				WindowHours: 24,
				ComputedAt:  time.Now().Format(time.RFC3339),
			},
		},
	}

	h := controlplane.NewIntelligenceHandler(impactEngine, rootCauseEngine, costEngine, correlationEngine, baselinesQuerier)

	r := chi.NewRouter()
	r.Route("/api/v1", func(r chi.Router) {
		// Inject org context for all requests.
		r.Use(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				ctx := config.ContextWithOrg(req.Context(), orgID)
				next.ServeHTTP(w, req.WithContext(ctx))
			})
		})
		controlplane.RegisterIntelligenceRoutes(r, h)
	})

	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)

	slaLimit := 2 * time.Second

	endpoints := []struct {
		name string
		path string
	}{
		{"impact", "/api/v1/intelligence/impact/" + nodeID.String()},
		{"root-cause", "/api/v1/intelligence/root-cause/" + anomalyID.String()},
		{"cost", "/api/v1/intelligence/cost?group_by=model"},
		{"correlations", "/api/v1/intelligence/correlations/" + anomalyID.String()},
		{"baselines", "/api/v1/intelligence/baselines?entity_type=route"},
	}

	for _, ep := range endpoints {
		t.Run(ep.name, func(t *testing.T) {
			start := time.Now()
			resp, err := http.Get(srv.URL + ep.path)
			elapsed := time.Since(start)

			require.NoError(t, err)
			defer resp.Body.Close()

			t.Logf("endpoint %s: %v (status %d)", ep.name, elapsed, resp.StatusCode)
			assert.Less(t, elapsed, slaLimit, "endpoint %s exceeded 2-second SLA", ep.name)
			assert.Equal(t, http.StatusOK, resp.StatusCode, "endpoint %s should return 200", ep.name)
		})
	}
}

// --- SLA mock engines ---

type slaImpactEngine struct {
	result *intelligence.ImpactAnalysisResult
}

func (e *slaImpactEngine) Analyze(_ context.Context, _, _ uuid.UUID) (*intelligence.ImpactAnalysisResult, error) {
	return e.result, nil
}

type slaRootCauseEngine struct {
	result *intelligence.RootCauseResponse
}

func (e *slaRootCauseEngine) Analyze(_ context.Context, _ uuid.UUID) (*intelligence.RootCauseResponse, error) {
	return e.result, nil
}

type slaCostEngine struct {
	result *intelligence.CostPerRequestResult
}

func (e *slaCostEngine) ComputePerRequest(_ context.Context, _ uuid.UUID, _ ontology.TimeRange, _ string) (*intelligence.CostPerRequestResult, error) {
	return e.result, nil
}

type slaCorrelationEngine struct {
	results []intelligence.CorrelationResult
}

func (e *slaCorrelationEngine) Correlate(_ context.Context, _, _ uuid.UUID) ([]intelligence.CorrelationResult, error) {
	return e.results, nil
}

type slaBaselineQuerier struct {
	list []controlplane.BaselineResponse
}

func (q *slaBaselineQuerier) ListByEntityType(_ context.Context, _ uuid.UUID, _ string) ([]controlplane.BaselineResponse, error) {
	return q.list, nil
}

func (q *slaBaselineQuerier) GetOne(_ context.Context, _ uuid.UUID, _ string, _ uuid.UUID, _ string) (*controlplane.BaselineResponse, error) {
	if len(q.list) > 0 {
		return &q.list[0], nil
	}
	return nil, nil
}
