// Package guardrail enforces deployment-time and runtime API configuration rules.
package guardrail

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

// ErrGuardrailViolation is returned when a route config violates one or more guardrails.
var ErrGuardrailViolation = errors.New("guardrail violation")

// RuleType classifies what a guardrail checks.
type RuleType string

const (
	RuleRequiredBlock  RuleType = "required_block"
	RuleForbiddenBlock RuleType = "forbidden_block"
	RuleRequiredTag    RuleType = "required_tag"
	RuleMaxTimeoutMS   RuleType = "max_timeout_ms"
)

// Guardrail is a single governance rule applied to route deployments.
type Guardrail struct {
	ID        uuid.UUID `json:"id"`
	OrgID     uuid.UUID `json:"org_id"`
	Name      string    `json:"name"`
	RuleType  RuleType  `json:"rule_type"`
	RuleValue string    `json:"rule_value"`
	IsEnabled bool      `json:"is_enabled"`
	CreatedAt time.Time `json:"created_at"`
}

// Violation describes a specific guardrail breach.
type Violation struct {
	GuardrailID   uuid.UUID `json:"guardrail_id"`
	GuardrailName string    `json:"guardrail_name"`
	RuleType      RuleType  `json:"rule_type"`
	RuleValue     string    `json:"rule_value"`
	Detail        string    `json:"detail"` // human-readable explanation
}

// ViolationRecord is a persisted compliance violation.
type ViolationRecord struct {
	ID          uuid.UUID  `json:"id"`
	OrgID       uuid.UUID  `json:"org_id"`
	RouteID     uuid.UUID  `json:"route_id"`
	GuardrailID uuid.UUID  `json:"guardrail_id"`
	DetectedAt  time.Time  `json:"detected_at"`
	ResolvedAt  *time.Time `json:"resolved_at,omitempty"`
	Details     Violation  `json:"details"`
}

// RouteConfig is the minimal projection of a route that the guardrail engine inspects.
// Avoids importing internal/config to prevent cycles.
type RouteConfig struct {
	RouteID    uuid.UUID
	OrgID      uuid.UUID
	Endpoint   string
	BlockNames []string          // names of attached blocks
	Tags       map[string]string
	TimeoutMS  int
}

// Store abstracts persistence for guardrails and violation records.
type Store interface {
	ListEnabled(ctx context.Context, orgID uuid.UUID) ([]Guardrail, error)
	SaveViolation(ctx context.Context, v *ViolationRecord) error
	ResolveViolation(ctx context.Context, routeID uuid.UUID, guardrailID uuid.UUID) error
	ListViolations(ctx context.Context, orgID uuid.UUID, activeOnly bool) ([]ViolationRecord, error)
	Create(ctx context.Context, g *Guardrail) error
	Delete(ctx context.Context, orgID uuid.UUID, id uuid.UUID) error
}
