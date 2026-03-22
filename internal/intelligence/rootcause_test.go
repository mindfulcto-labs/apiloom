package intelligence

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/flexgateway/flexgateway/internal/anomaly"
	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/flexgateway/flexgateway/internal/ontology"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- Mocks ---

type mockAnomalyLookup struct {
	anomalies map[uuid.UUID]*anomaly.Anomaly
}

func (m *mockAnomalyLookup) Get(_ context.Context, id uuid.UUID) (*anomaly.Anomaly, error) {
	a, ok := m.anomalies[id]
	if !ok {
		return nil, fmt.Errorf("anomaly %s: %w", id, domain.ErrNotFound)
	}
	return a, nil
}

// fmt is needed for the mock above — add a simple helper
type mockRootCauseAnalyzer struct {
	result *anomaly.RootCause
	err    error
}

func (m *mockRootCauseAnalyzer) AnalyzeRootCause(_ context.Context, _ *anomaly.Anomaly) (*anomaly.RootCause, error) {
	return m.result, m.err
}

// --- RootCauseService Tests ---

func TestRootCauseService_Analyze(t *testing.T) {
	t.Parallel()

	anomalyID := uuid.New()
	existingAnomaly := &anomaly.Anomaly{
		ID:        anomalyID,
		Type:      anomaly.KindLatencySpike,
		Severity:  anomaly.SeverityHigh,
		NodeLabel: "payment-route",
		NodeID:    uuid.New().String(),
		NodeType:  "Route",
	}
	chain := []anomaly.ChainHop{
		{NodeID: "node-1", NodeType: "Route", Label: "payment-route", Metric: "latency_spike", Value: 1.2},
		{NodeID: "node-2", NodeType: "Backend", Label: "payment-svc", Metric: "latency_spike", Value: 0.8},
	}
	rootCause := &anomaly.RootCause{
		OriginNodeID:    "node-2",
		OriginNodeType:  "Backend",
		OriginNodeLabel: "payment-svc",
		Chain:           chain,
		Explanation:     "Root cause traced from payment-route through 1 hop to payment-svc",
	}

	tests := []struct {
		name       string
		anomalyID  uuid.UUID
		anomaly    *anomaly.Anomaly
		rootCause  *anomaly.RootCause
		rcErr      error
		wantErr    bool
		wantErrIs  error
		wantChain  bool
	}{
		{
			name:      "anomaly found, root cause analyzed",
			anomalyID: anomalyID,
			anomaly:   existingAnomaly,
			rootCause: rootCause,
			wantChain: true,
		},
		{
			name:      "anomaly not found returns ErrNotFound",
			anomalyID: uuid.New(), // not in store
			wantErr:   true,
			wantErrIs: domain.ErrNotFound,
		},
		{
			name:      "analyzer returns error",
			anomalyID: anomalyID,
			anomaly:   existingAnomaly,
			rcErr:     errors.New("analyzer failed"),
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			anomaliesMap := map[uuid.UUID]*anomaly.Anomaly{}
			if tt.anomaly != nil {
				anomaliesMap[tt.anomalyID] = tt.anomaly
			}

			svc := NewRootCauseService(
				&mockAnomalyLookup{anomalies: anomaliesMap},
				&mockRootCauseAnalyzer{result: tt.rootCause, err: tt.rcErr},
			)

			resp, err := svc.Analyze(context.Background(), tt.anomalyID)

			if tt.wantErr {
				require.Error(t, err)
				if tt.wantErrIs != nil {
					assert.ErrorIs(t, err, tt.wantErrIs)
				}
				return
			}

			require.NoError(t, err)
			require.NotNil(t, resp)

			if tt.wantChain {
				assert.NotEmpty(t, resp.Chain)
			}
			assert.Equal(t, tt.anomalyID, resp.AnomalyID)
			assert.Nil(t, resp.ConfigCorrelation, "ConfigCorrelation should be nil until Plan 03")
		})
	}
}

// --- CostPerRequestService Tests ---

func TestCostPerRequestService_ComputePerRequest(t *testing.T) {
	t.Parallel()

	orgID := uuid.New()
	tr := ontology.TimeRange{}

	tests := []struct {
		name         string
		costItems    []ontology.CostItem
		wantCount    int
		wantFirstAvg float64
		wantErr      bool
	}{
		{
			name: "3 items with known costs and counts",
			costItems: []ontology.CostItem{
				{GroupKey: "model", GroupValue: "gpt-4", TotalCostDollars: 10.0, RequestCount: 100},
				{GroupKey: "model", GroupValue: "gpt-3.5", TotalCostDollars: 2.0, RequestCount: 200},
				{GroupKey: "model", GroupValue: "claude-2", TotalCostDollars: 5.0, RequestCount: 50},
			},
			wantCount:    3,
			wantFirstAvg: 0.1, // claude-2: 5.0/50 = 0.1 (highest avg)
		},
		{
			name: "item with RequestCount=0 excluded",
			costItems: []ontology.CostItem{
				{GroupKey: "model", GroupValue: "gpt-4", TotalCostDollars: 10.0, RequestCount: 100},
				{GroupKey: "model", GroupValue: "no-requests", TotalCostDollars: 0.0, RequestCount: 0},
			},
			wantCount:    1,
			wantFirstAvg: 0.1, // gpt-4: 10/100
		},
		{
			name:      "empty results",
			costItems: []ontology.CostItem{},
			wantCount: 0,
		},
		{
			name: "all items have zero requests",
			costItems: []ontology.CostItem{
				{GroupKey: "model", GroupValue: "x", TotalCostDollars: 1.0, RequestCount: 0},
			},
			wantCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			engine := &mockCostEngine{items: tt.costItems}
			svc := NewCostPerRequestService(engine)

			result, err := svc.ComputePerRequest(context.Background(), orgID, tr, "model")

			if tt.wantErr {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, result)
			assert.Equal(t, tt.wantCount, len(result.Items))

			if tt.wantCount > 0 && tt.wantFirstAvg > 0 {
				assert.InDelta(t, tt.wantFirstAvg, result.Items[0].AvgCostPerRequestUSD, 0.0001)
			}

			// Verify sorted descending by avg cost.
			for i := 1; i < len(result.Items); i++ {
				assert.GreaterOrEqual(t, result.Items[i-1].AvgCostPerRequestUSD, result.Items[i].AvgCostPerRequestUSD)
			}
		})
	}
}

type mockCostEngine struct {
	items []ontology.CostItem
	err   error
}

func (m *mockCostEngine) CostAttribution(_ context.Context, _ uuid.UUID, _ ontology.TimeRange, _ string) ([]ontology.CostItem, error) {
	return m.items, m.err
}
