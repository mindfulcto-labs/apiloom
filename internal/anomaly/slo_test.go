package anomaly

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// Mock SLO metric querier
// ---------------------------------------------------------------------------

type mockSLOQuerier struct {
	currentValue float64
	totalReqs    float64
	failedReqs   float64
	err          error
}

func (m *mockSLOQuerier) QueryCurrentValue(_ context.Context, _ string, _ string, _ string) (float64, error) {
	return m.currentValue, m.err
}

func (m *mockSLOQuerier) QueryErrorBudget(_ context.Context, _ string, _ string, _ string, _ time.Duration) (total float64, consumed float64, err error) {
	return m.totalReqs, m.failedReqs, m.err
}

// ---------------------------------------------------------------------------
// SLOTracker tests
// ---------------------------------------------------------------------------

func TestSLOTracker_Evaluate_Healthy(t *testing.T) {
	q := &mockSLOQuerier{
		currentValue: 150.0,  // 150ms p99
		totalReqs:    100000, // 100k requests in window
		failedReqs:   50,     // 50 exceeding target
	}

	tracker := NewSLOTracker(q)

	slo := SLODefinition{
		ID:           uuid.New(),
		OrgID:        uuid.New(),
		Name:         "API P99 Latency",
		TargetMetric: "p99_latency_ms",
		TargetValue:  200.0,
		Window:       "30d",
		NodeID:       "api-gateway",
		NodeType:     "Gateway",
	}

	status, err := tracker.Evaluate(context.Background(), slo)
	require.NoError(t, err)

	assert.False(t, status.Breached)
	assert.Equal(t, 150.0, status.CurrentValue)
	assert.Greater(t, status.ErrorBudgetRemaining, 0.0)
	assert.Less(t, status.BurnRate, 1.0)
}

func TestSLOTracker_Evaluate_Breached(t *testing.T) {
	q := &mockSLOQuerier{
		currentValue: 350.0,  // 350ms p99 — way over 200ms target
		totalReqs:    100000, // 100k total
		failedReqs:   200,    // consumed entire budget (target 0.1% = 100 allowed)
	}

	tracker := NewSLOTracker(q)

	slo := SLODefinition{
		ID:           uuid.New(),
		OrgID:        uuid.New(),
		Name:         "API P99 Latency",
		TargetMetric: "p99_latency_ms",
		TargetValue:  200.0,
		Window:       "30d",
		NodeID:       "api-gateway",
		NodeType:     "Gateway",
	}

	status, err := tracker.Evaluate(context.Background(), slo)
	require.NoError(t, err)

	assert.True(t, status.Breached)
	assert.Equal(t, 350.0, status.CurrentValue)
	assert.LessOrEqual(t, status.ErrorBudgetRemaining, 0.0)
	assert.Greater(t, status.BurnRate, 1.0)
}

func TestBurnRate_Calculation(t *testing.T) {
	tests := []struct {
		name           string
		totalReqs      float64
		failedReqs     float64
		targetValue    float64
		targetMetric   string
		wantBreached   bool
		wantBurnAbove1 bool
	}{
		{
			name:           "low burn rate — healthy",
			totalReqs:      100000,
			failedReqs:     10,
			targetValue:    1.0, // 1% error rate
			targetMetric:   "error_rate_percent",
			wantBreached:   false,
			wantBurnAbove1: false,
		},
		{
			name:           "high burn rate — breaching",
			totalReqs:      100000,
			failedReqs:     2000,
			targetValue:    1.0, // 1% = 1000 allowed
			targetMetric:   "error_rate_percent",
			wantBreached:   true,
			wantBurnAbove1: true,
		},
		{
			name:           "exactly at budget",
			totalReqs:      100000,
			failedReqs:     1000,
			targetValue:    1.0, // 1% = 1000 allowed
			targetMetric:   "error_rate_percent",
			wantBreached:   false, // exactly at limit is not breached
			wantBurnAbove1: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			q := &mockSLOQuerier{
				currentValue: 0.5,
				totalReqs:    tc.totalReqs,
				failedReqs:   tc.failedReqs,
			}

			tracker := NewSLOTracker(q)
			slo := SLODefinition{
				ID:           uuid.New(),
				OrgID:        uuid.New(),
				Name:         "Error Rate",
				TargetMetric: tc.targetMetric,
				TargetValue:  tc.targetValue,
				Window:       "7d",
				NodeID:       "api-gw",
				NodeType:     "Gateway",
			}

			status, err := tracker.Evaluate(context.Background(), slo)
			require.NoError(t, err)

			assert.Equal(t, tc.wantBreached, status.Breached, "breached mismatch")

			if tc.wantBurnAbove1 {
				assert.Greater(t, status.BurnRate, 1.0)
			} else {
				assert.LessOrEqual(t, status.BurnRate, 1.0)
			}
		})
	}
}

func TestSLODefinition_WindowDuration(t *testing.T) {
	tests := []struct {
		window string
		want   time.Duration
	}{
		{"7d", 7 * 24 * time.Hour},
		{"30d", 30 * 24 * time.Hour},
		{"1d", 24 * time.Hour},
	}

	for _, tc := range tests {
		t.Run(tc.window, func(t *testing.T) {
			slo := SLODefinition{Window: tc.window}
			got, err := slo.WindowDuration()
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}
