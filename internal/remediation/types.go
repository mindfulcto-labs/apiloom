// Package remediation provides a typed catalog of automatable remediation actions
// with risk classification. Phase 9 defines the registry (read-only).
// Phase 10 builds the execution engine.
package remediation

// RiskLevel classifies the risk of a remediation action.
type RiskLevel string

const (
	// RiskLow actions are safe to automate without human approval.
	RiskLow RiskLevel = "low"
	// RiskMedium actions generate a warning notification but execute automatically.
	RiskMedium RiskLevel = "medium"
	// RiskHigh actions require human approval before execution.
	RiskHigh RiskLevel = "high"
	// RiskCritical actions require human approval and are flagged for escalation.
	RiskCritical RiskLevel = "critical"
)

// ActionParam describes a single parameter accepted by a remediation action.
type ActionParam struct {
	Name        string `json:"name"`
	Type        string `json:"type"`        // "string", "int", "uuid"
	Required    bool   `json:"required"`
	Description string `json:"description"`
}

// Action is an automatable remediation action with risk classification.
type Action struct {
	ID               string        `json:"id"`
	Name             string        `json:"name"`
	Description      string        `json:"description"`
	RiskLevel        RiskLevel     `json:"risk_level"`
	TargetTypes      []string      `json:"target_types"`
	Reversible       bool          `json:"reversible"`
	Params           []ActionParam `json:"params"`
	RequiresApproval bool          `json:"requires_approval"`
}

// ActionFilter restricts which actions are returned from the Registry.
type ActionFilter struct {
	RiskLevel  string
	TargetType string
}
