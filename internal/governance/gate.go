package governance

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var gateDecisionsTotal = promauto.NewCounterVec(
	prometheus.CounterOpts{
		Name: "flexgw_governance_gate_decisions_total",
		Help: "Total autonomy gate decisions by risk level and decision type.",
	},
	[]string{"risk_level", "decision"},
)

// GateDecision is the outcome of an autonomy gate evaluation.
type GateDecision string

const (
	// GateAutoExecute allows the action to proceed without human involvement.
	GateAutoExecute GateDecision = "auto_execute"
	// GateRequiresApproval queues the action for human approval before execution.
	GateRequiresApproval GateDecision = "requires_approval"
	// GateBlocked permanently blocks the action without an approval path.
	GateBlocked GateDecision = "blocked"
)

// GateResult holds the decision and metadata from an autonomy gate evaluation.
type GateResult struct {
	// Decision is the outcome for this risk level.
	Decision GateDecision
	// Risk is the evaluated risk level.
	Risk RiskLevel
	// Warning is true for medium-risk auto-executions (notify operator after).
	Warning bool
	// BlockReason explains why a critical action was blocked.
	BlockReason string
}

// AutonomyGate evaluates a RiskLevel and returns a GateResult.
// It is stateless — all state is in the caller.
type AutonomyGate struct{}

// NewAutonomyGate creates a stateless AutonomyGate.
func NewAutonomyGate() *AutonomyGate {
	return &AutonomyGate{}
}

// Evaluate maps a RiskLevel to a GateResult:
//   - Low → auto-execute (no notification)
//   - Medium → auto-execute with warning flag (notify operator after execution)
//   - High → requires approval (action queued for human review)
//   - Critical → blocked entirely (no approval path without multi-party configuration)
func (g *AutonomyGate) Evaluate(risk RiskLevel) GateResult {
	var result GateResult
	result.Risk = risk

	switch risk {
	case RiskLow:
		result.Decision = GateAutoExecute
		result.Warning = false

	case RiskMedium:
		result.Decision = GateAutoExecute
		result.Warning = true

	case RiskHigh:
		result.Decision = GateRequiresApproval

	default: // RiskCritical and anything unknown.
		result.Decision = GateBlocked
		result.BlockReason = "critical-risk action requires multi-party approval; contact your platform administrator"
	}

	gateDecisionsTotal.WithLabelValues(risk.String(), string(result.Decision)).Inc()
	return result
}
