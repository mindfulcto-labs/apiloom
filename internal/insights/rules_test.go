package insights

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- Mock data sources for rules ---

type mockBudgetQuerier struct {
	budgets []BudgetStatus
	err     error
}

func (m *mockBudgetQuerier) ListBudgetStatuses(ctx context.Context, orgID uuid.UUID) ([]BudgetStatus, error) {
	return m.budgets, m.err
}

type mockSLOQuerier struct {
	statuses []SLOStatus
	err      error
}

func (m *mockSLOQuerier) ListSLOStatuses(ctx context.Context, orgID uuid.UUID) ([]SLOStatus, error) {
	return m.statuses, m.err
}

type mockTrafficQuerier struct {
	routes []RouteTraffic
	err    error
}

func (m *mockTrafficQuerier) ListRouteTraffic(ctx context.Context, orgID uuid.UUID, since time.Time) ([]RouteTraffic, error) {
	return m.routes, m.err
}

type mockCertQuerier struct {
	certs []CertStatus
	err   error
}

func (m *mockCertQuerier) ListCertificates(ctx context.Context, orgID uuid.UUID) ([]CertStatus, error) {
	return m.certs, m.err
}

type mockErrorRateQuerier struct {
	routes []RouteErrorRate
	err    error
}

func (m *mockErrorRateQuerier) ListRouteErrorRates(ctx context.Context, orgID uuid.UUID, window time.Duration) ([]RouteErrorRate, error) {
	return m.routes, m.err
}

// --- BudgetApproachingRule tests ---

func TestBudgetApproachingRule_FiresAbove80Percent(t *testing.T) {
	tests := []struct {
		name      string
		budgets   []BudgetStatus
		wantCount int
	}{
		{
			name: "budget at 85% fires",
			budgets: []BudgetStatus{
				{AgentID: "agent-1", AgentName: "agent-foo", UsedValue: 85, LimitValue: 100, PeriodEnd: time.Now().Add(2 * time.Hour)},
			},
			wantCount: 1,
		},
		{
			name: "budget at 70% does not fire",
			budgets: []BudgetStatus{
				{AgentID: "agent-1", AgentName: "agent-foo", UsedValue: 70, LimitValue: 100, PeriodEnd: time.Now().Add(2 * time.Hour)},
			},
			wantCount: 0,
		},
		{
			name: "budget at 90% but period ending soon (under 1h) does not fire",
			budgets: []BudgetStatus{
				{AgentID: "agent-1", AgentName: "agent-foo", UsedValue: 90, LimitValue: 100, PeriodEnd: time.Now().Add(30 * time.Minute)},
			},
			wantCount: 0,
		},
		{
			name: "budget exactly at 80% fires",
			budgets: []BudgetStatus{
				{AgentID: "agent-1", AgentName: "agent-foo", UsedValue: 80, LimitValue: 100, PeriodEnd: time.Now().Add(2 * time.Hour)},
			},
			wantCount: 1,
		},
		{
			name: "zero limit does not fire or panic",
			budgets: []BudgetStatus{
				{AgentID: "agent-1", AgentName: "agent-foo", UsedValue: 50, LimitValue: 0, PeriodEnd: time.Now().Add(2 * time.Hour)},
			},
			wantCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rule := NewBudgetApproachingRule(&mockBudgetQuerier{budgets: tt.budgets})
			insights, err := rule.Evaluate(context.Background(), uuid.New())
			require.NoError(t, err)
			assert.Len(t, insights, tt.wantCount)
			if tt.wantCount > 0 {
				assert.Equal(t, "budget_approaching", insights[0].Type)
				assert.Equal(t, "warning", insights[0].Severity)
				assert.Contains(t, insights[0].Title, "agent-foo")
			}
		})
	}
}

func TestBudgetApproachingRule_GracefulDegradation(t *testing.T) {
	rule := NewBudgetApproachingRule(nil)
	insights, err := rule.Evaluate(context.Background(), uuid.New())
	require.NoError(t, err)
	assert.Empty(t, insights)
}

// --- SLODegradingRule tests ---

func TestSLODegradingRule_FiresAboveBurnRate1_5(t *testing.T) {
	tests := []struct {
		name      string
		statuses  []SLOStatus
		wantCount int
	}{
		{
			name: "burn rate 2.0 fires",
			statuses: []SLOStatus{
				{SLOID: "slo-1", SLOName: "availability-99", BurnRate: 2.0, RemainingBudget: 0.5},
			},
			wantCount: 1,
		},
		{
			name: "burn rate 1.0 does not fire",
			statuses: []SLOStatus{
				{SLOID: "slo-1", SLOName: "availability-99", BurnRate: 1.0, RemainingBudget: 0.8},
			},
			wantCount: 0,
		},
		{
			name: "burn rate exactly 1.5 fires",
			statuses: []SLOStatus{
				{SLOID: "slo-1", SLOName: "availability-99", BurnRate: 1.5, RemainingBudget: 0.6},
			},
			wantCount: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rule := NewSLODegradingRule(&mockSLOQuerier{statuses: tt.statuses})
			insights, err := rule.Evaluate(context.Background(), uuid.New())
			require.NoError(t, err)
			assert.Len(t, insights, tt.wantCount)
			if tt.wantCount > 0 {
				assert.Equal(t, "slo_degrading", insights[0].Type)
				assert.Equal(t, "warning", insights[0].Severity)
			}
		})
	}
}

func TestSLODegradingRule_GracefulDegradation(t *testing.T) {
	rule := NewSLODegradingRule(nil)
	insights, err := rule.Evaluate(context.Background(), uuid.New())
	require.NoError(t, err)
	assert.Empty(t, insights)
}

// --- UnusedRouteRule tests ---

func TestUnusedRouteRule_FiresForZeroTraffic7Days(t *testing.T) {
	tests := []struct {
		name      string
		routes    []RouteTraffic
		wantCount int
	}{
		{
			name: "route with zero requests fires",
			routes: []RouteTraffic{
				{RouteID: "route-1", RouteName: "legacy-api", RequestCount: 0},
			},
			wantCount: 1,
		},
		{
			name: "route with traffic does not fire",
			routes: []RouteTraffic{
				{RouteID: "route-1", RouteName: "active-api", RequestCount: 150},
			},
			wantCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rule := NewUnusedRouteRule(&mockTrafficQuerier{routes: tt.routes})
			insights, err := rule.Evaluate(context.Background(), uuid.New())
			require.NoError(t, err)
			assert.Len(t, insights, tt.wantCount)
			if tt.wantCount > 0 {
				assert.Equal(t, "unused_route", insights[0].Type)
				assert.Equal(t, "info", insights[0].Severity)
			}
		})
	}
}

func TestUnusedRouteRule_GracefulDegradation(t *testing.T) {
	rule := NewUnusedRouteRule(nil)
	insights, err := rule.Evaluate(context.Background(), uuid.New())
	require.NoError(t, err)
	assert.Empty(t, insights)
}

// --- CertificateExpiryRule tests ---

func TestCertificateExpiryRule_FiresWithin14Days(t *testing.T) {
	tests := []struct {
		name      string
		certs     []CertStatus
		wantCount int
		severity  string
	}{
		{
			name: "cert expiring in 3 days fires critical",
			certs: []CertStatus{
				{CertID: "cert-1", Domain: "api.example.com", ExpiresAt: time.Now().Add(3 * 24 * time.Hour)},
			},
			wantCount: 1,
			severity:  "critical",
		},
		{
			name: "cert expiring in 10 days fires warning",
			certs: []CertStatus{
				{CertID: "cert-1", Domain: "api.example.com", ExpiresAt: time.Now().Add(10 * 24 * time.Hour)},
			},
			wantCount: 1,
			severity:  "warning",
		},
		{
			name: "cert expiring in 30 days does not fire",
			certs: []CertStatus{
				{CertID: "cert-1", Domain: "api.example.com", ExpiresAt: time.Now().Add(30 * 24 * time.Hour)},
			},
			wantCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rule := NewCertificateExpiryRule(&mockCertQuerier{certs: tt.certs})
			insights, err := rule.Evaluate(context.Background(), uuid.New())
			require.NoError(t, err)
			assert.Len(t, insights, tt.wantCount)
			if tt.wantCount > 0 {
				assert.Equal(t, "cert_expiry", insights[0].Type)
				assert.Equal(t, tt.severity, insights[0].Severity)
			}
		})
	}
}

func TestCertificateExpiryRule_GracefulDegradation(t *testing.T) {
	rule := NewCertificateExpiryRule(nil)
	insights, err := rule.Evaluate(context.Background(), uuid.New())
	require.NoError(t, err)
	assert.Empty(t, insights)
}

// --- HighErrorRateRule tests ---

func TestHighErrorRateRule_FiresAbove5Percent(t *testing.T) {
	tests := []struct {
		name      string
		routes    []RouteErrorRate
		wantCount int
	}{
		{
			name: "8% error rate fires",
			routes: []RouteErrorRate{
				{RouteID: "route-1", RouteName: "failing-api", ErrorRate: 8.0},
			},
			wantCount: 1,
		},
		{
			name: "3% error rate does not fire",
			routes: []RouteErrorRate{
				{RouteID: "route-1", RouteName: "ok-api", ErrorRate: 3.0},
			},
			wantCount: 0,
		},
		{
			name: "exactly 5% fires",
			routes: []RouteErrorRate{
				{RouteID: "route-1", RouteName: "edge-api", ErrorRate: 5.0},
			},
			wantCount: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rule := NewHighErrorRateRule(&mockErrorRateQuerier{routes: tt.routes})
			insights, err := rule.Evaluate(context.Background(), uuid.New())
			require.NoError(t, err)
			assert.Len(t, insights, tt.wantCount)
			if tt.wantCount > 0 {
				assert.Equal(t, "high_error_rate", insights[0].Type)
				assert.Equal(t, "critical", insights[0].Severity)
			}
		})
	}
}

func TestHighErrorRateRule_GracefulDegradation(t *testing.T) {
	rule := NewHighErrorRateRule(nil)
	insights, err := rule.Evaluate(context.Background(), uuid.New())
	require.NoError(t, err)
	assert.Empty(t, insights)
}
