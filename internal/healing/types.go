// Package healing implements the self-healing pipeline: detect → diagnose → propose → execute/escalate → learn.
package healing

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/flexgateway/flexgateway/internal/anomaly"
)

// RiskLevel classifies how dangerous a remediation action is.
type RiskLevel string

const (
	RiskLow      RiskLevel = "low"
	RiskMedium   RiskLevel = "medium"
	RiskHigh     RiskLevel = "high"
	RiskCritical RiskLevel = "critical"
)

// ActionType identifies a specific remediation action.
type ActionType string

const (
	ActionCertRotation      ActionType = "cert_rotation"
	ActionCacheClear        ActionType = "cache_clear"
	ActionConfigRevertMinor ActionType = "config_revert_minor"
	ActionScaleReplica      ActionType = "scale_replica"
	ActionRateLimitAdjust   ActionType = "rate_limit_adjust"
	ActionCanaryRollback    ActionType = "canary_rollback"
	ActionBudgetRealloc     ActionType = "budget_realloc"
	ActionBlockPolicyChange ActionType = "block_policy_change"
	ActionAPIDeprecation    ActionType = "api_deprecation"
	ActionConsumerSuspend   ActionType = "consumer_suspension"
)

// PipelineState represents the current state of a healing event in the state machine.
type PipelineState string

const (
	StateProposed  PipelineState = "proposed"
	StateApproved  PipelineState = "approved"
	StateExecuting PipelineState = "executing"
	StateCompleted PipelineState = "completed"
	StateFailed    PipelineState = "failed"
	StateEscalated PipelineState = "escalated"
)

// Event represents a single self-healing pipeline event.
type Event struct {
	ID          uuid.UUID     `json:"id"`
	OrgID       uuid.UUID     `json:"org_id"`
	AnomalyID   uuid.UUID     `json:"anomaly_id"`
	ActionType  ActionType    `json:"action_type"`
	RiskLevel   RiskLevel     `json:"risk_level"`
	State       PipelineState `json:"state"`
	Evidence    Evidence      `json:"evidence"`
	ProposedAt  time.Time     `json:"proposed_at"`
	ApprovedAt  *time.Time    `json:"approved_at,omitempty"`
	ApprovedBy  *uuid.UUID    `json:"approved_by,omitempty"`
	ExecutedAt  *time.Time    `json:"executed_at,omitempty"`
	CompletedAt *time.Time    `json:"completed_at,omitempty"`
	ErrorMsg    string        `json:"error_message,omitempty"`
	LearnedAt   *time.Time    `json:"learned_at,omitempty"`
}

// Evidence holds the diagnostic context that justifies the proposed action.
type Evidence struct {
	Anomaly   anomaly.Anomaly    `json:"anomaly"`
	RootCause *anomaly.RootCause `json:"root_cause,omitempty"`
	Metrics   map[string]float64 `json:"metrics"`
}

// Store abstracts persistence for healing pipeline events.
// Defined in consumer package per interfaces-in-consumer rule.
type Store interface {
	Save(ctx context.Context, e *Event) error
	Get(ctx context.Context, id uuid.UUID) (*Event, error)
	UpdateState(ctx context.Context, id uuid.UUID, state PipelineState) error
	SetApproved(ctx context.Context, id uuid.UUID, approverID uuid.UUID) error
	SetCompleted(ctx context.Context, id uuid.UUID) error
	SetFailed(ctx context.Context, id uuid.UUID, errMsg string) error
	SetLearned(ctx context.Context, id uuid.UUID) error
	ListPending(ctx context.Context, orgID uuid.UUID) ([]Event, error)
}

// Executor executes a low-risk action. Returns an error if the action fails.
// Defined in consumer package per interfaces-in-consumer rule.
type Executor interface {
	Execute(ctx context.Context, e *Event) error
	CanExecute(action ActionType) bool
}

// Learner updates baselines after a successfully executed healing event.
// Defined in consumer package per interfaces-in-consumer rule.
type Learner interface {
	Learn(ctx context.Context, e *Event) error
}
