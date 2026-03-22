package intelligence

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/flexgateway/flexgateway/internal/ontology"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- Mocks ---

type mockImpactGraphQuerier struct {
	items []ontology.ImpactItem
	err   error
}

func (m *mockImpactGraphQuerier) ImpactAnalysis(_ context.Context, _ uuid.UUID) ([]ontology.ImpactItem, error) {
	return m.items, m.err
}

type mockRevenueQuerier struct {
	revenues map[uuid.UUID]float64
	failFor  map[uuid.UUID]bool
}

func (m *mockRevenueQuerier) GetConsumerRevenue(_ context.Context, _ uuid.UUID, consumerID uuid.UUID) (float64, error) {
	if m.failFor[consumerID] {
		return 0, errors.New("revenue query failed")
	}
	return m.revenues[consumerID], nil
}

// --- Tests ---

func TestImpactAnalysisEngine_Analyze(t *testing.T) {
	t.Parallel()

	orgID := uuid.New()
	nodeID := uuid.New()
	c1ID := uuid.New()
	c2ID := uuid.New()
	c3ID := uuid.New()
	backendID := uuid.New()

	tests := []struct {
		name              string
		items             []ontology.ImpactItem
		revenues          map[uuid.UUID]float64
		failFor           map[uuid.UUID]bool
		wantConsumerCount int
		wantRevenue       float64
		wantEffort        string
		wantRecsContain   []string
		wantErr           bool
	}{
		{
			name: "3 consumers with revenue",
			items: []ontology.ImpactItem{
				{NodeID: c1ID, NodeType: "Consumer", Label: "acme", ImpactScore: 1.0, Depth: 1},
				{NodeID: c2ID, NodeType: "Consumer", Label: "globex", ImpactScore: 0.5, Depth: 2},
				{NodeID: c3ID, NodeType: "Consumer", Label: "initech", ImpactScore: 0.5, Depth: 2},
			},
			revenues: map[uuid.UUID]float64{
				c1ID: 1000.0,
				c2ID: 500.0,
				c3ID: 200.0,
			},
			wantConsumerCount: 3,
			wantRevenue:       1700.0,
			wantEffort:        "low",
			wantRecsContain:   []string{"Notify 3 consumer(s) of deprecation timeline"},
		},
		{
			name:              "no affected nodes",
			items:             []ontology.ImpactItem{},
			revenues:          map[uuid.UUID]float64{},
			wantConsumerCount: 0,
			wantRevenue:       0.0,
			wantEffort:        "none",
			wantRecsContain:   []string{"Verify deprecation timeline"},
		},
		{
			name: "revenue querier error for one consumer continues",
			items: []ontology.ImpactItem{
				{NodeID: c1ID, NodeType: "Consumer", Label: "acme", ImpactScore: 1.0, Depth: 1},
				{NodeID: c2ID, NodeType: "Consumer", Label: "globex", ImpactScore: 0.5, Depth: 2},
			},
			revenues: map[uuid.UUID]float64{
				c1ID: 1000.0,
				c2ID: 500.0,
			},
			failFor:           map[uuid.UUID]bool{c1ID: true},
			wantConsumerCount: 2,
			wantRevenue:       500.0, // only c2 contributes (c1 failed → 0)
			wantEffort:        "low",
		},
		{
			name: "backend node adds backend recommendation",
			items: []ontology.ImpactItem{
				{NodeID: backendID, NodeType: "Backend", Label: "payment-svc", ImpactScore: 1.0, Depth: 1},
			},
			revenues:          map[uuid.UUID]float64{},
			wantConsumerCount: 0,
			wantEffort:        "none",
			wantRecsContain:   []string{"Update backend routing rules"},
		},
		{
			name: "consumer count > 5 gives medium effort",
			items: func() []ontology.ImpactItem {
				items := make([]ontology.ImpactItem, 6)
				for i := range items {
					items[i] = ontology.ImpactItem{NodeID: uuid.New(), NodeType: "Consumer", Label: "c", ImpactScore: 0.3, Depth: 1}
				}
				return items
			}(),
			revenues: map[uuid.UUID]float64{},
			wantConsumerCount: 6,
			wantEffort:        "medium",
		},
		{
			name: "consumer count > 20 gives high effort",
			items: func() []ontology.ImpactItem {
				items := make([]ontology.ImpactItem, 21)
				for i := range items {
					items[i] = ontology.ImpactItem{NodeID: uuid.New(), NodeType: "Consumer", Label: "c", ImpactScore: 0.2, Depth: 1}
				}
				return items
			}(),
			revenues: map[uuid.UUID]float64{},
			wantConsumerCount: 21,
			wantEffort:        "high",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			engine := NewImpactAnalysisEngine(
				&mockImpactGraphQuerier{items: tt.items},
				&mockRevenueQuerier{revenues: tt.revenues, failFor: tt.failFor},
			)

			start := time.Now()
			result, err := engine.Analyze(context.Background(), orgID, nodeID)
			elapsed := time.Since(start)

			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, result)

			assert.Equal(t, tt.wantConsumerCount, result.ConsumerCount)
			assert.InDelta(t, tt.wantRevenue, result.RevenueAtRiskUSD, 0.01)
			assert.Equal(t, tt.wantEffort, result.MigrationEffort)

			for _, rec := range tt.wantRecsContain {
				found := false
				for _, r := range result.Recommendations {
					if len(r) >= len(rec) && r[:len(rec)] == rec {
						found = true
						break
					}
				}
				assert.True(t, found, "expected recommendation containing %q, got %v", rec, result.Recommendations)
			}

			// Mock queriers return instantly so elapsed should be well under 100ms.
			assert.Less(t, elapsed, 100*time.Millisecond, "mock should be fast")
		})
	}
}
