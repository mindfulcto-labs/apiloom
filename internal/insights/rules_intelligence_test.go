package insights

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- RateLimitSaturationRule Tests ---

type mockRateLimitQuerier struct {
	statuses []RateLimitStatus
	err      error
}

func (m *mockRateLimitQuerier) ListRateLimitedRoutes(_ context.Context, _ uuid.UUID, _ time.Duration) ([]RateLimitStatus, error) {
	return m.statuses, m.err
}

func TestRateLimitSaturationRule(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		statuses     []RateLimitStatus
		wantCount    int
		wantSeverity string
		nilQuerier   bool
	}{
		{
			name: "8 of 10 consumers rate limited (80%) → fires, warning",
			statuses: []RateLimitStatus{
				{RouteID: "r1", RouteName: "api/v1/payments", TotalConsumers: 10, RateLimitedConsumers: 8},
			},
			wantCount:    1,
			wantSeverity: "warning",
		},
		{
			name: "10 of 10 consumers rate limited (100%) → fires, critical",
			statuses: []RateLimitStatus{
				{RouteID: "r1", RouteName: "api/v1/payments", TotalConsumers: 10, RateLimitedConsumers: 10},
			},
			wantCount:    1,
			wantSeverity: "critical",
		},
		{
			name: "7 of 10 (70%) → does not fire",
			statuses: []RateLimitStatus{
				{RouteID: "r1", RouteName: "api/v1/payments", TotalConsumers: 10, RateLimitedConsumers: 7},
			},
			wantCount: 0,
		},
		{
			name: "TotalConsumers=0 → does not fire (avoid div-by-zero)",
			statuses: []RateLimitStatus{
				{RouteID: "r1", RouteName: "empty-route", TotalConsumers: 0, RateLimitedConsumers: 0},
			},
			wantCount: 0,
		},
		{
			name:       "nil querier → nil, nil",
			nilQuerier: true,
			wantCount:  0,
		},
		{
			name: "19 of 20 (95%) → critical",
			statuses: []RateLimitStatus{
				{RouteID: "r1", RouteName: "api/v1/search", TotalConsumers: 20, RateLimitedConsumers: 19},
			},
			wantCount:    1,
			wantSeverity: "critical",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var rule *RateLimitSaturationRule
			if tt.nilQuerier {
				rule = NewRateLimitSaturationRule(nil)
			} else {
				rule = NewRateLimitSaturationRule(&mockRateLimitQuerier{statuses: tt.statuses})
			}

			insights, err := rule.Evaluate(context.Background(), uuid.New())
			require.NoError(t, err)
			assert.Equal(t, tt.wantCount, len(insights))
			if tt.wantCount > 0 && tt.wantSeverity != "" {
				assert.Equal(t, tt.wantSeverity, insights[0].Severity)
				assert.Equal(t, "rate_limit_saturation", insights[0].Type)
				assert.Equal(t, "route", insights[0].NodeType)
			}
		})
	}
}

// --- ConsumerChurnRule Tests ---

type mockConsumerActivityQuerier struct {
	consumers []ConsumerActivity
	err       error
}

func (m *mockConsumerActivityQuerier) ListInactiveConsumers(_ context.Context, _ uuid.UUID, _ time.Time) ([]ConsumerActivity, error) {
	return m.consumers, m.err
}

func TestConsumerChurnRule(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name       string
		consumers  []ConsumerActivity
		wantCount  int
		nilQuerier bool
	}{
		{
			name: "consumer inactive 20 days → fires",
			consumers: []ConsumerActivity{
				{ConsumerID: "c1", ConsumerName: "acme", LastSeenAt: now.Add(-20 * 24 * time.Hour)},
			},
			wantCount: 1,
		},
		{
			name: "consumer inactive 13 days → does not fire",
			consumers: []ConsumerActivity{
				{ConsumerID: "c1", ConsumerName: "globex", LastSeenAt: now.Add(-13 * 24 * time.Hour)},
			},
			wantCount: 0,
		},
		{
			name: "consumer inactive exactly 14 days → fires",
			consumers: []ConsumerActivity{
				{ConsumerID: "c1", ConsumerName: "initech", LastSeenAt: now.Add(-14 * 24 * time.Hour)},
			},
			wantCount: 1,
		},
		{
			name:       "nil querier → nil, nil",
			nilQuerier: true,
			wantCount:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var rule *ConsumerChurnRule
			if tt.nilQuerier {
				rule = NewConsumerChurnRule(nil)
			} else {
				rule = &ConsumerChurnRule{
					querier: &mockConsumerActivityQuerier{consumers: tt.consumers},
					nowFunc: func() time.Time { return now },
				}
			}

			insights, err := rule.Evaluate(context.Background(), uuid.New())
			require.NoError(t, err)
			assert.Equal(t, tt.wantCount, len(insights))
			if tt.wantCount > 0 {
				assert.Equal(t, "consumer_churn_risk", insights[0].Type)
				assert.Equal(t, "consumer", insights[0].NodeType)
				assert.Equal(t, "info", insights[0].Severity)
			}
		})
	}
}

// --- SchemaDriftRule Tests ---

type mockSchemaDriftQuerier struct {
	drifts []DriftAlert
	err    error
}

func (m *mockSchemaDriftQuerier) ListUnacknowledgedDrifts(_ context.Context, _ uuid.UUID, _ time.Time) ([]DriftAlert, error) {
	return m.drifts, m.err
}

func TestSchemaDriftRule(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name       string
		drifts     []DriftAlert
		wantCount  int
		nilQuerier bool
	}{
		{
			name: "drift 2 hours old → fires",
			drifts: []DriftAlert{
				{
					RouteID:        "r1",
					RoutePath:      "/api/v1/payments",
					DetectedAt:     now.Add(-2 * time.Hour),
					OldFingerprint: "abcdef1234567890",
					NewFingerprint: "fedcba0987654321",
				},
			},
			wantCount: 1,
		},
		{
			name: "drift 30 minutes old → does not fire (within grace period)",
			drifts: []DriftAlert{
				{
					RouteID:        "r1",
					RoutePath:      "/api/v1/payments",
					DetectedAt:     now.Add(-30 * time.Minute),
					OldFingerprint: "abc",
					NewFingerprint: "def",
				},
			},
			wantCount: 0,
		},
		{
			name: "drift exactly 1 hour old → fires",
			drifts: []DriftAlert{
				{
					RouteID:        "r1",
					RoutePath:      "/api/v1/payments",
					DetectedAt:     now.Add(-1 * time.Hour),
					OldFingerprint: "aabbccdd11223344",
					NewFingerprint: "11223344aabbccdd",
				},
			},
			wantCount: 1,
		},
		{
			name:       "nil querier → nil, nil",
			nilQuerier: true,
			wantCount:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var rule *SchemaDriftRule
			if tt.nilQuerier {
				rule = NewSchemaDriftRule(nil)
			} else {
				rule = &SchemaDriftRule{
					querier: &mockSchemaDriftQuerier{drifts: tt.drifts},
					nowFunc: func() time.Time { return now },
				}
			}

			insights, err := rule.Evaluate(context.Background(), uuid.New())
			require.NoError(t, err)
			assert.Equal(t, tt.wantCount, len(insights))
			if tt.wantCount > 0 {
				assert.Equal(t, "schema_drift", insights[0].Type)
				assert.Equal(t, "route", insights[0].NodeType)
				assert.Equal(t, "warning", insights[0].Severity)
			}
		})
	}
}

// --- TeamBudgetAlertRule Tests ---

type mockTeamBudgetQuerier struct {
	statuses []TeamBudgetStatus
	err      error
}

func (m *mockTeamBudgetQuerier) ListTeamBudgetStatuses(_ context.Context, _ uuid.UUID) ([]TeamBudgetStatus, error) {
	return m.statuses, m.err
}

func TestTeamBudgetAlertRule(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name         string
		statuses     []TeamBudgetStatus
		wantCount    int
		wantSeverity string
		nilQuerier   bool
	}{
		{
			name: "85% consumed, 6h remaining → fires, warning",
			statuses: []TeamBudgetStatus{
				{TeamID: "t1", TeamName: "engineering", UsedValue: 85, LimitValue: 100, PeriodEnd: now.Add(6 * time.Hour)},
			},
			wantCount:    1,
			wantSeverity: "warning",
		},
		{
			name: "96% consumed, 2h remaining → fires, critical",
			statuses: []TeamBudgetStatus{
				{TeamID: "t1", TeamName: "engineering", UsedValue: 96, LimitValue: 100, PeriodEnd: now.Add(2 * time.Hour)},
			},
			wantCount:    1,
			wantSeverity: "critical",
		},
		{
			name: "85% consumed, 30min remaining → does not fire (period almost over)",
			statuses: []TeamBudgetStatus{
				{TeamID: "t1", TeamName: "engineering", UsedValue: 85, LimitValue: 100, PeriodEnd: now.Add(30 * time.Minute)},
			},
			wantCount: 0,
		},
		{
			name: "70% consumed → does not fire",
			statuses: []TeamBudgetStatus{
				{TeamID: "t1", TeamName: "engineering", UsedValue: 70, LimitValue: 100, PeriodEnd: now.Add(24 * time.Hour)},
			},
			wantCount: 0,
		},
		{
			name: "LimitValue=0 → does not fire (guard div-by-zero)",
			statuses: []TeamBudgetStatus{
				{TeamID: "t1", TeamName: "engineering", UsedValue: 0, LimitValue: 0, PeriodEnd: now.Add(24 * time.Hour)},
			},
			wantCount: 0,
		},
		{
			name:       "nil querier → nil, nil",
			nilQuerier: true,
			wantCount:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var rule *TeamBudgetAlertRule
			if tt.nilQuerier {
				rule = NewTeamBudgetAlertRule(nil)
			} else {
				rule = &TeamBudgetAlertRule{
					querier: &mockTeamBudgetQuerier{statuses: tt.statuses},
					nowFunc: func() time.Time { return now },
				}
			}

			insights, err := rule.Evaluate(context.Background(), uuid.New())
			require.NoError(t, err)
			assert.Equal(t, tt.wantCount, len(insights))
			if tt.wantCount > 0 && tt.wantSeverity != "" {
				assert.Equal(t, tt.wantSeverity, insights[0].Severity)
				assert.Equal(t, "team_budget_alert", insights[0].Type)
				assert.Equal(t, "team", insights[0].NodeType)
			}
		})
	}
}

// --- ValidInsightTypes Tests ---

func TestValidInsightTypes_Count(t *testing.T) {
	t.Parallel()
	types := ValidInsightTypes()
	assert.Len(t, types, 9, "expected 5 original + 4 new insight types")

	// Verify new types are present.
	assert.True(t, types["rate_limit_saturation"])
	assert.True(t, types["consumer_churn_risk"])
	assert.True(t, types["schema_drift"])
	assert.True(t, types["team_budget_alert"])
}
