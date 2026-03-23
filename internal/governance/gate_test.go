package governance

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGate_LowRisk(t *testing.T) {
	t.Parallel()

	gate := NewAutonomyGate()
	result := gate.Evaluate(RiskLow)

	assert.Equal(t, GateAutoExecute, result.Decision)
	assert.Equal(t, RiskLow, result.Risk)
	assert.False(t, result.Warning)
	assert.Empty(t, result.BlockReason)
}

func TestGate_MediumRisk(t *testing.T) {
	t.Parallel()

	gate := NewAutonomyGate()
	result := gate.Evaluate(RiskMedium)

	assert.Equal(t, GateAutoExecute, result.Decision)
	assert.Equal(t, RiskMedium, result.Risk)
	assert.True(t, result.Warning)
	assert.Empty(t, result.BlockReason)
}

func TestGate_HighRisk(t *testing.T) {
	t.Parallel()

	gate := NewAutonomyGate()
	result := gate.Evaluate(RiskHigh)

	assert.Equal(t, GateRequiresApproval, result.Decision)
	assert.Equal(t, RiskHigh, result.Risk)
	assert.Empty(t, result.BlockReason)
}

func TestGate_CriticalRisk(t *testing.T) {
	t.Parallel()

	gate := NewAutonomyGate()
	result := gate.Evaluate(RiskCritical)

	assert.Equal(t, GateBlocked, result.Decision)
	assert.Equal(t, RiskCritical, result.Risk)
	assert.NotEmpty(t, result.BlockReason)
	// Critical must not be auto-execute or requires-approval.
	assert.NotEqual(t, GateAutoExecute, result.Decision)
	assert.NotEqual(t, GateRequiresApproval, result.Decision)
}

func TestGate_AllDecisions(t *testing.T) {
	t.Parallel()

	gate := NewAutonomyGate()

	tests := []struct {
		risk     RiskLevel
		decision GateDecision
	}{
		{RiskLow, GateAutoExecute},
		{RiskMedium, GateAutoExecute},
		{RiskHigh, GateRequiresApproval},
		{RiskCritical, GateBlocked},
	}

	for _, tt := range tests {
		t.Run(tt.risk.String(), func(t *testing.T) {
			t.Parallel()
			result := gate.Evaluate(tt.risk)
			assert.Equal(t, tt.decision, result.Decision)
		})
	}
}
