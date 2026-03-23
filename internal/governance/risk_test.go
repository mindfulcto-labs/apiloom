package governance

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRiskLevelOrdering(t *testing.T) {
	t.Parallel()

	assert.Less(t, int(RiskLow), int(RiskMedium))
	assert.Less(t, int(RiskMedium), int(RiskHigh))
	assert.Less(t, int(RiskHigh), int(RiskCritical))
}

func TestRiskLevelString(t *testing.T) {
	t.Parallel()

	tests := []struct {
		level RiskLevel
		want  string
	}{
		{RiskLow, "low"},
		{RiskMedium, "medium"},
		{RiskHigh, "high"},
		{RiskCritical, "critical"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, tt.level.String())
		})
	}
}

func TestActionTypeConstants(t *testing.T) {
	t.Parallel()

	// Verify all action type constants are defined.
	types := []ActionType{ActionRead, ActionWrite, ActionDelete, ActionFinancial, ActionAdmin, ActionBulk}
	assert.Len(t, types, 6)
}

func TestResourceScopeConstants(t *testing.T) {
	t.Parallel()

	scopes := []ResourceScope{ScopeSingle, ScopeScoped, ScopeCrossSystem, ScopeOrgWide}
	assert.Len(t, scopes, 4)
}
