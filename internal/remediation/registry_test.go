package remediation

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewRegistry_ContainsFiveActions(t *testing.T) {
	t.Parallel()
	r := NewRegistry()
	all := r.List(ActionFilter{})
	assert.Len(t, all, 5, "registry should contain exactly 5 built-in actions")
}

func TestRegistry_List_NoFilter_ReturnsAll(t *testing.T) {
	t.Parallel()
	r := NewRegistry()
	actions := r.List(ActionFilter{})
	assert.Len(t, actions, 5)
}

func TestRegistry_List_FilterByRiskLow_ReturnsThree(t *testing.T) {
	t.Parallel()
	r := NewRegistry()
	actions := r.List(ActionFilter{RiskLevel: "low"})
	// config_revert, cache_clear, cert_rotation
	assert.Len(t, actions, 3)
	for _, a := range actions {
		assert.Equal(t, RiskLow, a.RiskLevel)
	}
}

func TestRegistry_List_FilterByRiskMedium_ReturnsOne(t *testing.T) {
	t.Parallel()
	r := NewRegistry()
	actions := r.List(ActionFilter{RiskLevel: "medium"})
	require.Len(t, actions, 1)
	assert.Equal(t, "rate_limit_adjust", actions[0].ID)
}

func TestRegistry_List_FilterByRiskHigh_ReturnsOne(t *testing.T) {
	t.Parallel()
	r := NewRegistry()
	actions := r.List(ActionFilter{RiskLevel: "high"})
	require.Len(t, actions, 1)
	assert.Equal(t, "consumer_suspend", actions[0].ID)
}

func TestRegistry_List_FilterByRiskCritical_ReturnsZero(t *testing.T) {
	t.Parallel()
	r := NewRegistry()
	actions := r.List(ActionFilter{RiskLevel: "critical"})
	assert.Empty(t, actions)
}

func TestRegistry_List_FilterByTargetRoute_ReturnsThree(t *testing.T) {
	t.Parallel()
	r := NewRegistry()
	// cache_clear, rate_limit_adjust, cert_rotation have "Route" in TargetTypes
	actions := r.List(ActionFilter{TargetType: "Route"})
	assert.Len(t, actions, 3)
}

func TestRegistry_List_FilterByTargetConsumer_ReturnsOne(t *testing.T) {
	t.Parallel()
	r := NewRegistry()
	actions := r.List(ActionFilter{TargetType: "Consumer"})
	require.Len(t, actions, 1)
	assert.Equal(t, "consumer_suspend", actions[0].ID)
}

func TestRegistry_List_FilterByTargetGateway_ReturnsTwo(t *testing.T) {
	t.Parallel()
	r := NewRegistry()
	// config_revert and cert_rotation target "Gateway"
	actions := r.List(ActionFilter{TargetType: "Gateway"})
	assert.Len(t, actions, 2)
}

func TestRegistry_List_CombinedFilter(t *testing.T) {
	t.Parallel()
	r := NewRegistry()
	// low risk + Route target: cache_clear, cert_rotation (rate_limit_adjust is medium)
	actions := r.List(ActionFilter{RiskLevel: "low", TargetType: "Route"})
	assert.Len(t, actions, 2)
}

func TestRegistry_List_NonexistentRisk_ReturnsEmpty(t *testing.T) {
	t.Parallel()
	r := NewRegistry()
	actions := r.List(ActionFilter{RiskLevel: "nonexistent"})
	assert.Empty(t, actions)
}

func TestRegistry_Get_ConfigRevert(t *testing.T) {
	t.Parallel()
	r := NewRegistry()
	action, ok := r.Get("config_revert")
	require.True(t, ok)
	require.NotNil(t, action)
	assert.Equal(t, "config_revert", action.ID)
	assert.True(t, action.Reversible)
	assert.False(t, action.RequiresApproval, "low risk should not require approval")
	assert.Len(t, action.Params, 1)
	assert.Equal(t, "target_version", action.Params[0].Name)
}

func TestRegistry_Get_ConsumerSuspend_RequiresApproval(t *testing.T) {
	t.Parallel()
	r := NewRegistry()
	action, ok := r.Get("consumer_suspend")
	require.True(t, ok)
	require.NotNil(t, action)
	assert.True(t, action.RequiresApproval, "high risk should require approval")
	assert.Equal(t, RiskHigh, action.RiskLevel)
}

func TestRegistry_Get_Nonexistent_ReturnsFalse(t *testing.T) {
	t.Parallel()
	r := NewRegistry()
	action, ok := r.Get("nonexistent_action")
	assert.False(t, ok)
	assert.Nil(t, action)
}

func TestRegistry_RequiresApproval_HighAndCritical(t *testing.T) {
	t.Parallel()
	tests := []struct {
		risk  RiskLevel
		wants bool
	}{
		{RiskLow, false},
		{RiskMedium, false},
		{RiskHigh, true},
		{RiskCritical, true},
	}
	for _, tt := range tests {
		t.Run(string(tt.risk), func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.wants, requiresApproval(tt.risk))
		})
	}
}
